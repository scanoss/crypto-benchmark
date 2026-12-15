#!/usr/bin/env bash
# Produce independent inputs. Build sources, private key and store password
# never enter the scan roots. The manifest is the oracle for this run.
set -euo pipefail
if [[ $# != 1 || -e $1 ]]; then
  echo 'usage: prepare-suite-d.sh NEW_OUTPUT_DIR' >&2
  exit 2
fi
umask 077
root=$(realpath -m "$1")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$root/inputs"
cd "$root/inputs"
printf 'case\tfile\texpected\n' >../expected.tsv
pair() {
  mkdir "$1"
  printf '%s\tpositive.%s\t%s\n%s\tnegative.%s\tnone\n' "$1" "$2" "$3" "$1" "$2" >>../expected.tsv
}
pair pem pem X509
pair der der X509
openssl req -new -x509 -newkey rsa:2048 -nodes -days 14 -sha256 -subj /CN=asset.invalid \
  -keyout "$tmp/key" -out pem/positive.pem 2>"$tmp/log"
openssl x509 -in pem/positive.pem -outform DER -out der/positive.der
openssl x509 -in pem/positive.pem -noout -fingerprint -sha256 -enddate -subject >../certificate.txt
printf 'plain text\n' >pem/negative.pem
printf '\060\003\002\001\001' >der/negative.der
export STOREPASS=$(openssl rand -hex 16)
for kind in JKS PKCS12; do
  ext=jks
  if [[ $kind == PKCS12 ]]; then ext=p12; fi
  pair "$kind" "$ext" 'trust store with one X509 certificate'
  keytool -importcert -noprompt -storetype "$kind" -keystore "$kind/positive.$ext" \
    -file pem/positive.pem -alias sample -storepass:env STOREPASS
  keytool -list -keystore "$kind/positive.$ext" -storetype "$kind" -storepass:env STOREPASS -alias sample >"../$kind.txt"
  printf 'not a store\n' >"$kind/negative.$ext"
done
unset STOREPASS
pair bytecode class SHA-256
echo 'class Positive { Object digest() throws Exception { return java.security.MessageDigest.getInstance("SHA-256"); } }' >"$tmp/Positive.java"
echo 'class Negative { String text() { return "SHA-256"; } }' >"$tmp/Negative.java"
javac -g:none "$tmp"/*.java
cp "$tmp/Positive.class" bytecode/positive.class
cp "$tmp/Negative.class" bytecode/negative.class
pair native so SHA-256
printf '#include <openssl/sha.h>\nvoid digest(unsigned char *p) { SHA256(p, 8, p); }\n' | cc -shared -fPIC -x c - -lcrypto -o native/positive.so
echo 'const char *label = "SHA256";' | cc -shared -fPIC -x c - -o native/negative.so
pair snippet py SHA-256
printf 'import hashlib\ndef digest(data):\n    return hashlib.sha256(data).digest()\n' >snippet/positive.py
echo 'label = "hashlib.sha256(data)"' >snippet/negative.py
pair config conf TLSv1.3
echo 'ssl_protocols TLSv1.3;' >config/positive.conf
echo '# ssl_protocols TLSv1.3;' >config/negative.conf
pair dynamic conf unresolved
echo 'ssl_protocols ${TLS_PROTOCOLS};' >dynamic/positive.conf
echo '# ssl_protocols ${TLS_PROTOCOLS};' >dynamic/negative.conf
pair pqc go ML-KEM-768
printf 'package sample\nimport "crypto/mlkem"\nfunc Generate() { _, _ = mlkem.GenerateKey768() }\n' >pqc/positive.go
printf 'package sample\nconst Label = "mlkem.GenerateKey768()"\n' >pqc/negative.go
pair hybrid go X25519MLKEM768
printf 'package sample\nimport "crypto/tls"\nvar C = tls.Config{CurvePreferences: []tls.CurveID{tls.X25519MLKEM768}}\n' >hybrid/positive.go
printf 'package sample\nconst Label = "tls.X25519MLKEM768"\n' >hybrid/negative.go
sha256sum */* >../checksums

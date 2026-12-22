#!/usr/bin/env bash
# Installs the locked dependencies of a Python program and lays them out one
# directory per distribution (METHODOLOGY.md, "Suite E real dependencies").
#
#   scripts/suite-e-real-python.sh APP_DIR DEPS_DIR VENV_DIR
#
# Requirements come from uv.lock, else requirements.txt, else pyproject.toml
# resolved as of the checkout's commit date. Only wheels are installed, so no
# code of a package runs. DEPS_DIR/<name>@<version> gets a copy of the files
# of each distribution, dist-info included.
set -euo pipefail
app=$(realpath "$1") deps=$(realpath -m "$2") venv=$(realpath -m "$3")
date=$(git -C "$app" log -1 --format=%cI)
[ ! -e "$deps" ] && [ ! -e "$venv" ] || { echo "$0: $deps or $venv exists" >&2; exit 2; }
mkdir -p "$deps"
req=$venv.requirements.txt
common=(--quiet --no-progress)
python=${PYTHON_VERSION:-3.12}
if [ -f "$app/uv.lock" ]; then
	(cd "$app" && uv export "${common[@]}" --frozen --no-default-groups --no-emit-project --no-emit-workspace --no-hashes -o "$req" >/dev/null)
elif [ -f "$app/requirements.txt" ]; then
	(cd "$app" && uv pip compile "${common[@]}" --python-version "$python" --python-platform x86_64-manylinux_2_28 --exclude-newer "$date" --only-binary :all: requirements.txt -o "$req" >/dev/null)
else
	(cd "$app" && uv pip compile "${common[@]}" --python-version "$python" --python-platform x86_64-manylinux_2_28 --exclude-newer "$date" --only-binary :all: pyproject.toml -o "$req" >/dev/null)
fi
uv venv --quiet --python "$python" "$venv"
VIRTUAL_ENV=$venv uv pip install --quiet --no-deps --only-binary :all: --link-mode copy -r "$req"
python3 -I - "$venv" "$deps" <<'PY'
import csv, glob, os, shutil, sys
venv, deps = sys.argv[1:]
site = glob.glob(os.path.join(venv, "lib/python*/site-packages"))[0]
for info in sorted(glob.glob(os.path.join(site, "*.dist-info"))):
    meta = open(os.path.join(info, "METADATA"), encoding="utf-8", errors="replace").read().split("\n\n")[0].splitlines()
    get = lambda k: next(l.split(":", 1)[1].strip() for l in meta if l.lower().startswith(k + ":"))
    out = os.path.join(deps, f"{get('name')}@{get('version')}")
    for row in csv.reader(open(os.path.join(info, "RECORD"), encoding="utf-8")):
        rel = row[0]
        src = os.path.join(site, rel)
        if rel.startswith("..") or os.path.isabs(rel) or "__pycache__" in rel or not os.path.isfile(src):
            continue
        dst = os.path.join(out, rel)
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        shutil.copyfile(src, dst)
print(len(os.listdir(deps)), "distributions")
PY

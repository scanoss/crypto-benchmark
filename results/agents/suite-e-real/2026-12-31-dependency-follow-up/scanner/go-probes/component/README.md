# Are these versions already mined?

Yes. On 31 December 2026 the service returned findings for each of the three versions of `google.golang.org/api` below. The same requests with `include_call_chains` enabled failed on the two versions that had also failed in the [application probes](../README.md).

| Version | Mined (UTC) | Served rules | Findings only | With chains | Application with one pin |
|---|---|---|---|---|---|
| v0.293.0 | 17 Dec 2026 | v2.0.15 | READY | NO_INFO | NO_INFO |
| v0.304.0 | 17 Dec 2026 | v2.0.15 | READY | NO_INFO | NO_INFO |
| v0.317.0 | 23 Dec 2026 | v2.0.18 | READY | READY | READY |

The [six authenticated responses](results.tsv) all had HTTP status 200. Only the request for call chains changed within a pair. The two failures reported `reachability computation failed`. Each successful findings lookup served the requested version, with findings in six files. The [v1.12.0 client](../../release/version) also produced 11 cryptographic assets for each single-component SBOM. The results are compatible with a problem on the graph-dependent path. The endpoint does not expose a failed storage operation. These rows cannot establish whether the cause was a decoding error, a missing base, a service issue or anything to do with the older rule version.

The scanner's local ruleset pin describes the local pass. A precomputed report may have been produced with a different ruleset. A findings lookup alone supplies no application reachability verdict. None of these probes were used as answers in the agent experiments.

## Replay

The [commands](command.txt) use a configured CLI account with access to the component endpoint. An initial unauthenticated request received HTTP 403 and is outside the paired comparison. The first three commands use the release executable `CF` with the three SBOMs in this directory. The last uses a [test overlay](read_component_test.go.in) in the public client [at 01259550](https://github.com/scanoss/crypto-finder/commit/01259550f165f3c2c2c2d534c7bdac82d03e96bf), with the same CLI configuration. It checks the fixed service address and refuses redirects. The only submitted data besides credentials are the public package URL, version requirement and optional flag shown in the request files. No local project or source code is required.

Use absolute paths without spaces for `CF`, the client checkout `SOURCE`, this directory `HERE` and a fresh `WORK` outside both repositories. Prepare the input and run the commands from that checkout.

```sh
mkdir -p "$WORK/component-probes"
for v in v0.293.0 v0.304.0 v0.317.0; do
  mkdir "$WORK/component-probes/$v"
  cp "$HERE/$v/in.cdx.json" "$WORK/component-probes/$v/"
done
cd "$SOURCE"
jq -n --arg key "$PWD/internal/api/read_component_test.go" --arg val "$HERE/read_component_test.go.in" \
  '{Replace:{($key):$val}}' >"$WORK/component-overlay.json"
export CF WORK
bash -eu "$HERE/command.txt"
```

The CLI prints a component summary on standard error. Count the resulting assets with `jq '[.components[] | select(.type == "cryptographic-asset")] | length'` on each output. The overlay records a one-line response summary for each request. The `~` version requirement is the one the client uses for Go releases. Check the version actually served on any replay. The service and mined versions can change over time.

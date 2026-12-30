#!/usr/bin/env bash
# A failed dependency phase counts against recall. Emit only a labelled
# benchmark prediction or an empty agent inventory. Keep scanner files raw.
set -euo pipefail

if [[ $# != 4 || ! $1 =~ ^(prediction|inventory)$ ]]; then
	echo "usage: $0 prediction|inventory ENTRY SCAN_BASE OUT" >&2
	exit 2
fi
# shellcheck source=crypto-finder-v1.sh
source "$(dirname "$0")/crypto-finder-v1.sh"
base=$3
failed_dependency_scan "$base" || { echo "no recorded dependency failure" >&2; exit 1; }
args=(-n --arg id "$2" --arg v "$CF_VERSION" --arg rs "$RS_VERSION" --arg sha "$RS_SHA256")
if [[ $1 == prediction ]]; then
	jq "${args[@]}" --arg rc "$(cat "$base.exit")" '{
		schema_version:"1",entry:$id,reachability_reported:true,assets:[],
		tool:{name:"crypto-finder",version:$v,config:{ruleset_version:$rs,ruleset_checksum:$sha}},
		metadata:{scan_exit:$rc,scan_status:"dependency phase failed"}
	}' >"$4"
else
	jq "${args[@]}" '{
		schema_version:"1",entry:$id,findings:[],
		tool:{name:"crypto-finder",version:$v,ruleset_version:$rs,ruleset_checksum:("sha256:"+$sha)}
	}' >"$4"
fi

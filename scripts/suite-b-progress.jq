# jq -Rnr -f scripts/suite-b-progress.jq <scan.log
# A local path can be skipped before there is an API request. Count these
# separately, leaving the API and fallback denominators in hybrid-stats.jq.
def count_or_na:
  if type == "number" and . >= 0 and . == floor then . else "n/a" end;
[last(inputs | fromjson? | objects |
      select(.event == "scan_progress" and .schema_version == "1" and
             .phase == "dependencies" and
             (.status == "completed" or .status == "failed" or .status == "skipped")))][0] as $e |
(if $e.status == "completed" then $e.details else {} end) as $d |
($d.deps_skipped_list // []) as $list |
($d.deps_skipped | count_or_na) as $skipped |
[($e.status // "unavailable"), ($d.deps_scanned | count_or_na), $skipped,
 if ($list | type) == "array" and ($list | length) == $skipped then
   ($list | map(select(.reason == "unpinned")) | length),
   ($list | map(select(.reason == "unpinned" and ((.specifier // "") | startswith("path ")))) | length)
 else "n/a", "n/a" end] | @tsv

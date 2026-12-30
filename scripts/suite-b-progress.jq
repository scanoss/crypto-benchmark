# jq -Rnr -f scripts/suite-b-progress.jq <scan.log
# A local path can be skipped before there is an API request. Count these
# separately, leaving the API and fallback denominators in hybrid-stats.jq.
def count_or_na:
  if type == "number" and . >= 0 and . == floor then . else "n/a" end;
# The CLI writes a separate error after a failed phase. Recognize only
# this specific API response. Never copy a server message into a result.
(reduce (inputs | fromjson? | objects) as $line ({};
  if $line.event == "scan_progress" and $line.schema_version == "1" and
     $line.phase == "dependencies" then
    {event: (if (["completed","failed","skipped"] | index($line.status)) != null then $line else {} end)}
  elif .event.status == "failed" and $line.stage == "dependency" and
       $line.code == "dependency_resolution_failed" and $line.details.info_code == "INVALID_REQUEST" and
       ($line.message | type) == "string" and
       ($line.message | endswith("dependencies: at least one must be direct")) then
    .diagnostic = "no_direct_dependency"
  else . end)) as $result |
$result.event as $e |
(if $e.status == "completed" then $e.details else {} end) as $d |
($d.deps_skipped_list // []) as $list |
($d.deps_skipped | count_or_na) as $skipped |
[($e.status // "unavailable"), ($d.deps_scanned | count_or_na), $skipped,
 if ($list | type) == "array" and ($list | length) == $skipped then
   ($list | map(select(.reason == "unpinned")) | length),
   ($list | map(select(.reason == "unpinned" and ((.specifier // "") | startswith("path ")))) | length)
 else "n/a", "n/a" end,
 ($result.diagnostic // "n/a")] | @tsv

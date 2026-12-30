# jq -Rn -f scripts/hybrid-stats.jq <scan.log
# Keep only the terminal dependency counters. Warnings, paths, request and
# response contents, and per-package details stay with the private log.
def counter: type == "number" and . >= 0 and . == floor;
def code: if type == "string" and test("^[a-z][a-z0-9_]*$") then . else null end;
def names: map(select(type == "string" and test("^[a-zA-Z0-9_+-]+$"))) | unique;
[last(inputs | fromjson? | objects |
      select(.event == "scan_progress" and .schema_version == "1" and
             .phase == "dependencies" and .status != "started"))][0] as $e |
($e.details // {}) as $d |
{
  status: ($e.status // "unavailable"),
  phase_ms: $e.duration_ms,
  ecosystems: (($d.ecosystems // []) | names),
  skipped_ecosystems: ([$d.ecosystems_skipped[]?.ecosystem] | names),
  skip_details: [$d.ecosystems_skipped[]? | {
    ecosystem: (.ecosystem | code), reason: (.reason | code), error_code: (.error_code | code)
  }]
} |
if .status != "completed" then .
elif ([$d.deps_answered_online, $d.deps_answered_offline, $d.deps_scanned, $d.deps_skipped] | all(counter) | not)
then .status = "unavailable"
elif $d.deps_answered_online + $d.deps_answered_offline != $d.deps_scanned or ($d.deps_failed // 0) != 0
then .status = "inconsistent"
else . + {
  api: $d.deps_answered_online, local: $d.deps_answered_offline,
  unanswered: $d.deps_skipped, total: ($d.deps_scanned + $d.deps_skipped)
}
end

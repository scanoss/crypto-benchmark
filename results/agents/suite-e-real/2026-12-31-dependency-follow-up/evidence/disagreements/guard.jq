# The compact edge format stores caller and callee indexes, then source line.
.functions as $functions |
.scan_metadata.graph_algo_version as $version |
[.internal_edges_compact[] | select(.[2] == 775) |
  {version: $version, caller: $functions[.[0]].key,
   callee: $functions[.[1]].key, line: .[2]} |
  select(.callee == "reportlab.lib.pdfencrypt.test")]

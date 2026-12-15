from pathlib import Path
import collections, json, statistics, re, csv, sys
root = Path(sys.argv[1])
rows = []
for p in sorted(root.glob('*[123]-*/online/default/go-*/time')):
    if not p.stat().st_size: raise ValueError(f"Incomplete run {p}")
    mode,rep = re.fullmatch(r'(api|hybrid|local)([123])-.*',p.parents[3].name).groups()
    seconds, user, system, rss, status = p.read_text().split()
    if status != "0": raise ValueError(f"Failed scan {p}")
    d=p.parent
    cg=json.loads((d/'cg.json').read_text())
    findings=[f for f in cg['finding_graphs'] if f.get('dependency')]
    counts=collections.Counter(f['reachability'] for f in findings)
    timings=dict(re.findall(r'phase_total name=dependencies\.(\w+) count=\d+ wall_ms=(\d+)',(d/'phases').read_text()))
    if ("reachability_request" in timings) != (mode != "local"): raise ValueError(f"Unexpected API usage {p}")
    rows.append([d.name,mode,rep,float(seconds),int(rss),int(timings.get('reachability_request',0)),int(timings.get('offline_fallback',0)),len(findings),counts['reachable'],counts['unknown'],counts['unreachable']])
if len(rows) != 36: raise ValueError(f"Expected 36 samples, found {len(rows)}")
with (root/'bench'/'samples.tsv').open('w') as stream:
    writer=csv.writer(stream,delimiter='\t')
    writer.writerow('fixture mode repetition seconds rss_kib api_ms fallback_ms findings reachable unknown unreachable'.split())
    writer.writerows(rows)
for key in sorted({tuple(r[:2]) for r in rows}):
    group=[r for r in rows if tuple(r[:2])==key]
    print(*key,len(group),*[statistics.median(c) for c in list(zip(*group))[3:]],'stable' if len({tuple(r[7:]) for r in group})==1 else 'VARIES')

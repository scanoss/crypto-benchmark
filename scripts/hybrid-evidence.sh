# shellcheck shell=bash
# Snapshot the shared fallback cache outside the scanner clock. A resumed
# run must never use today's cache size to estimate an earlier observation.
hybrid_cache_count() (
	shopt -s nullglob
	local files=("$1"/mined/*/*/findings.json.gz)
	echo "${#files[@]}"
)
hybrid_cache_start() {
	hybrid_cache_count "$1" >"$1/$2/cache-before"
}
hybrid_cache_end() {
	hybrid_cache_count "$1" >"$1/$2/cache-after"
}

hybrid_evidence() {
	local raw=$1 out=$2 id before after growth
	shift 2
	{
		printf 'entry\tcache_entries_before\tcache_entries_after\tgrowth\n'
		for id in "$@"; do
			before=unknown after=unknown growth=unknown
			if [[ -s $raw/$id/cache-before ]]; then before=$(cat "$raw/$id/cache-before"); fi
			if [[ -s $raw/$id/cache-after ]]; then after=$(cat "$raw/$id/cache-after"); fi
			if [[ $before =~ ^[0-9]+$ && $after =~ ^[0-9]+$ ]]; then growth=$((after-before)); fi
			printf '%s\t%s\t%s\t%s\n' "$id" "$before" "$after" "$growth"
		done
	} >"$out/cache.tsv"
	# Only hash the files served to the agent, in stable filename order.
	(cd "$out" && sha256sum -- "${@/%/.json}" | LC_ALL=C sort -k2) >"$out/inventories.sha256"
}

I found nothing to report. The inventory has no findings at all: a search of dependency findings returned zero results, and the summary shows zero findings across zero files. The scanner recorded no cryptographic use in any direct or transitive dependency, so I can't name any as reachable or unreachable.

This doesn't prove the dependencies contain no cryptography. It only shows the scanner reported none. The scan may not have covered the dependencies, for example if they weren't vendored or resolved. I didn't check that, because my tools only read the inventory.

```json
{"claims": []}
```
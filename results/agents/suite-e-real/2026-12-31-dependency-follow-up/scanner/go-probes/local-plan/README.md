# Which graph keys would the client select?

An exploratory check of the selection step uses Memos and rclone's full, unchanged manifests. It does not scan or call the service. In one scenario every module needs local analysis. In the other, only `google.golang.org/api` lacks an answer. These are hypothetical response patterns. In particular, two additional pins had no data in the rclone probe that omitted that module.

| Go module metadata | Project | Dependency edges | Keys if all missing | Keys if only that module is missing |
|---|---|---:|---:|---:|
| Locally available | Memos | 812 | 151 | 7 |
| Locally available | rclone | 1,184 | 271 | 17 |
| Empty cache | Memos | 0 | 151 | 1 |
| Empty cache | rclone | 0 | 271 | 1 |

The client also needs graphs of dependencies that lead to the missing module. One missing answer can therefore require several graphs. With no module metadata, the client knows fewer edges and cannot follow those same paths. The Go module cache here supplies `go.mod` files. It is separate from the [local graph cache](../../go-warm/README.md). These counts measure selection before looking for reusable graphs. They cannot predict elapsed time or the number of records that a different server would return.

The [probe](plan_test.go.txt) calls the Go resolver, constructs a request with no application call sites and asks the production `fallbackMineKeys` function to select keys for each scenario. The first run uses the existing module cache. The second uses a temporary empty module cache. The [command](check.sh) loads the probe through a Go build overlay. The [recorded output](selection.txt) depends on the available `go.mod` files. No module cache is distributed here.

From this directory run `bash check.sh "$CLI_SRC" "$WORK/real"`. Use the public application checkouts from the [reproduction steps](../../README.md#reproduction) and a clean checkout of [CLI commit 36b6bf09](https://github.com/scanoss/crypto-finder/commit/36b6bf099ae9a694c22860a8a72b426411b97c78) with its Go build dependencies already available. The command sets `GOPROXY=off`.

# Seven verdict disagreements

The [seven sites](sites.tsv) have a matching dependency, file, line and algorithm family in the archived inventory. Each has a definite verdict opposite to the frozen key. Five labels came from two [annotators](../../../../../../groundtruth/E/real/annotation/) using the same model. Two came from Go analysis. None was established by observing a running application. These checks are exploratory and change no label or score.

| Site | What the disagreement turns on |
|---|---|
| Gitea 12 | The reported path from `runACME` reaches `StandardKeyGenerator.GenerateKey` through renewal. The annotated key excludes the P-384 branch because the application uses the P-256 default. Reaching a function need not exercise every branch. |
| Gitea 43, 44 | The key treated creation of each pool as execution of its MD5 callback. See the callback check below. |
| Open Code Review 1 | The annotators identified a login-session profile under which the AWS credential provider installs a signing callback. The inventory supplied no route. |
| Strix 5 | The annotators identified the Bedrock and SSO configuration path to the token loader. The inventory supplied no route. One annotator explicitly left part of the credential path untraced. |
| Strix 12 | The exported route goes from `PdfReader` through encryption handling and V4 verification. The annotators say the application reads its own unencrypted input and writes with AES-256. |
| Strix 14 | The route through `Canvas.setEncrypt` proceeds through the imported PDF encryption module's `test` helper. The annotators say the application supplies no encryption option there. In the installed source the call to `test` is also guarded by script entry. |

The route descriptions come from the original callgraph, which is not served to the agent in full. Resolve each finding's `call_chain_indexes` against `functions` to inspect them. The agent sees the normalized verdict. A model that copies it will be marked wrong in all seven cases. In the first score, C located all 35 repeated opportunities and agreed with the key on only three. A located 28 and agreed on 19.

## Go callbacks

A function literal in a package variable can be called later or never. The original Go key used the outer declaration when looking up a call in the static graph and in rapid type analysis (RTA). In both MinIO sites `sync.Pool.New` stores a function that creates a hash. The enclosing initializer creates the pool. Reaching that initializer alone does not establish that the call inside the function runs.

An AST check found four labelled Go calls inside function literals, all in Gitea and Prometheus. The opt-in `cbench dep-key --function-literals` identifies the innermost function by its `func` token, as the Go SSA builder does. With that check, both MinIO sites go from `reachable` to `undetermined`. RTA allows a dynamic route and no static route proves the callback runs. This also leaves the scanner's `unreachable` verdict unconfirmed. The other two labelled sites keep their verdicts. Across all 162 Gitea and 66 Prometheus candidates those are the only two label changes. Unchanged site denominators and matching throughout this report use the original key.

[Commands](keys.sh) · [Output](keys.txt)

Use the prepared checkout and Go module cache from the original run. Put the Go 1.27.5 toolchain first on `PATH` for the loader as well as building with it. An initial run with a different default Go on `PATH` failed to type-check the standard library. A 4 GiB attempt ran out of memory. The successful check used an 8 GiB cgroup without swap, with at most 90% of one CPU.

## Script entry in a Python library

For Strix 14 the archived path contains `reportlab.lib.pdfencrypt.<module>` followed by `reportlab.lib.pdfencrypt.test`. In the installed 5.0.0 wheel, `pdfencrypt.py:775` calls `test()` only under the `__main__` guard starting at line 770. A fresh standalone fragment produced by v1.12.0 records the caller as `<main>`. That distinction matters on import. The observation warrants checking the generation and age of served graphs. It does not identify which version produced the served graph or prove which processing step changed the route.

[Command](fragment-command.txt) · [Projection](guard.jq) · [Output](guard.json)

Run the command with `WORK` set to the prepared corpus, `OUT` to a private, empty directory and `CF` to the [release binary](../../scanner/release/version). Run `jq -f guard.jq "$OUT/fragment.json"` and compare its output with `guard.json`. This inspects one library's structural edge, independently of any scored scan.

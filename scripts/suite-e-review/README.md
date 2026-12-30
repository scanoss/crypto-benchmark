# Independent review of Suite E claims

The [protocol](../../METHODOLOGY.md#suite-e) draws up to 25 supported and 25 unsupported claims per run set. An independent reviewer should receive only the blank table, [questions](../../corpus/suite-e.yaml), [annotation guide](../../docs/annotation-guide.md) and instructions below. The published adjudication table would reveal both the original decisions and their order.

## Prepare a copy

From the repository root, set `RUN` to the original run directory and `WORK` to an external directory.

```sh
go run ./scripts/suite-e-review -run "$RUN" > "$WORK/blind.tsv"
```

The export selects the balanced sample from `judge-agreement.tsv`. It omits all verdicts, reference labels and reasons, then orders the claims by the SHA-256 of the run ID and claim fields. The links use the exact commits in the manifest.

## Review a claim

Read its question and inspect the linked source. Check whether the call uses the stated algorithm family. For example, RSA and RSA-OAEP belong to the same family. The type of operation in the answer is irrelevant here. Complete only the `verdict` column, retaining every row.

- `supported` means a call on the cited lines or within three lines directly performs a use in scope for the question.
- `supported_indirect` means the cited lines directly call a project function that performs that use. Follow just that one call.
- `unsupported` covers all other cases, including a different algorithm family, an import, type, constant, comment or configuration value.

## Compare the completed copy

```sh
go run ./scripts/suite-e-review -run "$RUN" -review "$WORK/completed.tsv"
```

The command rejects duplicate, missing, edited or unlabelled claims. It uses the scorer's agreement calculation, which groups the two supported verdicts together. Neither command modifies the run set. Report who completed the copy and the denominator. The balanced sample intentionally overrepresents one of the verdicts when the complete set is skewed. Its agreement rate does not estimate overall claim precision.

# Go regexp literal search tests

This temporary repository compares stock Go at the [pinned revision](inputs/revision.txt) with a [standalone patch](inputs/literal.patch) that uses a byte or string search when the entire expression matches a fixed literal.

Earlier versions of the shortcut could match the replacement character for an escaped surrogate such as `\x{D800}`. Use the patch on this branch. It excludes those expressions from the shortcut and keeps the existing `LiteralPrefix` result.

The [workflow](.github/workflows/native.yml) applies the same [regression cases](inputs/literal-tests.patch) to both builds. It checks the results of searches, exercises every surrogate escape, and runs the race detector on the patched package.

Each benchmark uses one Go processor. The [measurement script](measure.py) alternates build order for 15 pairs of standard, literal, and repository searches. It runs six pairs for whole documents. The [layout checks](layouts.py) use four builds to test sensitivity to function placement. Each job saves the CPU model and raw samples in its artifacts.

The Go source context is covered by the [Go license](GO-LICENSE).

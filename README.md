# Go regexp searches with overlapping starts

The [overlap workflow](.github/workflows/overlap.yml) compares stock Go 1.27.0 with the [NFA patch](inputs/nfa.patch). It checks match positions on 1 MiB of text and times a [64-byte literal](inputs/overlap_test.go) that has many overlapping possible starts. Both builds use the same regression cases. The workflow also runs 18 focused controls and 42 standard benchmarks.

## Earlier experiment on the development branch

This temporary repository compares stock Go at the [pinned revision](inputs/revision.txt) with a [standalone patch](inputs/literal.patch) that uses a byte or string search when the entire expression matches a fixed literal.

Earlier versions of the shortcut could match the replacement character for an escaped surrogate such as `\x{D800}`. The revised patch excludes those expressions from the shortcut and keeps the existing `LiteralPrefix` result.

The [workflow](.github/workflows/native.yml) applies the same [regression cases](inputs/literal-tests.patch) to both builds. It checks the results of searches, exercises every surrogate escape, and runs the race detector on the patched package.

Each benchmark uses one Go processor. The [measurement script](measure.py) alternates build order for 15 pairs of standard, literal, and repository searches. It runs six pairs for whole documents. The [layout checks](layouts.py) use four builds to test sensitivity to function placement. Each job saves the CPU model and raw samples in its artifacts.

The Go source context is covered by the [Go license](GO-LICENSE).

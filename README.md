# Go regexp native tests

This temporary benchmark compares stock Go at the [pinned revision](inputs/revision.txt) with [a first-byte filter for bounded backtracking](inputs/starts.patch). The [baseline patch](inputs/benchmark.patch) adds only the same benchmark. The Go source context is covered by the [Go license](GO-LICENSE).

The native Linux workflow checks the host architecture, builds Go once and tests the stock and patched trees. It checks match and capture digests, runs the race detector, then uses identical benchmark sources for the timings. Each block alternates build order and uses one Go processor. The repository and standard panels run 15 pairs. Large contiguous documents run six pairs as controls. Those inputs exceed the filter's backtracking limit.

The Actions artifacts contain raw results and test logs. Shared runner timing varies. Compare paired observations within each job. Keep the 32-bit Linux compatibility test separate from the native performance results.

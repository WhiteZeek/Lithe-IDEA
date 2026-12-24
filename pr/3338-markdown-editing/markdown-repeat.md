# Editor performance report

- Machine: windows/amd64, Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 7 results, 4 within budget, 0 over budget, 0 without budget, 3 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 316 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 208 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | — | ✅ within |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 7.4 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 6.93 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 0.94x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 103 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 100 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | — | ✅ within (scale 0.98x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 1.88 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 54.62 | — | — not judged |

This report never fails the build; overruns are findings to fix or to justify in the PR.


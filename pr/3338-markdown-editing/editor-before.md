# Editor performance report

- Machine: windows/amd64, Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 189 results, 115 within budget, 13 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 29 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 3537 | — | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 2.87 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 3657 | — | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 689 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 1.54 µs (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | — | ⚠️ over: scale 2.23x vs 100KiB > 2x |
| BenchmarkEditorRopeLineStart/go/100KiB | 586 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 736 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.26x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 74 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 193 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ⚠️ over: scale 2.61x vs 100KiB > 2x |
| BenchmarkEditorRopeViewportLines/go/100KiB | 41.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 72.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.75x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 16.7 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 6136 | — | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 2.14 ms (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 4905 | — | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 211 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 191 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 181 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 186 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 189 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 198 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 269 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 231 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | — | ✅ within (scale 0.86x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 250 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 235 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | — | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 249 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 385 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | — | ✅ within (scale 1.54x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 2.84 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 3.68 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.29x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 2.87 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 2.46 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 2.22 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 2.22 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 6.76 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 5.93 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 5.16 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 5.58 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 5.81 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 5.57 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 0.96x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 85.5 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 101 µs (not judged: CPU differs from the reference machine) | 3.51 KiB | 23 |  | — | ✅ within (scale 1.18x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 101 µs (not judged: CPU differs from the reference machine) | 3.06 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 81.7 µs (not judged: CPU differs from the reference machine) | 3.49 KiB | 23 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 94.9 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 81.7 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | — | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 3.05 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 33.55 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 3.08 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 33.28 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 1.71 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 59.98 | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 129 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 258 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 131 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 123 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 9.68 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 221 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | — | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 31 µs | 16 B | 0 | gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2586, worst-ns: 1584000 | — | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 42.5 µs | 16 B | 0 | gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2452, worst-ns: 1578000 | — | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 569 µs (not judged: CPU differs from the reference machine) | 3.42 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 512 µs (not judged: CPU differs from the reference machine) | 4.08 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 0.90x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 554 µs (not judged: CPU differs from the reference machine) | 3.4 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 620 µs (not judged: CPU differs from the reference machine) | 4.12 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 1.12x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 82.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 46.8 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within (scale 0.57x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 242 ms | 1.11 MiB | 3024 | dropped: 0, frames: 30, late-max-ns: 1170000, paint-max-ns: 1040000, wake-max-ns: 942900 | — | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 242 ms | 3.3 MiB | 3712 | dropped: 0, frames: 30, late-max-ns: 1014000, paint-max-ns: 553000, wake-max-ns: 917200 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 992 ms | 3.39 MiB | 10010 | dropped: 0, frames: 120, late-max-ns: 1773000, paint-max-ns: 810900, wake-max-ns: 1456000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 992 ms | 2.48 MiB | 1226 | dropped: 0, frames: 120, late-max-ns: 1643000, paint-max-ns: 454300, wake-max-ns: 1331000 | — | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 28.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 37.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.34x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 54.3 µs (not judged: CPU differs from the reference machine) | 1 B | 0 |  | — | ⚠️ over: B/op 1 B > 0 B |
| BenchmarkEditorViewPaint/large-fold/10MiB | 47.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 34.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 29.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 40.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 36.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.91x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 37.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 38.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.02x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 50 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 31.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.64x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 35.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 28.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 8.24 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 7.91 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.96x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 92.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 79.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 43.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 36.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 85 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 66.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 73.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 44.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.60x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 62.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 41.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.67x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 40.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 35.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 55.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 33.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.61x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 64.6 µs (not judged: CPU differs from the reference machine) | 2.87 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 56.1 µs (not judged: CPU differs from the reference machine) | 3.28 KiB | 10 |  | — | ✅ within (scale 0.87x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 13.8 µs (not judged: CPU differs from the reference machine) | 1.88 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 15.9 µs (not judged: CPU differs from the reference machine) | 2.32 KiB | 10 |  | — | ✅ within (scale 1.15x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 89 µs (not judged: CPU differs from the reference machine) | 2.38 KiB | 8 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 117 µs (not judged: CPU differs from the reference machine) | 3 KiB | 13 |  | — | ✅ within (scale 1.32x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 733 µs (not judged: CPU differs from the reference machine) | 3.53 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 604 µs (not judged: CPU differs from the reference machine) | 4.08 KiB | 10 |  | — | ✅ within (scale 0.82x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 762 µs (not judged: CPU differs from the reference machine) | 3.82 KiB | 20 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 843 µs (not judged: CPU differs from the reference machine) | 4.7 KiB | 31 |  | — | ✅ within (scale 1.11x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 74 µs (not judged: CPU differs from the reference machine) | 2.91 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 65.1 µs (not judged: CPU differs from the reference machine) | 3.3 KiB | 10 |  | — | ✅ within (scale 0.88x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 96.8 µs (not judged: CPU differs from the reference machine) | 2.94 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 61.9 µs (not judged: CPU differs from the reference machine) | 3.3 KiB | 10 |  | — | ✅ within (scale 0.64x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 57.3 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 63.8 µs (not judged: CPU differs from the reference machine) | 3.3 KiB | 10 |  | — | ✅ within (scale 1.11x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 74.3 µs (not judged: CPU differs from the reference machine) | 23.5 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 57.6 µs (not judged: CPU differs from the reference machine) | 18.5 B | 0 |  | — | ✅ within (scale 0.78x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 41.3 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 34.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.83x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 42.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 34.2 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 45.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 37.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.83x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 45.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 53.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.18x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 1.93 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | — | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 2.92 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | — | ✅ within (scale 1.51x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 231 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 234 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 272 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 236 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 0.87x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 211 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 197 µs (not judged: CPU differs from the reference machine) | 120 KiB | 514 |  | — | ✅ within (scale 0.93x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 247 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | — | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 319 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | — | ✅ within (scale 1.29x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 403 µs (not judged: CPU differs from the reference machine) | 121 KiB | 512 |  | — | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 337 µs (not judged: CPU differs from the reference machine) | 121 KiB | 512 |  | — | ✅ within (scale 0.84x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 398 µs (not judged: CPU differs from the reference machine) | 123 KiB | 517 |  | — | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 368 µs (not judged: CPU differs from the reference machine) | 123 KiB | 517 |  | — | ✅ within (scale 0.93x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 280 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 366.6 | — | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 10.8 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 976.2 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 198 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 517.1 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 10.3 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 1020 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 311 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 329 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 31.2 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 336.5 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 214 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 479.4 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 10.4 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 1007 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 111 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 925.8 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 5.28 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 1987 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 143 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 715.3 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 7.13 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 1474 | — | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 128 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | — | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 43.1 µs (not judged: CPU differs from the reference machine) | 151 B | 9 |  | — | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 4.35 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | — | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 14.3 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | — | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 3.88 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | — | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 40.8 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 5.22 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 13.3 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 4.1 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 13 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 19.6 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 354 KiB, retained/text-byte: 3.537 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 166 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.59 MiB, retained/text-byte: 16.27 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 16 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 17.2 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | — | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 9.7 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353600, retained-B: 519 KiB, retained/text-byte: 5.193 | — | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 15.3 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.51 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 8.47 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464100, retained-B: 528 KiB, retained/text-byte: 5.277 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 11 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 10.5 ms | 2.6 MiB | 2286 | after-close-B: 67.3 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 21.4 ms | 10.5 MiB | 2349 | after-close-B: 154 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | — | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 36.4 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220200, retained-B: 9.43 MiB, retained/text-byte: 0.9431 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 144 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 7.38 MiB, retained/text-byte: 0.7381 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 155 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 170 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 85.1 ms | 134 MiB | 30112 | edit-delta-B/doc: 33490000, retained-B: 39.5 MiB, retained/text-byte: 3.949 | — | ⚠️ over: retained-B 39.5 MiB > 17 MiB (+132%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 89.9 ms | 137 MiB | 30143 | edit-delta-B/doc: 34800000, retained-B: 40.8 MiB, retained/text-byte: 4.079 | — | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 92.6 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 99.4 ms | 137 MiB | 30120 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 137 ms | 218 MiB | 54805 | after-close-B: 1.13 KiB, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | — | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 174 ms | 226 MiB | 54860 | after-close-B: 1.13 KiB, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | — | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 642 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 526 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 696 µs | 193 KiB | 621 | frames: 1, gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-ns: 1563000 | — | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 48 ms | 2.52 MiB | 2195 | frames: 822.1, gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-ns: 1603000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 1.63 ms | 190 KiB | 619.5 | p99-ns: 3077000, worst-ns: 4000000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.82 ms | 275 KiB | 611.5 | p99-ns: 1533000, worst-ns: 1533000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 605 µs | 707 B | 30 | p99-ns: 1822000, worst-ns: 2107000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 241 µs | 638 B | 29 | p99-ns: 1510000, worst-ns: 2605000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 201 µs | 5.69 KiB | 58 | p99-ns: 1508000, worst-ns: 2567000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 155 µs | 8.9 KiB | 60 | p99-ns: 1096000, worst-ns: 1645000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 130 µs | 2.27 KiB | 14 | p99-ns: 1041000, worst-ns: 1878000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 83.9 µs | 2.83 KiB | 13 | p99-ns: 1009000, worst-ns: 1603000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 82.5 µs | 3.69 KiB | 27.5 | p99-ns: 1014000, worst-ns: 1610000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 62.4 µs | 3.72 KiB | 28.5 | p99-ns: 1029000, worst-ns: 1667000 | — | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.


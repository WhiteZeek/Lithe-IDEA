# Editor performance report

- Machine: windows/amd64, Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 189 results, 116 within budget, 12 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 35.1 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 2921 | — | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 3.15 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 3327 | — | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 667 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 872 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | — | ✅ within (scale 1.31x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 493 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 741 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.50x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 51.4 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 143 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ⚠️ over: scale 2.78x vs 100KiB > 2x |
| BenchmarkEditorRopeViewportLines/go/100KiB | 40.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 54 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.32x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 16.4 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 6249 | — | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 2.39 ms (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 4386 | — | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 270 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 210 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 270 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 312 µs (not judged: CPU differs from the reference machine) | 17.3 KiB | 62 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 365 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 366 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 451 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 317 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | — | ✅ within (scale 0.70x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 336 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 236 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | — | ✅ within (scale 0.70x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 238 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 219 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | — | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 2.49 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 2.51 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.01x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 2.48 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 2.52 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.02x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 2.41 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 2.39 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.99x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 6 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 6.43 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 6.18 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 6.35 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.03x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 7.22 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 6.35 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 97.9 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 116 µs (not judged: CPU differs from the reference machine) | 3.52 KiB | 23 |  | — | ✅ within (scale 1.19x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 122 µs (not judged: CPU differs from the reference machine) | 3.07 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 109 µs (not judged: CPU differs from the reference machine) | 3.5 KiB | 23 |  | — | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 135 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 231 µs (not judged: CPU differs from the reference machine) | 4.55 KiB | 83 |  | — | ⚠️ over: scale 1.71x vs 100KiB > 1.5x |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 6 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 17.09 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 5.71 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 17.94 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 2.32 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 44.41 | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 120 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 140 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 126 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 86.6 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 9.39 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 224 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | — | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 30.9 µs | 16 B | 0 | gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2404, worst-ns: 1580000 | — | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 35.7 µs | 16 B | 0 | gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2518, worst-ns: 1575000 | — | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 626 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 601 µs (not judged: CPU differs from the reference machine) | 4.14 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 0.96x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 620 µs (not judged: CPU differs from the reference machine) | 3.52 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 577 µs (not judged: CPU differs from the reference machine) | 4.12 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 0.93x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 42.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 34.6 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 242 ms | 1.11 MiB | 2991 | dropped: 0, frames: 30, late-max-ns: 1326000, paint-max-ns: 622600, wake-max-ns: 1296000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 242 ms | 3.3 MiB | 3710 | dropped: 0, frames: 30, late-max-ns: 1368000, paint-max-ns: 416800, wake-max-ns: 1326000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 992 ms | 3.38 MiB | 10000 | dropped: 0, frames: 120, late-max-ns: 1293000, paint-max-ns: 513900, wake-max-ns: 1204000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 992 ms | 2.49 MiB | 1244 | dropped: 0, frames: 120, late-max-ns: 1475000, paint-max-ns: 522400, wake-max-ns: 1270000 | — | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 25.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 22.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 38.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 41.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 38.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 28.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 46.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 35.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.78x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 42.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 37.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.90x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 41.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 29.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.71x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 37 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 29.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 9.73 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 9.71 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 96.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 105 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 49 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 37.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.77x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 48.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 51.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 40.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 28.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.70x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 49.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 39 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 40.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 29.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 43.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 35.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 65.2 µs (not judged: CPU differs from the reference machine) | 2.87 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 55.3 µs (not judged: CPU differs from the reference machine) | 3.29 KiB | 10 |  | — | ✅ within (scale 0.85x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 14.9 µs (not judged: CPU differs from the reference machine) | 1.88 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 18.6 µs (not judged: CPU differs from the reference machine) | 2.33 KiB | 10 |  | — | ✅ within (scale 1.25x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 92.8 µs (not judged: CPU differs from the reference machine) | 2.39 KiB | 8 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 141 µs (not judged: CPU differs from the reference machine) | 3.09 KiB | 13 |  | — | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 995 µs (not judged: CPU differs from the reference machine) | 3.53 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 643 µs (not judged: CPU differs from the reference machine) | 4.07 KiB | 10 |  | — | ✅ within (scale 0.65x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 1.23 ms (not judged: CPU differs from the reference machine) | 3.86 KiB | 20 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 871 µs (not judged: CPU differs from the reference machine) | 4.76 KiB | 31 |  | — | ✅ within (scale 0.71x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 90.4 µs (not judged: CPU differs from the reference machine) | 2.94 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 82.6 µs (not judged: CPU differs from the reference machine) | 3.36 KiB | 10 |  | — | ✅ within (scale 0.91x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 86.8 µs (not judged: CPU differs from the reference machine) | 2.92 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 72.6 µs (not judged: CPU differs from the reference machine) | 3.34 KiB | 10 |  | — | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 67.7 µs (not judged: CPU differs from the reference machine) | 2.85 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 64.2 µs (not judged: CPU differs from the reference machine) | 3.29 KiB | 10 |  | — | ✅ within (scale 0.95x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 72.4 µs (not judged: CPU differs from the reference machine) | 23.5 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 54.5 µs (not judged: CPU differs from the reference machine) | 18.5 B | 0 |  | — | ✅ within (scale 0.75x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 44.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 34.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.77x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 40.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 39.3 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 39 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 33 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.85x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 41.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 46.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.13x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 1.44 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | — | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 1.41 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | — | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 213 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 210 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 0.99x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 238 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 231 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 0.97x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 185 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 188 µs (not judged: CPU differs from the reference machine) | 120 KiB | 514 |  | — | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 232 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | — | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 279 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | — | ✅ within (scale 1.20x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 650 µs (not judged: CPU differs from the reference machine) | 121 KiB | 512 |  | — | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 309 µs (not judged: CPU differs from the reference machine) | 121 KiB | 512 |  | — | ✅ within (scale 0.48x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 297 µs (not judged: CPU differs from the reference machine) | 123 KiB | 517 |  | — | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 361 µs (not judged: CPU differs from the reference machine) | 123 KiB | 517 |  | — | ✅ within (scale 1.21x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 265 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 387 | — | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 11 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 950.5 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 184 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 557.9 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 8.68 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 1208 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 296 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 346.1 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 29.6 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 354.2 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 146 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 703.3 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 7.14 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 1471 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 80.4 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1275 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 5.33 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 1966 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 123 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 833 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 7.02 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 1495 | — | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 127 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | — | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 47.1 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | — | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 3.9 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | — | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 13.7 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | — | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 4.29 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | — | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 36.4 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 3.71 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 12.9 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 3.82 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 11.8 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 17.9 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 354 KiB, retained/text-byte: 3.54 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 168 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.59 MiB, retained/text-byte: 16.27 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 8.75 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 14.6 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | — | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 8.62 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353600, retained-B: 520 KiB, retained/text-byte: 5.197 | — | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 12.3 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.52 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 6.58 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.276 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 11.4 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 11.5 ms | 2.6 MiB | 2286 | after-close-B: 75 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 16.2 ms | 10.5 MiB | 2349 | after-close-B: 114 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | — | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 31.9 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220200, retained-B: 9.67 MiB, retained/text-byte: 0.9669 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 158 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 7.38 MiB, retained/text-byte: 0.7381 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 141 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 157 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 80 ms | 134 MiB | 30112 | edit-delta-B/doc: 33490000, retained-B: 39.5 MiB, retained/text-byte: 3.949 | — | ⚠️ over: retained-B 39.5 MiB > 17 MiB (+132%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 85.4 ms | 137 MiB | 30143 | edit-delta-B/doc: 34800000, retained-B: 40.8 MiB, retained/text-byte: 4.079 | — | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 88.8 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 89.7 ms | 137 MiB | 30120 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 142 ms | 218 MiB | 54800 | after-close-B: 1.13 KiB, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | — | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 152 ms | 226 MiB | 54860 | after-close-B: 1.13 KiB, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | — | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 374 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 449 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within (scale 1.20x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 687 µs | 193 KiB | 622 | frames: 1, gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0.5, sched-wait-over-5ms: 0, worst-ns: 1609000 | — | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 44.6 ms | 2.52 MiB | 2196 | frames: 832.8, gc-pause-max-ns: 0, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-ns: 1557000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 799 µs | 188 KiB | 616.5 | p99-ns: 1835000, worst-ns: 2002000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.91 ms | 277 KiB | 613.5 | p99-ns: 1616000, worst-ns: 1616000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 419 µs | 694 B | 30 | p99-ns: 1604000, worst-ns: 2020000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 196 µs | 632 B | 29 | p99-ns: 1242000, worst-ns: 1640000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 131 µs | 5.29 KiB | 67.5 | p99-ns: 1215000, worst-ns: 1630000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 135 µs | 8.58 KiB | 62 | p99-ns: 1088000, worst-ns: 1585000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 99.1 µs | 2.08 KiB | 14 | p99-ns: 1010000, worst-ns: 1592000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 87.5 µs | 2.95 KiB | 13 | p99-ns: 1010000, worst-ns: 1592000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 74.1 µs | 3.89 KiB | 32.5 | p99-ns: 1009000, worst-ns: 1577000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 62.8 µs | 3.74 KiB | 29 | p99-ns: 1010000, worst-ns: 1621000 | — | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.


# QA: the regression corpus and decoder verification

How to verify the decoder after any change. The corpus is synthetic and
lives in this repository: `testdata/` — the Go tests read it directly.

## 1. Corpus

| path | content | expectation |
|---|---|---|
| `testdata/bigtest2.gse` + `.gs` | synthetic, 261 KB, mode 0x29 | byte-exact match |
| `testdata/bigtest3.gse` + `.gs` | synthetic, 201 KB, mode 0x29 | byte-exact match |
| `testdata/halvfail.gse` + `.gs` | synthetic, 123 KB, mode 0x29 | byte-exact match |
| `testdata/minifail.gse` + `.gs` | synthetic, 10 KB | byte-exact match |
| `testdata/halvtest.gse` + `.gs` | synthetic, 150 KB, low-repetition text | byte-exact match; halving m1 ×2 |
| `testdata/stress.gse` + `.gs` | synthetic, 630 KB, a mix of repeats and noise | byte-exact match; **halving m1 ×8, m2 ×3** |
| `testdata/lvltest_L{2,3,5,8}.gse` + `lvltest.gs` | token modes 0x12/0x13/0x25 and Huffman 0x28 (Frida-forced levels) | byte-exact match |
| `testdata/*.stream` + `*.gs` | 28 small probes (mode 06/00) | all decode; b7, b11, b19, b35 are generation artifacts |

> The .gs of the four artifact probes keeps a bare `\r` where the
> stream contains `\n` — a probe generation artifact; the decoder is
> right, its output is consistent with the compressed streams. Five
> former probe failures (b11, b19, b35, pa16, pa20) were closed by the
> rollover fix of spec §5: they were matches at the flag-word boundary.

## 2. Regression procedure

From the repository root:

```
go test ./internal/gse -v
```

runs the whole corpus: the 10 synthetic pairs with byte-exact comparison
against the .gs sources (four of them share one source, `lvltest.gs`)
and the 28 `*.stream` probes.

Expected result: every subtest PASS. Any failure is a regression.

A CLI smoke over the corpus (write results outside the corpus):

```
go build -o bin\pointsman.exe .\cmd\pointsman
pointsman batch testdata -o <temp dir>    # every .gse, recursively
```

## 3. Generating new "source ↔ .gse" test pairs

To extend the corpus:

```
"F:\Program Files\Trainz Simulator 2012\bin\TrainzUtil.exe" encrypt <file>.gs -s
```

writes `<file>.gse` next to the source. Note: `compile` creates `.gsl`
(VM byte code) — a different format, unrelated to PointsMan.

Dumping the uncompressed stream before XOR (deep debugging): the Frida
scripts `F:\TrainzLag\gse\xordump4.js` / `xordump5.js` (a hook on
TrainzUtil.exe+0x4f8870, spawn mode). Tracing the encoder symbols:
`symtrace*.js` (a hook on Kernel_7c.dll+0x61b0). Debugging techniques
are described in `FAQ.md`.

## 4. Environment operating rules

- `F:\Program Files\Trainz Simulator 2012\UserData\editing\` is
  **read-only** (these are user assets opened for editing; editing
  breaks the game state). Copy outside for experiments.

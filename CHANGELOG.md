<div align="center">

English | [Deutsch](CHANGELOG.de.md) | [Русский](CHANGELOG.ru.md)

</div>

# Changelog

## v0.3.0

Changes from v0.2.0 (commit `7636443`, 2026-11-30) to commit `277ab62` (2026-12-04).

### Added

- Decoder: now supports the single container with version DWORD 2 (`internal/gse/gse.go`). Trainz: A New Era with trainz-build 3.9–4.5, TRS19 with trainz-build 4.6–5.0, and TRS22 / Trainz Plus with trainz-build 5.1 and later write this container. The containers of versions 1 and 2 differ only in the version field. The XOR32 key, the modes, and the length tables have not changed, so the same code as before decodes the payload.
- Regression: `TestDecodeFileMagicless` checks single containers of both versions (1 and 2) with a byte-exact comparison against the reference.

### Documentation and misc

- Specification and README (en/ru/de): now state that Trainz: A New Era and later games write version 2. Static analysis of `TANE.exe`, `TRS19.exe`, and `TRS22.exe` confirms this. However, files created by A New Era itself have not been decoded in the corpus. The documents also clarify the trainz-build ranges and the names TRS2006 and TS12 and note the absence of `CFIL` in the new executables.

## v0.2.0

Changes from v0.1.0 (commit `9866347`, 2026-11-29) to commit `7636443` (2026-11-30).

### Added

- Decoder: now supports the token format of windows 1–2 with levels 1–6, that is, the modes `0x11`–`0x16` / `0x21`–`0x26` (`internal/gse/tok.go`). The stream in this format consists of flag-words with 16-bit dist/len pairs and raw runs. TrainzUtil does not produce these modes, so the support rests on the disassembly of the decompressor at `0x7150`.
- Decoder: the Huffman parameter table gains the window 0 row with the parameters shift=8, distbits=4, m2size=16. The compressor does not produce this mode, but the game decoder supports it.
- Regression: the corpus gains the probes `lvltest_L2/L3/L5/L8.gse`, which are compared byte-exact with the shared reference `lvltest.gs`. The probes cover the token modes `0x12`/`0x13`/`0x25` and Huffman `0x28` with levels forced by a Frida substitution. The unsupported-mode test is switched to `0x31` (window 3), since `0x11` has become supported.

### Changed

- CLI: the mode strings in the status line and in the `info` output have changed. The Huffman mode string changes from "entropy ent=2 lvl=9 shift=14" to "huffman win=2 lvl=9 shift=14". The string change reflects the renaming of the high nibble of `mode` from entropy to window (`window`). For windows 1–2 with levels 1–6, the string "tok win=1 lvl=2 distbits=12" is new.

### Documentation and misc

- Specification `docs/{en,ru,de}/GSE_FORMAT_SPEC.md`: the mode table now covers all four families. A new section 5.2 describes the token format. The high nibble of `mode` is renamed from entropy to `window`. README, FAQ, and QA are updated in sync.
- README (en/ru/de): now explains the name Pointsman correctly.
- CI: the release checksums are now combined in a single `checksums.txt`. The `assets` job downloads the artifacts of the matrix build and attaches the binaries together with the checksums to the release in a single upload.

## v0.1.0

Changes up to commit `04878a3` (2026-11-29).

### Added

- Decoder: decodes Trainz `.gse` scripts to `.gs` sources fully offline. It supports the CFIL container in both forms (with and without the magic), XOR32, LZ with flag-words, and LZ + adaptive FGK Huffman. The format was reverse-engineered from `Kernel_7c.dll`. The specification is in `docs/en/GSE_FORMAT_SPEC.md`.
- CLI: provides the commands `decode`, `batch`, `info`, `version`, and `help`. The commands write the result to a file. By default, the input name gets the suffix `.gs` (`foo.gse` → `foo.gs`). The `-o` flag sets an exact name or a directory. The commands accept flags before and after positional arguments, and `--` ends flags. Status lines go to stderr. The command exits with code 0, 1, or 2.
- Localization: provides CLI messages in en, ru, and de, with en as the default. The `-lang` flag or the `POINTSMAN_LANG` environment variable sets the language.
- Regression: the repository contains the synthetic corpus `testdata/` and corpus tests for it. The corpus consists of 6 large pairs with byte-exact comparison and 28 probes of modes 06/00. The test `go test ./...` runs without external directories.
- Documentation: provides the format specification, QA, and FAQ in three languages in `docs/{en,ru,de}`. The README exists in three language versions: en, ru, and de.
- License: the project is distributed under the MIT license (`LICENSE`).
- CI: GitHub Actions runs `gofmt` and `go vet`, the build, and the tests on ubuntu and windows.

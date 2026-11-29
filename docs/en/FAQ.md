# FAQ: the questions that led to the complete solution

The answers are final (without the search history). Every item is a
verified fact.

---

## Format

**Q: Is the Huffman stage a classical Huffman?**
A: No. It is an adaptive FGK binary tree (Faller–Gallager–Knuth):
frequencies grow as encoding proceeds, nodes swap places to keep the
order, and on overflow (root ≥ 0x8000) the frequencies are halved.
There is no code table in the file — both sides compute it identically.

**Q: How many independent Huffman models are in the stream?**
A: Two. The first encodes token symbols (273 values: literals, length
slots, EOF), the second — the high bits of the distance (64 values).
They update independently; the bits are interleaved into one stream.

**Q: In which order do the bits go?**
A: LSB-first within every byte: the first bit read is the least
significant bit of the first byte after the mode byte. The same applies
to the flag-words of mode 06.

**Q: Does the mode byte belong to the bit stream?**
A: No, it stands separately before the stream. But when counting the
“bit position” inside the compressor it is counted as the first 8 bits —
that matters when matching positions against a live process.

**Q: How does a match in mode 06 differ from a match in 19/29?**
A: In 06 — four flag bits `[1][type:3]`: count = type+3 (3..9), with
type=7 additionally a length byte; the distance is always one byte
(window 255). In 19/29 — a length slot as a symbol of the first model
plus raw length bits, then a symbol of the second model plus raw
distance bits (window 4095/16383).

**Q: What does the identical first byte `a2 52 fc 12` of different .gse
mean?**
A: Nothing special: these are simply the first bits of the first tokens
(a common prefix `include "..."` of most scripts) in the initial, not
yet adapted tree. Not a header and not a key.

**Q: Does the format change between Trainz versions?**
A: Checked against the TRS2004, UTC, TRS2006, TS2009, TS12
distributions (2026-11-29):
- **.gse was born in the TRS2006 era** and did not change from birth to
  TS12: KEY32, the level table and the window parameters of
  TRS2006 are byte-identical to TS12; ent3 is dead (zeros) already in
  TRS2006.
- **TRS2004/UTC have no .gse format at all**: the engine has neither
  the key, nor the tables, nor CFIL code; the scripts are only compiled
  .gsl libraries (with a different TAG: `5d5762f7 ae47813f` instead of
  `5d5762f7 5c8f823f`) and binary .gs attachment files (not sources).
- A compressor nuance: TRS2006 does NOT normalize CRLF (srclen includes
  \r\n), TrainzUtil TS12 normalizes — a tool behavior, not a format
  one; the decoder does not care.

## Decoder debugging

**Q: The decoder is correct, but large files break closer to the end.
Where to start?**
A: With the container. CFIL is multi-block: blocks of 16384 B, each
with its own 2-byte header. If the file remainder is read as a single
block, the header of the second block lands inside the payload and
shifts the parsing from about byte ~16384. A sign: the “mismatch” is
always near the 16 KB boundary.

**Q: How to tell a tree divergence from a bit shift?**
A: Compare the full model state (freq, child, symmap) at the boundary
of the same call. If the arrays match but the symbol is still read
wrongly — the bits shifted; if the arrays diverge — an update error
(usually in the swap target choice).

**Q: How to get a reference from the live compressor?**
A: A Frida hook on the symbol encoding function (Kernel_7c.dll+0x61b0):
`ecx` is the model, `edx` the symbol, `edi` the compressor. The leaf
position = `[[ecx+0x18] + sym*4]`. The bit position = 8×(WriteByte
calls) + `[edi+0x4c]`. This yields both the symbol sequence and the
positions.

**Q: How to get the uncompressed stream before XOR?**
A: A hook at 0x4f8870 in TrainzUtil.exe (the command
`encrypt <file> -s`): the buffer and length are read from the context
(edi+0x20c, edi+0x218).

**Q: Why does the decoder output not match the source byte-exactly?**
A: Check CRLF normalization: in the Huffman modes (0x19/0x29 in practice)
the compressor replaces
`\r\n` with `\n` before compressing, and srclen is the normalized
length. Compare against the normalized text.

**Q: The state comparison “shifts by one update” — why?**
A: The hook fires before the model update, and the decoder replay is
after. Compare the states at one point: “before call N” or “after call
N”, without mixing.

**Q: Small files decode, large ones do not, with the same logic.**
A: Three causes by frequency: (1) container multi-blockness — a block
header at the 16384 B boundary inside the payload; (2) frequency
halving at freq[root] ≥ 0x8000 — fires only on large low-repetition
data, check with a call counter; (3) comparison with the source without
CRLF normalization accounting. A halving reference: a dump of the
freq/child/symmap arrays of the live encoder before and after (a hook
on Kernel_7c.dll+0x5e60).

## Practice

**Q: Is running the game needed for decoding?**
A: No. The decoder works fully offline. Running TrainzUtil under Frida
is needed only to generate “source ↔ stream” test pairs.

**Q: How to create a test .gse with a known source?**
A: `TrainzUtil.exe encrypt <file>.gs -s` — writes the .gse next to the
source. (`compile` creates .gsl — a different format, VM byte code.)

**Q: Which file sizes get which mode?**
A: window 2 (mode 0x29) requires > 4096 B, window 1 (0x19) — > 256 B,
otherwise a demotion to 0x06. The level for small data is capped at 6.

**Q: Where are the limits?**
A: The match window: 255 B (window 0), 4095 B (window 1), 16383 B (window 2).
The maximum
match length: 258 (LEN_BASE[15]+2^7-1+3). The container
block: 16384 B.

**Q: What about .gsl (VM byte code)?**
A: A separate project, postponed.

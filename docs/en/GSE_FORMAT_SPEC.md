# The Trainz Simulator .gse format — full specification

Pointsman project specification (the decoder is `internal/gse` in this
repository).

The document describes the format of encrypted Trainz scripts `.gse`
(GameScript Encrypted) from Trainz Railroad Simulator 2006 (TRS2006)
through Trainz Simulator 12 (TS12) SP1, trainz-build 2.5 … 3.7
(build 61388). The format did not change through its whole history: KEY32,
the level table and the window parameters of TRS2006 are byte-identical
to TS12 (checked against the 2004/UTC/2006/2009 distributions).
Trainz: A New Era (trainz-build 3.9 … 4.5), TRS19 (4.6 … 5.0) and
TRS22 / Trainz Plus (5.1 …) write single containers with a bumped
version DWORD (§2.1); this was established by static analysis of the
shipped game executables.
In TRS2004/UTC the .gse format does not exist
(the engine contains neither the key, nor the tables, nor the CFIL code
for scripts).

The specification was obtained by reverse engineering `Kernel_7c.dll`
and verified with the regression corpus (QA.md).

---

## 1. Overall scheme

```mermaid
flowchart TD
    A[".gse file"] --> B["CFIL container<br/>blocks ≤ 16384 B, raw or BPE"]
    B --> C["block concatenation → blob:<br/>8 B service · QWORD payload_len · payload"]
    C --> D["XOR32<br/>with a fixed 32-byte key"]
    D --> E["DWORD srclen LE · mode byte · compressed stream"]
    E --> F{"mode"}
    F -->|"0x00"| G["stream = source text<br/>(no decompression)"]
    F -->|"0x06"| H["LZ with flag-words<br/>section 5"]
    F -->|"0x19 / 0x29"| I["LZ + FGK adaptive Huffman<br/>section 6"]
    G --> J[".gs source text"]
    H --> J
    I --> J
```

---

## 2. CFIL container

### 2.1. File header

```
offset    size    purpose
0         4       magic «CFIL»
4         4       version: 01 01 00 00
8         4       total — total size of the unpacked blocks
12        —       blocks
```

A file may also start with `01 00 00 00` (without the magic) — then it
is a single uncompressed container:
`[4 B 01 00 00 00][4 B ?][QWORD len][payload]`, payload starts at
offset 16.

Trainz: A New Era and later write the same single container with the
version DWORD `02 00 00 00`. The writer was verified statically in
TANE.exe, TRS19.exe and TRS22.exe: the script buffer is initialized
with version 2, versions below 2 are rejected, and the field is stored
in the header. The reader stores the version without a range check.
The games were not run, and no A New Era-produced `.gse` has been
decoded; version 2 was observed on files from a newer asset
(trainz-build 5).

The version bump does not change the payload: KEY32, the XOR32 layer
and the length tables are identical, and the encoder always compresses
at level 9 (mode 0x29). The code of the new executables contains no
`CFIL` magic: A New Era and later use only the single-container form.

### 2.2. Blocks (critical for files > 16384 B)

The data after the header is split into blocks. **Every** block starts
with its own 2-byte header:

```
WORD header = len | flags:
  bits 0–13 — block data length (max. 16384 = 0x4000)
  bit  15   — 0x8000: the block is raw, 0 — the block is BPE-compressed
```

`len` bytes of data follow the header. Blocks go back to back up to the
end of the file.

> **Typical mistake:** reading the whole file remainder as a single
> block. Files larger than 16 KB are always multi-block; the header of
> the second block ends up inside the data and shifts the whole further
> parsing.

### 2.3. Payload assembly

All blocks are concatenated in order (BPE blocks are unpacked). The
resulting `blob` has the structure:

```
blob[0:8]    — service bytes
blob[8:16]   — QWORD payload_len (little-endian)
blob[16:]    — payload (bytes of the XOR cipher), the first payload_len
               bytes are taken
```

---

## 3. XOR layer

The payload is decrypted by a byte-wise XOR with a cyclic 32-byte key:

```
KEY32 = fe 91 c8 6b da 64 74 5f c3 b5 2b 9a f0 aa 0a ad
        14 78 df e5 4a 34 55 c6 5f 17 a9 18 cb 0b c0 60

plain[i] = payload[i] XOR KEY32[i mod 32]
```

The key is identical in TrainzUtil.exe and trainz.exe and does not
depend on the file or the version.

After decryption:

```
[0:4]   DWORD srclen (little-endian) — length of the source text
[4]     byte mode
[5:]    compressed stream
```

---

## 4. The mode byte

```
mode = (window << 4) | lz_level

window (high nibble): 0, 1 or 2. The value 3 is dead: its parameter
table row is zeroed (shift=0, m2size=0, distbits=0), the level table
gives a maximum of window=2 (level 0–9), and forced activation crashes
the compressor (verified by a Frida substitution in the live TrainzUtil,
a hook at 0x6f62) — mode 0x39 files cannot exist, so decoder support is
not implemented (moot)
lz_level (low nibble): 0..9
```

| mode | window | level | stream format |
|------|--------|-------|---------------|
| 0x00 | 0 | 0 | uncompressed data (stream = source text) |
| 0x01–0x06 | 0 | 1–9 | LZ with flag-words (section 5) |
| 0x11–0x16 | 1 | 1–6 | tokens: 16-bit dist/len pairs + raw runs (section 5.2) |
| 0x21–0x26 | 2 | 1–6 | same, 14-bit window |
| 0x18/0x19, 0x28/0x29 | 1–2 | 8–9 | LZ + adaptive Huffman (section 6) |

TrainzUtil always compresses at level 9, so the modes 0x06/0x19/0x29
cover every file met in practice. The remaining formats are implemented
from the decompressor disassembly and validated with Frida-forced
levels (the lvltest_L*.gse corpus files).

> **CRLF normalization:** in modes 0x18/0x19/0x28/0x29 the compressor
> replaces `\r\n` pairs with `\n` before compressing; `srclen`
> corresponds to the normalized length. In the other modes the text is
> not changed.

---

## 5. Window 0 (mode 0x0x): LZ with flag-words

The stream is an alternation of flag-words and data:

```
[flag-word 4 B LE][data][flag-word 4 B LE][data]...
```

A flag-word holds 32 bit slots iterated **LSB-first** (bit 0 is the
least significant bit of the first byte).

### Token parsing

```mermaid
flowchart TD
    W["read flag bit (LSB-first)"] --> B{bit}
    B -->|"0"| L["literal:<br/>data byte → output<br/>(1 slot, 1 byte)"]
    B -->|"1"| T["match: read 3 more flag bits<br/>b2, b3, b4"]
    T --> TY{"type = b2 + b3·2 + b4·4"}
    TY -->|"0..6"| S1["count = type + 3 (3..9)<br/>dist = data byte"]
    TY -->|"7"| S2["count = data byte + 3<br/>dist = one more data byte"]
    S1 --> C["copy count bytes<br/>from position −dist"]
    S2 --> C
```

A match occupies 4 bit slots. The distance is one byte (max. 255).

### 5.1. Crossing the flag-word boundary (critical)

Bit reading is streaming with a mask (engine semantics, confirmed by
disassembling TRS2006 `Kernel_7c.dll` @`0x732d`–`0x734e`): after each
read bit the mask shifts left; when it overflows to zero, the **next
flag-word** (4 B) is read from the stream immediately, and bit reading
continues from its LSB.

Consequence: the type bits of a match that started at slots 29–31 are
taken from the **beginning of the next flag-word** — the same word then
serves the further slots. Contrary to intuition, “padding with zeros”
is wrong and breaks decoding (a latent bug of the first implementation;
it showed up rarely — on matches at the word boundary).

A literal, unlike a match, does not cross the boundary problematically:
its flag bit is the last bit read, the reload happens at the next read.

### 5.2. Windows 1–2 with levels 1–6 (mode 0x1x / 0x2x): token format

The stream is flag-words of 4 B LE as in section 5, but the flag
semantics differ:

```mermaid
flowchart TD
    W["read flag bit (LSB-first)"] --> B{bit}
    B -->|"1"| T["match token: 16-bit LE"]
    T --> D["dist = token AND (2^distbits − 1)<br/>(12/14 bits)"]
    D --> L["len = (token &gt;&gt; distbits) AND lenmask"]
    L --> LM{"len == lenmask ?<br/>(all ones)"}
    LM -->|"yes"| X["len = next data byte"]
    LM -->|"no"| C["copy len + 3 bytes<br/>from position −dist"]
    X --> C
    B -->|"0"| N["read the next flag bit"]
    N --> N2{second bit}
    N2 -->|"0"| LIT["literal:<br/>data byte → output"]
    N2 -->|"1"| RUN["raw run:<br/>byte n−3, then n bytes verbatim"]
```

A match occupies 1 flag bit, a literal or a run — 2. TrainzUtil never
produces these modes (always level 9); the decoder implements them from
the decompressor disassembly at 0x7150, validated with Frida-forced
levels (the lvltest_L2/L3/L5 corpus files).

---

## 6. Windows 1–2 with levels 7–9 (0x18/0x19/0x28/0x29): LZ + adaptive
Huffman (FGK)

The stream is a continuous sequence of bits, **LSB-first** within every
byte (bit 0 is the least significant bit of the first byte after mode).
There are no separate flag-words: token boundaries are determined by the
decoding itself.

### 6.1. Two adaptive models

| Model | Symbols | Purpose |
|--------|---------|---------|
| m1 | 273 (+1 dummy leaf) | 0–255 literals, 256–271 length slots, 272 EOF |
| m2 | 64 | high bits of the distance |

### 6.2. The FGK tree (Faller–Gallager–Knuth)

The model is arrays of length `2N-1` (N is the number of leaves, rounded
up to even; root = `2N-2`):

```
freq[i]     node frequency
parent[i]   parent (the root has -1)
child[i]    for a leaf: 0x8000 | symbol;
            for an internal node: left child index
            (children: child[i], child[i]+1)
symmap[s]   current slot of the leaf of symbol s
```

**Initialization:** leaves 0..N-1 get `freq=1`, `child=0x8000|sym`;
internal nodes are built in pairs bottom-up, `freq` is the sum of the
children, `child` is the left child index (always even — an invariant
maintained by the fact that swaps only permute existing values).

**Reading a symbol:** descent from the root; at every internal node
1 bit is read, `next = child[node] + bit`; stop at `child & 0x8000`,
symbol = `child & 0x7FFF`.

**Update after every symbol:**

```mermaid
flowchart TD
    S["node = symmap(sym)"] --> INC["freq(node) += 1 → f"]
    INC --> CHK{"freq(node+1) &lt; f ?<br/>(order violation)"}
    CHK -->|"yes"| SCAN["scan upward from node+2,<br/>while freq(t) &lt; f"]
    SCAN --> SWAP["target = the last t with freq(t) &lt; f<br/>swap node ↔ target:<br/>freq, child, symmap, parents of children<br/>node = target"]
    CHK -->|"no"| PAR{"parent(node) == root ?"}
    SWAP --> PAR
    PAR -->|"yes"| ROOT["freq(root) += 1 — stop"]
    PAR -->|"no"| UP["node = parent(node)"] --> INC
```

**Halving** (a port of 0x5e60, confirmed by an encoder dump and a stress
test): when `freq[root] >= 0x8000`, a full rebuild of the internal nodes
runs:

1. All leaf frequencies are replaced in place by `(f+1)>>1`; all
   `parent[i] = -2` (invalidation).
2. Internal nodes are rebuilt in pairs: the children are the first pair
   of slots with `parent == -2` left to right; the position is the first
   free slot after the leaves and the already assembled nodes.
3. Frequency order is maintained by two mechanisms: insertion with a
   shift (if `freq[pos-1] > freq[new]` — shift the range by +1, the
   children of the shifted nodes get `parent += 1`, the leaves
   `symmap += 1`; the `parent` array itself is not shifted) and swaps
   with the leaves above (a leaf with a smaller frequency moves down,
   the new node is squeezed up).

The result is a canonical tree with non-decreasing frequencies over the
slots. On typical scripts it fires rarely (frequent matches do not
accumulate 32768 tokens); on low-repetition texts of ~150 KB+ it fires
regularly.

### 6.3. The main decoding loop

```mermaid
flowchart TD
    S["sym = ReadSymbol(m1)<br/>(tree descent, 1 bit per node)"] --> E{sym}
    E -->|"272"| END["end of stream"]
    E -->|"0..255"| L["output sym — literal"]
    E -->|"256..271"| M["slot = sym − 256"]
    M --> C1["count = LEN_BASE(slot)<br/>+ ReadBits(LEN_BITS(slot)) + 3"]
    C1 --> D1["dsym = ReadSymbol(m2)"]
    D1 --> D2["dist = ((dsym &lt;&lt; distbits)<br/>+ ReadBits(distbits)) AND distmask"]
    D2 --> CP["copy count bytes<br/>from position −dist"]
    L --> NXT["next iteration"]
    CP --> NXT
    NXT --> S
```

`ReadBits(n)` reads `n` bits from the same LSB-first stream.

### 6.4. Tables

Length slots (a deflate analogue):

```
slot:      0  1  2  3  4  5  6  7  8  9 10 11 12 13 14  15
LEN_BASE:  0  1  2  3  4  5  7  9 13 17 25 33 49 65 97 129
LEN_BITS:  0  0  0  0  0  1  1  2  2  3  3  4  4  5  5  7
```

Parameters by window:

| window | shift (distmask) | distbits | distance window |
|--------|------------------|----------|-----------------|
| 0 | 8 → 0x00FF | 4 | up to 255 |
| 1 | 12 → 0x0FFF | 6 | up to 4095 |
| 2 | 14 → 0x3FFF | 8 | up to 16383 |

Window 0 with level 7–9 is never produced by the compressor (the level
table gives window 2 there); the row is listed for completeness — the
game decoder supports it.

The m2 model is always 64 symbols; `dsym` is the high bits of the
distance, the low `distbits` bits go as raw bits after the symbol.

---

## 7. Reference addresses (Kernel_7c.dll, TS12 build 61388)

| RVA | Purpose |
|-----|---------|
| 0x2960 | CompressBlock (export, wrapper) |
| 0x2a10 | DecompressBlock (export, wrapper) |
| 0x5a00 | LZSSCompress constructor (default level = 5) |
| 0x5940 | WriteBits (accumulator [esi+0x48], counter [esi+0x4c]) |
| 0x5990 | ReadBits (LSB-first, 2-byte window) |
| 0x5cf0 | FGK tree initialization |
| 0x5e00 | Huffman context initialization |
| 0x5e60 | frequency halving |
| 0x60b0 | FGK tree update |
| 0x61b0 | symbol encoding (bit descent upward from the leaf) |
| 0x6230 | reading a symbol from the tree |
| 0x62c0 | match encoding (compressor) |
| 0x6ec0 | compressor core |
| 0x7150 | decompression (virtual method vtable[1]) |
| 0x18149+ | window parameter table (.data) |
| 0x18458+ | LEN_BASE/LEN_BITS (.data) |
| 0x194c0+ | level table: window by lz_level (.data) |

### 7.1. TRS2006 (Kernel_7c.dll, for comparison)

| RVA | Purpose |
|-----|---------|
| 0x2a30 | InitStreamDecompress (export; there is no DecompressBlock export) |
| ~0x72e0 | decompression core: flag-word reading, mask starting from 1 |
| 0x732d–0x734e | flag-word reload on mask overflow (§5.1) |
| 0x73c2–0x73e3 | type==7: length byte + distance byte |
| 0x19718 | window parameters (.data, byte-identical to TS12 0x18149) |
| 0x19728 | level table (.data, as TS12 0x194c0) |

Match encoding and bit reading are identical to TS12; the differences
are only in the export and data layout. The mode 0x06 format is the
same for both eras.

TrainzUtil.exe: pre-XOR stream dump — a hook at 0x4f8870
(base 0x400000).

---

## 8. Verification

The decoder implementing this specification (`internal/gse`) is
verified (the corpus and the procedure — QA.md):

- the synthetic corpus: 10 large files byte-exact against their `.gs`
  sources (61 B … 630 KB, accounting for CRLF normalization) and 28
  mode 06/00 probes — every algorithm branch is covered, including the
  flag-word boundary rollover (§5.1);
- files in the magicless container form (§2.1) decode as full sources
  (the output length equals srclen, the content is script sources);
- a round-trip check: decode → re-encrypt (TrainzUtil) → a byte-exact
  match (files compressed by TS2009 do not round-trip — the version
  compressors pick different matches with the same mode);
- frequency halving is confirmed by an encoder state dump (the
  freq/child/symmap arrays before and after) and the 630 KB stress test
  (11 firings, byte-exact);
- raw .gs (without CFIL/XOR) decode, the storage form is
  auto-detected.

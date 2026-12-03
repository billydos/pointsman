# Das Trainz-Simulator-.gse-Format — vollständige Spezifikation

Spezifikation des Pointsman-Projekts (der Dekoder ist `internal/gse` in
diesem Repository).

Das Dokument beschreibt das Format der verschlüsselten Trainz-Skripte
`.gse` (GameScript Encrypted) von Trainz Railroad Simulator 2006
(TRS2006) bis Trainz Simulator 12 (TS12) SP1, trainz-build 2.5 … 3.7
(Build 61388). Das Format hat sich in seiner ganzen Geschichte nicht
geändert: KEY32, die Level-Tabelle und die Fensterparameter von TRS2006
sind byte-identisch mit TS12 (geprüft an den Distributionen
2004/UTC/2006/2009).
Trainz: A New Era (trainz-build 3.9 … 4.5), TRS19 (4.6 … 5.0) und
TRS22 / Trainz Plus (5.1 …) schreiben einzelne Container mit erhöhtem
Versions-DWORD (§2.1); dies wurde durch statische Analyse der
ausgelieferten Spiel-Executables festgestellt.
In TRS2004/UTC existiert
das .gse-Format nicht (die Engine enthält weder den Schlüssel noch die
Tabellen noch den CFIL-Code für Skripte).

Die Spezifikation wurde durch Reverse Engineering von `Kernel_7c.dll`
gewonnen und mit dem Regressionskorpus (QA.md) verifiziert.

---

## 1. Gesamtschema

```mermaid
flowchart TD
    A[".gse-Datei"] --> B["CFIL-Container<br/>Blöcke ≤ 16384 B, raw oder BPE"]
    B --> C["Block-Konkatenation → blob:<br/>8 B Service · QWORD payload_len · payload"]
    C --> D["XOR32<br/>mit festem 32-Byte-Schlüssel"]
    D --> E["DWORD srclen LE · Mode-Byte · komprimierter Datenstrom"]
    E --> F{"mode"}
    F -->|"0x00"| G["Datenstrom = Quelltext<br/>(keine Dekompression)"]
    F -->|"0x06"| H["LZ mit Flagwörtern<br/>Abschnitt 5"]
    F -->|"0x19 / 0x29"| I["LZ + FGK adaptives Huffman<br/>Abschnitt 6"]
    G --> J[".gs-Quelltext"]
    H --> J
    I --> J
```

---

## 2. CFIL-Container

### 2.1. Datei-Header

```
Offset    Größe    Zweck
0         4        Magic «CFIL»
4         4        Version: 01 01 00 00
8         4        total — Gesamtgröße der entpackten Blöcke
12        —        Blöcke
```

Eine Datei kann auch mit `01 00 00 00` beginnen (ohne Magic) — dann ist
es ein einzelner unkomprimierter Container:
`[4 B 01 00 00 00][4 B ?][QWORD len][payload]`, das payload beginnt bei
Offset 16.

Trainz: A New Era und neuer schreiben denselben einzelnen Container mit
dem Versions-DWORD `02 00 00 00`. Der Writer wurde statisch in
TANE.exe, TRS19.exe und TRS22.exe verifiziert: der Skriptpuffer wird mit
Version 2 initialisiert, Versionen unter 2 werden abgelehnt, und das
Feld wird im Header gespeichert. Der Reader übernimmt die Version ohne
Bereichsprüfung. Die Spiele wurden nicht ausgeführt,
und keine von A New Era erzeugte `.gse` wurde dekodiert; Version 2 wurde
an Dateien eines neueren Assets beobachtet (trainz-build 5).

Die Versionserhöhung ändert das payload nicht: KEY32, die XOR32-Schicht
und die Längentabellen sind identisch, und der Encoder komprimiert immer
auf Level 9 (mode 0x29). Der Code der neuen Executables enthält kein
`CFIL`-Magic: A New Era und neuer verwenden nur den einzelnen Container.

### 2.2. Blöcke (kritisch für Dateien > 16384 B)

Die Daten nach dem Header sind in Blöcke geteilt. **Jeder** Block
beginnt mit seinem eigenen 2-Byte-Header:

```
WORD header = len | flags:
  Bits 0–13 — Datenlänge des Blocks (max. 16384 = 0x4000)
  Bit  15   — 0x8000: der Block ist raw, 0 — der Block ist BPE-komprimiert
```

Auf den Header folgen `len` Bytes Daten. Die Blöcke liegen lückenlos bis
zum Dateiende.

> **Typischer Fehler:** den ganzen Dateirest als einen Block lesen.
> Dateien über 16 KB sind immer mehrblockig; der Header des zweiten
> Blocks landet innerhalb der Daten und verschiebt das gesamte weitere
> Parsen.

### 2.3. Payload-Zusammenbau

Alle Blöcke werden der Reihe nach konkateniert (BPE-Blöcke werden
entpackt). Der resultierende `blob` hat die Struktur:

```
blob[0:8]    — Service-Bytes
blob[8:16]   — QWORD payload_len (little-endian)
blob[16:]    — payload (Bytes der XOR-Verschlüsselung), die ersten
               payload_len Bytes werden genommen
```

---

## 3. XOR-Schicht

Das payload wird byte-weise per XOR mit einem zyklischen 32-Byte-Schlüssel
entschlüsselt:

```
KEY32 = fe 91 c8 6b da 64 74 5f c3 b5 2b 9a f0 aa 0a ad
        14 78 df e5 4a 34 55 c6 5f 17 a9 18 cb 0b c0 60

plain[i] = payload[i] XOR KEY32[i mod 32]
```

Der Schlüssel ist in TrainzUtil.exe und trainz.exe identisch und hängt
weder von der Datei noch von der Version ab.

Nach der Entschlüsselung:

```
[0:4]   DWORD srclen (little-endian) — Länge des Quelltexts
[4]     Byte mode
[5:]    komprimierter Datenstrom
```

---

## 4. Das Mode-Byte

```
mode = (window << 4) | lz_level

window (oberes Halbbyte): 0, 1 oder 2. Der Wert 3 ist tot: seine
Parameterzeile ist genullt (shift=0, m2size=0, distbits=0), die
Level-Tabelle liefert maximal window=2 (Level 0–9), und erzwungene
Aktivierung stürzt den Kompressor ab (per Frida-Substitution im
lebenden TrainzUtil verifiziert, ein Hook auf 0x6f62) — Dateien mit
mode 0x39 können nicht existieren, eine Dekoder-Unterstützung ist
nicht implementiert (gegenstandslos)
lz_level (unteres Halbbyte): 0..9
```

| Modus | Fenster | Level | Datenstromformat |
|-------|---------|-------|------------------|
| 0x00 | 0 | 0 | unkomprimierte Daten (Datenstrom = Quelltext) |
| 0x01–0x06 | 0 | 1–9 | LZ mit Flagwörtern (Abschnitt 5) |
| 0x11–0x16 | 1 | 1–6 | Token: 16-Bit-dist/len-Paare + Raw-Läufe (Abschnitt 5.2) |
| 0x21–0x26 | 2 | 1–6 | dasselbe, 14-Bit-Fenster |
| 0x18/0x19, 0x28/0x29 | 1–2 | 8–9 | LZ + adaptives Huffman (Abschnitt 6) |

TrainzUtil komprimiert immer mit Level 9 — die Modi 0x06/0x19/0x29
decken jede in der Praxis vorkommende Datei ab. Die übrigen Formate sind
aus der Disassemblierung des Dekompressors implementiert und mit
Frida-erzwungenen Levels validiert (die Korpusdateien lvltest_L*.gse).

> **CRLF-Normalisierung:** in den Modi 0x18/0x19/0x28/0x29 ersetzt der
> Kompressor vor der Kompression `\r\n`-Paare durch `\n`; `srclen`
> entspricht der normalisierten Länge. In den übrigen Modi wird der
> Text nicht geändert.

---

## 5. Fenster 0 (mode 0x0x): LZ mit Flagwörtern

Der Datenstrom ist ein Wechsel von Flagwörtern und Daten:

```
[Flagwort 4 B LE][Daten][Flagwort 4 B LE][Daten]...
```

Ein Flagwort hält 32 Bit-Slots, die **LSB-first** durchlaufen werden
(Bit 0 ist das niederwertigste Bit des ersten Bytes).

### Token-Auswertung

```mermaid
flowchart TD
    W["Flag-Bit lesen (LSB-first)"] --> B{Bit}
    B -->|"0"| L["Literal:<br/>Datenbyte → Ausgabe<br/>(1 Slot, 1 Byte)"]
    B -->|"1"| T["Match: 3 weitere Flag-Bits lesen<br/>b2, b3, b4"]
    T --> TY{"type = b2 + b3·2 + b4·4"}
    TY -->|"0..6"| S1["count = type + 3 (3..9)<br/>dist = Datenbyte"]
    TY -->|"7"| S2["count = Datenbyte + 3<br/>dist = noch ein Datenbyte"]
    S1 --> C["count Bytes kopieren<br/>von Position −dist"]
    S2 --> C
```

Ein Match belegt 4 Bit-Slots. Die Distanz ist ein Byte (max. 255).

### 5.1. Überschreiten der Flagwort-Grenze (kritisch)

Das Bit-Lesen erfolgt als Strom mit Maske (Engine-Semantik, per
Disassemblierung von TRS2006 `Kernel_7c.dll` @`0x732d`–`0x734e`
bestätigt): nach jedem gelesenen Bit schiebt sich die Maske nach links;
läuft sie in null über, wird **sofort das nächste Flagwort** (4 B) aus
dem Strom gelesen, und das Bit-Lesen setzt sich an dessen LSB fort.

Folge: Die Typ-Bits eines Matches, das an den Slots 29–31 begann,
stammen vom **Beginn des nächsten Flagworts** — dasselbe Wort bedient
danach die weiteren Slots. Entgegen der Intuition ist „Auffüllen mit
Nullen“ falsch und bricht die Dekodierung (ein latenter Bug der ersten
Implementation; er zeigte sich selten — bei Matches an der Wortgrenze).

Ein Literal überschreitet die Grenze anders als ein Match nicht
problematisch: sein Flag-Bit ist das zuletzt gelesene Bit, das Nachladen
erfolgt beim nächsten Lesen.

### 5.2. Fenster 1–2 mit Levels 1–6 (mode 0x1x / 0x2x): Tokenformat

Der Datenstrom besteht aus Flagwörtern zu 4 B LE wie in Abschnitt 5,
aber die Flag-Semantik ist eine andere:

```mermaid
flowchart TD
    W["Flag-Bit lesen (LSB-first)"] --> B{Bit}
    B -->|"1"| T["Match-Token: 16-Bit LE"]
    T --> D["dist = Token AND (2^distbits − 1)<br/>(12/14 Bits)"]
    D --> L["len = (Token &gt;&gt; distbits) AND lenmask"]
    L --> LM{"len == lenmask ?<br/>(alle Einsen)"}
    LM -->|"ja"| X["len = nächstes Datenbyte"]
    LM -->|"nein"| C["len + 3 Bytes kopieren,<br/>ab Position −dist"]
    X --> C
    B -->|"0"| N["nächstes Flag-Bit lesen"]
    N --> N2{zweites Bit}
    N2 -->|"0"| LIT["Literal:<br/>Datenbyte → Ausgabe"]
    N2 -->|"1"| RUN["Raw-Lauf:<br/>Byte n−3, danach n Bytes unverändert"]
```

Ein Match belegt 1 Flag-Bit, ein Literal oder Lauf — 2. TrainzUtil
erzeugt diese Modi nie (immer Level 9); der Dekoder unterstützt sie
nach der Disassemblierung des Dekompressors 0x7150, validiert mit
Frida-erzwungenen Levels (die Korpusdateien lvltest_L2/L3/L5).

---

## 6. Fenster 1–2 mit Levels 7–9 (0x18/0x19/0x28/0x29): LZ +
adaptives Huffman (FGK)

Der Datenstrom ist eine durchgehende Bitfolge, **LSB-first** innerhalb
jedes Bytes (Bit 0 ist das niederwertigste Bit des ersten Bytes nach
mode). Es gibt keine eigenen Flagwörter: Die Tokengrenzen bestimmt die
Dekodierung selbst.

### 6.1. Zwei adaptive Modelle

| Modell | Symbole | Zweck |
|--------|---------|-------|
| m1 | 273 (+1 Dummy-Blatt) | 0–255 Literale, 256–271 Längen-Slots, 272 EOF |
| m2 | 64 | hohe Bits der Distanz |

### 6.2. Der FGK-Baum (Faller–Gallager–Knuth)

Das Modell besteht aus Arrays der Länge `2N-1` (N ist die Zahl der
Blätter, aufgerundet auf gerade; Wurzel = `2N-2`):

```
freq[i]     Frequenz des Knotens
parent[i]   Elternteil (die Wurzel hat -1)
child[i]    für ein Blatt: 0x8000 | Symbol;
            für einen inneren Knoten: Index des linken Kindes
            (Kinder: child[i], child[i]+1)
symmap[s]   aktueller Slot des Blatts des Symbols s
```

**Initialisierung:** Die Blätter 0..N-1 erhalten `freq=1`,
`child=0x8000|sym`; innere Knoten werden paarweise von unten aufgebaut,
`freq` ist die Summe der Kinder, `child` ist der Index des linken Kindes
(immer gerade — eine Invariante, die dadurch erhalten bleibt, dass
Swaps nur vorhandene Werte permutieren).

**Lesen eines Symbols:** Abstieg von der Wurzel; an jedem inneren
Knoten wird 1 Bit gelesen, `next = child[Knoten] + Bit`; Stopp bei
`child & 0x8000`, Symbol = `child & 0x7FFF`.

**Aktualisierung nach jedem Symbol:**

```mermaid
flowchart TD
    S["node = symmap(sym)"] --> INC["freq(node) += 1 → f"]
    INC --> CHK{"freq(node+1) &lt; f ?<br/>(Ordnungsverletzung)"}
    CHK -->|"ja"| SCAN["nach oben scannen ab node+2,<br/>solange freq(t) &lt; f"]
    SCAN --> SWAP["target = das letzte t mit freq(t) &lt; f<br/>Swap node ↔ target:<br/>freq, child, symmap, Eltern der Kinder<br/>node = target"]
    CHK -->|"nein"| PAR{"parent(node) == Wurzel ?"}
    SWAP --> PAR
    PAR -->|"ja"| ROOT["freq(Wurzel) += 1 — Stopp"]
    PAR -->|"nein"| UP["node = parent(node)"] --> INC
```

**Halbierung** (ein Port von 0x5e60, per Encoder-Dump und Stresstest
bestätigt): wenn `freq[Wurzel] >= 0x8000`, läuft ein vollständiger
Wiederaufbau der inneren Knoten:

1. Alle Blattfrequenzen werden an Ort und Stelle durch `(f+1)>>1` ersetzt;
   alle `parent[i] = -2` (Invalidierung).
2. Innere Knoten werden paarweise neu aufgebaut: Die Kinder sind das
   erste Paar Slots mit `parent == -2` von links nach rechts; die
   Position ist der erste freie Slot nach den Blättern und den bereits
   zusammengesetzten Knoten.
3. Die Frequenzordnung wird durch zwei Mechanismen erhalten: Einfügen
   mit Verschiebung (wenn `freq[pos-1] > freq[neu]` — den Bereich um +1
   verschieben, die Kinder verschobener Knoten erhalten `parent += 1`,
   die Blätter `symmap += 1`; das `parent`-Array selbst wird nicht
   verschoben) und Swaps mit den Blättern darüber (ein Blatt mit
   kleinerer Frequenz wandert nach unten, der neue Knoten wird nach oben
   gedrückt).

Das Ergebnis ist ein kanonischer Baum mit nicht abnehmenden Frequenzen
über die Slots. Bei typischen Skripten löst er selten aus (häufige
Matches akkumulieren keine 32768 Token); bei wiederholungsarmen Texten
von ~150 KB+ löst er regelmäßig aus.

### 6.3. Die Hauptschleife der Dekodierung

```mermaid
flowchart TD
    S["sym = ReadSymbol(m1)<br/>(Baumabstieg, 1 Bit pro Knoten)"] --> E{sym}
    E -->|"272"| END["Ende des Datenstroms"]
    E -->|"0..255"| L["sym ausgeben — Literal"]
    E -->|"256..271"| M["slot = sym − 256"]
    M --> C1["count = LEN_BASE(slot)<br/>+ ReadBits(LEN_BITS(slot)) + 3"]
    C1 --> D1["dsym = ReadSymbol(m2)"]
    D1 --> D2["dist = ((dsym &lt;&lt; distbits)<br/>+ ReadBits(distbits)) AND distmask"]
    D2 --> CP["count Bytes kopieren<br/>von Position −dist"]
    L --> NXT["nächste Iteration"]
    CP --> NXT
    NXT --> S
```

`ReadBits(n)` liest `n` Bits aus demselben LSB-first-Strom.

### 6.4. Tabellen

Längen-Slots (ein deflate-Analogon):

```
slot:      0  1  2  3  4  5  6  7  8  9 10 11 12 13 14  15
LEN_BASE:  0  1  2  3  4  5  7  9 13 17 25 33 49 65 97 129
LEN_BITS:  0  0  0  0  0  1  1  2  2  3  3  4  4  5  5  7
```

Parameter nach Fenster:

| Fenster | shift (distmask) | distbits | Distanzfenster |
|---------|------------------|----------|-----------------|
| 0 | 8 → 0x00FF | 4 | bis 255 |
| 1 | 12 → 0x0FFF | 6 | bis 4095 |
| 2 | 14 → 0x3FFF | 8 | bis 16383 |

Fenster 0 mit Level 7–9 erzeugt der Kompressor nie (die Level-Tabelle
liefert dort Fenster 2); die Zeile steht der Vollständigkeit halber
hier — der Spiel-Dekoder unterstützt sie.

Das m2-Modell hat immer 64 Symbole; `dsym` sind die hohen Bits der
Distanz, die niedrigen `distbits` Bits laufen als rohe Bits nach dem
Symbol.

---

## 7. Referenzadressen (Kernel_7c.dll, TS12 Build 61388)

| RVA | Zweck |
|-----|-------|
| 0x2960 | CompressBlock (Export, Wrapper) |
| 0x2a10 | DecompressBlock (Export, Wrapper) |
| 0x5a00 | LZSSCompress-Konstruktor (Standard-Level = 5) |
| 0x5940 | WriteBits (Akkumulator [esi+0x48], Zähler [esi+0x4c]) |
| 0x5990 | ReadBits (LSB-first, 2-Byte-Fenster) |
| 0x5cf0 | FGK-Baum-Initialisierung |
| 0x5e00 | Huffman-Kontext-Initialisierung |
| 0x5e60 | Halbierung der Frequenzen |
| 0x60b0 | FGK-Baum-Aktualisierung |
| 0x61b0 | Symbol-Kodierung (Bits vom Blatt nach oben) |
| 0x6230 | Lesen eines Symbols aus dem Baum |
| 0x62c0 | Match-Kodierung (Kompressor) |
| 0x6ec0 | Kompressor-Kern |
| 0x7150 | Dekompression (virtuelle Methode vtable[1]) |
| 0x18149+ | Fenstertabelle (.data) |
| 0x18458+ | LEN_BASE/LEN_BITS (.data) |
| 0x194c0+ | Level-Tabelle: Fenster nach lz_level (.data) |

### 7.1. TRS2006 (Kernel_7c.dll, zum Vergleich)

| RVA | Zweck |
|-----|-------|
| 0x2a30 | InitStreamDecompress (Export; einen DecompressBlock-Export gibt es nicht) |
| ~0x72e0 | Dekompressions-Kern: Flagwort-Lesen, Maske beginnend mit 1 |
| 0x732d–0x734e | Flagwort-Nachladen bei Masken-Überlauf (§5.1) |
| 0x73c2–0x73e3 | type==7: Längen-Byte + Distanz-Byte |
| 0x19718 | Fensterparameter (.data, byte-identisch zu TS12 0x18149) |
| 0x19728 | Level-Tabelle (.data, wie TS12 0x194c0) |

Match-Kodierung und Bit-Lesen sind mit TS12 identisch; die Unterschiede
liegen nur im Export- und Datenlayout. Das Format des Modus 0x06 ist für
beide Epochen gleich.

TrainzUtil.exe: Pre-XOR-Dump des Stroms — ein Hook auf 0x4f8870
(Basis 0x400000).

---

## 8. Verifizierung

Der Dekoder, der diese Spezifikation implementiert (`internal/gse`),
ist verifiziert (Korpus und Verfahren — QA.md):

- das synthetische Korpus: 10 große Dateien bytengleich gegen ihre
  .gs-Quellen (61 B … 630 KB, unter Berücksichtigung der
  CRLF-Normalisierung) und 28 Proben der Modi 06/00 — jeder
  Algorithmuszweig ist abgedeckt, einschließlich des Rollovers an der
  Flagwort-Grenze (§5.1);
- Dateien in der Containerform ohne Magic (§2.1) dekodieren als
  vollständige Quellen (die Ausgabelänge entspricht srclen, der Inhalt
  sind Quellen);
- ein Round-Trip: Dekodieren → Re-Encrypt (TrainzUtil) → bytengleiche
  Übereinstimmung (von TS2009 komprimierte Dateien ergeben keinen
  Round-Trip — die Versions-Kompressoren wählen bei gleichem Modus
  unterschiedliche Matches);
- die Halbierung der Frequenzen ist durch einen Encoder-Zustandsdump
  (die Arrays freq/child/symmap davor und danach) und den
  630-KB-Stresstest (11 Auslösungen, bytengleich) bestätigt;
- rohe .gs (ohne CFIL/XOR) dekodieren, die Speicherform wird
  automatisch erkannt.

# FAQ: die Fragen, die zur vollständigen Lösung führten

Die Antworten sind endgültig (ohne Suchgeschichte). Jeder Punkt ist ein
verifizierter Fakt.

---

## Format

**F: Ist die Huffman-Stufe ein klassisches Huffman?**
A: Nein. Es ist ein adaptiver FGK-Binärbaum (Faller–Gallager–Knuth):
Die Frequenzen wachsen mit dem Kodieren, Knoten tauschen die Plätze, um
die Ordnung zu halten, und bei einem Überlauf (Wurzel ≥ 0x8000) werden
die Frequenzen halbiert. Eine Kodetabelle steht nicht in der Datei —
beide Seiten berechnen sie identisch.

**F: Wie viele unabhängige Huffman-Modelle enthält der Datenstrom?**
A: Zwei. Das erste kodiert Token-Symbole (273 Werte: Literale,
Längen-Slots, EOF), das zweite — die hohen Bits der Distanz (64 Werte).
Sie aktualisieren sich unabhängig; die Bits werden in einen Strom
verschachtelt.

**F: In welcher Reihenfolge laufen die Bits?**
A: LSB-first innerhalb jedes Bytes: das zuerst gelesene Bit ist das
niederwertigste Bit des ersten Bytes nach dem Mode-Byte. Dasselbe gilt
für die Flagwörter des Modus 06.

**F: Gehört das Mode-Byte zum Bitstrom?**
A: Nein, es steht separat vor dem Strom. Beim Zählen der „Bitposition“
im Kompressor wird es aber als die ersten 8 Bits mitgezählt — das ist
beim Abgleich von Positionen mit einem lebenden Prozess wichtig.

**F: Wie unterscheidet sich ein Match im Modus 06 von einem Match in
19/29?**
A: In 06 — vier Flag-Bits `[1][type:3]`: count = type+3 (3..9), bei
type=7 zusätzlich ein Längen-Byte; die Distanz ist immer ein Byte
(Fenster 255). In 19/29 — ein Längen-Slot als Symbol des ersten Modells
plus rohe Längen-Bits, dann ein Symbol des zweiten Modells plus rohe
Distanz-Bits (Fenster 4095/16383).

**F: Was bedeutet das identische erste Byte `a2 52 fc 12` bei
verschiedenen .gse?**
A: Nichts Besonderes: das sind schlicht die ersten Bits der ersten
Tokens (ein gemeinsames Präfix `include "..."` der meisten Skripte) im
anfänglichen, noch nicht angepassten Baum. Kein Header und kein
Schlüssel.

**F: Ändert sich das Format zwischen den Trainz-Versionen?**
A: Geprüft an den Distributionen TRS2004, UTC, TRS2006, TS2009, TS12
(2026-11-29):
- **.gse wurde in der TRS2006-Ära geboren** und änderte sich von der
  Geburt bis TS12 nicht: KEY32, die Level-Tabelle und die
  Fensterparameter von TRS2006 sind byte-identisch mit TS12;
  ent3 ist schon in TRS2006 tot (Nullen).
- **TRS2004/UTC haben das .gse-Format überhaupt nicht**: die Engine hat
  weder den Schlüssel noch die Tabellen noch CFIL-Code; die Skripte sind
  nur kompilierte .gsl-Bibliotheken (mit einem anderen TAG:
  `5d5762f7 ae47813f` statt `5d5762f7 5c8f823f`) und binäre
  .gs-Anhangsdateien (keine Quellen).
- Eine Kompressor-Nuance: TRS2006 normalisiert CRLF NICHT (srclen
  enthält \r\n), TrainzUtil TS12 normalisiert — ein Verhalten des
  Werkzeugs, nicht des Formats; dem Dekoder ist es gleichgültig.

## Debugging des Dekoders

**F: Der Dekoder ist korrekt, aber große Dateien brechen näher zum Ende.
Womit beginnen?**
A: Mit dem Container. CFIL ist mehrblockig: Blöcke zu 16384 B, jeder mit
seinem eigenen 2-Byte-Header. Wird der Dateirest als ein Block gelesen,
landet der Header des zweiten Blocks im payload und verschiebt das
Parsen ab etwa Byte ~16384. Ein Zeichen: die „Abweichung“ liegt immer
in der Nähe der 16-KB-Grenze.

**F: Wie unterscheidet man eine Baum-Divergenz von einer Bit-Verschiebung?**
A: Den vollen Modellzustand (freq, child, symmap) an der Grenze desselben
Aufrufs vergleichen. Stimmen die Arrays, wird das Symbol aber trotzdem
falsch gelesen — haben sich die Bits verschoben; divergieren die Arrays
— ein Fehler im Update (meist in der Wahl des Swap-Ziels).

**F: Wie bekommt man eine Referenz vom lebenden Kompressor?**
A: Ein Frida-Hook auf der Symbol-Kodierfunktion (Kernel_7c.dll+0x61b0):
`ecx` ist das Modell, `edx` das Symbol, `edi` der Kompressor. Die
Blattposition = `[[ecx+0x18] + sym*4]`. Die Bitposition = 8×(WriteByte-
Aufrufe) + `[edi+0x4c]`. So entstehen sowohl die Symbolfolge als auch
die Positionen.

**F: Wie bekommt man den unkomprimierten Strom vor XOR?**
A: Ein Hook auf 0x4f8870 in TrainzUtil.exe (der Befehl
`encrypt <datei> -s`): der Puffer und die Länge werden aus dem Kontext
gelesen (edi+0x20c, edi+0x218).

**F: Warum stimmt die Dekoder-Ausgabe nicht bytengleich mit der Quelle
überein?**
A: Die CRLF-Normalisierung prüfen: in den Huffman-Modi (in der Praxis
0x19/0x29) ersetzt der
Kompressor `\r\n` vor der Kompression durch `\n`, und srclen ist die
normalisierte Länge. Mit dem normalisierten Text vergleichen.

**F: Der Zustandsvergleich „verschiebt sich um ein Update“ — warum?**
A: Der Hook feuert vor der Modell-Aktualisierung, die Dekoder-Wiedergabe
danach. Die Zustände an einem Punkt vergleichen: „vor Aufruf N“ oder
„nach Aufruf N“, ohne Mischung.

**F: Kleine Dateien dekodieren, große nicht — bei gleicher Logik.**
A: Drei Ursachen nach Häufigkeit: (1) die Mehrblockigkeit des
Containers — ein Block-Header an der 16384-B-Grenze im payload; (2) die
Frequenz-Halbierung bei freq[Wurzel] ≥ 0x8000 — löst nur bei großen
wiederholungsarmen Daten aus, mit einem Aufrufzähler prüfen; (3) der
Vergleich mit der Quelle ohne Berücksichtigung der
CRLF-Normalisierung. Eine Halving-Referenz: ein Dump der Arrays
freq/child/symmap des lebenden Encoders davor und danach (ein Hook auf
Kernel_7c.dll+0x5e60).

## Praxis

**F: Muss das Spiel für das Dekodieren laufen?**
A: Nein. Der Dekoder arbeitet vollständig offline. TrainzUtil unter
Frida zu starten ist nur für die Erzeugung von Testpaaren „Quelle ↔
Strom“ nötig.

**F: Wie erzeugt man eine Test-.gse mit bekannter Quelle?**
A: `TrainzUtil.exe encrypt <datei>.gs -s` — schreibt die .gse neben die
Quelle. (`compile` erzeugt .gsl — ein anderes Format, VM-Bytecode.)

**F: Welche Dateigrößen bekommen welchen Modus?**
A: Fenster 2 (Modus 0x29) erfordert > 4096 B, Fenster 1 (0x19) —
> 256 B, sonst eine Herabstufung auf 0x06. Das Level für kleine Daten
ist bei 6 gedeckelt.

**F: Wo sind die Grenzen?**
A: Das Match-Fenster: 255 B (Fenster 0), 4095 B (Fenster 1), 16383 B (Fenster 2).
Die maximale Match-Länge: 258 (LEN_BASE[15]+2^7-1+3). Der
Container-Block: 16384 B.

**F: Was ist mit .gsl (VM-Bytecode)?**
A: Ein eigenes, zurückgestelltes Projekt.

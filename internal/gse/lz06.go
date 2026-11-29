package gse

import "encoding/binary"

// LZ-06: режим 0x06, LZ с флаг-словами (entropy=0); docs/en/GSE_FORMAT_SPEC.md §5. Type-биты матча при пересечении
// границы флаг-слова читаются из следующего слова потока — латентный баг
// порта TS12, подтверждён дизассемблированием TRS2006 @0x732d–0x734e;
// виртуальные нули неверны.

// decode06 распаковывает поток флаг-слов: 32-битное LE слово флагов,
// бит 0 — литерал/матч, 3 бита типа матча, длинный матч (typ=7) — байт
// длины + байт дистанции, короткий — дистанция байтом. Второе значение
// false — сбой декодирования.
func decode06(body []byte, srclen int) ([]byte, bool) {
	out := make([]byte, 0, capHint(srclen))
	si := 0
	guard := 0
	word := 0
	bitpos := 32 // 32 = слово исчерпано, перезагрузить при чтении
	getbit := func() (int, bool) {
		if bitpos >= 32 {
			if si+4 > len(body) {
				return 0, false
			}
			word = int(binary.LittleEndian.Uint32(body[si : si+4]))
			si += 4
			bitpos = 0
		}
		b := (word >> bitpos) & 1
		bitpos++
		return b, true
	}
	for len(out) < srclen {
		guard++
		if guard > 500000 {
			return nil, false
		}
		flag, ok := getbit()
		if !ok {
			return nil, false
		}
		if flag == 0 {
			if si >= len(body) {
				return nil, false
			}
			out = append(out, body[si])
			si++
		} else {
			typ := 0
			for _, w := range [3]int{1, 2, 4} {
				b, ok := getbit()
				if !ok {
					return nil, false
				}
				if b != 0 {
					typ |= w
				}
			}
			var ln, dist int
			if typ == 7 {
				if si+1 >= len(body) {
					return nil, false
				}
				ln = int(body[si]) + 3
				dist = int(body[si+1])
				si += 2
			} else {
				if si >= len(body) {
					return nil, false
				}
				ln = typ + 3
				dist = int(body[si])
				si++
			}
			if dist == 0 || dist > len(out) || len(out)+ln > srclen {
				return nil, false
			}
			for i := 0; i < ln; i++ {
				out = append(out, out[len(out)-dist])
			}
		}
	}
	if len(out) != srclen {
		return nil, false
	}
	return out, true
}

package gse

// LZ + адаптивный Хаффман (FGK): режимы 0x19/0x29 (окна 1/2); параметры —
// docs/en/GSE_FORMAT_SPEC.md §6.

// lenBase — базовые длины слотов матча; RVA 0x18458 в .rdata
// Kernel_7c.dll.
var lenBase = [16]int{0, 1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129}

// lenBits — число дополнительных битов длины слота; RVA 0x18459.
var lenBits = [16]int{0, 0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 7}

// winParam — параметры окна; shift, distbits, m2size:
// docs/en/GSE_FORMAT_SPEC.md §6 (RVA 0x1814c–0x1814e).
type winParam struct {
	shift    int
	distbits int
	m2size   int
}

// winParams — таблица параметров окон (win=1/2). Окно 0 при уровне ≥7
// компрессором не создаётся, но декодер игры его поддерживает —
// включено для полноты.
var winParams = map[int]winParam{
	0: {shift: 8, distbits: 4, m2size: 16},
	1: {shift: 12, distbits: 6, m2size: 64},
	2: {shift: 14, distbits: 8, m2size: 64},
}

// decodeHuffman — LZ + FGK adaptive Huffman: модель 1 (273 символа) —
// литералы, слоты длин и EOF (272), модель 2 — старшие биты дистанции.
// Матч: len = lenBase[slot] + getbits(lenBits[slot]) + 3, dist =
// (dsym << distbits + getbits) & (2^shift - 1). Второе значение false —
// сбой декодирования.
func decodeHuffman(body []byte, srclen, win int) ([]byte, bool) {
	p := winParams[win]
	m1 := newFGKModel(273)
	m2 := newFGKModel(p.m2size)
	br := newBitReader(body, 0, len(body))
	out := make([]byte, 0, capHint(srclen))
	const eof = 272
	guard := 0
	for {
		guard++
		if guard > 4*srclen+1000 {
			return nil, false
		}
		sym := readSymbol(&br, m1)
		if sym == eof {
			break
		}
		if sym < 256 {
			out = append(out, byte(sym))
			if len(out) > srclen {
				return nil, false
			}
		} else {
			slot := sym - 256
			if slot > 15 {
				return nil, false
			}
			count := lenBase[slot] + br.getbits(lenBits[slot]) + 3
			dsym := readSymbol(&br, m2)
			dist := ((dsym << p.distbits) + br.getbits(p.distbits)) & ((1 << p.shift) - 1)
			if dist == 0 || dist > len(out) || len(out)+count > srclen {
				return nil, false
			}
			if dist >= count {
				start := len(out) - dist
				out = append(out, out[start:start+count]...)
			} else {
				for i := 0; i < count; i++ {
					out = append(out, out[len(out)-dist])
				}
			}
		}
	}
	if len(out) != srclen {
		return nil, false
	}
	return out, true
}

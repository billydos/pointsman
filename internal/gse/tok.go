package gse

import "encoding/binary"

// Токен-формат: окна 1–2 при уровнях 1–6 (режимы 0x11–0x16 / 0x21–0x26);
// docs/en/GSE_FORMAT_SPEC.md §5.2. TrainzUtil эти режимы не создаёт
// (всегда уровень 9); декодер поддерживает их по разборке декомпрессора
// 0x7150, валидировано пробами с Frida-подменой уровня.

// decodeTok распаковывает поток флаг-слов с 16-битными токенами:
// флаг 1 — матч-токен (dist в младших distbits битах, длина в старших,
// все единицы — длина следующим байтом, копируется len+3); флаг 0 и
// следующий флаг 0 — литерал; флаг 0 и следующий 1 — raw-прогон
// (байт n-3, затем n байт как есть). Матч занимает 1 флаг-бит,
// литерал и прогон — 2. Второе значение false — сбой декодирования.
func decodeTok(body []byte, srclen, distbits int) ([]byte, bool) {
	distmask := (1 << distbits) - 1
	lenmask := (1 << (16 - distbits)) - 1
	out := make([]byte, 0, capHint(srclen))
	si := 0
	guard := 0
	// word — текущее флаг-слово, bit — маска текущего слота. Сдвиг
	// маски за 2^31 обнуляет её и завершает слово — семантика uint32
	// C-оригинала, критичная на границе слова.
	word := 0
	bit := uint32(0)
	reload := func() bool {
		if si+4 > len(body) {
			return false
		}
		word = int(binary.LittleEndian.Uint32(body[si : si+4]))
		si += 4
		bit = 1
		return true
	}
	for si < len(body) {
		guard++
		if guard > 200000 {
			return nil, false
		}
		if !reload() {
			break
		}
		for bit != 0 {
			if si >= len(body) {
				break
			}
			if word&int(bit) == 0 {
				// селектор литерала/прогона — следующий флаг-бит
				bit <<= 1
				if bit == 0 && !reload() {
					return nil, false
				}
				if word&int(bit) == 0 {
					out = append(out, body[si])
					si++
				} else {
					if si >= len(body) {
						return nil, false
					}
					cnt := int(body[si]) + 3
					si++
					if si+cnt > len(body) {
						return nil, false
					}
					out = append(out, body[si:si+cnt]...)
					si += cnt
				}
			} else {
				if si+1 >= len(body) {
					return nil, false
				}
				tok := int(binary.LittleEndian.Uint16(body[si : si+2]))
				si += 2
				ln := (tok >> distbits) & lenmask
				if ln == lenmask {
					if si >= len(body) {
						return nil, false
					}
					ln = int(body[si])
					si++
				}
				dist := tok & distmask
				count := ln + 3
				if dist == 0 || dist > len(out) || len(out)+count > srclen {
					return nil, false
				}
				if dist >= count {
					start := len(out) - dist
					out = append(out, out[start:start+count]...)
				} else {
					for range count {
						out = append(out, out[len(out)-dist])
					}
				}
			}
			bit <<= 1
		}
	}
	if len(out) != srclen {
		return nil, false
	}
	return out, true
}

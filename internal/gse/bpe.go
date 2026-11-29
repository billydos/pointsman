// bpe.go — порт Jet::BPE::Decomp (KernelStandard_7c.dll @0x1000d960,
// build 61388).
// Формат блока: [таблица пар][WORD длина кодированного потока][поток].
// Таблица: токен<0x80 → (tok+1) записей {left:1б; right:1б если left!=index};
// токен>=0x80 → пропуск (tok-0x7f) записей (identity).

package gse

// decomp распаковывает цепочку BPE-блоков из data и возвращает накопленные
// декодированные байты. При обрыве данных внутри блока возвращает уже
// накопленное.
func decomp(data []byte) []byte {
	out := make([]byte, 0)
	pos := 0
	n := len(data)
	left := make([]byte, 256)
	// right не сбрасывается между блоками: читается только для записей,
	// перезаписанных таблицей текущего блока.
	right := make([]byte, 256)
	for pos < n {
		// left пересобирается в identity на каждом блоке; right — нет.
		for i := range 256 {
			left[i] = byte(i)
		}
		idx := 0
		for {
			if pos >= n {
				return out
			}
			tok := int(data[pos])
			pos++
			if tok < 0x80 {
				for w := 0; w <= tok; w++ {
					if idx > 0xFF {
						// переполнение таблицы внутри токена: битый блок
						return out
					}
					if pos >= n {
						return out
					}
					l := data[pos]
					pos++
					left[idx] = l
					if idx != int(l) {
						if pos >= n {
							// обрыв на правом байте пары: битый блок
							return out
						}
						r := data[pos]
						pos++
						right[idx] = r
					}
					idx++
				}
			} else {
				idx += tok - 0x7f
			}
			if idx > 0xFF {
				break
			}
		}
		if pos+2 > n {
			break
		}
		count := int(data[pos]) | int(data[pos+1])<<8
		pos += 2
		stack := make([]byte, 4096)
		sp := 0
		for {
			var b byte
			if sp == 0 {
				if count == 0 {
					break
				}
				if pos >= n {
					break
				}
				b = data[pos]
				pos++
				count--
			} else {
				sp--
				b = stack[sp]
			}
			l := left[b]
			if b == l {
				out = append(out, b)
			} else {
				stack[sp] = right[b]
				stack[sp+1] = l
				sp += 2
				// проверка роста после инкремента, с запасом sp+2:
				// следующая пара всегда помещается в стек.
				if sp+2 >= len(stack) {
					bigger := make([]byte, len(stack)*2)
					copy(bigger, stack)
					stack = bigger
				}
			}
		}
	}
	return out
}

package gse

// bitio.go — битовый читатель LSB-first, перенос 0x5990/0x6230 из
// Kernel_7c.dll. Курсор — пара (pos, bit): bit считает биты от младшего,
// переполнение байта продвигает pos.

// bitReader читает биты из data с позиции start; left — счётчик
// оставшихся байтов, логикой декодирования не читается.
type bitReader struct {
	data []byte
	pos  int
	bit  int
	left int
}

// newBitReader создаёт читатель над data с байтового смещения start;
// left задаёт счётчик оставшихся байтов (по умолчанию — хвост data).
func newBitReader(data []byte, start, left int) bitReader {
	return bitReader{data: data, pos: start, bit: 0, left: left}
}

// getbit возвращает очередной бит (LSB-first). При исчерпании данных
// возвращает 0, не двигая курсор: корректный поток до конца не доходит,
// отказ декодирования ловят инварианты и счётчик-ограничитель.
func (br *bitReader) getbit() int {
	if br.pos >= len(br.data) {
		return 0
	}
	b := int(br.data[br.pos])
	bit := (b >> br.bit) & 1
	br.bit++
	br.pos += br.bit >> 3
	br.left -= br.bit >> 3
	br.bit &= 7
	return bit
}

// getbits возвращает n младших по порядку битов (n ≤ 16); при n == 0 —
// 0. Слово читается из двух байт, второй — только если он есть.
func (br *bitReader) getbits(n int) int {
	if n == 0 {
		return 0
	}
	if br.pos >= len(br.data) {
		return 0
	}
	w := int(br.data[br.pos])
	if br.pos+1 < len(br.data) {
		w |= int(br.data[br.pos+1]) << 8
	}
	v := (w >> br.bit) & ((1 << n) - 1)
	br.bit += n
	br.pos += br.bit >> 3
	br.left -= br.bit >> 3
	br.bit &= 7
	return v
}

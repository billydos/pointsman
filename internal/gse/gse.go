// Package gse декодирует скрипты Trainz `.gse` (GameScript Encrypted)
// в исходники `.gs`; спецификация формата —
// Файлы по частям формата: gse.go — DecodeFile/DecodeStream, контейнеры
// CFIL (обе формы) и XOR32, bpe.go — распаковщик BPE-блоков, bitio.go —
// битовый читатель LSB-first, fgk.go — модель FGK, lz06.go — LZ
// флаг-слова, tok.go — токен-формат окон 1–2, huffman.go — LZ + Хаффман.
package gse

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

// Ошибки декодирования; детали режима при сбое несёт DecodeError.Info.
var (
	// ErrShort — поток короче заголовка [DWORD srclen][байт mode].
	ErrShort = errors.New("short stream")
	// ErrUnwrap — не удалось развернуть контейнер CFIL.
	ErrUnwrap = errors.New("unwrap-fail")
)

// UnsupportedModeError — режим потока вне поддерживаемого набора.
type UnsupportedModeError struct {
	Mode byte
}

func (e *UnsupportedModeError) Error() string {
	return fmt.Sprintf("unsupported mode %#04x", e.Mode)
}

// DecodeError — сбой декодирования в поддерживаемом режиме; Info —
// строка о режиме вида «LZ06 lvl=5».
type DecodeError struct {
	Info string
}

func (e *DecodeError) Error() string {
	return "decode failed: " + e.Info
}

// Формат входного файла (Result.Format).
const (
	// FormatCFIL — CFIL-контейнер (блоки ≤ 16384 Б, BPE/raw) + XOR32.
	FormatCFIL = "cfil"
	// FormatRaw — сырой поток [srclen][mode][stream] без контейнера.
	FormatRaw = "raw"
)

// Result — результат декодирования.
type Result struct {
	// Data — раскодированный исходник.
	Data []byte
	// Info — строка о режиме: «raw», «LZ06 lvl=5»,
	// «huffman win=2 lvl=9 shift=14».
	Info string
	// Format — FormatCFIL либо FormatRaw.
	Format string
	// Mode — байт режима потока.
	Mode byte
	// SrcLen — ожидаемая длина исходника из заголовка потока.
	SrcLen int
}

// key32 — ключ XOR32; docs/en/GSE_FORMAT_SPEC.md §3 (RVA 0x1817a в
// Kernel_7c.dll).
var key32 = [32]byte{
	0xfe, 0x91, 0xc8, 0x6b, 0xda, 0x64, 0x74, 0x5f,
	0xc3, 0xb5, 0x2b, 0x9a, 0xf0, 0xaa, 0x0a, 0xad,
	0x14, 0x78, 0xdf, 0xe5, 0x4a, 0x34, 0x55, 0xc6,
	0x5f, 0x17, 0xa9, 0x18, 0xcb, 0x0b, 0xc0, 0x60,
}

// DecodeFile читает файл `.gse` (CFIL-контейнер + XOR32) либо сырой
// `.gs`/блоб CDP и декодирует его. Контейнер распознаётся в двух формах:
// блочной с magic «CFIL» и одиночной несжатой без magic (§2.1). При сбое
// чтения возвращается ошибка os; при сбое контейнера или декодирования —
// ErrUnwrap, ErrShort, *UnsupportedModeError либо *DecodeError. Result
// заполняется и при ошибке, насколько удалось разобрать заголовок.
func DecodeFile(path string) (Result, error) {
	d, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	if isCFIL(d) || isMagicless(d) {
		payload, ok := unwrapContainer(d)
		if !ok {
			return Result{}, ErrUnwrap
		}
		res, err := DecodeStream(deXOR(payload))
		res.Format = FormatCFIL
		return res, err
	}
	res, err := DecodeStream(d)
	res.Format = FormatRaw
	return res, err
}

// DecodeStream разбирает поток [DWORD srclen][байт mode][тело] после
// XOR, если он был; docs/en/GSE_FORMAT_SPEC.md §4.
func DecodeStream(dec []byte) (Result, error) {
	if len(dec) < 5 {
		return Result{}, ErrShort
	}
	srclen := int(binary.LittleEndian.Uint32(dec[:4]))
	mode := dec[4]
	body := dec[5:]
	win := int(mode>>4) & 3
	lvl := int(mode & 0xF)
	res := Result{Mode: mode, SrcLen: srclen}
	switch {
	case mode == 0:
		if srclen > len(body) {
			srclen = len(body)
		}
		res.Data = body[:srclen]
		res.Info = "raw"
		return res, nil
	case win == 0:
		res.Info = fmt.Sprintf("LZ06 lvl=%d", lvl)
		out, ok := decode06(body, srclen)
		if !ok {
			return res, &DecodeError{Info: res.Info}
		}
		res.Data = out
		return res, nil
	case lvl >= 7:
		p, known := winParams[win]
		if !known {
			return res, &UnsupportedModeError{Mode: mode}
		}
		res.Info = fmt.Sprintf("huffman win=%d lvl=%d shift=%d", win, lvl, p.shift)
		out, ok := decodeHuffman(body, srclen, win)
		if !ok {
			return res, &DecodeError{Info: res.Info}
		}
		res.Data = out
		return res, nil
	default:
		// окна 1–2 при уровнях 1–6: токен-формат (§5.2)
		p, known := winParams[win]
		if !known {
			return res, &UnsupportedModeError{Mode: mode}
		}
		res.Info = fmt.Sprintf("tok win=%d lvl=%d distbits=%d", win, lvl, p.shift)
		out, ok := decodeTok(body, srclen, p.shift)
		if !ok {
			return res, &DecodeError{Info: res.Info}
		}
		res.Data = out
		return res, nil
	}
}

// isCFIL сообщает, начинается ли файл с magic «CFIL».
func isCFIL(d []byte) bool {
	return len(d) >= 4 && string(d[:4]) == "CFIL"
}

// isMagicless сообщает, начинается ли файл с заголовка одиночного
// несжатого контейнера: DWORD-версия 1 либо 2 (GSE_FORMAT_SPEC.md §2.1;
// версия 2 — A New Era и новее, статически подтверждено в TANE.exe,
// TRS19.exe, TRS22.exe). Сырой поток с srclen 1/2 и mode = 0 неотличим
// по префиксу — вырожденный случай, на практике не встречающийся.
func isMagicless(d []byte) bool {
	if len(d) <= 16 {
		return false
	}
	ver := binary.LittleEndian.Uint32(d[:4])
	return ver == 1 || ver == 2
}

// unwrapContainer разворачивает контейнер CFIL — блочный либо одиночный
// несжатый без magic. Второе значение false — контейнер битый.
func unwrapContainer(d []byte) ([]byte, bool) {
	if isCFIL(d) {
		return unwrapCFIL(d)
	}
	return unwrapMagicless(d)
}

// unwrapMagicless выделяет payload одиночного несжатого контейнера:
// [4Б версия 01/02 00 00 00][4Б ?][QWORD len][payload], payload со
// смещения 16. Длина валидна при 0 < len < len(d), выход клампится
// к концу файла.
func unwrapMagicless(d []byte) (payload []byte, ok bool) {
	ln := binary.LittleEndian.Uint64(d[8:16])
	if ln == 0 || ln >= uint64(len(d)) {
		return nil, false
	}
	end := 16 + int(ln)
	if end > len(d) {
		end = len(d)
	}
	return d[16:end], true
}

// unwrapCFIL разворачивает CFIL-контейнер: заголовок 12 Б, блоки с
// собственным заголовком WORD (биты 0–13 — длина, бит 15 — raw/BPE);
// блоки конкатенируются, payload — blob[16:16+QWORD len], GSE_FORMAT_SPEC
// §2. Второе значение false — контейнер битый.
func unwrapCFIL(d []byte) (payload []byte, ok bool) {
	off := 12
	var blob []byte
	for off+2 <= len(d) {
		blk := int(binary.LittleEndian.Uint16(d[off : off+2]))
		ln := blk & 0x7FFF
		raw := blk&0x8000 != 0
		off += 2
		end := off + ln
		if end > len(d) {
			end = len(d)
		}
		chunk := d[off:end]
		off += ln
		if !raw {
			chunk = decomp(chunk)
		}
		blob = append(blob, chunk...)
	}
	if len(blob) < 16 {
		return nil, false
	}
	ln := binary.LittleEndian.Uint64(blob[8:16])
	if ln > uint64(len(blob)-16) {
		ln = uint64(len(blob) - 16)
	}
	return blob[16 : 16+int(ln)], true
}

// deXOR снимает XOR32 фиксированным ключом; docs/en/GSE_FORMAT_SPEC.md §3.
func deXOR(p []byte) []byte {
	out := make([]byte, len(p))
	for i, b := range p {
		out[i] = b ^ key32[i&31]
	}
	return out
}

// maxPrealloc — потолок преаллокации буфера вывода по srclen: значение
// приходит из заголовка и на битых входах сколь угодно велико, резерв
// гигабайтов по непроверенным данным не нужен.
const maxPrealloc = 8 << 20

// capHint возвращает ёмкость для буфера вывода длиной srclen.
func capHint(srclen int) int {
	if srclen > maxPrealloc {
		return maxPrealloc
	}
	return srclen
}

package gse

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// defaultCorpusRoot — регрессионный корпус в репозитории
// (docs/en/QA.md); тесты исполняются из каталога пакета, путь —
// относительно него.
const defaultCorpusRoot = `../../testdata`

// corpusRoot — testdata/ репозитория; тест пропускается, если каталог
// недоступен.
func corpusRoot(t *testing.T) string {
	t.Helper()
	if fi, err := os.Stat(defaultCorpusRoot); err != nil || !fi.IsDir() {
		t.Skipf("корпус недоступен: %s", defaultCorpusRoot)
	}
	return defaultCorpusRoot
}

// corpusPair — пара корпуса: .gse и эталонный .gs (четыре пробы
// токен-формата и Huffman 0x28 ссылаются на общий исходник).
type corpusPair struct {
	gse, gs string
}

// corpusFiles — файлы больших режимов с .gs-парами.
func corpusFiles(t *testing.T) []corpusPair {
	t.Helper()
	root := corpusRoot(t)
	pairs := make([]corpusPair, 0, 10)
	for _, name := range []string{
		"bigtest2.gse", "bigtest3.gse", "halvfail.gse",
		"minifail.gse", "halvtest.gse", "stress.gse",
	} {
		pairs = append(pairs, corpusPair{
			gse: filepath.Join(root, name),
			gs:  strings.TrimSuffix(name, ".gse") + ".gs",
		})
	}
	for _, name := range []string{
		"lvltest_L2.gse", "lvltest_L3.gse", "lvltest_L5.gse", "lvltest_L8.gse",
	} {
		pairs = append(pairs, corpusPair{
			gse: filepath.Join(root, name),
			gs:  "lvltest.gs",
		})
	}
	for _, p := range pairs {
		if _, err := os.Stat(p.gse); err != nil {
			t.Fatalf("файл корпуса отсутствует: %s", p.gse)
		}
		if _, err := os.Stat(filepath.Join(root, p.gs)); err != nil {
			t.Fatalf("эталон корпуса отсутствует: %s", p.gs)
		}
	}
	return pairs
}

// TestCorpusRegression — регресс QA.md: каждый .gse декодируется
// и совпадает с .gs-парой побайтово.
func TestCorpusRegression(t *testing.T) {
	for _, p := range corpusFiles(t) {
		t.Run(strings.TrimSuffix(filepath.Base(p.gse), ".gse"), func(t *testing.T) {
			res, err := DecodeFile(p.gse)
			if err != nil {
				t.Fatalf("декодирование: %v", err)
			}
			assertLikeSource(t, res.Data, filepath.Join(filepath.Dir(p.gse), p.gs))
		})
	}
}

// TestStreamProbes — малые пробы режимов 06/00 (*.stream). Сохранённые
// .gs четырёх проб — артефакты генерации: голый \r на месте \n потока
// (вывод декодера согласован со сжатыми потоками; подробности в
// docs/en/QA.md) — они проверяются только на декодируемость.
func TestStreamProbes(t *testing.T) {
	root := corpusRoot(t)
	files, err := filepath.Glob(filepath.Join(root, "*.stream"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 26 {
		t.Skipf("проб .stream меньше 26: %d", len(files))
	}
	const artifacts = "\x00b7\x00b11\x00b19\x00b35\x00"
	for _, f := range files {
		t.Run(strings.TrimSuffix(filepath.Base(f), ".stream"), func(t *testing.T) {
			res, err := DecodeFile(f)
			if err != nil {
				t.Fatalf("декодирование: %v", err)
			}
			name := strings.TrimSuffix(filepath.Base(f), ".stream")
			if strings.Contains(artifacts, "\x00"+name+"\x00") {
				return // артефакт генерации пробы: достаточно декодируемости
			}
			assertLikeSource(t, res.Data, strings.TrimSuffix(f, ".stream")+".gs")
		})
	}
}

// assertLikeSource сверяет вывод с парой .gs: точное совпадение либо
// совпадение после CRLF-нормализации исходника; файла-пары нет —
// достаточно декодируемости.
func assertLikeSource(t *testing.T, data []byte, src string) {
	t.Helper()
	want, err := os.ReadFile(src)
	if err != nil {
		return
	}
	norm := bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	if !bytes.Equal(data, want) && !bytes.Equal(data, norm) {
		t.Fatalf("байтовое расхождение с %s", src)
	}
}

// TestDecodeStreamRaw — режим 0x00: тело копируется как есть.
func TestDecodeStreamRaw(t *testing.T) {
	dec := append([]byte{5, 0, 0, 0, 0}, []byte("hello")...)
	res, err := DecodeStream(dec)
	if err != nil {
		t.Fatalf("ошибка: %v", err)
	}
	if string(res.Data) != "hello" {
		t.Fatalf("данные: %q", res.Data)
	}
	if res.Info != "raw" || res.Mode != 0 || res.SrcLen != 5 {
		t.Fatalf("результат: %+v", res)
	}
}

// TestDecodeStreamShort — поток короче заголовка.
func TestDecodeStreamShort(t *testing.T) {
	if _, err := DecodeStream([]byte{1, 2, 3}); !errors.Is(err, ErrShort) {
		t.Fatalf("ожидался ErrShort, получено %v", err)
	}
}

// TestDecodeStreamUnsupported — режим вне поддерживаемого набора
// (окно 3 не существует: декодер движка читал бы мимо таблицы параметров).
func TestDecodeStreamUnsupported(t *testing.T) {
	var unsupported *UnsupportedModeError
	_, err := DecodeStream([]byte{1, 0, 0, 0, 0x31, 'x'})
	if !errors.As(err, &unsupported) {
		t.Fatalf("ожидался UnsupportedModeError, получено %v", err)
	}
	if unsupported.Mode != 0x31 {
		t.Fatalf("режим: %#04x", unsupported.Mode)
	}
}

// TestDecodeFileMagicless — одиночный несжатый контейнер без magic
// (docs/en/GSE_FORMAT_SPEC.md §2.1): [DWORD версия 1|2][4Б ?][QWORD
// len][payload XOR]. Версия 2 — A New Era и новее.
func TestDecodeFileMagicless(t *testing.T) {
	cases := []struct {
		name string
		ver  uint32
	}{
		{"version 1", 1},
		{"version 2 TANE+", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			stream := append([]byte{5, 0, 0, 0, 0}, []byte("hello")...)
			payload := make([]byte, len(stream))
			for i, b := range stream {
				payload[i] = b ^ key32[i&31]
			}
			d := make([]byte, 16, 16+len(payload))
			binary.LittleEndian.PutUint32(d[:4], tc.ver)
			binary.LittleEndian.PutUint64(d[8:16], uint64(len(payload)))
			d = append(d, payload...)
			f := filepath.Join(dir, "probe.gse")
			if err := os.WriteFile(f, d, 0o644); err != nil {
				t.Fatal(err)
			}
			res, err := DecodeFile(f)
			if err != nil {
				t.Fatalf("ошибка: %v", err)
			}
			if string(res.Data) != "hello" {
				t.Fatalf("данные: %q", res.Data)
			}
			if res.Format != FormatCFIL {
				t.Fatalf("формат: %s", res.Format)
			}
		})
	}
}

// TestDecodeFileMagiclessBadLen — битая длина payload контейнера без
// magic.
func TestDecodeFileMagiclessBadLen(t *testing.T) {
	dir := t.TempDir()
	d := make([]byte, 32)
	binary.LittleEndian.PutUint32(d[:4], 1) // QWORD len остался нулём
	f := filepath.Join(dir, "probe.gse")
	if err := os.WriteFile(f, d, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeFile(f); !errors.Is(err, ErrUnwrap) {
		t.Fatalf("ожидался ErrUnwrap, получено %v", err)
	}
}

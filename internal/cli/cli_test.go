package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// rawStream — сырой поток режима 0x00 с телом body.
func rawStream(body string) []byte {
	dec := make([]byte, 5+len(body))
	dec[0] = byte(len(body))
	dec[1] = byte(len(body) >> 8)
	dec[2] = byte(len(body) >> 16)
	dec[3] = byte(len(body) >> 24)
	dec[4] = 0
	copy(dec[5:], body)
	return dec
}

// TestDecodeRaw — запись результата в файл, статус в stderr, пустой
// stdout.
func TestDecodeRaw(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "probe.gse")
	if err := os.WriteFile(in, rawStream("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"decode", in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout не пуст: %q", stdout.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "probe.gs"))
	if err != nil {
		t.Fatalf("результат не записан: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("содержимое: %q", data)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("OK [raw]: 5 B →")) {
		t.Fatalf("статус: %q", stderr.String())
	}
}

// TestDecodeRefusesOverwrite — существующий результат без -f не
// перезаписывается; с -f — перезаписывается.
func TestDecodeRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.gse")
	out := filepath.Join(dir, "a.gs")
	if err := os.WriteFile(in, rawStream("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"decode", in}, &stdout, &stderr); code != exitFail {
		t.Fatalf("код %d", code)
	}
	data, _ := os.ReadFile(out)
	if string(data) != "old" {
		t.Fatalf("результат перезаписан: %q", data)
	}
	stderr.Reset()
	if code := Run([]string{"decode", "-f", in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	data, _ = os.ReadFile(out)
	if string(data) != "x" {
		t.Fatalf("после -f: %q", data)
	}
}

// TestBatch — каталог с двумя .gse: оба декодируются, сводка в stderr.
func TestBatch(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.gse", "two.gse"} {
		if err := os.WriteFile(filepath.Join(src, name), rawStream("body-"+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "skip.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"batch", src}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	for _, name := range []string{"one.gs", "two.gs"} {
		data, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatalf("%s не записан: %v", name, err)
		}
		if want := "body-" + name[:len(name)-3] + ".gse"; string(data) != want {
			t.Fatalf("%s: %q, want %q", name, data, want)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "skip.txt")); err != nil {
		t.Fatalf("посторонний файл затронут: %v", err)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("decoded 2, failed 0, skipped 0")) {
		t.Fatalf("сводка: %q", stderr.String())
	}
}

// TestBatchOutDir — каталог результатов создаётся при необходимости.
func TestBatchOutDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "one.gse"), rawStream("body"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out", "deep")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"batch", "-o", out, src}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(out, "one.gs"))
	if err != nil {
		t.Fatalf("результат не записан: %v", err)
	}
	if string(data) != "body" {
		t.Fatalf("содержимое: %q", data)
	}
}

// TestInfoRaw — формат, режим и результат в stdout.
func TestInfoRaw(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "p.gse")
	if err := os.WriteFile(in, rawStream("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"info", in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	for _, want := range []string{"mode:\traw", "result:\tOK, 5 B", "source length:\t5"} {
		if !bytes.Contains(stdout.Bytes(), []byte(want)) {
			t.Fatalf("stdout без %q: %q", want, stdout.String())
		}
	}
}

// TestLangRu — язык статусной строки через флаг -lang.
func TestLangRu(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "b.gse")
	if err := os.WriteFile(in, rawStream("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"-lang", "ru", "decode", in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	if !bytes.Contains(stderr.Bytes(), []byte("OK [raw]: 1 Б →")) {
		t.Fatalf("stderr: %q", stderr.String())
	}
}

// TestUnknownCommand — код 2 и сообщение об ошибке.
func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"bogus"}, &stdout, &stderr); code != exitUsage {
		t.Fatalf("код %d", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("unknown command bogus")) {
		t.Fatalf("stderr: %q", stderr.String())
	}
}

// TestDecodeFlagsAfterPositional — флаги команды допускаются после
// позиционного аргумента.
func TestDecodeFlagsAfterPositional(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.gse")
	out := filepath.Join(dir, "a.gs")
	if err := os.WriteFile(in, rawStream("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"decode", in, "-f"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	data, _ := os.ReadFile(out)
	if string(data) != "new" {
		t.Fatalf("результат: %q", data)
	}
}

// TestFlagErrors — локализованные ошибки разбора флагов команды.
func TestFlagErrors(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.gse")
	if err := os.WriteFile(in, rawStream("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"флаг без значения", []string{"decode", "-o"}, "flag -o requires a value"},
		{"неизвестный флаг", []string{"decode", "-x", "a"}, "unknown flag -x"},
		{"значение у булева", []string{"decode", "-f=x", "a"}, "boolean flag -f does not take a value"},
		{"глобальный флаг после команды", []string{"decode", "-lang", "ru", "a"}, "unknown flag -lang"},
		{"лишний аргумент", []string{"decode", "a", "b"}, "unexpected argument b"},
		{"терминатор и второй --", []string{"decode", "a", "--", "--"}, "unexpected argument --"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(tc.args, &stdout, &stderr); code != exitUsage {
				t.Fatalf("код %d, stderr: %s", code, stderr.String())
			}
			if !bytes.Contains(stderr.Bytes(), []byte(tc.want)) {
				t.Fatalf("stderr: %q", stderr.String())
			}
		})
	}
}

// TestDecodeOutDir — существующий каталог в -o: результат пишется внутрь
// с именем по умолчанию.
func TestDecodeOutDir(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "probe.gse")
	if err := os.WriteFile(in, rawStream("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"decode", "-o", dir, in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "probe.gs"))
	if err != nil {
		t.Fatalf("результат не записан: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("содержимое: %q", data)
	}
}

// TestEnvLangOverriddenByFlag — сломанная переменная POINTSMAN_LANG
// лечится явным флагом -lang.
func TestEnvLangOverriddenByFlag(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.gse")
	if err := os.WriteFile(in, rawStream("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POINTSMAN_LANG", "xx")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"-lang", "en", "info", in}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d, stderr: %s", code, stderr.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("file:")) {
		t.Fatalf("stdout: %q", stdout.String())
	}
	// без флага сломанное окружение — ошибка использования
	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"info", in}, &stdout, &stderr); code != exitUsage {
		t.Fatalf("код %d", code)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("unknown language xx")) {
		t.Fatalf("stderr: %q", stderr.String())
	}
}

// TestHelpScreens — общий экран и экран команды пишутся в stdout.
func TestHelpScreens(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"help"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d", code)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("decode <input> [-o output] [-f]")) {
		t.Fatalf("общая справка: %q", stdout.String())
	}
	stdout.Reset()
	if code := Run([]string{"help", "decode"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("код %d", code)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("usage: pointsman decode <input>")) {
		t.Fatalf("справка decode: %q", stdout.String())
	}
}

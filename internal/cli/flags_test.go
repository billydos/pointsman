package cli

import "testing"

// testDefs — спецификации для тестов: o со значением, f булев.
var testDefs = []flagDef{{name: "o", value: true}, {name: "f"}}

// TestParseArgs — разбор GNU-стиля: значение отдельным аргументом и
// через «=», флаги вперемешку с позиционными, «--», дефис и пустой
// аргумент как позиционные.
func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		name      string
		args      []string
		wantFlags map[string]string
		wantBools []string
		wantPos   []string
	}{
		{
			name:      "флаги до позиционного",
			args:      []string{"-o", "out", "in"},
			wantFlags: map[string]string{"o": "out"},
			wantPos:   []string{"in"},
		},
		{
			name:      "флаги после позиционного",
			args:      []string{"in", "-f", "-o", "out"},
			wantFlags: map[string]string{"o": "out"},
			wantBools: []string{"f"},
			wantPos:   []string{"in"},
		},
		{
			name:      "значение через равно перезаписывает",
			args:      []string{"-o=out", "--o=out2"},
			wantFlags: map[string]string{"o": "out2"},
		},
		{
			name:      "длинная запись булева",
			args:      []string{"--f"},
			wantBools: []string{"f"},
		},
		{
			name:    "терминатор -- поглощает дальнейшие флаги",
			args:    []string{"in", "--", "-f", "-o"},
			wantPos: []string{"in", "-f", "-o"},
		},
		{
			name:    "второй -- после терминатора — позиционный",
			args:    []string{"in", "--", "--", "-f"},
			wantPos: []string{"in", "--", "-f"},
		},
		{
			name:    "дефис и пустой аргумент — позиционные",
			args:    []string{"-", "", "x"},
			wantPos: []string{"-", "", "x"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags, pos, ferr := parseArgs(tc.args, testDefs, false)
			if ferr != nil {
				t.Fatalf("ошибка: %v", ferr)
			}
			for k, v := range tc.wantFlags {
				if got, ok := flags.value(k); !ok || got != v {
					t.Errorf("флаг %s: %q %v, want %q", k, got, ok, v)
				}
			}
			for _, b := range tc.wantBools {
				if !flags.bool(b) {
					t.Errorf("булев %s не установлен", b)
				}
			}
			if len(pos) != len(tc.wantPos) {
				t.Fatalf("позиционные: %v, want %v", pos, tc.wantPos)
			}
			for i := range pos {
				if pos[i] != tc.wantPos[i] {
					t.Fatalf("позиционные: %v, want %v", pos, tc.wantPos)
				}
			}
		})
	}
}

// TestParseArgsStopAtPositional — префиксный режим глобальных флагов:
// разбор останавливается на первом позиционном аргументе (имени
// команды), флаги команды не съедаются.
func TestParseArgsStopAtPositional(t *testing.T) {
	defs := []flagDef{{name: "lang", value: true}}
	flags, pos, ferr := parseArgs([]string{"-lang", "ru", "decode", "file", "-f"}, defs, true)
	if ferr != nil {
		t.Fatalf("ошибка: %v", ferr)
	}
	if v, ok := flags.value("lang"); !ok || v != "ru" {
		t.Fatalf("lang: %q %v", v, ok)
	}
	want := []string{"decode", "file", "-f"}
	if len(pos) != len(want) {
		t.Fatalf("позиционные: %v, want %v", pos, want)
	}
	for i := range want {
		if pos[i] != want[i] {
			t.Fatalf("позиционные: %v, want %v", pos, want)
		}
	}
}

// TestParseArgsErrors — типизированные ошибки разбора.
func TestParseArgsErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"неизвестный флаг", []string{"-x"}, "unknown flag -x"},
		{"неизвестный длинный", []string{"--bogus=1"}, "unknown flag --bogus"},
		{"флаг без значения", []string{"-o"}, "flag -o requires a value"},
		{"значение похоже на флаг", []string{"-o", "-f"}, "flag -o requires a value"},
		{"значение у булева", []string{"-f=x"}, "boolean flag -f does not take a value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, ferr := parseArgs(tc.args, testDefs, false)
			if ferr == nil {
				t.Fatal("ожидалась ошибка")
			}
			if ferr.Error() != tc.want {
				t.Fatalf("ошибка: %q, want %q", ferr.Error(), tc.want)
			}
		})
	}
}

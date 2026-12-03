<div align="center">

[![CI](https://github.com/billydos/pointsman/actions/workflows/ci.yml/badge.svg)](https://github.com/billydos/pointsman/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/billydos/pointsman)](https://github.com/billydos/pointsman/releases/latest)

[English](README.md) | [Deutsch](README.de.md) | Русский

</div>

# Pointsman

Офлайн-декодер скриптов Trainz `.gse` (GameScript Encrypted) в исходники
`.gs`. Поддерживаемые игры: TRS2006 … TS12 SP1 (trainz-build 2.5–3.7),
а также новые игры, которые пишут одиночные контейнеры с версией 2:
Trainz: A New Era (3.9–4.5), TRS19 (4.6–5.0) и TRS22 / Trainz Plus
(5.1+). Установка Trainz не нужна: декодер работает полностью офлайн.

Название переводится как «стрелочник»: декодер адаптивного Хаффмана ходит по
бинарному дереву, переводя стрелку каждым битом, а после каждого символа
дерево само переставляет узлы.

## Режимы сжатия

| режим | поток | поддержка |
|---|---|---|
| `0x00` | без сжатия | 100% |
| `0x01`–`0x06` | LZ с флаг-словами (окно 0) | 100% |
| `0x11`–`0x16`, `0x21`–`0x26` | токены 16-бит dist/len (окна 1–2, уровни 1–6) | 100% |
| `0x18`/`0x19`, `0x28`/`0x29` | LZ + адаптивный FGK-Хаффман (окна 1–2, уровни 7–9) | 100% |

Принимаются обе формы хранения: `.gse` (CFIL-контейнер с блоками либо
одиночный контейнер с версией 1 или 2, плюс XOR32) и сырой `.gs`/блоб
CDP (`[srclen][mode][stream]`, автоопределение).

## Краткая схема формата

```mermaid
flowchart LR
    A[".gse"] --> B["CFIL или одиночный контейнер<br/>версия · QWORD len · payload"]
    B --> D["XOR32<br/>фиксированным ключом"]
    D --> E["srclen · mode · поток"]
    E --> F{"mode"}
    F -->|"06"| G["LZ флаг-слова"]
    F -->|"19/29"| H["LZ + FGK adaptive Huffman<br/>2 модели, LSB-first биты"]
    F -->|"00"| I["без распаковки"]
    G --> J[".gs"]
    H --> J
    I --> J
```

Поднятие версии касается только контейнера: Trainz: A New Era и новее
пишут версию 2, а KEY32, режимы и таблицы длин не меняются (§2.1 спеки).

Детали — в [docs/ru/GSE_FORMAT_SPEC.md](docs/ru/GSE_FORMAT_SPEC.md).

## Сборка

Go 1.26+, только стандартная библиотека:

```
go build -o bin\pointsman.exe .\cmd\pointsman    # Windows
go build -o bin/pointsman ./cmd/pointsman        # Linux / macOS
```

## Использование

```
pointsman [-lang en|ru|de] <команда> [аргументы]
```

Примеры:

```console
$ pointsman decode probe.gse
OK [huffman win=2 lvl=9 shift=14]: 48216 Б → probe.gs

$ # точное имя результата; -f перезаписывает существующий файл
$ pointsman decode probe.gse -o out/probe.gs -f

$ # все .gse каталога, рекурсивно
$ pointsman batch C:\games\trainz\scripts -o decoded

$ pointsman info probe.gse
файл:           probe.gse
формат:         контейнер CFIL + XOR32
режим:          huffman win=2 lvl=9 shift=14
длина исходника: 48216
результат:      OK, 48216 Б

$ # язык сообщений: en, ru, de
$ pointsman -lang de info probe.gse
```

Контракт:

- декодированный текст пишется в файл: по умолчанию имя входа с суффиксом
  `.gs` (`foo.gse` → `foo.gs`); `-o` задаёт точное имя или каталог;
  существующий результат не перезаписывается без `-f`;
- флаги команды допускаются до и после позиционных аргументов; `--`
  завершает флаги; глобальный `-lang` стоит до имени команды;
- статус (`OK [режим]: N Б → путь`, сводки batch, `FAIL: причина`) —
  в stderr; stdout чист, кроме текстовых выводов `info`, `version`
  и `help`;
- коды возврата: 0 — успех, 1 — сбой декодирования, 2 — ошибка
  использования;
- язык сообщений: en по умолчанию, `-lang` либо переменная окружения
  `POINTSMAN_LANG`.

Полная справка: `pointsman help`; по команде: `pointsman help decode`.

## Верификация

Декодер сверен с корпусом (см. [docs/ru/QA.md](docs/ru/QA.md)):
побайтовое совпадение с .gs-исходниками синтетических файлов, покрытие
всех семейств режимов (`0x00`, `0x0x`, `0x1x`, `0x2x`) и обеих форм
контейнера (CFIL и одиночный, версии 1 и 2), нагрузочные прогоны — без
сбоев. Регрессия запускается
`go test ./...` — корпус хранится в репозитории.

Формат получен обратной разработкой `Kernel_7c.dll`; полная спецификация —
[docs/ru/GSE_FORMAT_SPEC.md](docs/ru/GSE_FORMAT_SPEC.md).

## Структура репозитория

| путь | содержимое |
|---|---|
| `cmd/pointsman/` | точка входа CLI |
| `internal/cli/` | команды: decode, batch, info, version, help |
| `internal/i18n/` | сообщения: en (канонический), ru, de |
| `internal/gse/` | декодер: контейнеры CFIL и одиночные, XOR32, LZ-06, FGK-Хаффман |
| `testdata/` | регрессионный корпус: синтетика и пробы режимов |
| `docs/` | спецификация формата, QA, FAQ, обзор |

| документ | содержимое |
|---|---|
| [docs/ru/GSE_FORMAT_SPEC.md](docs/ru/GSE_FORMAT_SPEC.md) | полная спецификация формата |
| [docs/ru/QA.md](docs/ru/QA.md) | регрессионный корпус, проверка, генерация тестовых пар, правила окружения |
| [docs/ru/FAQ.md](docs/ru/FAQ.md) | заметки обратной разработки |

## Лицензия

Распространяется по лицензии MIT — см. [LICENSE](LICENSE).

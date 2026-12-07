# cliout

[English](README.en.md) | **Русский**

[![Go Reference](https://pkg.go.dev/badge/github.com/Windemiatrix/go-libs/cliout.svg)](https://pkg.go.dev/github.com/Windemiatrix/go-libs/cliout)

Библиотека на Go, которая пишет результат команды текстом, таблицей, JSON или YAML. Она подойдёт программе с флагом `--output`: формат выбирает пользователь, а результат вы описываете один раз.

## Подключение

Выполните `go get github.com/Windemiatrix/go-libs/cliout@latest`. Нужен Go 1.26 или новее.

## Вывод результата

Опишите результат структурой с тегами `json` и `yaml`. Добавьте метод `Document() cliout.Document`: он раскладывает результат для человека. Тип с этим методом реализует интерфейс `cliout.Tabler` — `interface { Document() cliout.Document }`. `Write` выведет результат в нужном формате.

```go
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Windemiatrix/go-libs/cliout"
)

type problem struct {
	Key  string `json:"key" yaml:"key"`
	Line int    `json:"line" yaml:"line"`
	Text string `json:"text" yaml:"text"`
}

type report struct {
	File     string    `json:"file" yaml:"file"`
	Status   string    `json:"status" yaml:"status"`
	Problems []problem `json:"problems" yaml:"problems"`
}

func (r report) Document() cliout.Document {
	rows := make([][]string, 0, len(r.Problems))
	for _, p := range r.Problems {
		rows = append(rows, []string{p.Key, strconv.Itoa(p.Line), p.Text})
	}
	return cliout.Document{
		Title: "Config check",
		Fields: []cliout.Field{
			{Key: "File", Value: r.File},
			{Key: "Status", Value: r.Status},
		},
		Tables: []cliout.Table{{
			Title:   "Problems",
			Columns: []string{"Key", "Line", "Problem"},
			Rows:    rows,
		}},
	}
}

func main() {
	r := report{
		File:   "config.yaml",
		Status: "2 errors & 0 warnings",
		Problems: []problem{
			{Key: "sync.deletes", Line: 12, Text: "must be true or false"},
			{Key: "lang", Line: 3, Text: "unknown language"},
		},
	}
	if err := cliout.Write(os.Stdout, cliout.FormatTable, r); err != nil {
		fmt.Println(err)
	}
}
```

Вывод:

```
Config check
File: config.yaml
Status: 2 errors & 0 warnings

Problems
Key           Line  Problem
sync.deletes  12    must be true or false
lang          3     unknown language
```

Тот же `r` в других форматах. `cliout.FormatJSON` пишет его по тегам `json` и не экранирует `&`, `<` и `>`. Полный вывод `json` — в [example_formats_test.go](example_formats_test.go). Каждая строка вывода, включая последнюю, заканчивается переводом строки. Вывод `cliout.FormatText` и `cliout.FormatYAML` по порядку:

```text
Config check
File: config.yaml
Status: 2 errors & 0 warnings

Problems
Key: sync.deletes
Line: 12
Problem: must be true or false

Key: lang
Line: 3
Problem: unknown language
```

```yaml
file: config.yaml
status: 2 errors & 0 warnings
problems:
  - key: sync.deletes
    line: 12
    text: must be true or false
  - key: lang
    line: 3
    text: unknown language
```

Имя формата из флага разберите так. Имя должно совпасть точно, строчными буквами. Неизвестное имя даёт ошибку, которую узнаёт `errors.Is(err, cliout.ErrUnknownFormat)`. Списка имён в API нет: для справки флага перечислите их сами. Ниже фрагмент кода: добавьте импорты `errors` и `fmt`.

```go
f, err := cliout.ParseFormat("table")
fmt.Println(f, err)

_, err = cliout.ParseFormat("xml")
fmt.Println(errors.Is(err, cliout.ErrUnknownFormat))
fmt.Println(err)
```

Вывод:

```
table <nil>
true
cliout: unknown format "xml"
```

## Форматы

| Формат | Константа | Что пишет | Нужен `Document()` |
|---|---|---|---|
| `text` | `cliout.FormatText` | Заголовок, строки `Ключ: Значение`, строки таблиц по ячейкам | да |
| `table` | `cliout.FormatTable` | То же, но таблицы выровнены по колонкам | да |
| `json` | `cliout.FormatJSON` | Значение по тегам `json`, с отступом 2 пробела | нет |
| `yaml` | `cliout.FormatYAML` | Значение по тегам `yaml`, с отступом 2 пробела | нет |

Для `text` и `table` значение должно реализовать `Tabler`, иначе `Write` вернёт `ErrNotTabler`. Обязательных полей в `Document`, `Field` и `Table` нет; пустой `Title` не выводится. `Value` и ячейки таблицы — строки, числа переводите сами. В каждой строке `Rows` столько ячеек, сколько в `Columns`, иначе `Write` вернёт ошибку. `Write` принимает значение и указатель; если `Document()` объявлен у `*T`, передавайте указатель. Нулевой `Format` не считается форматом.

`Write` вызывает `w.Write` один раз. При ошибке он не пишет ничего, поэтому в stdout не попадает половина документа.

## Экранирование

В `text` и `table` библиотека заменяет опасные символы на `\uXXXX` со строчными цифрами. Это касается всех строк `Document`: заголовков, ключей, значений, колонок и ячеек. Так значение из ненадёжного источника не сдвинет курсор, не сменит цвет, не разорвёт и не переставит строку. Заменяются:

- управляющие символы C0, DEL и C1, включая ESC, перевод строки и табуляцию;
- символы направления письма U+061C, U+200E, U+200F, U+202A–U+202E и U+2066–U+2069;
- разделители строк U+2028 и U+2029.

Неверный UTF-8 превращается в U+FFFD. Остальные символы, включая эмодзи и кириллицу, остаются как есть. JSON и YAML пишут значения как есть, а программа, которая показывает их человеку, экранирует сама.

## Чего нет

Библиотека не знает о терминале. Цвет, прогресс, перевод текстов и выбор формата остаются за вашей программой.

## Версии

Версии выходят с тегами `cliout/vX.Y.Z`. До `v1.0.0` API может меняться. Несовместимыми считаются:

- удаление или переименование экспортированного имени;
- смена сигнатуры;
- новый метод в `Tabler` или новое поле в `Field`;
- другие байты `json` и `yaml` при тех же тегах.

Совместимыми считаются изменение раскладки `text` и `table` и расширение набора экранирования. Они попадают в заметки к выпуску.

## Лицензия

[MIT](LICENSE).

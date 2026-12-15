# Глава 22. Работа с XML и JSON

Go — язык, который часто выбирают для сетевых сервисов. Многие сетевые сервисы обмениваются данными в формате XML и JSON. Если вы работаете на Go, то вам наверняка придется писать код по разбору XML, либо JSON. Эти форматы используются, например, при реализации REST API или генерации Excel отчета. 

Работа с XML и JSON строится по похожим принципам. Необходимо определить структуру данных, а стандартная библиотека автоматически преобразует ее в нужный формат и обратно. Однако все же некоторые различия в деталях присутствуют, поэтому рассмотрим работу с каждым форматом отдельно.

## Что такое XML 

[XML](https://ru.wikipedia.org/wiki/XML) — eXtensible Markup Language — это расширяемый язык разметки. Он предназначен для описания структурированных данных в виде иерархии элементов. Документ XML состоит из элементов. Каждый элемент содержит имя, необязательные атрибуты и содержимое — текст/вложенные элементы:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!-- Корневой элемент user, обязательно ровно один -->
<!-- id и active — атрибуты элемента user, которые описывают этот элемент -->
<user id="1" active="true">
	<!-- Элемент name-->
    <name>Alice</name>
	<!-- Элемент tags — список элементов -->
    <tags>
		<!-- Элемент списка tag -->
        <tag>admin</tag>
        <tag>user</tag>
    </tags>
    <address>
        <city>Moscow</city>
        <country>Russia</country>
    </address>
    <!-- Комментарий -->
</user>
```

Представленный XML начинается с необязательного пролога: `<?xml version="1.0" encoding="UTF-8"?>`. В нем указывается версия используемого XML и кодировка документа. Язык XML содержит много разных возможностей, но информация об этом выходит за рамки курса. Мы не будем здесь подробно на этом останавливаться. 


## Работа с XML

В стандартную библиотеку Go входит пакет `encoding/xml`. В этом пакете чаще всего вам придется пользоваться двумя функциями: 

* `Marshal` — сериализация Go структуры в XML,
* `Unmarshal` — десериализация XML в Go структуру.

Чтобы корректно сопоставить Go структуру и XML, используют теги. Поля должны быть экспортируемые — их имена начинаются с заглавной буквы. Вот так выполняют сериализацию Go структуры в XML:

```go {.example_for_playground}
package main

import (
	"encoding/xml"
	"fmt"
	"log"
)

type Person struct {
	// Имя корневого элемента
	XMLName xml.Name `xml:"person"`
	// Атрибут id
	ID int `xml:"id,attr"`
	// Элемент <name>
	Name string `xml:"name"`
	// Элемент <age> (опускается, если 0)
	Age int `xml:"age,omitempty"`
	// Вложенный элемент: <address><city>...</city></address>
	Address string `xml:"address>city"`
	// XML-комментарий
	Comment string `xml:",comment"`
}

func main() {
	p := Person{
		ID:      1,
		Name:    "John Doe",
		Age:     30,
		Address: "New York",
		Comment: "Example user",
	}

	xmlData, err := xml.Marshal(p)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(xml.Header + string(xmlData))
}
```
```
<?xml version="1.0" encoding="UTF-8"?>
<person id="1"><name>John Doe</name><age>30</age><address><city>New York</city></address><!--Example user--></person>
```

Для более аккуратного вывода вместо `xml.Marshal` используют `xml.MarshalIdent`:

```go 
/*
	Первый аргумент — структура,
	второй — префикс перед каждой строкой,
	третий — отступы внутри XML.
*/
xmlData, err := xml.MarshalIndent(p, "", "  ")
```
```
<?xml version="1.0" encoding="UTF-8"?>
<person id="1">
  <name>John Doe</name>
  <age>30</age>
  <address>
    <city>New York</city>
  </address>
  <!--Example user-->
</person>
```

Десериализация XML в структуру: 

```go
func main() {
	data := []byte(`
<person id="2">
    <name>Jane Smith</name>
    <age>25</age>
    <address><city>London</city></address>
</person>`)

	var p Person
	err := xml.Unmarshal(data, &p)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", p)
}
```
```
{XMLName:{Space: Local:person} ID:2 Name:Jane Smith Age:25 Address:London Comment:}
```

Необходимо реализовать тело функции `UnmarshalLibrary`, а также проставить теги рядом с полями структур `Library` и `Book`. Функция `UnmarshalLibrary` должна вернуть структуру `Library` с разобранным XML. Функция `UnmarshalLibrary` также возвращает ошибку с произвольным текстом в случае, когда разбор не удался. {.task_text}

```go {.task_source #golang_chapter_0220_task_0010}
package main

import (
	"encoding/xml"
	"fmt"
	"log"
)

type Library struct {
	XMLName xml.Name // Ваш код здесь
	Books   []Book
}

type Book struct {
	ID        int // Ваш код здесь
	Available bool
	Title     string
	Author    string
	Year      int
	Tags      []string
}

func main() {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<library>
    <book id="101" available="true">
        <title>Go Programming Language</title>
        <author>Alan Donovan</author>
        <year>2015</year>
        <tags>
            <tag>programming</tag>
            <tag>go</tag>
        </tags>
    </book>
    <book id="102" available="false">
        <title>Clean Code</title>
        <author>Robert Martin</author>
        <year>2008</year>
        <tags>
            <tag>software</tag>
        </tags>
    </book>
</library>`)
	lib, err := UnmarshalLibrary(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Корневой элемент: %s\n", lib.XMLName.Local)
	fmt.Printf("Книг в библиотеке: %d\n\n", len(lib.Books))

	for _, b := range lib.Books {
		fmt.Printf("ID=%d available=%v\n", b.ID, b.Available)
		fmt.Printf("  Название: %s\n", b.Title)
		fmt.Printf("  Автор:    %s (%d)\n", b.Author, b.Year)
		fmt.Printf("  Теги:     %v\n\n", b.Tags)
	}
}

func UnmarshalLibrary(data []byte) (Library, error) {
	// Ваш код здесь
}
```

Внутри `UnmarshalLibrary` вызовете `xml.Unmarshal`. Обратите внимание на то, как ставить кавычки для тегов. {.task_hint}

```go {.task_answer}
package main

import (
	"encoding/xml"
	"fmt"
	"log"
)

type Library struct {
	XMLName xml.Name `xml:"library"`
	Books   []Book   `xml:"book"`
}

type Book struct {
	ID        int      `xml:"id,attr"`
	Available bool     `xml:"available,attr"`
	Title     string   `xml:"title"`
	Author    string   `xml:"author"`
	Year      int      `xml:"year"`
	Tags      []string `xml:"tags>tag"`
}

func main() {
	data := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<library>
    <book id="101" available="true">
        <title>Go Programming Language</title>
        <author>Alan Donovan</author>
        <year>2015</year>
        <tags>
            <tag>programming</tag>
            <tag>go</tag>
        </tags>
    </book>
    <book id="102" available="false">
        <title>Clean Code</title>
        <author>Robert Martin</author>
        <year>2008</year>
        <tags>
            <tag>software</tag>
        </tags>
    </book>
</library>`)
	lib, err := UnmarshalLibrary(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Корневой элемент: %s\n", lib.XMLName.Local)
	fmt.Printf("Книг в библиотеке: %d\n\n", len(lib.Books))

	for _, b := range lib.Books {
		fmt.Printf("ID=%d available=%v\n", b.ID, b.Available)
		fmt.Printf("  Название: %s\n", b.Title)
		fmt.Printf("  Автор:    %s (%d)\n", b.Author, b.Year)
		fmt.Printf("  Теги:     %v\n\n", b.Tags)
	}
}

func UnmarshalLibrary(data []byte) (Library, error) {
	var lib Library
	if err := xml.Unmarshal(data, &lib); err != nil {
		return Library{},
			fmt.Errorf("ошибка разбора XML: %v", err)
	}
	return lib, nil
}
```
## Что такое JSON 

[JSON](https://ru.wikipedia.org/wiki/JSON) — JavaScript Object Notation — это текстовый формат обмена данными. Он основан на синтаксисе JavaScript, однако не зависит от него. JSON часто используют для передачи через API веб-сервисов, а также для хранения конфигураций. JSON — менее выразительный формат, чем XML. Это его плюс и минус одновременно. С одной стороны, XML дает больше возможностей для описания структуры данных. С другой стороны, JSON проще, а значит с ним легче работать. Рассмотрим, что JSON из себя представляет.

JSON состоит из таких конструкций: 

* Объект — неупорядоченный набор пар ключ-значение, заключенный в фигурные скобки `{}`.
* Массив — упорядоченный список значений в квадратных скобках `[]`.
* Значения — строка в двойных кавычках, число, `true`, `false`, объект, массив. 

```json
{
  "id": 1,
  "name": "Alice",
  "active": true,
  "tags": ["admin", "user"],
  "address": {
    "city": "Moscow",
    "country": "Russia"
  },
  "surname": null
}
``` 

## Работа с JSON 

Работа с JSON во многом аналогична работе с XML. В стандартную библиотеку Go входит пакет `encoding/json`. В нем все те же две основные функции: 

* `Marshal` — сериализация Go структуры в JSON,
* `Unmarshal` — десериализация JSON в Go структуру.

Вот так выполняют сериализацию Go структуры в JSON:

```go {.example_for_playground}
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// Если поле пустое, оно будет опущено
	Email string `json:"email,omitempty"`
	// Поле игнорируется при сериализации/десериализации
	Password string `json:"-"`
}

func main() {
	u := User{
		ID:    1,
		Name:  "Alice",
		Email: "alice@example.com",
		// Это поле не попадет в JSON
		Password: "secret",
	}

	// Marshal возвращает срез байтов
	jsonData, err := json.Marshal(u)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(jsonData))
}
```
```
{"id":1,"name":"Alice","email":"alice@example.com"}
```

Десериализация JSON в структуру: 

```go 
func main() {
	data := []byte(`{"id":2,"name":"Bob","email":"bob@example.com"}`)

	var u user
	err := json.Unmarshal(data, &u)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", u)
}
```
```
{ID:2 Name:Bob Email:bob@example.com Password:}
```

Если в JSON есть поля, которых нет в структуре, `Unmarshal` проигнорирует их. Если в JSON отсутствует поле, которое есть в структуре, оно останется со значением по умолчанию.

Когда структура JSON заранее неизвестна, его десериализацию выполняют в `any`, либо в `map[string]any`:

```go {.example_for_playground}
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	data := []byte(`{"id":2,"name":"Bob","email":"bob@example.com"}`)
	var result map[string]any
	err := json.Unmarshal(data, &result)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result["id"],
		result["name"],
		result["email"])
}
```
```
2 Bob bob@example.com
```


Реализуйте тело функции `findItem`. Функция принимает на вход `jsonData` — JSON в виде строки и `key` — ключ внутри этого JSON, значение которого нужно найти. Функция должна вернуть это значение в `res`, а также `ok` и ошибку `err`. Переменная `ok = true`, когда значения найдено, иначе — `ok=false`. В случае, когда в JSON более одного ключа `key` с таким именем, верните любое значение для этого ключа. Сам JSON произвольный и может иметь любую структуру. Вы можете использовать вспомогательные функции, которые вызовете из `findItem`. {.task_text}

В процессе обхода JSON вам нужно будет узнать тип того значения, которое вы сейчас просматриваете. Делают это таким образом: {.task_text}

```go
var res any = "Moscow"
switch res.(type) {
case int:
	fmt.Println("this is int")
case string:
	fmt.Println("this is string")
default:
	fmt.Println("this is another type")
}
```
```
this is string
```

```go {.task_source #golang_chapter_0220_task_0020}
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

const jsonExample = `{
	"order":
    {
    	"id": 10045,
        "number": "ORD-2026-10045",
        "status": "shipped",
        "created_at": "2026-12-09T14:22:11Z",
        "updated_at": "2026-12-10T08:05:47Z",
        "customer": {
          "id": 501,
          "first_name": "Alice",
          "last_name": "Ivanova",
          "email": "alice.ivanova@example.com",
          "phone": "+7-900-123-45-67",
          "is_vip": true,
          "address": {
            "country": "RU",
            "city": "Moscow",
            "street": "Tverskaya 12",
            "apartment": "45"
          }
    	}
	}
}
`

func main() {
	res, ok, err := findItem(jsonExample, "city")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ok, res)
}

func findItem(jsonData string, key string) (res any, ok bool,
	err error) {
	// Ваш код здесь
}

// Ваш код здесь
```

Внутри функции `findItem` вызовете `Unmarshal` и десериализуйте JSON в переменную типа `any`. Затем создайте вспомогательную функцию `findFirst` и вызовете ее из `findItem`. Функция `findFirst` должна рекурсивно обойти JSON и найти нужное значение. {.task_hint}

```go {.task_answer}
package main

import (
	"encoding/json"
	"fmt"
	"log"
)

const jsonExample = `{
	"order":
    {
    	"id": 10045,
        "number": "ORD-2026-10045",
        "status": "shipped",
        "created_at": "2026-12-09T14:22:11Z",
        "updated_at": "2026-12-10T08:05:47Z",
        "customer": {
          "id": 501,
          "first_name": "Alice",
          "last_name": "Ivanova",
          "email": "alice.ivanova@example.com",
          "phone": "+7-900-123-45-67",
          "is_vip": true,
          "address": {
            "country": "RU",
            "city": "Moscow",
            "street": "Tverskaya 12",
            "apartment": "45"
          }
    	}
	}
}
`

func main() {
	res, ok, err := findItem(jsonExample, "city")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ok, res)
}

func findItem(jsonData string, key string) (res any, ok bool,
	err error) {
	var root any
	err = json.Unmarshal([]byte(jsonData), &root)
	if err != nil {
		return
	}
	res, ok = findFirst(root, key)
	return
}

// findFirst рекурсивно ищет первое вхождение ключа key.
// Возвращает значение и true, если ключ найден.
func findFirst(v any, key string) (any, bool) {
	switch node := v.(type) {
	case map[string]any:
		// Сначала проверяем текущий уровень.
		if val, ok := node[key]; ok {
			return val, true
		}
		// Затем спускаемся вглубь.
		for _, child := range node {
			if val, ok := findFirst(child, key); ok {
				return val, true // немедленный выход наверх
			}
		}
	case []any:
		for _, item := range node {
			if val, ok := findFirst(item, key); ok {
				return val, true
			}
		}
	}
	return nil, false
}
```

## Резюме

1. XML — язык разметки для описания структурированных данных.
2. JSON — текстовый формат обмена данными.
3. Для некоторых задач подходит как XML, так JSON. Например, для обмена сообщений между сервисами. Синтаксис XML богаче по сравнению с JSON. Он позволяет описать то, чего нельзя выразить на JSON. Например, комментарии и атрибуты. Однако JSON проще, поэтому JSON для таких задач используют чаще. 
4. Для работы с XML и JSON в Go используются схожие механизмы.
5. Две основные функции по работы с XML и JSON — это `Marshal` и `Unmarshal`.
6. `Marshal` превращает Go структуру в XML/JSON. Этот процесс называется «сериализация».
7. `Unmarshal` разбирает XML/JSON в Go структуру. Этот процесс называется «десериализация». 

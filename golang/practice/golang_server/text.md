# Практика. Веб-сервер

## Описание проекта

В этой практике вам предстоит написать веб-сервер на стандартной библиотеке Go. Для этого вам понадобятся некоторые знания того, как это принято делать. Мы не стали выносить информацию в отдельную главу, потому что этой информации не так много. Вы сможете найти все необходимое в [справке](#справка). В этом разделе приведен текст самого задания.

Вам нужно написать веб-сервер, который реализует детскую игру «камень — ножницы — бумага». 

### Правила игры

Правила игры простые. Игрок загадывает одно из слов: «камень», «ножницы» или «бумага», то же самое делает второй игрок. Затем игроки одновременно называют свою слово. Относительно первого игрока возможные следующие комбинации: 

* камень — камень — ничья,
* камень — ножницы — победа,
* камень — бумага — проигрыш,
* ножницы — камень — проигрыш,
* ножницы — ножницы — ничья,
* ножницы — бумага — победа,
* бумага — камень — победа,
* бумага — ножницы — проигрыш,
* бумага — бумага — ничья.

Например, комбинация «камень — ножницы — победа» означает, что первый игрок загадал «камень». Второй игрок загадал «ножницы». «Камень» бьет «ножницы», и первый игрок побеждает.

### Веб-сервер

Вам нужно реализовать веб-сервер с такими раутами: 

* `/` — GET запрос на получение главной страницы,
* `/play` — POST запрос, который принимает загаданное игроком слово. Он возвращает слово сервера и результат игры.
* `/api/moves` — GET запрос, возвращает все слова, которые можно загадать.
* `/api/stats/{player}/{server}` — GET запрос, возвращает результат для пары заранее загаданных слов. Здесь `{player}` — выбор игрока, а `{server}` — выбор сервера.

Раут, возвращающий главную страницу, уже написан. Он находится в файле `router.go` и называется `Index`. Он возвращает страницу, которая делает POST запрос `/play`.

Чтобы проверить раут `/play`, удобно воспользоваться curl:

```bash
curl -X POST http://localhost:8080/play \
  -H 'Content-Type: application/json' \
  -d '{"move":"rock"}'
```

Возможный ответ сервера: 

```json
{"player":"rock","result":"lose","server":"paper"}
```

Подробнее про рауты и другую логику, которую нужно реализовать, вы прочтете в комментариях файлов вашего проекта.

## Структура программы

```
.  
├── cmd  
│   ├── main.go  
│   └── main_test.go  
├── internal  
│   ├── game 
│	│	├── game.go
│   │   └── game_test.go
│   ├── router
│   │   └── router.go
│   └── tools   
│   │   └── tools.go
├── go.mod  
└── go.sum  
```

### main.go
Пакет `main`. Отсюда стартует сервер.

### main_test.go
Пакет `main`. Здесь содержатся тесты. Их трогать не нужно.

### game.go
Пакет `game`. Здесь содержится основная логика игры.

### game_test.go
Пакет `game`. Здесь содержатся тесты. Их трогать не нужно.

### router.go
Пакет `router`. Здесь содержатся рауты веб-сервера.

### tools.go
Пакет `tools`. Здесь содержатся вспомогательные инструменты. Их трогать не нужно.

## Справка

Для начала покажем, как написать «hello-world» сервер.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

/*
host и port нужно задавать в настроечном файле,
например, в .env. Мы для примера будем выносить
их в константы. Однако имейте в виду, что
в реальных проектах так не делают.
*/
const (
	host = "127.0.0.1"
	port = 8080
)

func main() {
	address := fmt.Sprintf("%s:%d", host, port)
	/*
	 Регистрируем обработчик, который выполнится
	 при заходе на сервер.
	 w — интерфейс для записи ответа сервера клиенту,
	 r — структура, которая представляет запрос, полученный сервером
	*/
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Записываем ответ сервера
		fmt.Fprint(w, "Привет, senjun!")
	})

	log.Printf("сервер запущен на %s\n", address)
	/*
		Запускаем сам сервер по адресу address.
		Обработчик nil всех входящих запросов означает,
		что будет использован обработчик по умолчанию.
	*/
	log.Fatal(http.ListenAndServe(address, nil))
}
```

После старта программы нужно перейти в браузере по адресу `127.0.0.1`, и вы увидите надпись «Привет, senjun!»

Следующий веб-сервер уже более приближен к реальному. Он реализует различные GET и POST запросы. GET запрос позволяет получить какие-либо данные с сервера на клиент. POST запрос позволяет отправить данные с клиента на сервер. Чтобы выполнить GET запрос, достаточно перейти по соответствующему адресу в браузере, например: 

* `http://127.0.0.1:8080/api/hello` 
* `http://127.0.0.1:8080/users/41/posts/10` 
  
Проверить POST запрос проще всего через утилиту curl:

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Иван","email":"ivan@example.com"}'
```

Подробнее про сами запросы — их еще иногда называют «рауты» или «эндпоинты» — написано в комментариях.

```go
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const (
	host = "127.0.0.1"
	port = 8080
)

// Ответ на запрос
type response struct {
	Message string `json:"message"`
	Path    string `json:"path"`
	Time    string `json:"time"`
}

// Входные данные для POST /users
type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Ответ на успешное создание пользователя
type userResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

/*
newMux создает мультиплексор,
он сопоставляет входящие запросы — метод и путь —
с зарегистрированными обработчиками и вызывает нужный.
*/
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	// Маршруты декларативны: метод + паттерн + параметры в фигурных скобках.

	// {$} гарантирует точное совпадение с корневым путем,
	// вложенные пути игнорируются
	mux.HandleFunc("GET /{$}", homeHandler) // {$} — только корень "/"
	mux.HandleFunc("GET /api/hello", helloAPI)
	// {id} — параметр, id пользователя
	mux.HandleFunc("GET /users/{id}", userHandler)
	mux.HandleFunc("GET /users/{id}/posts/{postID}", userPostHandler)
	// POST /users — создание пользователя
	mux.HandleFunc("POST /users", createUserHandler)
	return mux
}

func main() {
	mux := newMux()
	srv := &http.Server{
		Addr: fmt.Sprintf("%s:%d", host, port),
		// Функция logging будет вызываться
		// для каждого обработчика
		Handler: logging(mux),
		// Таймаут чтения запроса
		ReadTimeout: 10 * time.Second,
		// Таймаут записи ответа
		WriteTimeout: 10 * time.Second,
		// Таймаут ожидания следующего запроса
		IdleTimeout: 60 * time.Second,
	}

	log.Printf("start %s:%d", host, port)
	// Запускам сервер
	log.Fatal(srv.ListenAndServe())
}

// homeHandler — GET обработчик главной страницы
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte("<h1>Главная страница</h1>"))
}

// helloApi — GET обработчик hello-world сообщения
func helloAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, response{
		Message: "Hello, world!",
		Path:    r.URL.Path,
		Time:    time.Now().Format(time.RFC3339),
	})
}

// userHandler — GET обработчик, выдает id пользователя.
func userHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // "123" из /users/123
	writeJSON(w, http.StatusOK, map[string]string{"user": id})
}

/*
userPostHandler — GET обработчик.
Выдает id пользователя user, отправившего сообщение, и
id пользователя post, получившего сообщение.
*/
func userPostHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	postID := r.PathValue("postID")
	writeJSON(w, http.StatusOK, map[string]string{
		"user": id,
		"post": postID,
	})
}

/*
createUserHandler — POST обработчик /users.
Создает нового пользователя.
*/
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	/*
		Ограничиваем размер тела запроса — защита от атак — 1 Кб.
		1<<10 — побитовый сдвиг 1 на 10 позиций влево.

		1 << 10 — 1024 байт = 1 Кб,
		1 << 20 — 1 Мб,
		1 << 30 — 1 Гб
		...
	*/
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	var req createUserRequest
	/*
		Разбираем json как поток, без необходимости иметь
		его целиком в памяти. В данном случае это эффективнее,
		чем использовать Unmarshal.
	*/
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest,
			"invalid json")
		return
	}

	// Валидация обязательных полей.
	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}

	/*
		«Создаём» пользователя. В реальном приложении здесь был бы
		INSERT в БД, возвращающий id.
	*/
	user := userResponse{
		ID:    "42", // условный id из БД
		Name:  req.Name,
		Email: req.Email,
	}

	// 201 Created + Location на созданный ресурс.
	w.Header().Set("Location", "/users/"+user.ID)
	writeJSON(w, http.StatusCreated, user)
}

// --- Вспомогательные функции ответа ---

/*
writeJSON отправляет v виде json клиенту.
Она также отправляет клиенту HTTP статус.
*/
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type",
		"application/json; charset=utf-8")
	// Отправляем клиенту строку статуса HTTP.
	w.WriteHeader(status)
	/*
		Разбираем v в json как поток, без буфера.
		В данном случае это эффективнее,
		чем использовать Marshal.
	*/
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

// writeError пишет ошибку клиенту.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// logging логирует обработчики.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

/*
statusRecorder — обертка вокруг http.ResponseWriter.
Она нужна, чтобы функция логирования знала,
какой статус реально ушел клиенту.
*/
type statusRecorder struct {
	http.ResponseWriter
	status int
}

/*
WriteHeader перехватывает WriteHeader по умолчанию.
Она записывает статус, который ушел клиенту,
а потом вызывает WriteHeader по умолчанию.
*/
func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
```

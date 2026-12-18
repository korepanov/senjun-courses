# Практика. Веб-сервер

## Описание проекта

В этой практике вам предстоит написать веб-сервер на стандартной библиотеке Go. Для этого вам понадобятся некоторые знания того, как это принято делать. Мы не стали выносить информацию в отдельную главу, потому что ее не так много. Вы сможете найти все необходимое в [справке](#справка). В этом разделе приведен текст самого задания.

```bash
curl -X POST http://localhost:8080/play \
  -H 'Content-Type: application/json' \
  -d '{"move":"rock"}'
```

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





```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Message string `json:"message"`
	Path    string `json:"path"`
	Time    string `json:"time"`
}

type createUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	mux := http.NewServeMux()

	// Маршруты декларативны: метод + паттерн + параметры в фигурных скобках.
	mux.HandleFunc("GET /{$}", homeHandler) // {$} — только корень "/"
	mux.HandleFunc("GET /api/hello", helloAPI)
	mux.HandleFunc("GET /users/{id}", userHandler) // id = r.PathValue("id")
	mux.HandleFunc("GET /users/{id}/posts/{postID}", userPostHandler)
	mux.HandleFunc("POST /users", createUserHandler)

	// Статика: префикс снимается один раз, дальше FileServer сам разбирается.
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fs))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte("<h1>Главная страница</h1>"))
}

func helloAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, Response{
		Message: "Hello, world!",
		Path:    r.URL.Path,
		Time:    time.Now().Format(time.RFC3339),
	})
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // "123" из /users/123
	if id == "" {
		writeError(w, http.StatusBadRequest, "user id required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"user": id})
}

func userPostHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	postID := r.PathValue("postID")
	writeJSON(w, http.StatusOK, map[string]string{
		"user": id,
		"post": postID,
	})
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Name == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "name and email are required")
		return
	}

	user := map[string]string{"id": "42", "name": req.Name, "email": req.Email}
	w.Header().Set("Location", "/users/42")
	writeJSON(w, http.StatusCreated, user)
}

// --- вспомогательные функции ответа ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// --- middleware ---

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d %s", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}

// statusRecorder перехватывает код ответа для лога.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

/*
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Иван","email":"ivan@example.com"}'
*/
```
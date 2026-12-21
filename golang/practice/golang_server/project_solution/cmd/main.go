package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"server.com/internal/router"
	"server.com/internal/tools"
)

const (
	host = "127.0.0.1"
	port = 8080
)

/*
newMux создает мультиплексор,
он сопоставляет входящие запросы — метод и путь —
с зарегистрированными обработчиками и вызывает нужный.
*/
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	// {$} гарантирует точное совпадение с корневым путем,
	// вложенные пути игнорируются
	mux.HandleFunc("GET /{$}", router.Index)
	mux.HandleFunc("POST /play", router.Play)
	mux.HandleFunc("GET /api/moves", router.MovesHandler)
	mux.HandleFunc("GET /api/stats/{player}/{server}",
		router.StatsHandler)
	return mux
}

func main() {
	mux := newMux()
	srv := &http.Server{
		Addr: fmt.Sprintf("%s:%d", host, port),
		// Функция Logging будет вызываться
		// для каждого обработчика
		Handler: tools.Logging(mux),
		// Таймаут чтения запроса
		ReadTimeout: 10 * time.Second,
		// Таймаут записи ответа
		WriteTimeout: 10 * time.Second,
		// Таймаут ожидания следующего запроса
		IdleTimeout: 60 * time.Second,
	}
	log.Printf("start %s:%d\n", host, port)
	log.Fatal(srv.ListenAndServe())
}

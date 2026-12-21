package main

import (
	"net/http"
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
	// Ваш код здесь
}

func main() {
	mux := newMux()
	// Ваш код здесь
}

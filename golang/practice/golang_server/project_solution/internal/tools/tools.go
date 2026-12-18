// tools содержит вспомогательные инструменты.
package tools

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

/*
WriteJSON отправляет v виде json клиенту.
Она также отправляет клиенту HTTP статус.
*/
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type",
		"application/json; charset=utf-8")
	// Отправляем клиенту строку статуса HTTP.
	w.WriteHeader(status)
	/*
		Разбираем v в json как поток, без использования буфера.
		В данном случае это эффективнее,
		чем использовать Marshal.
	*/
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

// WriteError пишет ошибку клиенту.
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// Logging логирует обработчики.
func Logging(next http.Handler) http.Handler {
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

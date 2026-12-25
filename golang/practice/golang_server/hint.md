## Подход к выполнению практики

В этой подсказке приводятся указания по способу выполнения практики. Указания даются относительно каждого файла и конкретного места в нем, которое нужно изменить. 

## main.go

### newMux

Функция `newMux` аналогична функции с тем именем из справки: 

```go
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
```

Только здесь вам нужно описать рауты: 

* `/play`
* `/api/moves`
* `/api/stats/{player}/{server}`
  
Переход по рауту `/api/stats/{player}/{server}`, например, — `/api/stats/rock/paper`.

## game.go

### PlayRequest 

Здесь нужно описать поле типа `Object`, которое в json должно называться `move`.

### ValidMove 

Создайте переменную, которая содержит все допустимые слова: `rock`, `paper` и `scissors`. Затем проверьте, что `m` входит в число этих слов.

### RandomMove

Реализуйте выбор случайного слова из всех допустимых.

### Judge

Когда `player` и `server` одинаковые, то результат — `draw`. Проверьте это и, в случае когда это так, сразу сделайте возврат из функции. 
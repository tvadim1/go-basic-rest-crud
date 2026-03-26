package main

import (
	"log"
	"net/http"
	"os"
	"restapi-tasks/internal/database"
	"restapi-tasks/internal/handlers"
)

/*
	go get github.com/jmoiron/sqlx (надстройка над database/sql)
	go get github.com/jackc/pgx/v5 (postgres driver) пришел на замену go get github.com/lib/pq
	go get github.com/jackc/pgx/v5/pgxpool@v5.8.0

	// go get github.com/golang-migrate/migrate/v4  // не использую

	go mod tidy
*/

// Используем только стандартную библиотеку для создания REST API, без фреймворков
func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://myuser:1234@localhost:5432/mydb?sslmode=disable"
	}

	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	log.Printf("Начинаем запуск сервера на порту %s", serverPort)

	// Подключение к БД. Возвращает *sqlx.DB, который представляет собой пул соединений с БД и предоставляет методы для выполнения SQL запросов. Если при подключении возникает ошибка, она будет возвращена и обработана в main, что позволяет корректно завершить программу с сообщением об ошибке
	db, err := database.Connect(databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("Успешно подключено к БД")

	taskStore := database.NewTaskStore(db)     // создаем TaskStore, который будет использоваться для доступа к данным задач в БД
	handler := handlers.NewHandlers(taskStore) // создаем Handlers, который будет использовать TaskStore для обработки HTTP запросов

	//Настроим роутинг для маршрутизации HTTP requests к соответствующим обработчикам
	mux := http.NewServeMux() //ServeMux - это HTTP марштуртизатор, который позволяет нам регистрировать обработчики для различных URL паттернов. Он будет использоваться для маршрутизации входящих HTTP запросов к соответствующим функциям-обработчикам в Handlers
	mux.HandleFunc("/api/tasks", methodHandler(handler.GetAllTasks, http.MethodGet /*GET"*/))
	mux.HandleFunc("/api/tasks/create", methodHandler(handler.CreateTask, http.MethodPost))

	mux.HandleFunc("/api/tasks/", taskIdHandler(handler)) // для обработки запросов на /api/tasks/{id} (GET, PUT, DELETE)

	// добавим middleware для логирования входящих HTTP запросов. Этот middleware будет оборачивать
	// наш основной ServeMux и логировать информацию о каждом запросе (метод, URL, время обработки)
	// перед передачей его основному обработчику. Это полезно для мониторинга и отладки нашего API,
	// позволяя нам видеть, какие запросы приходят на сервер и сколько времени занимает их обработка
	loggedMux := loggingMiddleware(mux)
	// можно добавить corsMiddleware(также)
	serverPort2 := ":" + serverPort
	log.Printf("Сервер запущен и слушает на порту %s", serverPort2)
	err = http.ListenAndServe(serverPort2, loggedMux) // БЛОКИРУЮЩАЯ функция - запуск сервера
	if err != nil {
		log.Fatal(err)
	}

}

// вспомогательная функция 1 для создания адаптера, который проверяет HTTP метод запроса
// и вызывает соответствующий обработчик. Это позволяет нам использовать один и тот же
// URL паттерн для разных HTTP методов (например, GET, POST) и обрабатывать их разными
// функциями-обработчиками в Handlers. Если метод запроса не совпадает с ожидаемым,
// функция возвращает ошибку "Method Not Allowed" клиенту
func methodHandler(handlerFunc http.HandlerFunc /*адаптер*/, allowedMethod string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != allowedMethod {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		handlerFunc(w, r) // вызываем переданный обработчик, если HTTP метод совпадает с ожидаемым
	}
}

// вспомогательная функция 2 для обработки запросов на /api/tasks/{id} (GET, PUT, DELETE).
// Она извлекает ID задачи из URL, проверяет HTTP метод запроса и вызывает соответствующий
// обработчик в Handlers. Если метод запроса не совпадает с ожидаемым, функция возвращает
// ошибку "Method Not Allowed" клиенту. Этот адаптер позволяет нам использовать один и тот
// же URL паттерн для разных HTTP методов и обрабатывать их разными функциями-обработчиками
// в Handlers, что упрощает маршрутизацию и обработку запросов на /api/tasks/{id}
func taskIdHandler(handler *handlers.Handlers) http.HandlerFunc {
	var x func(w http.ResponseWriter, r *http.Request) = func(w http.ResponseWriter, r *http.Request) {

		switch r.Method {
		case http.MethodGet:
			handler.GetTaskByID(w, r)
		case http.MethodPatch:
			handler.UpdateTask(w, r)
		case http.MethodDelete:
			handler.DeleteTask(w, r)
		default: //
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	}

	return x
}

// фильтр для логирования входящих HTTP запросов. Этот middleware оборачивает основной ServeMux и
// логирует информацию о каждом запросе (метод, URL, адрес клиента) перед передачей
// его основному обработчику
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr) // логируем метод, URL и адрес клиента каждого входящего запроса
		next.ServeHTTP(w, r)                                       //вызываем следующий обработчик в цепочке (в нашем случае, это будет основной ServeMux, который обрабатывает маршрутизацию запросов к соответствующим функциям-обработчикам в Handlers)
	})
}

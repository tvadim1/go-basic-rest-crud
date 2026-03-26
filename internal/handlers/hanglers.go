package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"restapi-tasks/internal/database"
	"restapi-tasks/internal/models"
	"strconv"
	"strings"
)

// @Controller - аналог контроллера в Java стиле
type Handlers struct {
	// внедрение зависимости TaskStore в Handler, что позволяет использовать методы TaskStore
	store *database.TaskStore
}

// конструктор(фабричный метод) для Handler, который принимает TaskStore и возвращает новый экземпляр Handler
func NewHandlers(store *database.TaskStore) *Handlers {
	return &Handlers{
		store: store,
	}
}

// 2 вспомогательные функции для отправки JSON ответов и ошибок клиенту. Эти функции упрощают код обработчиков, позволяя им фокусироваться на бизнес-логике, а не на форматировании ответов
// 1.
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload) // кодирует payload в JSON и записывает его в тело ответа. Если при обработке данных возникает ошибка, она будет проигнорирована, что может привести к отправке некорректного JSON клиенту. В реальных приложениях стоит обрабатывать эту ошибку и, при необходимости, отправлять соответствующий статус ошибки
}

// 2.
func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func (h *Handlers) GetAllTasks(w http.ResponseWriter, _ *http.Request) { // ResponseWriter - интерфейс, Request - структура
	tasks, err := h.store.GetAllTasks()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Ошибка получения задач")
		return
	}
	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/tasks/"), "/") // для запроса на http://localhost:8080/api/tasks/1 значение r.URL.Path будет Path = "/api/tasks/1"
	idString := pathParts[0]                                                       // т.к. знаем что один элемент
	id, err := strconv.Atoi(idString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Неверный ID задачи")
		return
	}

	task, err := h.store.GetTaskByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Задача не найдена")
		return
	}

	respondWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input models.CreateTaskDto

	err := json.NewDecoder(r.Body).Decode(&input) // декодирует JSON из тела запроса в структуру CreateTaskDto. Если JSON некорректный или не соответствует структуре, будет возвращена ошибка, которая обрабатывается и отправляет клиенту ответ с ошибкой
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректно отправленые данные")
		return
	}

	// валидация
	if strings.TrimSpace(input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Title задачи не может быть пустым")
		return
	}
	if strings.TrimSpace(input.Description) == "" {
		respondWithError(w, http.StatusBadRequest, "Description задачи не может быть пустым")
		return
	}

	// создание
	createdTask, err := h.store.CreateTask(&input)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Errorf("Ошибка создания задачи: %w", err).Error())
		return
	}

	respondWithJSON(w, http.StatusCreated /*201*/, createdTask)
}

// PATCH /api/tasks/{id}
func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/tasks/"), "/")
	idString := pathParts[0]
	id, err := strconv.Atoi(idString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Неверный ID задачи")
		return
	}

	var input models.UpdateTaskDto
	err = json.NewDecoder(r.Body).Decode(&input) // декодирует JSON из тела запроса в структуру UpdateTaskDto. Если JSON некорректный или не соответствует структуре, будет возвращена ошибка, которая обрабатывается и отправляет клиенту ответ с ошибкой
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Некорректно отправленые данные")
		return
	}

	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Title задачи не может быть пустым")
		return
	}

	// обновление задачи
	updatedTask, err := h.store.UpdateTask(id, &input)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, fmt.Errorf("Задача не найдена: %w", err).Error())
			return
		} else {
			respondWithError(w, http.StatusInternalServerError, fmt.Errorf("Ошибка обновления задачи: %w", err).Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, updatedTask)
}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/tasks/"), "/")
	idString := pathParts[0]
	id, err := strconv.Atoi(idString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Неверный ID задачи")
		return
	}

	err = h.store.DeleteTask(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, fmt.Errorf("Задача не найдена: %w", err).Error())
			return
		} else {
			respondWithError(w, http.StatusInternalServerError, fmt.Errorf("Ошибка удаления задачи: %w", err).Error())
			return
		}
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Задача успешно удалена"})
}

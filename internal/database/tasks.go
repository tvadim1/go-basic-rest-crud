package database

import (
	"database/sql"
	"fmt"
	"restapi-tasks/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

// создаем Repository (отделяем бизнес-логику от логики доступа к данным)
// CRUD слой для работы с БД
type TaskStore struct { // аналог TaskRepository в Java стиле
	db *sqlx.DB // поле для хранения подключения к БД, которое будет использоваться для выполнения SQL запросов
}

// конструктор для TaskStore, который принимает подключение к БД через *sqlx.DB и возвращает новый экземпляр TaskStore
func NewTaskStore(db *sqlx.DB) *TaskStore {
	return &TaskStore{db: db}
}

func (ts *TaskStore) GetAllTasks() ([]models.Task, error) {
	var tasks []models.Task

	query := `
	SELECT *
	FROM tasks
	ORDER BY created_at desc`

	err := ts.db.Select(&tasks, query)
	if err != nil {
		return nil, err
	}

	return tasks, err
}

func (ts *TaskStore) GetTaskByID(id int) (*models.Task, error) {
	var task models.Task

	query := `
	SELECT *
	FROM tasks
	WHERE id = $1`

	err := ts.db.Get(&task, query, id)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task with id %d not found", id)
	}

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (ts *TaskStore) CreateTask(createDto *models.CreateTaskDto) (*models.Task, error) {
	var task models.Task

	query := `
	INSERT INTO tasks (title, description, completed, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, title, description, completed, created_at, updated_at`

	// выносим, чтобы updated_at и created_at были 100% одинаковыми при создании новой задачи
	now := time.Now().UTC()

	err := ts.db.QueryRowx(query,
		createDto.Title,
		createDto.Description,
		createDto.Completed,
		now,
		now,
	).StructScan(&task) // заполняем структуру task данными из БД, которые возвращает RETURNING

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (ts *TaskStore) UpdateTask(id int, updateDto *models.UpdateTaskDto) (*models.Task, error) {
	task, err := ts.GetTaskByID(id)
	if err != nil {
		return nil, err
	}

	if updateDto.Title != nil {
		task.Title = *updateDto.Title
	}
	if updateDto.Description != nil {
		task.Description = *updateDto.Description
	}
	if updateDto.Completed != nil {
		task.Completed = *updateDto.Completed
	}

	// но можно было и COALESCE использовать в SQL запросе, тогда бы не нужно было делать проверку на nil и обновлять поля структуры task, а просто передавать в запрос input.Title, input.Description, input.Completed, а в самом SQL запросе использовать COALESCE($1, title), COALESCE($2, description), COALESCE($3, completed), тогда бы если input.Title был nil, то в запросе использовалось бы текущее значение title из БД
	query := `
	UPDATE tasks
	SET title = $1, description = $2, completed = $3, updated_at = $4
	WHERE id = $5
	RETURNING id, title, description, completed, created_at, updated_at
	`
	var updatedTask models.Task

	now := time.Now().UTC()

	err = ts.db.QueryRowx(query,
		task.Title,
		task.Description,
		task.Completed,
		now, //updated_at
		id,
	).StructScan(&updatedTask)

	if err != nil {
		return nil, err
	}

	return &updatedTask, nil
}

func (ts *TaskStore) DeleteTask(id int) error {
	query := `
	DELETE FROM tasks
	WHERE id = $1
	`

	result, err := ts.db.Exec(query, id) //аналог executeUpdate
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task with id %d not found", id)
	}

	return nil
}

# Basic Go REST API

Go + PostgreSQL REST API с CRUD операциями над задачами. Без фреймворков — только стандартная библиотека.

## Стек

- **Go** — стандартная библиотека `net/http`
- **PostgreSQL** — хранение данных
- **sqlx** — надстройка над `database/sql`
- **pgx** — драйвер PostgreSQL
- **Docker** — запуск БД

## Запуск

```bash
docker compose up -d --build
```

## Эндпоинты

| Метод    | URL                 | Описание              |
| -------- | ------------------- | --------------------- |
| `GET`    | `/api/tasks`        | Получить все задачи   |
| `GET`    | `/api/tasks/{id}`   | Получить задачу по ID |
| `POST`   | `/api/tasks/create` | Создать задачу        |
| `PATCH`  | `/api/tasks/{id}`   | Частично обновить     |
| `DELETE` | `/api/tasks/{id}`   | Удалить задачу        |

## Примеры запросов

**Подключиться к БД:**

```bash
docker exec -it pgcont123 psql -U myuser -d mydb
\d tasks
select * from tasks;
```

**Получить все задачи:**

```bash
curl http://localhost:8080/api/tasks
```

**Получить задачу по ID:**

```bash
curl http://localhost:8080/api/tasks/1
```

**Создать задачу:**

```bash
curl -X POST http://localhost:8080/api/tasks/create \
-H "Content-Type: application/json" \
-d '{"title": "Сыграть на гитаре", "description": "Струнный инструмент", "completed": false}'
```

**Частично обновить задачу:**

```bash
curl -X PATCH http://localhost:8080/api/tasks/4 \
-H "Content-Type: application/json" \
-d '{"completed": true}'
```

**Удалить задачу:**

```bash
curl -X DELETE http://localhost:8080/api/tasks/4
```

## Структура проекта

```
├── cmd/api/          # Точка входа, роутинг, middleware
├── internal/
│   ├── database/     # Подключение к БД, CRUD (TaskStore)
│   ├── handlers/     # HTTP обработчики
│   └── models/       # Модели и DTO
└── migrations/       # SQL миграции
```

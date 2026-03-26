package database

import (
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // импорт пакета(pg driver) только ради его side эффектов (выполняются автоматически при импорте пакета, без явного вызова его функций), конкретно, в go драйверы БД (как pgx) регистрируют себя в database/sql при импорте, что позволяет использовать их косвенно через sqlx.Connect
	"github.com/jmoiron/sqlx"
)

// Подключение к БД
func Connect(databaseURL string) (*sqlx.DB, error) {
	db, err := sqlx.Connect("pgx", databaseURL) // "postgres", если бы использовали go get github.com/lib/pq
	if err != nil {
		return nil, fmt.Errorf("ошибка при открытии базы данных: %w", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("ошибка при пинге базы данных: %w", err)
	}

	db.SetMaxOpenConns(20) //max
	db.SetMaxIdleConns(5)  //min

	return db, nil
}

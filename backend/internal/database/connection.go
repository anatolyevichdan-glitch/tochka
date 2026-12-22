// Подключение PostgreSQL через pgxpool.
package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("OTK_DATABASE_URL is required")
	}
	// Разбираем строку подключения: адрес, порт, имя БД и учётные данные.
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	// Ограничиваем пул десятью соединениями.
	config.MaxConns = 10
	config.ConnConfig.ConnectTimeout = 5 * time.Second
	// Создаём пул для повторного использования соединений.
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, errors.New("cannot create database pool")
	}
	ping, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	// Проверяем доступность базы.
	if err := pool.Ping(ping); err != nil {
		pool.Close()
		return nil, errors.New("database is unavailable")
	}
	return pool, nil
}

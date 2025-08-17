package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func initDB() error {
	connStr := "postrges://postgres:641@localhost:5432/urls"
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return fmt.Errorf("ошибка подключения к базе данных: %v", err)
	}
	db = pool
	return nil
}
func closeDB() {
	if db != nil {
		db.Close()
	}
}
func InsertUrl(originalUrl string, shortUrl string) error {

	query := "INSERT INTO urls (original_url, short_url) VALUES ($1, $2)"
	_, err := db.Exec(context.Background(), query, originalUrl, shortUrl)
	if err != nil {
		return fmt.Errorf("ошибка при вставке пары URL: %v", err)
	}
	return nil

}

func GetOriginalUrl(shortUrl string) (string, error) {
	query := "SELECT original_url FROM urls WHERE short_url = $1"
	var originalUrl string
	err := db.QueryRow(context.Background(), query, shortUrl).Scan(&originalUrl)
	if err != nil {
		return "", fmt.Errorf("ошибка при получении оригинального URL: %v", err)
	}
	return originalUrl, nil
}

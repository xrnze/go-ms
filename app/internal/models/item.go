package models

import (
	"context"
	"database/sql"
	"time"
)

type Item struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func Create(ctx context.Context, db *sql.DB, item *Item) (*Item, error) {
	var created Item
	err := db.QueryRowContext(
		ctx,
		`INSERT INTO items (name, description) VALUES ($1, $2)
		 RETURNING id, name, description, created_at`,
		item.Name, item.Description,
	).Scan(&created.ID, &created.Name, &created.Description, &created.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func List(ctx context.Context, db *sql.DB) ([]Item, error) {
	rows, err := db.QueryContext(
		ctx,
		`SELECT id, name, description, created_at FROM items ORDER BY id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

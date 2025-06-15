package model

import "time"

type Source struct {
	ID          int       `db:"id" json:"id"`
	Name        string    `db:"source_name" json:"sourceName"`
	Description string    `db:"source_description" json:"sourceDescription"`
	CreatedAt   time.Time `db:"created_at" json:"createdAt"`
}

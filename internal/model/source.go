package model

import "time"

type Source struct {
	ID          int       `json:"id"                db:"id"`
	Name        string    `json:"sourceName"        db:"source_name"`
	Description string    `json:"sourceDescription" db:"source_description"`
	TgId        int64     `json:"tgId"     db:"tg_id"`
	CreatedAt   time.Time `json:"createdAt"         db:"created_at"`
}

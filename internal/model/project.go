package model

import "time"

type Project struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	TechnicalFrameworks []string  `json:"technical_frameworks"`
	Description         string    `json:"description"`
}

package repository

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type ConsumptionRepository struct {
	DB *sql.DB
}

func NewConsumptionRepository(db *sql.DB) *ConsumptionRepository {
	return &ConsumptionRepository{
		DB: db,
	}
}
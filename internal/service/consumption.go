package service

import "bia-backend/internal/repository"

type ConsumptionService struct {
	Repo *repository.ConsumptionRepository
}

func NewConsumptionService(
	repo *repository.ConsumptionRepository,
) *ConsumptionService {
	return &ConsumptionService{
		Repo: repo,
	}
}
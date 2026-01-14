package usecase

import (
	"backend-service/internal/domain"
	"backend-service/internal/infrastructure/repositories"
)

type Usecase struct {
	exampleRepo domain.ExampleInterface
}

func New(repo *repositories.Repository) *Usecase {
	return &Usecase{
		exampleRepo: repo.ExampleRepo,
	}
}

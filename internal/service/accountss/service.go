package accountss

import (
	"context"
	"gappsvc/internal/entity"
)

func New(
	accountsR accountsRepo,
) *Service {
	return &Service{
		accountsR: accountsR,
	}
}

type Service struct {
	accountsR accountsRepo
}

type accountsRepo interface {
	GetOrCreate(ctx context.Context, email string) (*entity.Account, error)
}

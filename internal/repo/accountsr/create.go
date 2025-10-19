package accountsr

import (
	"context"
	"gappsvc/internal/entity"
)

func (r *Repo) Create(ctx context.Context, email string) (*entity.Account, error) {
	const query = `insert into accounts (email) values ($1) returning *`
	account := new(entity.Account)
	if err := r.db.GetContext(ctx, account, query, email); err != nil {
		return nil, err
	}
	return account, nil
}

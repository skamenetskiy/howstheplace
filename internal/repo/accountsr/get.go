package accountsr

import (
	"context"
	"database/sql"
	"errors"
	"gappsvc/internal/entity"
)

func (r *Repo) GetOrCreate(ctx context.Context, email string) (*entity.Account, error) {
	account, err := r.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if account != nil {
		return account, nil
	}
	return r.Create(ctx, email)
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (*entity.Account, error) {
	const query = `select * from accounts where email = $1`
	return r.Get(ctx, query, email)
}

func (r *Repo) GetByID(ctx context.Context, id int64) (*entity.Account, error) {
	const query = `select * from accounts where id = $1`
	return r.Get(ctx, query, id)
}

func (r *Repo) Get(ctx context.Context, query string, args ...any) (*entity.Account, error) {
	account := new(entity.Account)
	if err := r.db.GetContext(ctx, account, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return account, nil
}

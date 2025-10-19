package accountss

import (
	"context"

	"github.com/pkg/errors"
)

func (s *Service) LoginStart(ctx context.Context, email string) (string, error) {
	account, err := s.accountsR.GetOrCreate(ctx, email)
	if err != nil {
		return "", errors.Wrap(err, "failed to init account")
	}

}

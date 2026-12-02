package users_service

import (
	"context"

	"github.com/google/uuid"
)

func (s *UsersService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return s.usersRepository.DeleteUser(ctx, id)
}

package game

import (
	"context"

	"durak-server/internal/modules/game/domain"
)

type Repository interface {
	FindRoomByID(ctx context.Context, ID string) (*domain.Room, error)
}

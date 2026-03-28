package leaderboard

import (
	"context"

	"github.com/polypups/polypups/internal/db"
)

type Store interface {
	ListLeaderboard(ctx context.Context, arg db.ListLeaderboardParams) ([]db.ListLeaderboardRow, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) List(ctx context.Context, limit, offset int32) ([]db.ListLeaderboardRow, error) {
	return s.store.ListLeaderboard(ctx, db.ListLeaderboardParams{Limit: limit, Offset: offset})
}

package badges

import (
	"context"

	"github.com/polypups/polypups/internal/db"
)

type Store interface {
	GetBadgeStats(ctx context.Context, userID int64) (db.GetBadgeStatsRow, error)
	ListRecentSnipeOutcomes(ctx context.Context, arg db.ListRecentSnipeOutcomesParams) ([]db.ListRecentSnipeOutcomesRow, error)
	GetUserBadges(ctx context.Context, userID int64) ([]db.GetUserBadgesRow, error)
	CreateUserBadge(ctx context.Context, arg db.CreateUserBadgeParams) (db.UserBadge, error)
}

type Service struct {
	store  Store
	engine *Engine
}

func NewService(store Store, engine *Engine) *Service {
	return &Service{store: store, engine: engine}
}

func (s *Service) AwardBadges(ctx context.Context, userID int64) ([]db.UserBadge, error) {
	statsRow, err := s.store.GetBadgeStats(ctx, userID)
	if err != nil {
		return nil, err
	}
	outcomes, err := s.store.ListRecentSnipeOutcomes(ctx, db.ListRecentSnipeOutcomesParams{UserID: userID, Limit: 6})
	if err != nil {
		return nil, err
	}
	snipeSuccesses := 0
	snipeStreak := 0
	for idx, outcome := range outcomes {
		if outcome.Success {
			snipeSuccesses++
			if idx == snipeStreak {
				snipeStreak++
			}
		}
		if idx == snipeStreak && !outcome.Success {
			break
		}
	}

	stats := Stats{
		HasBigSpender:     statsRow.HasBigSpender,
		HasLoneWolf:       statsRow.HasLoneWolf,
		HasInstigator:     statsRow.HasInstigator,
		HasProphet:        statsRow.HasProphet,
		HasCaptainObvious: statsRow.HasCaptainObvious,
		HasPhilanthropist: statsRow.HasPhilanthropist,
		SnipeAttempts:     len(outcomes),
		SnipeSuccesses:    snipeSuccesses,
		SnipeStreak:       snipeStreak,
	}

	defs, err := s.engine.Evaluate(stats)
	if err != nil {
		return nil, err
	}

	existing, err := s.store.GetUserBadges(ctx, userID)
	if err != nil {
		return nil, err
	}
	owned := make(map[string]struct{}, len(existing))
	for _, badge := range existing {
		owned[badge.BadgeID] = struct{}{}
	}

	var awarded []db.UserBadge
	for _, def := range defs {
		if _, ok := owned[def.ID]; ok {
			continue
		}
		badge, err := s.store.CreateUserBadge(ctx, db.CreateUserBadgeParams{UserID: userID, BadgeID: def.ID})
		if err != nil {
			return nil, err
		}
		awarded = append(awarded, badge)
	}
	return awarded, nil
}

func (s *Service) List(ctx context.Context, userID int64) ([]db.GetUserBadgesRow, error) {
	return s.store.GetUserBadges(ctx, userID)
}

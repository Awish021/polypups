package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgconn"
	"github.com/polypups/polypups/internal/db"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserStore interface {
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	ListUsers(ctx context.Context) ([]db.ListUsersRow, error)
	GetGlobalSettings(ctx context.Context) (db.GlobalSetting, error)
	CreateDailyAllowanceClaim(ctx context.Context, arg db.CreateDailyAllowanceClaimParams) (db.DailyAllowanceClaim, error)
	AddUserCoins(ctx context.Context, arg db.AddUserCoinsParams) (db.User, error)
	CreateCoinLedgerEntry(ctx context.Context, arg db.CreateCoinLedgerEntryParams) (db.CoinLedger, error)
}

type Service struct {
	store UserStore
	token *TokenMaker
}

type RegisterRequest struct {
	Email       string
	Password    string
	AvatarEmoji string
}

type LoginRequest struct {
	Email    string
	Password string
}

func NewService(store UserStore, tokenMaker *TokenMaker) *Service {
	return &Service{store: store, token: tokenMaker}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (db.User, string, error) {
	hash, err := HashPassword(req.Password)
	if err != nil {
		return db.User{}, "", err
	}

	user, err := s.store.CreateUser(ctx, db.CreateUserParams{
		GroupID:      sql.NullInt64{Valid: false},
		Email:        req.Email,
		PasswordHash: hash,
		Role:         "user",
		AvatarEmoji:  req.AvatarEmoji,
		CoinsBalance: 10,
		Streak:       0,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return db.User{}, "", ErrEmailTaken
		}
		return db.User{}, "", err
	}

	token, err := s.token.CreateToken(user.ID, user.Role)
	if err != nil {
		return db.User{}, "", err
	}

	return user, token, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (db.User, string, error) {
	user, err := s.store.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return db.User{}, "", ErrInvalidCredentials
		}
		return db.User{}, "", err
	}

	if err := VerifyPassword(user.PasswordHash, req.Password); err != nil {
		return db.User{}, "", ErrInvalidCredentials
	}

	settings, err := s.store.GetGlobalSettings(ctx)
	if err != nil {
		return db.User{}, "", err
	}

	claimDate := time.Now().UTC().Truncate(24 * time.Hour)
	_, err = s.store.CreateDailyAllowanceClaim(ctx, db.CreateDailyAllowanceClaimParams{
		UserID:    user.ID,
		ClaimDate: claimDate,
		Amount:    settings.DailyAllowance,
	})
	if err == nil {
		user, err = s.store.AddUserCoins(ctx, db.AddUserCoinsParams{ID: user.ID, CoinsBalance: settings.DailyAllowance})
		if err != nil {
			return db.User{}, "", err
		}
		_, err = s.store.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
			UserID:    user.ID,
			MarketID:  sql.NullInt64{Valid: false},
			EntryType: "allowance",
			Amount:    settings.DailyAllowance,
		})
		if err != nil {
			return db.User{}, "", err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return db.User{}, "", err
	}

	token, err := s.token.CreateToken(user.ID, user.Role)
	if err != nil {
		return db.User{}, "", err
	}

	return user, token, nil
}

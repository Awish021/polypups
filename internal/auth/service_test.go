package auth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgconn"
	"github.com/polypups/polypups/internal/db"
)

func TestServiceRegister(t *testing.T) {
	store := &stubStore{
		CreateUserFunc: func(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
			if arg.Email != "player@game.io" {
				t.Fatalf("unexpected email: %q", arg.Email)
			}
			return db.User{
				ID:          1,
				Email:       arg.Email,
				Role:        arg.Role,
				AvatarEmoji: arg.AvatarEmoji,
			}, nil
		},
	}
	service := NewService(store, NewTokenMaker("secret", time.Minute))

	user, token, err := service.Register(context.Background(), RegisterRequest{
		Email:       "player@game.io",
		Password:    "password123",
		AvatarEmoji: "🎯",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Email != "player@game.io" {
		t.Fatalf("expected returned email, got %q", user.Email)
	}

	if token == "" {
		t.Fatalf("expected token to be issued")
	}
}

func TestServiceRegisterDuplicate(t *testing.T) {
	store := &stubStore{
		CreateUserFunc: func(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
			return db.User{}, &pgconn.PgError{Code: "23505"}
		},
	}
	service := NewService(store, NewTokenMaker("secret", time.Minute))

	_, _, err := service.Register(context.Background(), RegisterRequest{
		Email:       "player@game.io",
		Password:    "password123",
		AvatarEmoji: "🎯",
	})
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func TestServiceLoginSuccess(t *testing.T) {
	hash, _ := HashPassword("hunter2")
	store := &stubStore{
		GetUserByEmailFunc: func(ctx context.Context, email string) (db.User, error) {
			return db.User{ID: 7, Email: email, PasswordHash: hash, Role: "user"}, nil
		},
		GetGlobalSettingsFunc: func(ctx context.Context) (db.GlobalSetting, error) {
			return db.GlobalSetting{DailyAllowance: 10}, nil
		},
		CreateDailyAllowanceClaimFunc: func(ctx context.Context, arg db.CreateDailyAllowanceClaimParams) (db.DailyAllowanceClaim, error) {
			return db.DailyAllowanceClaim{ID: 1, UserID: arg.UserID, Amount: arg.Amount}, nil
		},
		AddUserCoinsFunc: func(ctx context.Context, arg db.AddUserCoinsParams) (db.User, error) {
			return db.User{ID: arg.ID, CoinsBalance: 10, Role: "user"}, nil
		},
		CreateCoinLedgerEntryFunc: func(ctx context.Context, arg db.CreateCoinLedgerEntryParams) (db.CoinLedger, error) {
			return db.CoinLedger{ID: 1, UserID: arg.UserID, Amount: arg.Amount}, nil
		},
	}
	service := NewService(store, NewTokenMaker("secret", time.Minute))

	user, token, err := service.Login(context.Background(), LoginRequest{Email: "hello@world", Password: "hunter2"})
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}

	if user.ID != 7 {
		t.Fatalf("expected id 7, got %d", user.ID)
	}

	if token == "" {
		t.Fatalf("expected token from login")
	}
}

func TestServiceLoginInvalidPassword(t *testing.T) {
	hash, _ := HashPassword("hunter2")
	store := &stubStore{
		GetUserByEmailFunc: func(ctx context.Context, email string) (db.User, error) {
			return db.User{ID: 7, Email: email, PasswordHash: hash, Role: "user"}, nil
		},
		GetGlobalSettingsFunc: func(ctx context.Context) (db.GlobalSetting, error) {
			return db.GlobalSetting{DailyAllowance: 10}, nil
		},
		CreateDailyAllowanceClaimFunc: func(ctx context.Context, arg db.CreateDailyAllowanceClaimParams) (db.DailyAllowanceClaim, error) {
			return db.DailyAllowanceClaim{}, sql.ErrNoRows
		},
	}
	service := NewService(store, NewTokenMaker("secret", time.Minute))

	_, _, err := service.Login(context.Background(), LoginRequest{Email: "hello@world", Password: "wrong"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}

func TestServiceLoginMissingUser(t *testing.T) {
	store := &stubStore{
		GetUserByEmailFunc: func(ctx context.Context, email string) (db.User, error) {
			return db.User{}, sql.ErrNoRows
		},
	}
	service := NewService(store, NewTokenMaker("secret", time.Minute))

	_, _, err := service.Login(context.Background(), LoginRequest{Email: "missing@game", Password: "password"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials for missing user, got %v", err)
	}
}

type stubStore struct {
	CreateUserFunc                func(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUserByEmailFunc            func(ctx context.Context, email string) (db.User, error)
	ListUsersFunc                 func(ctx context.Context) ([]db.ListUsersRow, error)
	GetGlobalSettingsFunc         func(ctx context.Context) (db.GlobalSetting, error)
	CreateDailyAllowanceClaimFunc func(ctx context.Context, arg db.CreateDailyAllowanceClaimParams) (db.DailyAllowanceClaim, error)
	AddUserCoinsFunc              func(ctx context.Context, arg db.AddUserCoinsParams) (db.User, error)
	CreateCoinLedgerEntryFunc     func(ctx context.Context, arg db.CreateCoinLedgerEntryParams) (db.CoinLedger, error)
}

func (s *stubStore) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	if s.CreateUserFunc != nil {
		return s.CreateUserFunc(ctx, arg)
	}
	return db.User{}, errors.New("not implemented")
}

func (s *stubStore) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	if s.GetUserByEmailFunc != nil {
		return s.GetUserByEmailFunc(ctx, email)
	}
	return db.User{}, errors.New("not implemented")
}

func (s *stubStore) ListUsers(ctx context.Context) ([]db.ListUsersRow, error) {
	if s.ListUsersFunc != nil {
		return s.ListUsersFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

func (s *stubStore) GetGlobalSettings(ctx context.Context) (db.GlobalSetting, error) {
	if s.GetGlobalSettingsFunc != nil {
		return s.GetGlobalSettingsFunc(ctx)
	}
	return db.GlobalSetting{DailyAllowance: 10}, nil
}

func (s *stubStore) CreateDailyAllowanceClaim(ctx context.Context, arg db.CreateDailyAllowanceClaimParams) (db.DailyAllowanceClaim, error) {
	if s.CreateDailyAllowanceClaimFunc != nil {
		return s.CreateDailyAllowanceClaimFunc(ctx, arg)
	}
	return db.DailyAllowanceClaim{}, sql.ErrNoRows
}

func (s *stubStore) AddUserCoins(ctx context.Context, arg db.AddUserCoinsParams) (db.User, error) {
	if s.AddUserCoinsFunc != nil {
		return s.AddUserCoinsFunc(ctx, arg)
	}
	return db.User{}, errors.New("not implemented")
}

func (s *stubStore) CreateCoinLedgerEntry(ctx context.Context, arg db.CreateCoinLedgerEntryParams) (db.CoinLedger, error) {
	if s.CreateCoinLedgerEntryFunc != nil {
		return s.CreateCoinLedgerEntryFunc(ctx, arg)
	}
	return db.CoinLedger{}, errors.New("not implemented")
}

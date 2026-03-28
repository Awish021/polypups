package prediction

import (
	"context"
	"database/sql"
	"errors"

	"github.com/polypups/polypups/internal/db"
)

const (
	StatusDraft  = "draft"
	StatusActive = "active"
	StatusClosed = "closed"
)

var (
	ErrActiveQuestionExists = errors.New("another question is already active")
	ErrQuestionNotActive    = errors.New("question is not active")
	ErrQuestionClosed       = errors.New("question is already closed")
	ErrQuestionNotDraft     = errors.New("question is not in draft state")
	ErrCannotDeleteActive   = errors.New("cannot delete an active question")
	ErrInvalidOptions       = errors.New("question must include between 2 and 6 options")
	ErrInvalidBetAmount     = errors.New("bet amount is outside the configured range")
	ErrInsufficientCoins    = errors.New("insufficient coin balance")
	ErrAlreadyResolved      = errors.New("question is already resolved")
	ErrQuestionNotClosed    = errors.New("question is not closed")
	ErrQuestionNotResolved  = errors.New("question is not resolved")
)

type CreateQuestionInput struct {
	CreatorID   int64
	Slug        string
	Title       string
	Description string
	Status      string
	Options     []string
}

type UpdateQuestionInput struct {
	Title       string
	Description string
}

type Store interface {
	CreateQuestion(ctx context.Context, payload CreateQuestionInput) (db.Market, error)
	GetQuestion(ctx context.Context, slug string) (db.Market, error)
	ListQuestions(ctx context.Context) ([]db.Market, error)
	ListQuestionOptions(ctx context.Context, slug string) ([]db.MarketOption, error)
	UpdateQuestion(ctx context.Context, slug string, payload UpdateQuestionInput) (db.Market, error)
	UpdateQuestionStatus(ctx context.Context, slug, status string) (db.Market, error)
	DeleteQuestion(ctx context.Context, slug string) error
	GetActiveQuestion(ctx context.Context) (db.Market, error)
	ActivateQuestion(ctx context.Context, slug string) (db.Market, error)
	SubmitParticipation(ctx context.Context, userID int64, slug string, payload ParticipationInput) (db.MarketParticipation, error)
	ResolveQuestion(ctx context.Context, slug string) (ResolutionSummary, error)
	GetRevealSummary(ctx context.Context, slug string) (RevealSummary, error)
}

type ParticipationInput struct {
	VoteOptionID      int64
	BetOptionID       int64
	BetAmount         int32
	SnipeTargetUserID sql.NullInt64
	SnipeOptionID     sql.NullInt64
}

type QuestionWithOptions struct {
	Question db.Market
	Options  []db.MarketOption
}

type ResolutionSummary struct {
	Question        db.Market
	WinningOptionID int64
	TotalBetCoins   int32
	CreatorFeeCoins int32
	NetPoolCoins    int32
}

type RevealParticipant struct {
	UserID            int64
	Handle            string
	AvatarEmoji       string
	VoteOptionID      int64
	BetOptionID       int64
	BetAmount         int32
	PayoutCoins       int32
	WonBet            bool
	SnipeTargetUserID sql.NullInt64
	SnipeOptionID     sql.NullInt64
	SuccessfulSnipe   bool
}

type RevealSummary struct {
	Question      db.Market
	Options       []db.MarketOption
	Participants  []RevealParticipant
	WinningOption int64
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) CreateQuestion(ctx context.Context, slug, title, description string) (db.Market, error) {
	return s.CreateQuestionWithOptions(ctx, 1, slug, title, description, []string{"Yes", "No"})
}

func (s *Service) CreateQuestionWithOptions(ctx context.Context, creatorID int64, slug, title, description string, options []string) (db.Market, error) {
	if len(options) < 2 || len(options) > 6 {
		return db.Market{}, ErrInvalidOptions
	}
	return s.store.CreateQuestion(ctx, CreateQuestionInput{
		CreatorID:   creatorID,
		Slug:        slug,
		Title:       title,
		Description: description,
		Status:      StatusDraft,
		Options:     options,
	})
}

func (s *Service) GetQuestion(ctx context.Context, slug string) (db.Market, error) {
	return s.store.GetQuestion(ctx, slug)
}

func (s *Service) GetQuestionWithOptions(ctx context.Context, slug string) (QuestionWithOptions, error) {
	question, err := s.store.GetQuestion(ctx, slug)
	if err != nil {
		return QuestionWithOptions{}, err
	}
	options, err := s.store.ListQuestionOptions(ctx, slug)
	if err != nil {
		return QuestionWithOptions{}, err
	}
	return QuestionWithOptions{Question: question, Options: options}, nil
}

func (s *Service) UpdateQuestion(ctx context.Context, slug, title, description string) (db.Market, error) {
	question, err := s.store.GetQuestion(ctx, slug)
	if err != nil {
		return db.Market{}, err
	}
	if question.Status != StatusDraft {
		return db.Market{}, ErrQuestionNotDraft
	}
	return s.store.UpdateQuestion(ctx, slug, UpdateQuestionInput{Title: title, Description: description})
}

func (s *Service) DeleteQuestion(ctx context.Context, slug string) error {
	question, err := s.store.GetQuestion(ctx, slug)
	if err != nil {
		return err
	}
	if question.Status == StatusActive {
		return ErrCannotDeleteActive
	}
	return s.store.DeleteQuestion(ctx, slug)
}

func (s *Service) ActivateQuestion(ctx context.Context, slug string) (db.Market, error) {
	question, err := s.store.GetQuestion(ctx, slug)
	if err != nil {
		return db.Market{}, err
	}
	if question.Status == StatusActive {
		return question, nil
	}
	if question.Status == StatusClosed {
		return db.Market{}, ErrQuestionClosed
	}
	updated, err := s.store.ActivateQuestion(ctx, slug)
	if err != nil {
		if errors.Is(err, ErrActiveQuestionExists) {
			return db.Market{}, ErrActiveQuestionExists
		}
		return db.Market{}, err
	}
	return updated, nil
}

func (s *Service) CloseQuestion(ctx context.Context, slug string) (db.Market, error) {
	question, err := s.store.GetQuestion(ctx, slug)
	if err != nil {
		return db.Market{}, err
	}
	if question.Status != StatusActive {
		return db.Market{}, ErrQuestionNotActive
	}
	return s.store.UpdateQuestionStatus(ctx, slug, StatusClosed)
}

func (s *Service) ListQuestions(ctx context.Context) ([]db.Market, error) {
	return s.store.ListQuestions(ctx)
}

func (s *Service) GetActiveQuestion(ctx context.Context) (db.Market, error) {
	return s.store.GetActiveQuestion(ctx)
}

func (s *Service) ListQuestionOptions(ctx context.Context, slug string) ([]db.MarketOption, error) {
	return s.store.ListQuestionOptions(ctx, slug)
}

func (s *Service) SubmitParticipation(ctx context.Context, userID int64, slug string, payload ParticipationInput) (db.MarketParticipation, error) {
	return s.store.SubmitParticipation(ctx, userID, slug, payload)
}

func (s *Service) ResolveQuestion(ctx context.Context, slug string) (ResolutionSummary, error) {
	return s.store.ResolveQuestion(ctx, slug)
}

func (s *Service) GetRevealSummary(ctx context.Context, slug string) (RevealSummary, error) {
	return s.store.GetRevealSummary(ctx, slug)
}

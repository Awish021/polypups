package prediction

import (
	"context"
	"errors"
	"testing"

	"github.com/polypups/polypups/internal/db"
)

func TestPredictionServiceActivateFailsWhenActiveQuestionExists(t *testing.T) {
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusDraft}, nil
		},
		ActivateQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{}, ErrActiveQuestionExists
		},
	}
	svc := NewService(store)
	if _, err := svc.ActivateQuestion(context.Background(), "new-question"); !errors.Is(err, ErrActiveQuestionExists) {
		t.Fatalf("expected ErrActiveQuestionExists, got %v", err)
	}
}

func TestPredictionServiceActivateSetsStatusWhenNoOtherActive(t *testing.T) {
	var updatedStatus string
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusDraft}, nil
		},
		UpdateQuestionStatusFunc: func(ctx context.Context, slug, status string) (db.Market, error) {
			updatedStatus = status
			return db.Market{Slug: slug, Status: status}, nil
		},
		ActivateQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			updatedStatus = StatusActive
			return db.Market{Slug: slug, Status: StatusActive}, nil
		},
	}
	svc := NewService(store)
	market, err := svc.ActivateQuestion(context.Background(), "new-slug")
	if err != nil {
		t.Fatalf("unexpected error activating: %v", err)
	}
	if market.Status != StatusActive {
		t.Fatalf("expected status %s, got %s", StatusActive, market.Status)
	}
	if updatedStatus != StatusActive {
		t.Fatalf("expected UpdateQuestionStatus called with %s, got %s", StatusActive, updatedStatus)
	}
}

func TestPredictionServiceCloseActiveQuestion(t *testing.T) {
	var updatedStatus string
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusActive}, nil
		},
		UpdateQuestionStatusFunc: func(ctx context.Context, slug, status string) (db.Market, error) {
			updatedStatus = status
			return db.Market{Slug: slug, Status: status}, nil
		},
	}
	svc := NewService(store)
	market, err := svc.CloseQuestion(context.Background(), "closing-slug")
	if err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
	if market.Status != StatusClosed {
		t.Fatalf("expected status %s, got %s", StatusClosed, market.Status)
	}
	if updatedStatus != StatusClosed {
		t.Fatalf("expected closed status recorded, got %s", updatedStatus)
	}
}

func TestPredictionServiceCloseRejectsWhenNotActive(t *testing.T) {
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusDraft}, nil
		},
	}
	svc := NewService(store)
	if _, err := svc.CloseQuestion(context.Background(), "still-draft"); !errors.Is(err, ErrQuestionNotActive) {
		t.Fatalf("expected ErrQuestionNotActive, got %v", err)
	}
}

func TestPredictionServiceCreateQuestionDefaultsToDraft(t *testing.T) {
	var createdStatus string
	store := &stubStore{
		CreateQuestionFunc: func(ctx context.Context, payload CreateQuestionInput) (db.Market, error) {
			createdStatus = payload.Status
			return db.Market{Slug: payload.Slug, Title: payload.Title, Description: payload.Description, Status: payload.Status}, nil
		},
	}
	svc := NewService(store)
	market, err := svc.CreateQuestion(context.Background(), "create-slug", "title", "description")
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if market.Status != StatusDraft {
		t.Fatalf("expected draft status, got %s", market.Status)
	}
	if createdStatus != StatusDraft {
		t.Fatalf("expected CreateQuestion payload status %s, got %s", StatusDraft, createdStatus)
	}
}

func TestPredictionServiceUpdateRejectsNonDraft(t *testing.T) {
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusActive}, nil
		},
	}
	svc := NewService(store)
	if _, err := svc.UpdateQuestion(context.Background(), "slug", "title", "description"); !errors.Is(err, ErrQuestionNotDraft) {
		t.Fatalf("expected ErrQuestionNotDraft, got %v", err)
	}
}

func TestPredictionServiceDeleteActiveQuestionFails(t *testing.T) {
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusActive}, nil
		},
	}
	svc := NewService(store)
	if err := svc.DeleteQuestion(context.Background(), "slug"); !errors.Is(err, ErrCannotDeleteActive) {
		t.Fatalf("expected ErrCannotDeleteActive, got %v", err)
	}
}

func TestPredictionServiceActivateClosedQuestion(t *testing.T) {
	store := &stubStore{
		GetQuestionFunc: func(ctx context.Context, slug string) (db.Market, error) {
			return db.Market{Slug: slug, Status: StatusClosed}, nil
		},
	}
	svc := NewService(store)
	if _, err := svc.ActivateQuestion(context.Background(), "slug"); !errors.Is(err, ErrQuestionClosed) {
		t.Fatalf("expected ErrQuestionClosed, got %v", err)
	}
}

type stubStore struct {
	CreateQuestionFunc       func(ctx context.Context, payload CreateQuestionInput) (db.Market, error)
	GetQuestionFunc          func(ctx context.Context, slug string) (db.Market, error)
	ListQuestionsFunc        func(ctx context.Context) ([]db.Market, error)
	UpdateQuestionFunc       func(ctx context.Context, slug string, payload UpdateQuestionInput) (db.Market, error)
	UpdateQuestionStatusFunc func(ctx context.Context, slug, status string) (db.Market, error)
	DeleteQuestionFunc       func(ctx context.Context, slug string) error
	GetActiveQuestionFunc    func(ctx context.Context) (db.Market, error)
	ActivateQuestionFunc     func(ctx context.Context, slug string) (db.Market, error)
	ListQuestionOptionsFunc  func(ctx context.Context, slug string) ([]db.MarketOption, error)
	SubmitParticipationFunc  func(ctx context.Context, userID int64, slug string, payload ParticipationInput) (db.MarketParticipation, error)
	ResolveQuestionFunc      func(ctx context.Context, slug string) (ResolutionSummary, error)
	GetRevealSummaryFunc     func(ctx context.Context, slug string) (RevealSummary, error)
}

func (s *stubStore) CreateQuestion(ctx context.Context, payload CreateQuestionInput) (db.Market, error) {
	if fn := s.CreateQuestionFunc; fn != nil {
		return fn(ctx, payload)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) GetQuestion(ctx context.Context, slug string) (db.Market, error) {
	if fn := s.GetQuestionFunc; fn != nil {
		return fn(ctx, slug)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) ListQuestions(ctx context.Context) ([]db.Market, error) {
	if fn := s.ListQuestionsFunc; fn != nil {
		return fn(ctx)
	}
	return nil, errors.New("not implemented")
}

func (s *stubStore) UpdateQuestion(ctx context.Context, slug string, payload UpdateQuestionInput) (db.Market, error) {
	if fn := s.UpdateQuestionFunc; fn != nil {
		return fn(ctx, slug, payload)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) UpdateQuestionStatus(ctx context.Context, slug, status string) (db.Market, error) {
	if fn := s.UpdateQuestionStatusFunc; fn != nil {
		return fn(ctx, slug, status)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) DeleteQuestion(ctx context.Context, slug string) error {
	if fn := s.DeleteQuestionFunc; fn != nil {
		return fn(ctx, slug)
	}
	return errors.New("not implemented")
}

func (s *stubStore) GetActiveQuestion(ctx context.Context) (db.Market, error) {
	if fn := s.GetActiveQuestionFunc; fn != nil {
		return fn(ctx)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) ActivateQuestion(ctx context.Context, slug string) (db.Market, error) {
	if fn := s.ActivateQuestionFunc; fn != nil {
		return fn(ctx, slug)
	}
	return db.Market{}, errors.New("not implemented")
}

func (s *stubStore) ListQuestionOptions(ctx context.Context, slug string) ([]db.MarketOption, error) {
	if fn := s.ListQuestionOptionsFunc; fn != nil {
		return fn(ctx, slug)
	}
	return nil, errors.New("not implemented")
}

func (s *stubStore) SubmitParticipation(ctx context.Context, userID int64, slug string, payload ParticipationInput) (db.MarketParticipation, error) {
	if fn := s.SubmitParticipationFunc; fn != nil {
		return fn(ctx, userID, slug, payload)
	}
	return db.MarketParticipation{}, errors.New("not implemented")
}

func (s *stubStore) ResolveQuestion(ctx context.Context, slug string) (ResolutionSummary, error) {
	if fn := s.ResolveQuestionFunc; fn != nil {
		return fn(ctx, slug)
	}
	return ResolutionSummary{}, errors.New("not implemented")
}

func (s *stubStore) GetRevealSummary(ctx context.Context, slug string) (RevealSummary, error) {
	if fn := s.GetRevealSummaryFunc; fn != nil {
		return fn(ctx, slug)
	}
	return RevealSummary{}, errors.New("not implemented")
}

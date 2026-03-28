package prediction

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/polypups/polypups/internal/db"
)

type dbStore struct {
	queries *db.Queries
	db      *sql.DB
}

func NewDBStore(dbConn *sql.DB, queries *db.Queries) Store {
	return &dbStore{queries: queries, db: dbConn}
}

func (s *dbStore) CreateQuestion(ctx context.Context, payload CreateQuestionInput) (db.Market, error) {
	var market db.Market
	err := s.execTx(ctx, func(q *db.Queries) error {
		created, err := q.CreateMarket(ctx, db.CreateMarketParams{
			Slug:        payload.Slug,
			Title:       payload.Title,
			Description: payload.Description,
			Status:      payload.Status,
			CreatorID:   payload.CreatorID,
		})
		if err != nil {
			return err
		}
		for idx, option := range payload.Options {
			if _, err := q.CreateMarketOption(ctx, db.CreateMarketOptionParams{
				MarketID: created.ID,
				Position: int16(idx + 1),
				Label:    option,
			}); err != nil {
				return err
			}
		}
		market = created
		return nil
	})
	return market, err
}

func (s *dbStore) GetQuestion(ctx context.Context, slug string) (db.Market, error) {
	return s.queries.GetMarket(ctx, slug)
}

func (s *dbStore) ListQuestions(ctx context.Context) ([]db.Market, error) {
	return s.queries.ListMarkets(ctx)
}

func (s *dbStore) ListQuestionOptions(ctx context.Context, slug string) ([]db.MarketOption, error) {
	return s.queries.ListMarketOptionsBySlug(ctx, slug)
}

func (s *dbStore) UpdateQuestion(ctx context.Context, slug string, payload UpdateQuestionInput) (db.Market, error) {
	return s.queries.UpdateMarket(ctx, db.UpdateMarketParams{
		Slug:        slug,
		Title:       payload.Title,
		Description: payload.Description,
	})
}

func (s *dbStore) UpdateQuestionStatus(ctx context.Context, slug, status string) (db.Market, error) {
	return s.queries.UpdateMarketStatus(ctx, db.UpdateMarketStatusParams{
		Slug:   slug,
		Status: status,
	})
}

func (s *dbStore) DeleteQuestion(ctx context.Context, slug string) error {
	_, err := s.queries.DeleteMarket(ctx, slug)
	return err
}

func (s *dbStore) GetActiveQuestion(ctx context.Context) (db.Market, error) {
	return s.queries.GetActiveMarket(ctx)
}

func (s *dbStore) ActivateQuestion(ctx context.Context, slug string) (db.Market, error) {
	var result db.Market
	err := s.execTx(ctx, func(q *db.Queries) error {
		if _, err := q.GetMarketForUpdate(ctx, slug); err != nil {
			return err
		}
		settings, err := q.GetGlobalSettings(ctx)
		if err != nil {
			return err
		}
		active, err := q.GetActiveMarketForUpdate(ctx)
		if err == nil && active.Slug != slug {
			return ErrActiveQuestionExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		closesAt := sql.NullTime{Time: time.Now().UTC().Add(time.Duration(settings.DefaultQuestionDurationMinutes) * time.Minute), Valid: true}
		updated, err := q.ActivateMarket(ctx, db.ActivateMarketParams{
			Slug:     slug,
			ClosesAt: closesAt,
		})
		if err != nil {
			if db.IsUniqueViolation(err, "markets_active_unique") {
				return ErrActiveQuestionExists
			}
			return err
		}
		result = updated
		return nil
	})
	return result, err
}

func (s *dbStore) SubmitParticipation(ctx context.Context, userID int64, slug string, payload ParticipationInput) (db.MarketParticipation, error) {
	var participation db.MarketParticipation
	err := s.execTx(ctx, func(q *db.Queries) error {
		question, err := q.GetMarketForUpdate(ctx, slug)
		if err != nil {
			return err
		}
		if question.Status != StatusActive {
			return ErrQuestionNotActive
		}

		settings, err := q.GetGlobalSettings(ctx)
		if err != nil {
			return err
		}
		if payload.BetAmount < settings.MinBet || payload.BetAmount > settings.MaxBet {
			return ErrInvalidBetAmount
		}

		options, err := q.ListMarketOptionsByMarketID(ctx, question.ID)
		if err != nil {
			return err
		}
		validOptions := make(map[int64]struct{}, len(options))
		for _, option := range options {
			validOptions[option.ID] = struct{}{}
		}
		if _, ok := validOptions[payload.VoteOptionID]; !ok {
			return ErrInvalidOptions
		}
		if _, ok := validOptions[payload.BetOptionID]; !ok {
			return ErrInvalidOptions
		}
		if payload.SnipeOptionID.Valid {
			if _, ok := validOptions[payload.SnipeOptionID.Int64]; !ok {
				return ErrInvalidOptions
			}
		}

		previousBet := int32(0)
		existing, err := q.GetParticipation(ctx, db.GetParticipationParams{MarketID: question.ID, UserID: userID})
		if err == nil {
			previousBet = existing.BetAmount
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		delta := payload.BetAmount - previousBet
		if delta > 0 {
			user, err := q.GetUserByID(ctx, userID)
			if err != nil {
				return err
			}
			if user.CoinsBalance < delta {
				return ErrInsufficientCoins
			}
			if _, err := q.AddUserCoins(ctx, db.AddUserCoinsParams{ID: userID, CoinsBalance: -delta}); err != nil {
				return err
			}
			if _, err := q.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
				UserID:    userID,
				MarketID:  sql.NullInt64{Int64: question.ID, Valid: true},
				EntryType: "bet",
				Amount:    -delta,
			}); err != nil {
				return err
			}
		} else if delta < 0 {
			refund := -delta
			if _, err := q.AddUserCoins(ctx, db.AddUserCoinsParams{ID: userID, CoinsBalance: refund}); err != nil {
				return err
			}
			if _, err := q.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
				UserID:    userID,
				MarketID:  sql.NullInt64{Int64: question.ID, Valid: true},
				EntryType: "refund",
				Amount:    refund,
			}); err != nil {
				return err
			}
		}

		participation, err = q.UpsertParticipation(ctx, db.UpsertParticipationParams{
			MarketID:          question.ID,
			UserID:            userID,
			VoteOptionID:      payload.VoteOptionID,
			BetOptionID:       payload.BetOptionID,
			BetAmount:         payload.BetAmount,
			SnipeTargetUserID: payload.SnipeTargetUserID,
			SnipeOptionID:     payload.SnipeOptionID,
		})
		return err
	})
	return participation, err
}

func (s *dbStore) ResolveQuestion(ctx context.Context, slug string) (ResolutionSummary, error) {
	var summary ResolutionSummary
	err := s.execTx(ctx, func(q *db.Queries) error {
		question, err := q.GetMarketForUpdate(ctx, slug)
		if err != nil {
			return err
		}
		if question.Status != StatusClosed {
			return ErrQuestionNotClosed
		}
		if question.ResolvedAt.Valid {
			return ErrAlreadyResolved
		}

		participations, err := q.ListParticipationsByMarketID(ctx, question.ID)
		if err != nil {
			return err
		}
		settings, err := q.GetGlobalSettings(ctx)
		if err != nil {
			return err
		}

		voteCounts := make(map[int64]int)
		var totalBet int32
		for _, p := range participations {
			voteCounts[p.VoteOptionID]++
			totalBet += p.BetAmount
		}

		winningOptionID, hasWinner := winningOption(voteCounts)
		creatorFee := (totalBet * settings.CreatorFeePercent) / 100
		netPool := totalBet - creatorFee

		if creatorFee > 0 {
			if _, err := q.AddUserCoins(ctx, db.AddUserCoinsParams{ID: question.CreatorID, CoinsBalance: creatorFee}); err != nil {
				return err
			}
			if _, err := q.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
				UserID:    question.CreatorID,
				MarketID:  sql.NullInt64{Int64: question.ID, Valid: true},
				EntryType: "creator_fee",
				Amount:    creatorFee,
			}); err != nil {
				return err
			}
		}

		winners := make([]db.MarketParticipation, 0)
		bettors := make([]db.MarketParticipation, 0)
		winningBetTotal := int32(0)
		for _, p := range participations {
			if p.BetAmount <= 0 {
				continue
			}
			bettors = append(bettors, p)
			if hasWinner && p.BetOptionID == winningOptionID {
				winners = append(winners, p)
				winningBetTotal += p.BetAmount
			}
		}

		if winningBetTotal > 0 {
			payouts := proportionalAllocation(winners, winningBetTotal, netPool)
			for _, payout := range payouts {
				if payout.amount <= 0 {
					continue
				}
				if _, err := q.AddUserCoins(ctx, db.AddUserCoinsParams{ID: payout.userID, CoinsBalance: payout.amount}); err != nil {
					return err
				}
				if _, err := q.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
					UserID:    payout.userID,
					MarketID:  sql.NullInt64{Int64: question.ID, Valid: true},
					EntryType: "payout",
					Amount:    payout.amount,
				}); err != nil {
					return err
				}
				if _, err := q.IncrementUserStreak(ctx, payout.userID); err != nil {
					return err
				}
			}
			winnerSet := map[int64]struct{}{}
			for _, w := range winners {
				winnerSet[w.UserID] = struct{}{}
			}
			for _, p := range bettors {
				if _, ok := winnerSet[p.UserID]; ok {
					continue
				}
				if _, err := q.SetUserStreak(ctx, db.SetUserStreakParams{ID: p.UserID, Streak: 0}); err != nil {
					return err
				}
			}
		} else if len(bettors) > 0 && netPool > 0 {
			refunds := proportionalAllocation(bettors, totalBet, netPool)
			for _, refund := range refunds {
				if refund.amount <= 0 {
					continue
				}
				if _, err := q.AddUserCoins(ctx, db.AddUserCoinsParams{ID: refund.userID, CoinsBalance: refund.amount}); err != nil {
					return err
				}
				if _, err := q.CreateCoinLedgerEntry(ctx, db.CreateCoinLedgerEntryParams{
					UserID:    refund.userID,
					MarketID:  sql.NullInt64{Int64: question.ID, Valid: true},
					EntryType: "refund",
					Amount:    refund.amount,
				}); err != nil {
					return err
				}
				if _, err := q.SetUserStreak(ctx, db.SetUserStreakParams{ID: refund.userID, Streak: 0}); err != nil {
					return err
				}
			}
		}

		winningNullable := sql.NullInt64{Valid: hasWinner, Int64: winningOptionID}
		resolvedQuestion, err := q.SetMarketResolution(ctx, db.SetMarketResolutionParams{
			ID:              question.ID,
			WinningOptionID: winningNullable,
			TotalBetCoins:   totalBet,
			CreatorFeeCoins: creatorFee,
			NetPoolCoins:    netPool,
		})
		if err != nil {
			return err
		}
		summary = ResolutionSummary{
			Question:        resolvedQuestion,
			WinningOptionID: winningOptionID,
			TotalBetCoins:   totalBet,
			CreatorFeeCoins: creatorFee,
			NetPoolCoins:    netPool,
		}
		return nil
	})
	return summary, err
}

func (s *dbStore) GetRevealSummary(ctx context.Context, slug string) (RevealSummary, error) {
	question, err := s.queries.GetMarket(ctx, slug)
	if err != nil {
		return RevealSummary{}, err
	}
	if !question.ResolvedAt.Valid || !question.WinningOptionID.Valid {
		return RevealSummary{}, ErrQuestionNotResolved
	}

	options, err := s.queries.ListMarketOptionsByMarketID(ctx, question.ID)
	if err != nil {
		return RevealSummary{}, err
	}
	participations, err := s.queries.ListParticipationsByMarketID(ctx, question.ID)
	if err != nil {
		return RevealSummary{}, err
	}
	ledgerEntries, err := s.queries.ListCoinLedgerByMarket(ctx, sql.NullInt64{Int64: question.ID, Valid: true})
	if err != nil {
		return RevealSummary{}, err
	}

	payoutByUser := map[int64]int32{}
	for _, entry := range ledgerEntries {
		if entry.EntryType == "payout" || entry.EntryType == "refund" {
			payoutByUser[entry.UserID] += entry.Amount
		}
	}
	voteByUser := map[int64]int64{}
	for _, participation := range participations {
		voteByUser[participation.UserID] = participation.VoteOptionID
	}

	userCache := map[int64]db.User{}
	participants := make([]RevealParticipant, 0, len(participations))
	for _, participation := range participations {
		user, ok := userCache[participation.UserID]
		if !ok {
			user, err = s.queries.GetUserByID(ctx, participation.UserID)
			if err != nil {
				return RevealSummary{}, err
			}
			userCache[participation.UserID] = user
		}
		snipeSuccess := false
		if participation.SnipeTargetUserID.Valid && participation.SnipeOptionID.Valid {
			targetVote, hasTarget := voteByUser[participation.SnipeTargetUserID.Int64]
			snipeSuccess = hasTarget && targetVote == participation.SnipeOptionID.Int64
		}
		participants = append(participants, RevealParticipant{
			UserID:            participation.UserID,
			Handle:            handleFromEmail(user.Email),
			AvatarEmoji:       user.AvatarEmoji,
			VoteOptionID:      participation.VoteOptionID,
			BetOptionID:       participation.BetOptionID,
			BetAmount:         participation.BetAmount,
			PayoutCoins:       payoutByUser[participation.UserID],
			WonBet:            participation.BetAmount > 0 && participation.BetOptionID == question.WinningOptionID.Int64,
			SnipeTargetUserID: participation.SnipeTargetUserID,
			SnipeOptionID:     participation.SnipeOptionID,
			SuccessfulSnipe:   snipeSuccess,
		})
	}
	sort.SliceStable(participants, func(i, j int) bool {
		if participants[i].PayoutCoins == participants[j].PayoutCoins {
			return participants[i].Handle < participants[j].Handle
		}
		return participants[i].PayoutCoins > participants[j].PayoutCoins
	})

	return RevealSummary{
		Question:      question,
		Options:       options,
		Participants:  participants,
		WinningOption: question.WinningOptionID.Int64,
	}, nil
}

func handleFromEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) == 0 || parts[0] == "" {
		return email
	}
	return parts[0]
}

func winningOption(voteCounts map[int64]int) (int64, bool) {
	if len(voteCounts) == 0 {
		return 0, false
	}
	var winnerID int64
	maxVotes := -1
	for optionID, votes := range voteCounts {
		if votes > maxVotes || (votes == maxVotes && optionID < winnerID) {
			winnerID = optionID
			maxVotes = votes
		}
	}
	return winnerID, true
}

type allocation struct {
	userID int64
	bet    int32
	amount int32
}

func proportionalAllocation(participants []db.MarketParticipation, denominator int32, pool int32) []allocation {
	if denominator <= 0 || pool <= 0 || len(participants) == 0 {
		return nil
	}
	allocations := make([]allocation, 0, len(participants))
	var distributed int32
	for _, p := range participants {
		amount := int32((int64(p.BetAmount) * int64(pool)) / int64(denominator))
		distributed += amount
		allocations = append(allocations, allocation{userID: p.UserID, bet: p.BetAmount, amount: amount})
	}

	remainder := pool - distributed
	if remainder > 0 {
		sort.SliceStable(allocations, func(i, j int) bool {
			if allocations[i].bet == allocations[j].bet {
				return allocations[i].userID < allocations[j].userID
			}
			return allocations[i].bet > allocations[j].bet
		})
		for i := int32(0); i < remainder; i++ {
			idx := int(i % int32(len(allocations)))
			allocations[idx].amount++
		}
	}

	return allocations
}

func (s *dbStore) execTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	queries := s.queries.WithTx(tx)
	if err := fn(queries); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return rbErr
		}
		return err
	}
	return tx.Commit()
}

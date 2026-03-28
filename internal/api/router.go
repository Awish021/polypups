package api

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/polypups/polypups/internal/auth"
	"github.com/polypups/polypups/internal/badges"
	"github.com/polypups/polypups/internal/db"
	"github.com/polypups/polypups/internal/health"
	"github.com/polypups/polypups/internal/leaderboard"
	"github.com/polypups/polypups/internal/prediction"
	"github.com/polypups/polypups/internal/share"
)

type RouterDeps struct {
	AuthService        *auth.Service
	Store              auth.UserStore
	PredictionService  *prediction.Service
	TokenMaker         *auth.TokenMaker
	BadgeService       *badges.Service
	LeaderboardService *leaderboard.Service
	Queries            *db.Queries
	ShareOrigin        string
}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func NewRouter(deps RouterDeps) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	registerRoutes(router, deps)
	registerRoutes(router.Group("/api"), deps)
	return router
}

func registerRoutes(router gin.IRouter, deps RouterDeps) {
	router.GET("/health", gin.WrapF(health.Handler))

	router.POST("/auth/register", registerHandler(deps.AuthService))
	router.POST("/auth/login", loginHandler(deps.AuthService))

	admin := router.Group("/admin")
	admin.Use(authMiddleware(deps.TokenMaker))
	admin.Use(requireRole("admin"))
	admin.GET("/users", listUsersHandler(deps.Store))
	admin.GET("/questions", listQuestionsHandler(deps.PredictionService))
	admin.POST("/questions", createQuestionHandler(deps.PredictionService))
	admin.GET("/questions/:slug", getQuestionHandler(deps.PredictionService))
	admin.PATCH("/questions/:slug", updateQuestionHandler(deps.PredictionService))
	admin.DELETE("/questions/:slug", deleteQuestionHandler(deps.PredictionService))
	admin.DELETE("/users/:id", deleteUserHandler(deps.Queries))
	admin.POST("/questions/:slug/activate", activateQuestionHandler(deps.PredictionService))
	admin.POST("/questions/:slug/close", closeQuestionHandler(deps.PredictionService))
	admin.POST("/questions/:slug/resolve", resolveQuestionHandler(deps.PredictionService))
	admin.GET("/settings", getSettingsHandler(deps.Queries))
	admin.PATCH("/settings", updateSettingsHandler(deps.Queries))

	me := router.Group("/me")
	me.Use(authMiddleware(deps.TokenMaker))
	me.GET("/feed", activeFeedHandler(deps.PredictionService, deps.Queries))
	me.POST("/questions/:slug/participation", submitParticipationHandler(deps.PredictionService))
	me.GET("/questions/:slug/reveal", revealQuestionHandler(deps.PredictionService))

	router.GET("/leaderboard", leaderboardHandler(deps.LeaderboardService))
	router.GET("/badges", listBadgesHandler(deps.BadgeService))
	router.POST("/badges/award", authMiddleware(deps.TokenMaker), awardBadgesHandler(deps.BadgeService))
	router.GET("/share/question/:slug", share.Handler(deps.Queries, deps.ShareOrigin))
}

func registerHandler(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			Email       string `json:"email" binding:"required,email"`
			Password    string `json:"password" binding:"required,min=8"`
			AvatarEmoji string `json:"avatarEmoji" binding:"required"`
		}

		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, token, err := service.Register(c.Request.Context(), auth.RegisterRequest{
			Email:       payload.Email,
			Password:    payload.Password,
			AvatarEmoji: payload.AvatarEmoji,
		})
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, auth.ErrEmailTaken) {
				status = http.StatusConflict
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"user":  userResponseFromUser(user),
			"token": token,
		})
	}
}

func loginHandler(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			Email    string `json:"email" binding:"required"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, token, err := service.Login(c.Request.Context(), auth.LoginRequest{
			Email:    payload.Email,
			Password: payload.Password,
		})
		if err != nil {
			status := http.StatusUnauthorized
			if !errors.Is(err, auth.ErrInvalidCredentials) {
				status = http.StatusInternalServerError
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user":  userResponseFromUser(user),
			"token": token,
		})
	}
}

func listUsersHandler(store auth.UserStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := store.ListUsers(c.Request.Context())
		if err != nil {
			respondInternalError(c, err)
			return
		}

		response := make([]userResponse, 0, len(users))
		for _, user := range users {
			response = append(response, userResponseFromRow(user))
		}
		c.JSON(http.StatusOK, gin.H{"users": response})
	}
}

type userResponse struct {
	ID          int64     `json:"id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	AvatarEmoji string    `json:"avatarEmoji"`
	CreatedAt   time.Time `json:"createdAt"`
}

func userResponseFromUser(user db.User) userResponse {
	return userResponse{
		ID:          user.ID,
		Email:       user.Email,
		Role:        user.Role,
		AvatarEmoji: user.AvatarEmoji,
		CreatedAt:   user.CreatedAt,
	}
}

func userResponseFromRow(row db.ListUsersRow) userResponse {
	return userResponse{
		ID:          row.ID,
		Email:       row.Email,
		Role:        row.Role,
		AvatarEmoji: row.AvatarEmoji,
		CreatedAt:   row.CreatedAt,
	}
}

func respondInternalError(c *gin.Context, err error) {
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}

func leaderboardHandler(service *leaderboard.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := parseInt32(c.Query("limit"), 10)
		offset := parseInt32(c.Query("offset"), 0)
		rows, err := service.List(c.Request.Context(), limit, offset)
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"leaderboard": rows})
	}
}

func listBadgesHandler(service *badges.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := parseUserID(c.Query("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		list, err := service.List(c.Request.Context(), userID)
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"badges": list})
	}
}

func awardBadgesHandler(service *badges.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := currentClaims(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}
		userID, err := parseUserID(c.Query("user_id"))
		if err != nil {
			userID = claims.UserID
		}
		if claims.Role != "admin" && userID != claims.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		awarded, err := service.AwardBadges(c.Request.Context(), userID)
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"awarded": awarded})
	}
}

func parseInt32(value string, fallback int32) int32 {
	if parsed, err := strconv.Atoi(value); err == nil && parsed >= 0 {
		return int32(parsed)
	}
	return fallback
}

func parseUserID(value string) (int64, error) {
	if value == "" {
		return 0, fmt.Errorf("missing user id")
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid user id")
	}
	return id, nil
}

type questionResponse struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatorID   int64     `json:"creatorId"`
	ClosesAt    time.Time `json:"closesAt,omitempty"`
	ResolvedAt  time.Time `json:"resolvedAt,omitempty"`
	WinningID   int64     `json:"winningOptionId,omitempty"`
	TotalBet    int32     `json:"totalBetCoins"`
	CreatorFee  int32     `json:"creatorFeeCoins"`
	NetPool     int32     `json:"netPoolCoins"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func newQuestionResponse(m db.Market) questionResponse {
	resp := questionResponse{
		ID:          m.ID,
		Slug:        m.Slug,
		Title:       m.Title,
		Description: m.Description,
		Status:      m.Status,
		CreatorID:   m.CreatorID,
		TotalBet:    m.TotalBetCoins,
		CreatorFee:  m.CreatorFeeCoins,
		NetPool:     m.NetPoolCoins,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
	if m.ClosesAt.Valid {
		resp.ClosesAt = m.ClosesAt.Time
	}
	if m.ResolvedAt.Valid {
		resp.ResolvedAt = m.ResolvedAt.Time
	}
	if m.WinningOptionID.Valid {
		resp.WinningID = m.WinningOptionID.Int64
	}
	return resp
}

type createQuestionPayload struct {
	Slug        string   `json:"slug" binding:"required"`
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Options     []string `json:"options" binding:"required,min=2,max=6"`
}

type updateQuestionPayload struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

func listQuestionsHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		questions, err := service.ListQuestions(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		resp := make([]questionResponse, 0, len(questions))
		for _, question := range questions {
			resp = append(resp, newQuestionResponse(question))
		}
		c.JSON(http.StatusOK, gin.H{"questions": resp})
	}
}

func createQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload createQuestionPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !slugRegex.MatchString(payload.Slug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "slug must be lowercase alphanumeric with optional hyphens"})
			return
		}
		claims, err := currentClaims(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}
		question, err := service.CreateQuestionWithOptions(c.Request.Context(), claims.UserID, payload.Slug, payload.Title, payload.Description, payload.Options)
		if err != nil {
			if errors.Is(err, prediction.ErrInvalidOptions) {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if db.IsUniqueViolation(err, "markets_slug_key") {
				c.JSON(http.StatusConflict, gin.H{"error": "question slug already exists"})
				return
			}
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"question": newQuestionResponse(question)})
	}
}

func getQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		questionWithOptions, err := service.GetQuestionWithOptions(c.Request.Context(), slug)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
				return
			}
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"question": newQuestionResponse(questionWithOptions.Question),
			"options":  optionResponses(questionWithOptions.Options),
		})
	}
}

func updateQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		var payload updateQuestionPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		question, err := service.UpdateQuestion(c.Request.Context(), slug, payload.Title, payload.Description)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
				return
			}
			if errors.Is(err, prediction.ErrQuestionNotDraft) {
				c.JSON(http.StatusConflict, gin.H{"error": "can only update draft questions"})
				return
			}
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"question": newQuestionResponse(question)})
	}
}

func deleteQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		if err := service.DeleteQuestion(c.Request.Context(), slug); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
				return
			}
			if errors.Is(err, prediction.ErrCannotDeleteActive) {
				c.JSON(http.StatusConflict, gin.H{"error": "cannot delete an active question"})
				return
			}
			respondInternalError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func activateQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		question, err := service.ActivateQuestion(c.Request.Context(), slug)
		if err != nil {
			switch {
			case errors.Is(err, prediction.ErrActiveQuestionExists):
				c.JSON(http.StatusConflict, gin.H{"error": "an active question already exists"})
			case errors.Is(err, prediction.ErrQuestionClosed):
				c.JSON(http.StatusConflict, gin.H{"error": "closed questions cannot be reactivated"})
			case errors.Is(err, sql.ErrNoRows):
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
			default:
				respondInternalError(c, err)
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{"question": newQuestionResponse(question)})
	}
}

func closeQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("slug")
		question, err := service.CloseQuestion(c.Request.Context(), slug)
		if err != nil {
			switch {
			case errors.Is(err, prediction.ErrQuestionNotActive):
				c.JSON(http.StatusConflict, gin.H{"error": "question is not active"})
			case errors.Is(err, sql.ErrNoRows):
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
			default:
				respondInternalError(c, err)
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{"question": newQuestionResponse(question)})
	}
}

type optionResponse struct {
	ID       int64  `json:"id"`
	Position int16  `json:"position"`
	Label    string `json:"label"`
}

func optionResponses(options []db.MarketOption) []optionResponse {
	out := make([]optionResponse, 0, len(options))
	for _, option := range options {
		out = append(out, optionResponse{ID: option.ID, Position: option.Position, Label: option.Label})
	}
	return out
}

func deleteUserHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseUserID(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}
		if _, err := queries.DeleteUser(c.Request.Context(), id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			respondInternalError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func getSettingsHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		settings, err := queries.GetGlobalSettings(c.Request.Context())
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"settings": settings})
	}
}

func updateSettingsHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload struct {
			DefaultQuestionDurationMinutes int32 `json:"defaultQuestionDurationMinutes" binding:"required,min=1"`
			MinBet                         int32 `json:"minBet" binding:"required,min=0"`
			MaxBet                         int32 `json:"maxBet" binding:"required,min=0"`
			CreatorFeePercent              int32 `json:"creatorFeePercent" binding:"required,min=0,max=50"`
			DailyAllowance                 int32 `json:"dailyAllowance" binding:"required,min=0"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if payload.MaxBet < payload.MinBet {
			c.JSON(http.StatusBadRequest, gin.H{"error": "maxBet must be greater than or equal to minBet"})
			return
		}
		settings, err := queries.UpdateGlobalSettings(c.Request.Context(), db.UpdateGlobalSettingsParams{
			DefaultQuestionDurationMinutes: payload.DefaultQuestionDurationMinutes,
			MinBet:                         payload.MinBet,
			MaxBet:                         payload.MaxBet,
			CreatorFeePercent:              payload.CreatorFeePercent,
			DailyAllowance:                 payload.DailyAllowance,
		})
		if err != nil {
			respondInternalError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"settings": settings})
	}
}

func activeFeedHandler(service *prediction.Service, queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		settings, err := queries.GetGlobalSettings(c.Request.Context())
		if err != nil {
			respondInternalError(c, err)
			return
		}

		active, err := service.GetActiveQuestion(c.Request.Context())
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.JSON(http.StatusOK, gin.H{
					"question": nil,
					"options":  []any{},
					"limits": gin.H{
						"minBet": settings.MinBet,
						"maxBet": settings.MaxBet,
					},
				})
				return
			}
			respondInternalError(c, err)
			return
		}

		options, err := service.ListQuestionOptions(c.Request.Context(), active.Slug)
		if err != nil {
			respondInternalError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"question": newQuestionResponse(active),
			"options":  optionResponses(options),
			"limits": gin.H{
				"minBet": settings.MinBet,
				"maxBet": settings.MaxBet,
			},
		})
	}
}

func submitParticipationHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := currentClaims(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
			return
		}
		var payload struct {
			VoteOptionID      int64  `json:"voteOptionId" binding:"required"`
			BetOptionID       int64  `json:"betOptionId" binding:"required"`
			BetAmount         int32  `json:"betAmount" binding:"required"`
			SnipeTargetUserID *int64 `json:"snipeTargetUserId"`
			SnipeOptionID     *int64 `json:"snipeOptionId"`
		}
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		input := prediction.ParticipationInput{
			VoteOptionID: payload.VoteOptionID,
			BetOptionID:  payload.BetOptionID,
			BetAmount:    payload.BetAmount,
		}
		if payload.SnipeTargetUserID != nil {
			input.SnipeTargetUserID = sql.NullInt64{Int64: *payload.SnipeTargetUserID, Valid: true}
		}
		if payload.SnipeOptionID != nil {
			input.SnipeOptionID = sql.NullInt64{Int64: *payload.SnipeOptionID, Valid: true}
		}
		participation, err := service.SubmitParticipation(c.Request.Context(), claims.UserID, c.Param("slug"), input)
		if err != nil {
			switch {
			case errors.Is(err, prediction.ErrQuestionNotActive):
				c.JSON(http.StatusConflict, gin.H{"error": "question is not active"})
			case errors.Is(err, prediction.ErrInvalidBetAmount), errors.Is(err, prediction.ErrInvalidOptions):
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			case errors.Is(err, prediction.ErrInsufficientCoins):
				c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			default:
				respondInternalError(c, err)
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{"participation": participation})
	}
}

func resolveQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary, err := service.ResolveQuestion(c.Request.Context(), c.Param("slug"))
		if err != nil {
			switch {
			case errors.Is(err, prediction.ErrQuestionNotClosed):
				c.JSON(http.StatusConflict, gin.H{"error": "question must be closed before resolving"})
			case errors.Is(err, prediction.ErrAlreadyResolved):
				c.JSON(http.StatusConflict, gin.H{"error": "question already resolved"})
			case errors.Is(err, sql.ErrNoRows):
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
			default:
				respondInternalError(c, err)
			}
			return
		}
		c.JSON(http.StatusOK, gin.H{"resolution": summary})
	}
}

type revealParticipantResponse struct {
	UserID          int64  `json:"userId"`
	Handle          string `json:"handle"`
	AvatarEmoji     string `json:"avatarEmoji"`
	VoteOptionID    int64  `json:"voteOptionId"`
	BetOptionID     int64  `json:"betOptionId"`
	BetAmount       int32  `json:"betAmount"`
	PayoutCoins     int32  `json:"payoutCoins"`
	WonBet          bool   `json:"wonBet"`
	SuccessfulSnipe bool   `json:"successfulSnipe"`
}

func revealQuestionHandler(service *prediction.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		summary, err := service.GetRevealSummary(c.Request.Context(), c.Param("slug"))
		if err != nil {
			switch {
			case errors.Is(err, prediction.ErrQuestionNotResolved):
				c.JSON(http.StatusConflict, gin.H{"error": "question is not resolved"})
			case errors.Is(err, sql.ErrNoRows):
				c.JSON(http.StatusNotFound, gin.H{"error": "question not found"})
			default:
				respondInternalError(c, err)
			}
			return
		}
		participants := make([]revealParticipantResponse, 0, len(summary.Participants))
		for _, participant := range summary.Participants {
			participants = append(participants, revealParticipantResponse{
				UserID:          participant.UserID,
				Handle:          participant.Handle,
				AvatarEmoji:     participant.AvatarEmoji,
				VoteOptionID:    participant.VoteOptionID,
				BetOptionID:     participant.BetOptionID,
				BetAmount:       participant.BetAmount,
				PayoutCoins:     participant.PayoutCoins,
				WonBet:          participant.WonBet,
				SuccessfulSnipe: participant.SuccessfulSnipe,
			})
		}
		c.JSON(http.StatusOK, gin.H{
			"question":        newQuestionResponse(summary.Question),
			"options":         optionResponses(summary.Options),
			"winningOptionId": summary.WinningOption,
			"participants":    participants,
		})
	}
}

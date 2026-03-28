package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/polypups/polypups/internal/api"
	"github.com/polypups/polypups/internal/auth"
	"github.com/polypups/polypups/internal/badges"
	"github.com/polypups/polypups/internal/config"
	"github.com/polypups/polypups/internal/db"
	"github.com/polypups/polypups/internal/leaderboard"
	"github.com/polypups/polypups/internal/prediction"
)

const migrationsDir = "/migrations"

var migrationFilePattern = regexp.MustCompile(`^\d+_.*\.sql$`)

const defaultAdminAvatar = "🦾"

func main() {
	cfg := config.Load()
	ctx := context.Background()

	conn, err := db.Connect(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer conn.Close()

	queries := db.New(conn)
	tokenMaker := auth.NewTokenMaker(cfg.Auth.TokenSecret, cfg.Auth.TokenTTL)
	authService := auth.NewService(queries, tokenMaker)
	predictionStore := prediction.NewDBStore(conn, queries)
	predictionService := prediction.NewService(predictionStore)
	leaderboardService := leaderboard.NewService(queries)
	badgeEngine := badges.NewEngine(badges.DefaultDefinitions())
	badgeService := badges.NewService(queries, badgeEngine)
	if err := applyMigrations(ctx, conn); err != nil {
		log.Fatalf("apply migrations: %v", err)
	}
	if err := seedDefaultAdminUser(ctx, conn, cfg.Admin.Username, cfg.Admin.Password); err != nil {
		log.Fatalf("seed default admin user: %v", err)
	}
	if err := seedBadges(ctx, conn); err != nil {
		log.Fatalf("seed badges: %v", err)
	}

	router := api.NewRouter(api.RouterDeps{
		AuthService:        authService,
		Store:              queries,
		PredictionService:  predictionService,
		TokenMaker:         tokenMaker,
		LeaderboardService: leaderboardService,
		BadgeService:       badgeService,
		Queries:            queries,
		ShareOrigin:        cfg.UIOrigin,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("starting API on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-stopCtx.Done()
	log.Println("shutting down API")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
}

func seedBadges(ctx context.Context, conn *sql.DB) error {
	for _, def := range badges.DefaultDefinitions() {
		if _, err := conn.ExecContext(ctx, `
			INSERT INTO badges (id, title, description, tier, icon)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (id) DO UPDATE
			SET title = EXCLUDED.title,
				description = EXCLUDED.description,
				tier = EXCLUDED.tier,
				icon = EXCLUDED.icon
		`, def.ID, def.Title, def.Description, def.Tier, def.Icon); err != nil {
			return fmt.Errorf("upsert badge %q: %w", def.ID, err)
		}
	}
	return nil
}

func seedDefaultAdminUser(ctx context.Context, conn *sql.DB, username, password string) error {
	if strings.TrimSpace(username) == "" || password == "" {
		return nil
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash default admin password: %w", err)
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO users (group_id, email, password_hash, role, avatar_emoji, coins_balance, streak)
		VALUES (NULL, $1, $2, 'admin', $3, 10, 0)
		ON CONFLICT (email) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
			role = 'admin',
			avatar_emoji = EXCLUDED.avatar_emoji
	`, username, hash, defaultAdminAvatar); err != nil {
		return fmt.Errorf("upsert default admin user: %w", err)
	}

	return nil
}

func applyMigrations(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].Name() < files[j].Name()
	})
	for _, file := range files {
		if file.IsDir() || !migrationFilePattern.MatchString(file.Name()) {
			continue
		}

		alreadyApplied, err := migrationAlreadyApplied(ctx, conn, file.Name())
		if err != nil {
			return err
		}
		if alreadyApplied {
			continue
		}

		path := filepath.Join(migrationsDir, file.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		content := string(data)
		if idx := strings.Index(content, "-- atlas:down"); idx >= 0 {
			content = content[:idx]
		}
		content = strings.TrimSpace(content)
		if content == "" {
			continue
		}

		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", file.Name(), err)
		}

		if _, err := tx.ExecContext(ctx, content); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply %s: %w", path, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, file.Name()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %s: %w", file.Name(), err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", file.Name(), err)
		}
	}
	return nil
}

func migrationAlreadyApplied(ctx context.Context, conn *sql.DB, version string) (bool, error) {
	var exists bool
	if err := conn.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM schema_migrations WHERE version = $1
		)
	`, version).Scan(&exists); err != nil {
		return false, fmt.Errorf("check migration %s: %w", version, err)
	}
	return exists, nil
}

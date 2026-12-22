package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"sunnysmile/internal/config"
	"sunnysmile/internal/db"
	"sunnysmile/internal/handler"
	"sunnysmile/internal/repo"
	"sunnysmile/internal/service"
	"sunnysmile/internal/sse"
)

func main() {
	cfg := config.Load()

	seed := flag.Bool("seed-admin", false, "buat/perbarui admin lalu keluar")
	keepalive := flag.Bool("keepalive", false, "ping Supabase lalu keluar")
	username := flag.String("username", "", "username admin untuk -seed-admin")
	password := flag.String("password", "", "password admin untuk -seed-admin (min 12 karakter)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if *keepalive {
		if err := pool.Ping(ctx); err != nil {
			slog.Error("keepalive", "err", err)
			os.Exit(1)
		}
		fmt.Println("Supabase keepalive OK")
		return
	}

	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("migrasi", "err", err)
		os.Exit(1)
	}

	if *seed {
		seedAdmin(ctx, pool, *username, *password)
		return
	}

	store := repo.New(pool)
	svc := service.New(store, cfg.Loc)
	hub := sse.NewHub()

	app, err := handler.New(cfg, store, svc, hub)
	if err != nil {
		slog.Error("template", "err", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		// WriteTimeout 0: SSE register stream tetap hidup.
		IdleTimeout: 120 * time.Second,
	}

	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				store.DeleteExpiredSessions(context.Background())
			}
		}
	}()

	go func() {
		slog.Info("SunnySmile Go listening", "addr", srv.Addr, "tz", cfg.Loc.String())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
	slog.Info("server berhenti")
}

func seedAdmin(ctx context.Context, pool *pgxpool.Pool, username, password string) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		username = strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_USERNAME")))
	}
	if password == "" {
		password = os.Getenv("ADMIN_PASSWORD")
	}
	if username == "" || len([]byte(password)) < 12 {
		fmt.Println("Butuh username dan password (min 12 karakter).")
		fmt.Println("Contoh: go run ./cmd/server -seed-admin -username admin -password 'RahasiaPanjang123'")
		fmt.Println("Atau set ADMIN_USERNAME + ADMIN_PASSWORD di .env")
		os.Exit(1)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		slog.Error("hash password", "err", err)
		os.Exit(1)
	}
	store := repo.New(pool)
	id, err := store.UpsertAdmin(ctx, username, string(hash))
	if err != nil {
		slog.Error("simpan admin", "err", err)
		os.Exit(1)
	}
	if err := store.DeleteSessionsForAdmin(ctx, id); err != nil {
		slog.Warn("gagal menghapus sesi lama", "err", err)
	}
	fmt.Printf("Admin siap: %s (id %d), sesi lama dicabut. Login di /login.\n", username, id)
}

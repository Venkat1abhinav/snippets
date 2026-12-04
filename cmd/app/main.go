package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Venkat1abhinav/codebox/internal/database"
	"github.com/Venkat1abhinav/codebox/internal/logger"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/go-playground/form/v4"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	ctx := context.Background()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := newConfig()
	databaseConfig := database.NewDatabaseConfig(
		cfg.dbConfig.url,
		cfg.dbConfig.maxOpenConn,
		cfg.dbConfig.maxIdleConns,
		cfg.dbConfig.maxLifetimeConns,
	)

	log := logger.LoadLogger()

	db, err := database.Open(
		ctx,
		databaseConfig,
	)
	if err != nil {
		return err
	}

	defer func() {
		err = errors.Join(err, db.Close())
	}()

	formDecorder := form.NewDecoder()

	templaceCache, err := newTemplates()
	if err != nil {
		return err
	}

	store := sqlite3store.New(db.DB)

	defer store.StopCleanup()

	sessionManager := NewSession(store)
	app := NewApplication(db, cfg, templaceCache, log, formDecorder, sessionManager)

	app.logger.Info("database connected", "database", db.DriverName())

	srv := &http.Server{
		Addr:     app.config.addr,
		Handler:  app.routes(),
		ErrorLog: slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
		TLSConfig: &tls.Config{
			MinVersion:       tls.VersionTLS12,
			CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
			CipherSuites: []uint16{
				tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
				tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
			},
		},
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	app.logger.Info("server running at", "addr", app.config.addr, "environment", app.config.environment)

	serverErr := make(chan error, 1)

	go func() {
		app.logger.Info("Listenting", "addr", app.config.addr)
		serverErr <- srv.ListenAndServeTLS("./tls/cert.pem", "./tls/key.pem")
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		app.logger.Info("Server is shutting down")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}

		if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}

	return nil
}

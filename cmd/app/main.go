package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Venkat1abhinav/codebox/internal/database"
	"github.com/Venkat1abhinav/codebox/internal/logger"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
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
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	cfg := newConfig()
	databaseConfig := database.NewDatabaseConfig(
		cfg.dbConfig.url,
		cfg.dbConfig.maxOpenConn,
		cfg.dbConfig.maxIdleConns,
		cfg.dbConfig.maxLifetimeConns,
	)

	logger := logger.LoadLogger()

	db, err := database.Open(
		ctx,
		databaseConfig,
	)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	form := form.NewDecoder()

	templaceCache, err := newTemplates()
	if err != nil {
		return err
	}

	scs := scs.New()

	scs.Lifetime = 12 * time.Hour

	scs.Store = sqlite3store.New(db.DB)

	app := NewApplication(db, cfg, templaceCache, logger, form, scs)

	app.logger.Info("database connected", "database", db.DriverName())

	srv := &http.Server{
		Addr:     app.config.addr,
		Handler:  app.routes(),
		ErrorLog: slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
	}

	app.logger.Info("server running at", "port", app.config.addr, "environment", app.config.environment)

	// if err := srv.ListenAndServe(); err != nil {
	// 	app.logger.Error("server error", "error", err.Error(), "port", app.config.addr, "enviroment", app.config.environment)
	// 	fmt.Fprintf(os.Stderr, "shutting down the server at %s due to error %v\n", app.config.addr, err)
	// 	os.Exit(1)
	// }

	serverErr := make(chan error, 1)

	go func() {
		app.logger.Info("Listenting", "addr", app.config.addr)
		serverErr <- srv.ListenAndServe()
	}()

	// var wg sync.WaitGroup

	// wg.Go(func() {
	// 	<-ctx.Done()
	// 	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	// 	defer cancel()

	// 	if err := srv.Shutdown(shutdownCtx); err != nil {
	// 		fmt.Fprintf(os.Stderr, "error shutting down http server: %s\n", err)
	// 	}
	// })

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

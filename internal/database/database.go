package database

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

type DatabaseConfig struct {
	url              string
	maxOpenConns     int
	maxIdleConns     int
	maxLifetimeConns time.Duration
}

func NewDatabaseConfig(
	url string,
	maxOpenConns int,
	maxIdleConns int,
	maxLifeTimeConns time.Duration,
) DatabaseConfig {
	return DatabaseConfig{
		url:              url,
		maxOpenConns:     maxIdleConns,
		maxIdleConns:     maxIdleConns,
		maxLifetimeConns: maxLifeTimeConns,
	}
}

func Open(
	ctx context.Context,
	config DatabaseConfig,
) (*sqlx.DB, error) {
	// _, path, _ := strings.Cut(config.url, "file:")

	if err := os.MkdirAll(filepath.Dir(config.url), 0o755); err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_txlock", "immediate")

	dsn := "file:" + config.url + "?" + q.Encode()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db, err := sqlx.ConnectContext(pingCtx, "sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(config.maxOpenConns)
	db.SetConnMaxLifetime(config.maxLifetimeConns)
	db.SetMaxIdleConns(config.maxIdleConns)

	return db, err
}

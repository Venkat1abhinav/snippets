package main

import (
	"html/template"
	"log/slog"
	"time"

	"github.com/Venkat1abhinav/codebox/internal/models"
	"github.com/Venkat1abhinav/codebox/internal/utils"
	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
	"github.com/jmoiron/sqlx"
)

type application struct {
	config         config
	logger         *slog.Logger
	snippets       models.SnippetInterface
	templateCache  map[string]*template.Template
	formDecoder    *form.Decoder
	sessionManager *scs.SessionManager
}
type config struct {
	addr        string
	staticDir   string
	environment string
	dbConfig    dbConfig
}

type dbConfig struct {
	url              string
	maxOpenConn      int
	maxIdleConns     int
	maxLifetimeConns time.Duration
}

func newDBconfig() dbConfig {
	return dbConfig{
		url:              utils.GetString("DB_PATH", "./data/codebox.db"),
		maxOpenConn:      utils.GetInt("MAX_OPEN_CONNS", 1),
		maxIdleConns:     utils.GetInt("MAX_IDLE_CONNS", 1),
		maxLifetimeConns: utils.GetDuration("MAX_LIFE)TIME_CONNS", 0),
	}
}

func newConfig() config {
	return config{
		addr:        utils.GetString("ADDR", ":8080"),
		staticDir:   utils.GetString("STATIC_DIR", "./web/static"),
		environment: utils.GetString("APP_ENV", "development"),
		dbConfig:    newDBconfig(),
	}
}

func NewApplication(db *sqlx.DB, cfg config, templateCache map[string]*template.Template, logger *slog.Logger, form *form.Decoder, scs *scs.SessionManager) application {
	return application{
		config:         cfg,
		logger:         logger,
		snippets:       models.NewSnippetDatabase(db),
		templateCache:  templateCache,
		formDecoder:    form,
		sessionManager: scs,
	}
}

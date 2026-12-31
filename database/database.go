package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/rdev-org/helpers/app"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/bun/extra/bundebug"
)

type DBConfig struct {
	URL          string
	MaxOpenConns int
	MaxIdleConns int
	Debug        bool
	MaxLifetime  time.Duration
	MaxIdleTime  time.Duration
	PingTimeout  time.Duration
}

func NewDBConnect(ctx context.Context) (*bun.DB, error) {
	url := app.GetEnv("DB_URL", "")
	if url == "" {
		return nil, errors.New("DB_URL is required")
	}

	maxOpen, err := parsePositiveIntEnv("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return nil, err
	}

	maxIdle, err := parseNonNegativeIntEnv("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return nil, err
	}

	debugEnabled, err := app.ParseBoolEnv("DB_DEBUG", false)
	if err != nil {
		return nil, err
	}

	return ConnectDB(ctx, DBConfig{
		URL:          url,
		MaxOpenConns: maxOpen,
		MaxIdleConns: maxIdle,
		Debug:        debugEnabled,
		MaxLifetime:  1 * time.Hour,
		MaxIdleTime:  30 * time.Minute,
		PingTimeout:  5 * time.Second,
	})
}

func ConnectDB(ctx context.Context, conf DBConfig) (*bun.DB, error) {
	if conf.URL == "" {
		return nil, errors.New("database URL is required")
	}

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(conf.URL)))

	if conf.MaxOpenConns > 0 {
		sqldb.SetMaxOpenConns(conf.MaxOpenConns)
	}
	if conf.MaxIdleConns >= 0 {
		sqldb.SetMaxIdleConns(conf.MaxIdleConns)
	}
	if conf.MaxLifetime > 0 {
		sqldb.SetConnMaxLifetime(conf.MaxLifetime)
	}
	if conf.MaxIdleTime > 0 {
		sqldb.SetConnMaxIdleTime(conf.MaxIdleTime)
	}

	db := bun.NewDB(sqldb, pgdialect.New())
	if conf.Debug {
		db.AddQueryHook(bundebug.NewQueryHook(
			bundebug.WithEnabled(true),
			bundebug.WithVerbose(true),
		))
	}

	timeout := conf.PingTimeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return db, nil
}

func parsePositiveIntEnv(key string, fallback int) (int, error) {
	raw := app.GetEnv(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("invalid %s=%q: must be a positive integer", key, raw)
	}
	return v, nil
}

func parseNonNegativeIntEnv(key string, fallback int) (int, error) {
	raw := app.GetEnv(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid %s=%q: must be a non-negative integer", key, raw)
	}
	return v, nil
}

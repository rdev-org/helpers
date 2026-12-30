package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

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
}

func NewDBConnect() *bun.DB {
	maxOpen, err := strconv.Atoi(getEnv("DB_MAX_OPEN_CONNS", "25"))
	if err != nil {
		maxOpen = 25
	}

	maxIdle, err := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNS", "5"))
	if err != nil {
		maxIdle = 5
	}

	conn, err := ConnectDB(DBConfig{
		URL:          getEnv("DB_URL", ""),
		MaxOpenConns: maxOpen,
		MaxIdleConns: maxIdle,
		Debug:        getEnv("DB_DEBUG", "false") == "true",
		MaxLifetime:  1 * time.Hour,
		MaxIdleTime:  30 * time.Minute,
	})
	if err != nil {
		log.Fatalf("error connecting to database: %v\n", err)
	}

	return conn
}

func ConnectDB(conf DBConfig) (*bun.DB, error) {
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(conf.URL)))

	sqldb.SetMaxOpenConns(conf.MaxOpenConns)
	sqldb.SetMaxIdleConns(conf.MaxIdleConns)
	sqldb.SetConnMaxLifetime(conf.MaxLifetime)
	sqldb.SetConnMaxIdleTime(conf.MaxIdleTime)

	db := bun.NewDB(sqldb, pgdialect.New())

	db.AddQueryHook(bundebug.NewQueryHook(
		bundebug.WithEnabled(conf.Debug),
		bundebug.WithVerbose(conf.Debug),
	))

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return db, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

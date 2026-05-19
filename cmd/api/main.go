package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/pauljomy/shopping_cart/internal/data"
	"github.com/pauljomy/shopping_cart/internal/env"
)

var version = "1.0.0"

type application struct {
	cfg    config
	logger *slog.Logger
	models *data.Models
}

type config struct {
	port string
	env  string
	db   dbConfig
}

type dbConfig struct {
	dsn         string
	maxConns    int
	minConns    int
	maxIdleTime string
}

func main() {

	var cfg config
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	err := godotenv.Load()
	if err != nil {
		logger.Error("failed to load .env file", "error", err)
		os.Exit(1)
	}

	port := env.GetString("PORT", "8080")
	environment := env.GetString("ENV", "development")
	dsn := env.GetString("DB_DSN", "")

	flag.StringVar(&cfg.env, "env", environment, "environment | staging | production")
	flag.StringVar(&cfg.port, "port", port, "server port")
	flag.StringVar(&cfg.db.dsn, "dsn", dsn, "database connection string")
	flag.IntVar(&cfg.db.maxConns, "max-conns", 25, "maximum number of connections")
	flag.IntVar(&cfg.db.minConns, "min-conns", 25, "minimum number of connections")
	flag.StringVar(&cfg.db.maxIdleTime, "max-idle-time", "5m", "maximum idle time")

	flag.Parse()

	db, err := OpenDB(cfg.db.dsn, cfg.db.maxConns, cfg.db.minConns, cfg.db.maxIdleTime)
	if err != nil {
		logger.Error("failed to open db", "error", err)
		os.Exit(1)
	}

	defer db.Close()

	app := application{
		cfg:    cfg,
		logger: logger,
		models: data.NewModels(db),
	}

	logger.Info("starting server", "version", version, "port", cfg.port, "env", cfg.env)

	logger.Info("Postgres DB connection established", "dsn", cfg.db.dsn, "max-conns", cfg.db.maxConns, "min-conns", cfg.db.minConns, "max-idle-time", cfg.db.maxIdleTime)

	err = app.serve()
	if err != nil {
		logger.Error("failed to serve", "error", err)
		os.Exit(1)
	}

}

func OpenDB(dsn string, maxConns int, minConns int, maxIdleTime string) (*pgxpool.Pool, error) {
	duration, err := time.ParseDuration(maxIdleTime)
	if err != nil {
		return nil, err
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = int32(maxConns)
	poolConfig.MinConns = int32(minConns)
	poolConfig.MaxConnIdleTime = duration

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	return pool, nil
}

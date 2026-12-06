package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const slowQueryThreshold = 200 * time.Millisecond

type SessionFactory interface {
	New(ctx context.Context) *gorm.DB
}

type Session struct {
	database *gorm.DB
	pool     *sql.DB
}

func NewSession(ctx context.Context, config config.DatabaseConfig) (*Session, error) {
	database, err := gorm.Open(
		postgres.Open(config.ConnectionString()),
		&gorm.Config{
			TranslateError:       true,
			NowFunc:              func() time.Time { return time.Now().UTC() },
			DisableAutomaticPing: true,
			Logger: gormlogger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), gormlogger.Config{
				SlowThreshold:             slowQueryThreshold,
				LogLevel:                  gormlogger.Warn,
				IgnoreRecordNotFoundError: true,
				ParameterizedQueries:      true,
			}),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	pool, err := database.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection pool: %w", err)
	}

	pool.SetMaxOpenConns(config.MaxOpenConnections)
	pool.SetMaxIdleConns(config.MaxIdleConnections)

	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	return &Session{
		database: database,
		pool:     pool,
	}, nil
}

func (s *Session) New(ctx context.Context) *gorm.DB {
	if tx := TxFromContext(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return s.database.WithContext(ctx)
}

func (s *Session) Ping(ctx context.Context) error {
	return s.pool.PingContext(ctx)
}

func (s *Session) Close() error {
	return s.pool.Close()
}

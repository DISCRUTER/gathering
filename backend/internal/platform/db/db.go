// Package db establishes connection pool with database
package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Errors
var (
	ErrPoolNotEst     = errors.New("unable to establish pool")
	ErrDBNotReachable = errors.New("database not reachable")
)

// New creates a new *pgxpool instance
func New(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, ErrPoolNotEst
	}
	err = waitForPing(ctx, pool)
	if err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Pings the database for connection
func waitForPing(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancelFunc := context.WithTimeout(ctx, 30*time.Second)
	defer cancelFunc()

	backoff := 500 * time.Millisecond
	timer := time.NewTimer(backoff)
	for {
		err := pool.Ping(ctx)
		if err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return ErrDBNotReachable
		case <-timer.C:
			backoff = min(2*backoff, 5*time.Second)
			timer.Reset(backoff)
		}
	}
}

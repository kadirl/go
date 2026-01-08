package postgre

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Dial(url string) (*pgxpool.Pool, error) {
	conf, cfgErr := pgxpool.ParseConfig(url)
	if cfgErr != nil {
		return nil, cfgErr
	}
	conf.MaxConns = 20
	conf.MinConns = 10
	conf.MaxConnIdleTime = 10 * time.Second

	conn, connErr := pgxpool.NewWithConfig(context.Background(), conf)

	if connErr != nil {
		return nil, connErr
	}
	return conn, nil
}
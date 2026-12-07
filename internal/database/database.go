package database

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Baglan(ctx context.Context, url string) (*pgxpool.Pool, error) {
	havuz, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	ctx, iptal := context.WithTimeout(ctx, 5*time.Second)
	defer iptal()
	if err := havuz.Ping(ctx); err != nil {
		havuz.Close()
		return nil, err
	}
	return havuz, nil
}

func HataMetni(err error) string {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return "Kayıt zaten mevcut"
		case "23503":
			return "İlişkili kayıt bulunamadı veya kayıt kullanımda"
		case "23514", "23502", "22P02", "22007", "22003":
			return "Geçersiz değer"
		}
		return pg.Message
	}
	return err.Error()
}

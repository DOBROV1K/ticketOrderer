package bootstrap

import (
	"context"
	"net"
	"net/url"
	"strconv"

	"ticketOrderer/config"
	"ticketOrderer/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg *config.Config) (*pgstorage.PGstorage, error) {
	return pgstorage.NewPGStorage(ctx, databaseURL(cfg))
}

func databaseURL(cfg *config.Config) string {
	if cfg.DatabaseURL != "" {
		return cfg.DatabaseURL
	}
	db := cfg.Database
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(db.Username, db.Password),
		Host:   net.JoinHostPort(db.Host, strconv.Itoa(db.Port)),
		Path:   "/" + db.DBName,
	}
	query := dsn.Query()
	query.Set("sslmode", db.SSLMode)
	dsn.RawQuery = query.Encode()

	return dsn.String()
}

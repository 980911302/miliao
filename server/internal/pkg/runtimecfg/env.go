package runtimecfg

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"net"
	"os"
)

// init explicitly injects environment configuration. GoFrame's database/redis
// map loaders do not expand arbitrary GF_* nested environment variables.
func init() {
	if link := os.Getenv("GF_DATABASE_DEFAULT_LINK"); link != "" {
		if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "pgsql", Link: link}}); err != nil {
			panic("invalid database environment configuration")
		}
	} else if user := os.Getenv("POSTGRES_USER"); user != "" {
		if err := gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "pgsql", Host: env("POSTGRES_HOST", "127.0.0.1"), Port: env("POSTGRES_PORT", "5432"), User: user, Pass: os.Getenv("POSTGRES_PASSWORD"), Name: os.Getenv("POSTGRES_DB")}}); err != nil {
			panic("invalid database environment configuration")
		}
	}
	if pass := env("GF_REDIS_DEFAULT_PASS", os.Getenv("REDIS_PASSWORD")); pass != "" {
		gredis.SetConfig(&gredis.Config{Address: env("GF_REDIS_DEFAULT_ADDRESS", net.JoinHostPort(env("REDIS_HOST", "127.0.0.1"), env("REDIS_PORT", "6379"))), Pass: pass})
	}
}
func env(k, fallback string) string {
	if s := os.Getenv(k); s != "" {
		return s
	}
	return fallback
}

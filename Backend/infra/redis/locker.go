package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	redisclient "github.com/redis/go-redis/v9"
)

type Locker struct{ client *redisclient.Client }

func New(addr, password string) *Locker {
	return &Locker{client: redisclient.NewClient(&redisclient.Options{Addr: addr, Password: password})}
}

func (l *Locker) Ping(ctx context.Context) error { return l.client.Ping(ctx).Err() }
func (l *Locker) Close() error                   { return l.client.Close() }

func (l *Locker) Acquire(ctx context.Context, key string, ttl time.Duration) (func(context.Context) error, bool, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return nil, false, err
	}
	token := hex.EncodeToString(bytes)
	key = "lock:" + key
	ok, err := l.client.SetNX(ctx, key, token, ttl).Result()
	if err != nil || !ok {
		return func(context.Context) error { return nil }, ok, err
	}
	unlock := func(ctx context.Context) error {
		const script = `if redis.call("GET", KEYS[1]) == ARGV[1] then return redis.call("DEL", KEYS[1]) else return 0 end`
		return l.client.Eval(ctx, script, []string{key}, token).Err()
	}
	return unlock, true, nil
}

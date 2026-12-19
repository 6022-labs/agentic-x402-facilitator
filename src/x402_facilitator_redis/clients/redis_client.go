package clients

import (
	"context"
	"net"
	"time"

	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_redis/settings"
	"github.com/redis/go-redis/v9"
)

const (
	dialTimeout = 5 * time.Second
	// idleCloseMargin closes a connection only once the pool no longer hands it out.
	idleCloseMargin = time.Second
)

// NewRedisClient leaves no idle connection open: its TCP keepalives would keep an idle host from sleeping.
func NewRedisClient(redisSettings *settings.RedisSettings) *redis.Client {
	maxIdle := time.Duration(redisSettings.MaxConnectionIdleSeconds) * time.Second
	dial := redis.NewDialer(&redis.Options{DialTimeout: dialTimeout})

	return redis.NewClient(&redis.Options{
		Addr:            redisSettings.Host,
		Password:        redisSettings.Password,
		DB:              int(redisSettings.DB),
		ConnMaxIdleTime: maxIdle,
		Dialer: func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := dial(ctx, network, address)
			if err != nil {
				return nil, err
			}
			return NewIdleClosingConn(conn, maxIdle+idleCloseMargin), nil
		},
	})
}

package clients_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_redis/clients"
	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_redis/settings"
	"github.com/6022-labs/agentic-x402-facilitator/tests/common_tests/container_builders"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type WhenConnectingToRedisTestingSuite struct {
	// observer lists the connections the server still holds.
	observer *redis.Client
	sut      *redis.Client
}

func WhenConnectingToRedisBeforeEach(_ *testing.T) *WhenConnectingToRedisTestingSuite {
	observer := container_builders.GetRedisContainerBuilder().Create()

	return &WhenConnectingToRedisTestingSuite{
		observer: observer,
		sut: clients.NewRedisClient(&settings.RedisSettings{
			Host:                     observer.Options().Addr,
			MaxConnectionIdleSeconds: 1,
		}),
	}
}

func WhenConnectingToRedisAfterEach(suite *WhenConnectingToRedisTestingSuite) {
	_ = suite.sut.Close()
	container_builders.GetRedisContainerBuilder().DropConnection(suite.observer)
}

func (suite *WhenConnectingToRedisTestingSuite) connectionId(t *testing.T) int64 {
	id, err := suite.sut.ClientID(context.Background()).Result()
	require.NoError(t, err)
	return id
}

func (suite *WhenConnectingToRedisTestingSuite) requireClosed(t *testing.T, connectionId int64) {
	require.Eventually(t, func() bool {
		connections, err := suite.observer.ClientList(context.Background()).Result()
		return err == nil && !strings.Contains(connections, fmt.Sprintf("id=%d ", connectionId))
	}, 10*time.Second, 100*time.Millisecond)
}

func TestWhenConnectingToRedis(t *testing.T) {
	t.Parallel()

	t.Run("Given a connection idle past the maximum", func(t *testing.T) {
		t.Parallel()

		t.Run("Should close it", func(t *testing.T) {
			t.Parallel()

			suite := WhenConnectingToRedisBeforeEach(t)
			defer WhenConnectingToRedisAfterEach(suite)

			connectionId := suite.connectionId(t)

			suite.requireClosed(t, connectionId)
		})

		t.Run("Should open a new one for the next command", func(t *testing.T) {
			t.Parallel()

			suite := WhenConnectingToRedisBeforeEach(t)
			defer WhenConnectingToRedisAfterEach(suite)
			closedConnectionId := suite.connectionId(t)
			suite.requireClosed(t, closedConnectionId)

			connectionId := suite.connectionId(t)

			assert.NotEqual(t, closedConnectionId, connectionId)
		})
	})

	t.Run("Given a connection used more often than the maximum", func(t *testing.T) {
		t.Parallel()

		t.Run("Should keep using it", func(t *testing.T) {
			t.Parallel()

			suite := WhenConnectingToRedisBeforeEach(t)
			defer WhenConnectingToRedisAfterEach(suite)
			firstConnectionId := suite.connectionId(t)

			for range 10 {
				time.Sleep(300 * time.Millisecond)
				require.Equal(t, firstConnectionId, suite.connectionId(t))
			}
		})
	})
}

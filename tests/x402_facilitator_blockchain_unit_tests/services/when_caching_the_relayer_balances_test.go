package services_test

import (
	"context"
	"math/big"
	"testing"
	"testing/synctest"
	"time"

	blockchain_services "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/services"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
	blockchain_interfaces_mocks "github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_blockchain_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCachingTheRelayerBalancesTestingSuite struct {
	sut *blockchain_services.CachedRelayerBalanceReader

	mockRelayerBalanceReader *blockchain_interfaces_mocks.MockRelayerBalanceReaderInterface
}

func WhenCachingTheRelayerBalancesBeforeEach(t *testing.T) *WhenCachingTheRelayerBalancesTestingSuite {
	mockRelayerBalanceReader := blockchain_interfaces_mocks.NewMockRelayerBalanceReaderInterface(
		gomock.NewController(t),
	)

	return &WhenCachingTheRelayerBalancesTestingSuite{
		sut: blockchain_services.NewCachedRelayerBalanceReader(
			mockRelayerBalanceReader,
			&blockchain_settings.ChainsSettings{80002: {}, 84532: {}},
		),
		mockRelayerBalanceReader: mockRelayerBalanceReader,
	}
}

func TestWhenCachingTheRelayerBalances(t *testing.T) {
	t.Parallel()

	first := map[uint64]*big.Int{80002: big.NewInt(5), 84532: big.NewInt(7)}
	second := map[uint64]*big.Int{80002: big.NewInt(4), 84532: big.NewInt(7)}

	t.Run("Given the balances were never read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read them", func(t *testing.T) {
			t.Parallel()

			suite := WhenCachingTheRelayerBalancesBeforeEach(t)
			suite.mockRelayerBalanceReader.EXPECT().Balances(gomock.Any()).Return(first)

			assert.Equal(t, first, suite.sut.Balances(context.Background()))
		})
	})

	t.Run("Given every balance was read less than 15 minutes ago", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return them without reading again", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenCachingTheRelayerBalancesBeforeEach(t)
				suite.mockRelayerBalanceReader.EXPECT().Balances(gomock.Any()).Return(first).Times(1)
				suite.sut.Balances(context.Background())
				time.Sleep(15*time.Minute - time.Second)

				assert.Equal(t, first, suite.sut.Balances(context.Background()))
			})
		})
	})

	t.Run("Given every balance was read 15 minutes ago", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read them again", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenCachingTheRelayerBalancesBeforeEach(t)
				gomock.InOrder(
					suite.mockRelayerBalanceReader.EXPECT().Balances(gomock.Any()).Return(first),
					suite.mockRelayerBalanceReader.EXPECT().Balances(gomock.Any()).Return(second),
				)
				suite.sut.Balances(context.Background())
				time.Sleep(15 * time.Minute)

				assert.Equal(t, second, suite.sut.Balances(context.Background()))
			})
		})
	})

	t.Run("Given a chain could not be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should read again at the next call", func(t *testing.T) {
			t.Parallel()

			suite := WhenCachingTheRelayerBalancesBeforeEach(t)
			gomock.InOrder(
				suite.mockRelayerBalanceReader.EXPECT().
					Balances(gomock.Any()).
					Return(map[uint64]*big.Int{80002: big.NewInt(5)}),
				suite.mockRelayerBalanceReader.EXPECT().Balances(gomock.Any()).Return(first),
			)
			suite.sut.Balances(context.Background())

			assert.Equal(t, first, suite.sut.Balances(context.Background()))
		})
	})
}

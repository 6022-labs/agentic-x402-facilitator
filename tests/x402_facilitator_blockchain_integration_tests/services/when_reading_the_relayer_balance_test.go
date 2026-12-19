package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrors "github.com/6022-labs/agentic-x402-facilitator/src/common/errors"
	x402_facilitator_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services/interfaces"
	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/factory"
	blockchain_services "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/services"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
	"github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_blockchain_integration_tests/fixtures"
	"github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenReadingTheRelayerBalanceTestingSuite struct {
	chain *fixtures.IntegrationChain
	sut   *blockchain_services.RelayerAccount
}

// WhenReadingTheRelayerBalanceBeforeEach uses the chain's relayer unless relayerKeyStorage is given.
func WhenReadingTheRelayerBalanceBeforeEach(
	t *testing.T,
	relayerKeyStorage x402_facilitator_interfaces.RelayerKeyStorageInterface,
) *WhenReadingTheRelayerBalanceTestingSuite {
	chain := fixtures.NewIntegrationChain(t, blockchain_settings.ChainConfig{})
	transactorFactory := chain.TransactorFactory
	if relayerKeyStorage != nil {
		transactorFactory = factory.NewTransactorFactory(relayerKeyStorage, zap.NewNop())
	}
	(*chain.ChainsSettings)[unreachableChainId] = &blockchain_settings.ChainConfig{
		RpcHttpUrl:     "http://127.0.0.1:1",
		RequestTimeout: 2 * time.Second,
	}

	return &WhenReadingTheRelayerBalanceTestingSuite{
		chain: chain,
		sut:   blockchain_services.NewRelayerAccount(chain.EthClientFactory, transactorFactory, chain.ChainsSettings),
	}
}

func TestWhenReadingTheRelayerBalance(t *testing.T) {
	t.Parallel()

	t.Run("Given the chain has no configured RPC", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a no RPC configured error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingTheRelayerBalanceBeforeEach(t, nil)

			_, err := suite.sut.Balance(context.Background(), 1)

			assert.ErrorContains(t, err, "no RPC configured for chain 1")
		})
	})

	t.Run("Given the relayer key cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a relayer unavailable error", func(t *testing.T) {
			t.Parallel()

			mockRelayerKeyStorage := interfaces_mocks.NewMockRelayerKeyStorageInterface(gomock.NewController(t))
			mockRelayerKeyStorage.EXPECT().ReadPrivateKey(gomock.Any()).Return("", errors.New("vault sealed"))
			suite := WhenReadingTheRelayerBalanceBeforeEach(t, mockRelayerKeyStorage)

			_, err := suite.sut.Balance(context.Background(), suite.chain.ChainId)

			assert.ErrorIs(t, err, apperrors.ErrRelayerUnavailable)
		})
	})

	t.Run("Given the chain is unreachable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the connection error", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingTheRelayerBalanceBeforeEach(t, nil)

			_, err := suite.sut.Balance(context.Background(), unreachableChainId)

			assert.ErrorContains(t, err, "connection refused")
		})
	})

	t.Run("Given the chain is reachable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return the relayer's native token balance on it", func(t *testing.T) {
			t.Parallel()

			suite := WhenReadingTheRelayerBalanceBeforeEach(t, nil)
			expected, err := suite.chain.Client.BalanceAt(context.Background(), suite.chain.Relayer.Address, nil)
			require.NoError(t, err)

			balance, err := suite.sut.Balance(context.Background(), suite.chain.ChainId)

			require.NoError(t, err)
			assert.Equal(t, expected, balance)
		})
	})
}

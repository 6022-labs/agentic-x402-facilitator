package services_test

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	x402_facilitator_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services/interfaces"

	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/factory"
	blockchain_services "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/services"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
	"github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_blockchain_integration_tests/fixtures"
	blockchain_metrics_mocks "github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_blockchain_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type WhenRecordingTheRelayerBalanceOnOneChainTestingSuite struct {
	chain              *fixtures.IntegrationChain
	mockRelayerMetrics *blockchain_metrics_mocks.MockRelayerMetricsInterface
	logs               *observer.ObservedLogs
	sut                *blockchain_services.RelayerBalanceRecorder
}

// WhenRecordingTheRelayerBalanceOnOneChainBeforeEach uses the chain's relayer unless relayerKeyStorage is given.
func WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(
	t *testing.T,
	relayerKeyStorage x402_facilitator_interfaces.RelayerKeyStorageInterface,
) *WhenRecordingTheRelayerBalanceOnOneChainTestingSuite {
	chain := fixtures.NewIntegrationChain(t, blockchain_settings.ChainConfig{})
	transactorFactory := chain.TransactorFactory
	if relayerKeyStorage != nil {
		transactorFactory = factory.NewTransactorFactory(relayerKeyStorage, zap.NewNop())
	}
	(*chain.ChainsSettings)[unreachableChainId] = &blockchain_settings.ChainConfig{
		RpcHttpUrl:     "http://127.0.0.1:1",
		RequestTimeout: 2 * time.Second,
	}
	mockRelayerMetrics := blockchain_metrics_mocks.NewMockRelayerMetricsInterface(gomock.NewController(t))
	core, logs := observer.New(zap.WarnLevel)

	return &WhenRecordingTheRelayerBalanceOnOneChainTestingSuite{
		chain:              chain,
		mockRelayerMetrics: mockRelayerMetrics,
		logs:               logs,
		sut: blockchain_services.NewRelayerBalanceRecorder(
			chain.EthClientFactory,
			transactorFactory,
			chain.ChainsSettings,
			mockRelayerMetrics,
			zap.New(core),
		),
	}
}

// expectBalance returns a channel closed once the chain's actual balance is recorded.
func (suite *WhenRecordingTheRelayerBalanceOnOneChainTestingSuite) expectBalance(t *testing.T) <-chan struct{} {
	balance, err := suite.chain.Client.BalanceAt(context.Background(), suite.chain.Relayer.Address, nil)
	require.NoError(t, err)

	recorded := make(chan struct{})
	suite.mockRelayerMetrics.EXPECT().
		RecordBalance(
			gomock.Cond(func(ctx context.Context) bool { return ctx.Err() == nil }),
			suite.chain.ChainId,
			gomock.Cond(func(recordedBalance *big.Int) bool { return recordedBalance.Cmp(balance) == 0 }),
		).
		Do(func(context.Context, uint64, *big.Int) { close(recorded) })
	return recorded
}

func (suite *WhenRecordingTheRelayerBalanceOnOneChainTestingSuite) assertRecorded(
	t *testing.T,
	recorded <-chan struct{},
) {
	select {
	case <-recorded:
	case <-time.After(10 * time.Second):
		t.Fatal("no balance recorded")
	}
}

// assertNotRead waits for the failure's log: the metrics mock already refuses any recorded balance.
func (suite *WhenRecordingTheRelayerBalanceOnOneChainTestingSuite) assertNotRead(t *testing.T, chainId uint64) {
	assert.Eventually(t, func() bool {
		return suite.logs.FilterMessage("relayer balance not read").
			FilterField(zap.Uint64("chainId", chainId)).
			Len() ==
			1
	}, 10*time.Second, 10*time.Millisecond)
}

func TestWhenRecordingTheRelayerBalanceOnOneChain(t *testing.T) {
	t.Parallel()

	t.Run("Given the chain has no configured RPC", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log that the balance was not read, and record none", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, nil)

			suite.sut.Record(context.Background(), 1)

			suite.assertNotRead(t, 1)
		})
	})

	t.Run("Given the relayer key cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log that the balance was not read, and record none", func(t *testing.T) {
			t.Parallel()

			mockRelayerKeyStorage := interfaces_mocks.NewMockRelayerKeyStorageInterface(gomock.NewController(t))
			mockRelayerKeyStorage.EXPECT().ReadPrivateKey(gomock.Any()).Return("", errors.New("vault sealed"))
			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, mockRelayerKeyStorage)

			suite.sut.Record(context.Background(), suite.chain.ChainId)

			suite.assertNotRead(t, suite.chain.ChainId)
		})
	})

	t.Run("Given the chain is unreachable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should log that the balance was not read, and record none", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, nil)

			suite.sut.Record(context.Background(), unreachableChainId)

			suite.assertNotRead(t, unreachableChainId)
		})
	})

	t.Run("Given the request that settled was cancelled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still record the relayer's balance on that chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, nil)
			recorded := suite.expectBalance(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			suite.sut.Record(ctx, suite.chain.ChainId)

			suite.assertRecorded(t, recorded)
		})
	})
}

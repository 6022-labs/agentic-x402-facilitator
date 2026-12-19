package services_test

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"testing/synctest"

	x402_facilitator_services "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services"
	x402_facilitator_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/settings"
	metrics_mocks "github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_mocks/metrics_mocks/interfaces_mocks"
	interfaces_mocks "github.com/6022-labs/agentic-x402-facilitator/tests/x402_facilitator_mocks/services_mocks/interfaces_mocks"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenRecordingTheRelayerBalanceTestingSuite struct {
	mockRelayerAccount *interfaces_mocks.MockRelayerAccountInterface
	mockRelayerMetrics *metrics_mocks.MockRelayerMetricsInterface
	sut                *x402_facilitator_services.RelayerBalanceRecorder
}

func WhenRecordingTheRelayerBalanceBeforeEach(t *testing.T) *WhenRecordingTheRelayerBalanceTestingSuite {
	mockController := gomock.NewController(t)
	mockRelayerAccount := interfaces_mocks.NewMockRelayerAccountInterface(mockController)
	mockRelayerMetrics := metrics_mocks.NewMockRelayerMetricsInterface(mockController)

	return &WhenRecordingTheRelayerBalanceTestingSuite{
		mockRelayerAccount: mockRelayerAccount,
		mockRelayerMetrics: mockRelayerMetrics,
		sut: x402_facilitator_services.NewRelayerBalanceRecorder(
			&x402_facilitator_settings.TokensSettings{137: {}, 80002: {}},
			mockRelayerAccount,
			mockRelayerMetrics,
			zap.NewNop(),
		),
	}
}

func TestWhenRecordingTheRelayerBalanceOnOneChain(t *testing.T) {
	t.Parallel()

	t.Run("Given the balance cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should leave the recorded balance as it is", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRecordingTheRelayerBalanceBeforeEach(t)
				suite.mockRelayerAccount.EXPECT().
					Balance(gomock.Any(), uint64(80002)).
					Return(nil, errors.New("rpc down"))
				suite.mockRelayerMetrics.EXPECT().
					RecordBalance(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)

				suite.sut.Record(context.Background(), 80002)

				synctest.Wait()
			})
		})
	})

	t.Run("Given the request that settled was cancelled", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still record the relayer's balance on that chain", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRecordingTheRelayerBalanceBeforeEach(t)
				suite.mockRelayerAccount.EXPECT().
					Balance(gomock.Cond(func(ctx context.Context) bool { return ctx.Err() == nil }), uint64(80002)).
					Return(big.NewInt(42), nil)
				suite.mockRelayerMetrics.EXPECT().
					RecordBalance(gomock.Any(), uint64(80002), big.NewInt(42))
				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				suite.sut.Record(ctx, 80002)

				synctest.Wait()
			})
		})
	})

	t.Run("Given the balance can be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record it for that chain only", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRecordingTheRelayerBalanceBeforeEach(t)
				suite.mockRelayerAccount.EXPECT().Balance(gomock.Any(), uint64(80002)).Return(big.NewInt(42), nil)
				suite.mockRelayerMetrics.EXPECT().
					RecordBalance(gomock.Any(), uint64(80002), big.NewInt(42))

				suite.sut.Record(context.Background(), 80002)

				synctest.Wait()
			})
		})
	})
}

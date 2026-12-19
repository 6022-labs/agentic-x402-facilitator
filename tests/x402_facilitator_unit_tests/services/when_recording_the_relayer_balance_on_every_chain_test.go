package services_test

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"testing/synctest"

	"go.uber.org/mock/gomock"
)

func TestWhenRecordingTheRelayerBalanceOnEveryChain(t *testing.T) {
	t.Parallel()

	t.Run("Given the balance cannot be read on one of the chains", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still record it on the other chain", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRecordingTheRelayerBalanceBeforeEach(t)
				suite.mockRelayerAccount.EXPECT().Balance(gomock.Any(), uint64(137)).Return(nil, errors.New("rpc down"))
				suite.mockRelayerAccount.EXPECT().Balance(gomock.Any(), uint64(80002)).Return(big.NewInt(42), nil)
				suite.mockRelayerMetrics.EXPECT().
					RecordBalance(gomock.Any(), uint64(80002), big.NewInt(42))

				suite.sut.RecordAll(context.Background())

				synctest.Wait()
			})
		})
	})

	t.Run("Given the balance can be read on every chain", func(t *testing.T) {
		t.Parallel()

		t.Run("Should record each chain's own balance", func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				suite := WhenRecordingTheRelayerBalanceBeforeEach(t)
				suite.mockRelayerAccount.EXPECT().Balance(gomock.Any(), uint64(137)).Return(big.NewInt(7), nil)
				suite.mockRelayerAccount.EXPECT().Balance(gomock.Any(), uint64(80002)).Return(big.NewInt(42), nil)
				suite.mockRelayerMetrics.EXPECT().RecordBalance(gomock.Any(), uint64(137), big.NewInt(7))
				suite.mockRelayerMetrics.EXPECT().
					RecordBalance(gomock.Any(), uint64(80002), big.NewInt(42))

				suite.sut.RecordAll(context.Background())

				synctest.Wait()
			})
		})
	})
}

package services_test

import (
	"context"
	"testing"
)

func TestWhenRecordingTheRelayerBalanceOnEveryChain(t *testing.T) {
	t.Parallel()

	t.Run("Given one of the configured chains is unreachable", func(t *testing.T) {
		t.Parallel()

		t.Run("Should still record the relayer's balance on the reachable chain", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, nil)
			recorded := suite.expectBalance(t)

			suite.sut.RecordAll(context.Background())

			suite.assertRecorded(t, recorded)
		})

		t.Run("Should log that the unreachable chain's balance was not read", func(t *testing.T) {
			t.Parallel()

			suite := WhenRecordingTheRelayerBalanceOnOneChainBeforeEach(t, nil)
			recorded := suite.expectBalance(t)

			suite.sut.RecordAll(context.Background())

			suite.assertNotRead(t, unreachableChainId)
			suite.assertRecorded(t, recorded)
		})
	})
}

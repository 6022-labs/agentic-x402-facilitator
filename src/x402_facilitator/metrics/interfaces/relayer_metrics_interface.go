package interfaces

import (
	"context"
	"math/big"
)

// RelayerMetricsInterface records the gas the relayer's settlements cost and what it has left.
type RelayerMetricsInterface interface {
	// RecordGasSpent records one mined settlement's gas; status is "confirmed" or "reverted".
	RecordGasSpent(ctx context.Context, chainId uint64, gasUsed uint64, costWei *big.Int, status string)
	// RecordBalance records the native token the relayer has left on one chain.
	RecordBalance(ctx context.Context, chainId uint64, balanceWei *big.Int)
}

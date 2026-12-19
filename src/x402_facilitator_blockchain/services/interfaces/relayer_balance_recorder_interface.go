package interfaces

import "context"

// RelayerBalanceRecorderInterface feeds the relayer balance gauge in the background, so no caller waits on the RPC.
type RelayerBalanceRecorderInterface interface {
	// Record reads and records the balance on one chain, leaving the gauge as it is when the chain cannot be read.
	Record(ctx context.Context, chainId uint64)
	// RecordAll does the same on every configured chain.
	RecordAll(ctx context.Context)
}

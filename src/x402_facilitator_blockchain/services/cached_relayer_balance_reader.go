package services

import (
	"context"
	"math/big"
	"sync"
	"time"

	blockchain_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/services/interfaces"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
)

// relayerBalanceMaxAge exceeds the 10 idle minutes after which a host without outbound traffic sleeps.
const relayerBalanceMaxAge = 15 * time.Minute

// CachedRelayerBalanceReader keeps the collection of the balance gauge from calling every RPC each minute.
type CachedRelayerBalanceReader struct {
	relayerBalanceReader blockchain_interfaces.RelayerBalanceReaderInterface
	chainsSettings       *blockchain_settings.ChainsSettings
	mu                   sync.Mutex
	balances             map[uint64]*big.Int
	readAt               time.Time
}

func NewCachedRelayerBalanceReader(
	relayerBalanceReader blockchain_interfaces.RelayerBalanceReaderInterface,
	chainsSettings *blockchain_settings.ChainsSettings,
) *CachedRelayerBalanceReader {
	return &CachedRelayerBalanceReader{relayerBalanceReader: relayerBalanceReader, chainsSettings: chainsSettings}
}

func (r *CachedRelayerBalanceReader) Balances(ctx context.Context) map[uint64]*big.Int {
	r.mu.Lock()
	defer r.mu.Unlock()

	// A chain that could not be read is retried at the next call.
	isComplete := len(r.balances) == len(r.chainsSettings.ChainIds())
	if isComplete && time.Since(r.readAt) < relayerBalanceMaxAge {
		return r.balances
	}
	r.balances = r.relayerBalanceReader.Balances(ctx)
	r.readAt = time.Now()
	return r.balances
}

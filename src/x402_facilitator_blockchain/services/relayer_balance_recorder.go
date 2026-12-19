package services

import (
	"context"
	"fmt"
	"math/big"
	"sync"

	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/factory"
	metrics_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/metrics/interfaces"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
	"go.uber.org/zap"
)

// RelayerBalanceRecorder reads a balance only when asked: polling it would keep an idle host from sleeping.
type RelayerBalanceRecorder struct {
	ethClientFactory  *factory.EthClientFactory
	transactorFactory *factory.TransactorFactory
	chainsSettings    *blockchain_settings.ChainsSettings
	relayerMetrics    metrics_interfaces.RelayerMetricsInterface
	logger            *zap.Logger
	// mu keeps a slow read from overwriting a newer balance.
	mu sync.Mutex
}

func NewRelayerBalanceRecorder(
	ethClientFactory *factory.EthClientFactory,
	transactorFactory *factory.TransactorFactory,
	chainsSettings *blockchain_settings.ChainsSettings,
	relayerMetrics metrics_interfaces.RelayerMetricsInterface,
	logger *zap.Logger,
) *RelayerBalanceRecorder {
	return &RelayerBalanceRecorder{
		ethClientFactory:  ethClientFactory,
		transactorFactory: transactorFactory,
		chainsSettings:    chainsSettings,
		relayerMetrics:    relayerMetrics,
		logger:            logger,
	}
}

func (r *RelayerBalanceRecorder) Record(ctx context.Context, chainId uint64) {
	// The request that settled may end before the read does.
	go r.record(context.WithoutCancel(ctx), chainId)
}

func (r *RelayerBalanceRecorder) RecordAll(ctx context.Context) {
	for _, chainId := range r.chainsSettings.ChainIds() {
		r.Record(ctx, chainId)
	}
}

func (r *RelayerBalanceRecorder) record(ctx context.Context, chainId uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	balance, err := r.balance(ctx, chainId)
	if err != nil {
		r.logger.Warn("relayer balance not read", zap.Uint64("chainId", chainId), zap.Error(err))
		return
	}
	r.relayerMetrics.RecordBalance(ctx, chainId, balance)
}

func (r *RelayerBalanceRecorder) balance(ctx context.Context, chainId uint64) (*big.Int, error) {
	chain := r.chainsSettings.Get(chainId)
	if chain == nil {
		return nil, fmt.Errorf("no RPC configured for chain %d", chainId)
	}
	client, err := r.ethClientFactory.For(chainId)
	if err != nil {
		return nil, err
	}
	relayer, err := r.transactorFactory.Address(ctx)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, chain.RequestTimeout)
	defer cancel()
	return client.BalanceAt(ctx, relayer, nil)
}

package services

import (
	"context"
	"sync"

	metrics_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/metrics/interfaces"
	x402_facilitator_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services/interfaces"
	x402_facilitator_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/settings"
	"go.uber.org/zap"
)

// RelayerBalanceRecorder reads a balance only when asked: polling it would keep an idle host from sleeping.
type RelayerBalanceRecorder struct {
	tokensSettings *x402_facilitator_settings.TokensSettings
	relayerAccount x402_facilitator_interfaces.RelayerAccountInterface
	relayerMetrics metrics_interfaces.RelayerMetricsInterface
	logger         *zap.Logger
	// mu keeps a slow read from overwriting a newer balance.
	mu sync.Mutex
}

func NewRelayerBalanceRecorder(
	tokensSettings *x402_facilitator_settings.TokensSettings,
	relayerAccount x402_facilitator_interfaces.RelayerAccountInterface,
	relayerMetrics metrics_interfaces.RelayerMetricsInterface,
	logger *zap.Logger,
) *RelayerBalanceRecorder {
	return &RelayerBalanceRecorder{
		tokensSettings: tokensSettings,
		relayerAccount: relayerAccount,
		relayerMetrics: relayerMetrics,
		logger:         logger,
	}
}

func (r *RelayerBalanceRecorder) Record(ctx context.Context, chainId uint64) {
	// The request that settled may end before the read does.
	go r.record(context.WithoutCancel(ctx), chainId)
}

func (r *RelayerBalanceRecorder) RecordAll(ctx context.Context) {
	for _, chainId := range r.tokensSettings.ChainIds() {
		r.Record(ctx, chainId)
	}
}

func (r *RelayerBalanceRecorder) record(ctx context.Context, chainId uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	balance, err := r.relayerAccount.Balance(ctx, chainId)
	if err != nil {
		r.logger.Warn("relayer balance not read", zap.Uint64("chainId", chainId), zap.Error(err))
		return
	}
	r.relayerMetrics.RecordBalance(ctx, chainId, balance)
}

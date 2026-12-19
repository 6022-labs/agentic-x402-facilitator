package metrics

import (
	"context"
	"math/big"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

var weiPerNativeToken = new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))

type RelayerMetrics struct {
	gasUsed  metric.Int64Counter
	gasSpent metric.Float64Counter
	balance  metric.Float64Gauge
}

func NewRelayerMetrics() *RelayerMetrics {
	noopMeter := noop.NewMeterProvider().Meter(meterName)
	meter := otel.GetMeterProvider().Meter(meterName)

	gasUsed, err := meter.Int64Counter(
		"x402.facilitator.relayer.gas.used",
		metric.WithUnit("{gas}"),
		metric.WithDescription("Gas units the relayer's mined settlements used"),
	)
	if err != nil {
		gasUsed, _ = noopMeter.Int64Counter("x402.facilitator.relayer.gas.used")
	}

	gasSpent, err := meter.Float64Counter(
		"x402.facilitator.relayer.gas.spent",
		metric.WithUnit("{native_token}"),
		metric.WithDescription("Native token the relayer paid for its mined settlements"),
	)
	if err != nil {
		gasSpent, _ = noopMeter.Float64Counter("x402.facilitator.relayer.gas.spent")
	}

	balance, err := meter.Float64Gauge(
		"x402.facilitator.relayer.balance",
		metric.WithUnit("{native_token}"),
		metric.WithDescription("Native token balance of the relayer wallet"),
	)
	if err != nil {
		balance, _ = noopMeter.Float64Gauge("x402.facilitator.relayer.balance")
	}

	return &RelayerMetrics{gasUsed: gasUsed, gasSpent: gasSpent, balance: balance}
}

func (m *RelayerMetrics) RecordGasSpent(
	ctx context.Context,
	chainId uint64,
	gasUsed uint64,
	costWei *big.Int,
	status string,
) {
	attrs := metric.WithAttributes(m.chainAttribute(chainId), attribute.String("x402.settlement.status", status))
	m.gasUsed.Add(ctx, int64(gasUsed), attrs)
	m.gasSpent.Add(ctx, m.toNativeToken(costWei), attrs)
}

func (m *RelayerMetrics) RecordBalance(ctx context.Context, chainId uint64, balanceWei *big.Int) {
	m.balance.Record(ctx, m.toNativeToken(balanceWei), metric.WithAttributes(m.chainAttribute(chainId)))
}

func (m *RelayerMetrics) toNativeToken(wei *big.Int) float64 {
	value, _ := new(big.Float).Quo(new(big.Float).SetInt(wei), weiPerNativeToken).Float64()
	return value
}

func (m *RelayerMetrics) chainAttribute(chainId uint64) attribute.KeyValue {
	return attribute.String("chain.id", strconv.FormatUint(chainId, 10))
}

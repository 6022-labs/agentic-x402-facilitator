package configurations

import (
	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/metrics"
	metrics_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/metrics/interfaces"
	x402_facilitator_services "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services"
	x402_facilitator_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services/interfaces"
	x402_facilitator_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/settings"
	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/use_cases"
	"go.uber.org/dig"
)

const assetTransferMethodStrategiesGroup = "asset_transfer_method_strategies"

func AddX402FacilitatorConfiguration(container *dig.Container) {
	if err := container.Provide(x402_facilitator_settings.NewTokensSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(x402_facilitator_settings.NewRateLimitSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(x402_facilitator_settings.NewProxySettings); err != nil {
		panic(err)
	}

	if err := container.Provide(x402_facilitator_settings.NewAccessSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(x402_facilitator_settings.NewSettlementSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(x402_facilitator_settings.NewGasBudgetSettings); err != nil {
		panic(err)
	}

	if err := container.Provide(
		metrics.NewFacilitatorMetrics,
		dig.As(new(metrics_interfaces.FacilitatorMetricsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		metrics.NewRelayerMetrics,
		dig.As(new(metrics_interfaces.RelayerMetricsInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewPayToEligibilityChecker,
		dig.As(new(x402_facilitator_interfaces.PayToEligibilityCheckerInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewAssetTransferMethodStrategies,
		dig.As(new(x402_facilitator_interfaces.AssetTransferMethodStrategiesInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewEip3009AssetTransferMethodStrategy,
		dig.Group(assetTransferMethodStrategiesGroup),
		dig.As(new(x402_facilitator_interfaces.AssetTransferMethodStrategyInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewPermit2AssetTransferMethodStrategy,
		dig.Group(assetTransferMethodStrategiesGroup),
		dig.As(new(x402_facilitator_interfaces.AssetTransferMethodStrategyInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewPayerLimiter,
		dig.As(new(x402_facilitator_interfaces.PayerLimiterInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewGasBudget,
		dig.As(new(x402_facilitator_interfaces.GasBudgetInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewPaymentVerifier,
		dig.As(new(x402_facilitator_interfaces.PaymentVerifierInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewSettlementGuard,
		dig.As(new(x402_facilitator_interfaces.SettlementGuardInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(
		x402_facilitator_services.NewRelayerBalanceRecorder,
		dig.As(new(x402_facilitator_interfaces.RelayerBalanceRecorderInterface)),
	); err != nil {
		panic(err)
	}

	if err := container.Provide(use_cases.NewVerifyPayment); err != nil {
		panic(err)
	}

	if err := container.Provide(use_cases.NewSettlePayment); err != nil {
		panic(err)
	}

	if err := container.Provide(use_cases.NewGetSupported); err != nil {
		panic(err)
	}

	if err := container.Provide(use_cases.NewGetHealth); err != nil {
		panic(err)
	}
}

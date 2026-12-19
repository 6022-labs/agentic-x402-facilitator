package configurations

import (
	"context"

	x402_facilitator_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator/services/interfaces"
	"go.uber.org/dig"
)

// ConfigureRelayerBalance fills the balance gauge at startup: until a settlement, nothing else records it.
func ConfigureRelayerBalance(container *dig.Container) {
	if err := container.Invoke(
		func(relayerBalanceRecorder x402_facilitator_interfaces.RelayerBalanceRecorderInterface) {
			relayerBalanceRecorder.RecordAll(context.Background())
		},
	); err != nil {
		panic(err)
	}
}

package configurations

import (
	"context"

	blockchain_interfaces "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/services/interfaces"
	"go.uber.org/dig"
)

// ConfigureRelayerBalance fills the balance gauge at startup: until a settlement, nothing else records it.
func ConfigureRelayerBalance(container *dig.Container) {
	if err := container.Invoke(func(relayerBalanceRecorder blockchain_interfaces.RelayerBalanceRecorderInterface) {
		relayerBalanceRecorder.RecordAll(context.Background())
	}); err != nil {
		panic(err)
	}
}

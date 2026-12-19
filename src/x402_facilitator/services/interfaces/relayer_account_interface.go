package interfaces

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// RelayerAccountInterface is the wallet that submits settlements and pays their gas.
type RelayerAccountInterface interface {
	Address(ctx context.Context) (common.Address, error)
	// Balance returns the native token left on one chain, in wei.
	Balance(ctx context.Context, chainId uint64) (*big.Int, error)
}

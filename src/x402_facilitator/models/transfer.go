package models

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type TransferStatus string

const (
	TransferStatusConfirmed TransferStatus = "confirmed"
	TransferStatusReverted  TransferStatus = "reverted"
	// TransferStatusPending is a broadcast transfer still unconfirmed when the receipt wait ended.
	TransferStatusPending TransferStatus = "pending"
)

// Transfer is a broadcast transferWithAuthorization and how far it got.
type Transfer struct {
	TxHash common.Hash
	Status TransferStatus
	// GasUsed is zero until the transfer is mined.
	GasUsed uint64
	// GasCost is what the relayer paid in wei, nil until mined or when the node returns no gas price.
	GasCost *big.Int
}

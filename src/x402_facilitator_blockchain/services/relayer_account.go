package services

import (
	"context"
	"fmt"
	"math/big"

	"github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/factory"
	blockchain_settings "github.com/6022-labs/agentic-x402-facilitator/src/x402_facilitator_blockchain/settings"
	"github.com/ethereum/go-ethereum/common"
)

type RelayerAccount struct {
	ethClientFactory  *factory.EthClientFactory
	transactorFactory *factory.TransactorFactory
	chainsSettings    *blockchain_settings.ChainsSettings
}

func NewRelayerAccount(
	ethClientFactory *factory.EthClientFactory,
	transactorFactory *factory.TransactorFactory,
	chainsSettings *blockchain_settings.ChainsSettings,
) *RelayerAccount {
	return &RelayerAccount{
		ethClientFactory:  ethClientFactory,
		transactorFactory: transactorFactory,
		chainsSettings:    chainsSettings,
	}
}

func (a *RelayerAccount) Address(ctx context.Context) (common.Address, error) {
	return a.transactorFactory.Address(ctx)
}

func (a *RelayerAccount) Balance(ctx context.Context, chainId uint64) (*big.Int, error) {
	chain := a.chainsSettings.Get(chainId)
	if chain == nil {
		return nil, fmt.Errorf("no RPC configured for chain %d", chainId)
	}
	client, err := a.ethClientFactory.For(chainId)
	if err != nil {
		return nil, err
	}
	relayer, err := a.transactorFactory.Address(ctx)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, chain.RequestTimeout)
	defer cancel()
	return client.BalanceAt(ctx, relayer, nil)
}

package test

import (
	"context"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	ethchannel "github.com/perun-network/perun-eth-backend/channel"
	"perun.network/go-perun/channel"
)

// adjustCoordinatorGasLimit is the gas limit for the coordinator contract.
const coordinatorGasLimit = uint64(1000000)

type SimCoordinator struct {
	ethchannel.Coordinator
	sb *SimulatedBackend
}

// NewSimCoordinator returns a new SimCoordinator for the given backend. The
// backend must be a SimulatedBackend or it panics.
func NewSimCoordinator(backend ethchannel.ContractBackend, contract common.Address, receiver common.Address, acc accounts.Account) *SimCoordinator {
	sb, ok := unwrapSimulatedBackend(backend.ContractInterface)
	if !ok {
		panic("SimCoordinator can only be created with a SimulatedBackend.")
	}
	return &SimCoordinator{
		Coordinator: *ethchannel.NewCoordinator(backend, contract, receiver, acc, coordinatorGasLimit),
		sb:          sb,
	}
}

// Subscribe returns a RegisteredEvent subscription on the simulated
// blockchain backend.
func (a *SimCoordinator) Subscribe(ctx context.Context, chID channel.ID) (channel.AdjudicatorSubscription, error) {
	sub, err := a.Coordinator.Subscribe(ctx, chID)
	if err != nil {
		return nil, err
	}
	return &SimRegisteredSub{
		RegisteredSub: sub.(*ethchannel.RegisteredSub),
		sb:            a.sb,
	}, nil
}

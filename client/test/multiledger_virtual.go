package test

import (
	"context"
	"math/big"
	"testing"
	"time"

	ethwallet "github.com/perun-network/perun-eth-backend/wallet"
	"perun.network/go-perun/channel"
	ctest "perun.network/go-perun/client/test"
	"perun.network/go-perun/wire"
	"polycry.pt/poly-go/test"
)

const (
	challengeDuration = 10 * uint64(time.Second/BlockInterval)
)

// SetupMultiLedgerVirtualTest creates a multi-ledger virtual test setup.
func SetupMultiLedgerVirtualTest(t *testing.T, testDuration time.Duration) ctest.MultiLedgerVirtualSetup {
	t.Helper()
	rng := test.Prng(t)

	ctx, cancel := context.WithTimeout(context.Background(), testDuration)
	defer cancel()

	l1 := setupLedger(ctx, t, rng, big.NewInt(1337)) //nolint:mnd
	l2 := setupLedger(ctx, t, rng, big.NewInt(1338)) //nolint:mnd

	// Setup message bus.
	bus := wire.NewLocalBus()

	// Setup clients.
	c1 := setupClient(t, rng, l1, l2, bus)
	c2 := setupClient(t, rng, l1, l2, bus)
	hub := setupClient(t, rng, l1, l2, bus)

	// Setup coordinator.
	coordinator := setupCoordinator(t, rng, l1, l2, bus)

	// Fund accounts.
	l1.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(c1.WalletAddress[ethwallet.BackendID]))
	l1.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(c2.WalletAddress[ethwallet.BackendID]))
	l1.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(hub.WalletAddress[ethwallet.BackendID]))
	l2.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(c1.WalletAddress[ethwallet.BackendID]))
	l2.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(c2.WalletAddress[ethwallet.BackendID]))
	l2.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(hub.WalletAddress[ethwallet.BackendID]))

	// Fund coordinator accounts.
	l1.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(coordinator.WalletAddress[ethwallet.BackendID]))
	l2.simSetup.SimBackend.FundAddress(ctx, ethwallet.AsEthAddr(coordinator.WalletAddress[ethwallet.BackendID]))

	return ctest.MultiLedgerVirtualSetup{
		Alice:       c1,
		Bob:         c2,
		Hub:         hub,
		Coordinator: coordinator,
		Asset1:      l1.asset,
		Asset2:      l2.asset,
		Balances: ctest.MultiLedgerVirtualBalances{
			// Alice and Hub each hold 10 of each asset in the Alice-Hub parent.
			InitBalsAliceHub: channel.Balances{
				{EtherToWei(10), EtherToWei(10)},
				{EtherToWei(10), EtherToWei(10)},
			},
			// Bob and Hub each hold 10 of each asset in the Bob-Hub parent.
			InitBalsBobHub: channel.Balances{
				{EtherToWei(10), EtherToWei(10)},
				{EtherToWei(10), EtherToWei(10)},
			},
			// Virtual channel: equal initial split.
			InitBalsVirtual: channel.Balances{
				{EtherToWei(5), EtherToWei(5)},
				{EtherToWei(5), EtherToWei(5)},
			},
			// After one update Alice transfers value to Bob.
			UpdateBalsVirtual: channel.Balances{
				{EtherToWei(2), EtherToWei(8)},
				{EtherToWei(3), EtherToWei(7)},
			},
			// Alice-Hub final: Alice=10-5+update_alice, Hub=10-5+update_bob
			FinalBalsAlice: channel.Balances{
				{EtherToWei(7), EtherToWei(13)},
				{EtherToWei(8), EtherToWei(12)},
			},
			// Bob-Hub final: Bob=10-5+update_bob, Hub=10-5+update_alice
			FinalBalsBob: channel.Balances{
				{EtherToWei(13), EtherToWei(7)},
				{EtherToWei(12), EtherToWei(8)},
			},
		},
		ChallengeDuration:  challengeDuration,
		BalanceDelta:       EtherToWei(0.001),
		WaitWatcherTimeout: 100 * time.Millisecond,
		IsUTXO:             false,
	}
}

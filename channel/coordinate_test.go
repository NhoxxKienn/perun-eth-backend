// Copyright 2025 - See NOTICE file for copyright holders.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package channel_test

import (
	"context"
	"math/big"
	"math/rand"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ethchannel "github.com/perun-network/perun-eth-backend/channel"
	"github.com/perun-network/perun-eth-backend/channel/test"
	ethwallet "github.com/perun-network/perun-eth-backend/wallet"
	"github.com/perun-network/perun-eth-backend/wallet/keystore"
	"perun.network/go-perun/channel"
	channeltest "perun.network/go-perun/channel/test"
	"perun.network/go-perun/wallet"
	wallettest "perun.network/go-perun/wallet/test"
	pkgtest "polycry.pt/poly-go/test"
)

// coordTestSetup holds everything needed to run coordinate unit tests.
// It uses a single simulated chain but creates a multi-ledger state by
// combining the real ETH asset with a second asset that has a different
// chain ID (funded via NoOpDepositor so no real deposit is needed).
type coordTestSetup struct {
	sim      *test.SimSetup
	adjAddr  common.Address
	adj      *test.SimAdjudicator  // participant 0's adjudicator
	coord    *test.SimCoordinator
	coordAcc *keystore.Account
	funders  []*ethchannel.Funder // one funder per participant
	accs     []*keystore.Account
	parts    []map[wallet.BackendID]wallet.Address
	asset1   *ethchannel.Asset // ETH asset on chain1 (real)
	asset2   *ethchannel.Asset // ETH asset on chain2 (no-op on chain1)
}

// newCoordTestSetup builds a coordTestSetup with n participant accounts.
func newCoordTestSetup(t *testing.T, rng *rand.Rand, n int) *coordTestSetup {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*defaultTxTimeout)
	defer cancel()

	// Chain 1 simulation (chain ID 1337).
	sim := test.NewSimSetup(t, rng, TxFinalityDepth, blockInterval,
		test.WithChainID(big.NewInt(1337)))

	// Deploy adjudicator and ETH asset holder on chain 1.
	adjAddr, err := ethchannel.DeployAdjudicator(ctx, *sim.CB, sim.TxSender.Account)
	require.NoError(t, err)
	assetAddr, err := ethchannel.DeployETHAssetholder(ctx, *sim.CB, adjAddr, sim.TxSender.Account)
	require.NoError(t, err)
	asset1 := ethchannel.NewAsset(big.NewInt(1337), assetAddr)

	// asset2 lives on chain 2 (different chain ID makes it multi-ledger).
	asset2 := ethchannel.NewAsset(big.NewInt(1338), common.Address{})

	const ethGasLimit = uint64(50000)

	// Create participant accounts, funders, and a participant-0 adjudicator.
	ksWallet := wallettest.RandomWallet(test.BackendID).(*keystore.Wallet)
	accs := make([]*keystore.Account, n)
	parts := make([]map[wallet.BackendID]wallet.Address, n)
	funders := make([]*ethchannel.Funder, n)
	for i := range accs {
		accs[i] = ksWallet.NewRandomAccount(rng).(*keystore.Account)
		parts[i] = map[wallet.BackendID]wallet.Address{test.BackendID: accs[i].Address()}
		sim.SimBackend.FundAddress(ctx, accs[i].Account.Address)
		cb := ethchannel.NewContractBackend(
			sim.SimBackend,
			ethchannel.MakeChainID(big.NewInt(1337)),
			keystore.NewTransactor(*ksWallet, sim.SimBackend.Signer),
			TxFinalityDepth,
		)
		funders[i] = ethchannel.NewFunder(cb)
		require.True(t, funders[i].RegisterAsset(*asset1, ethchannel.NewETHDepositor(ethGasLimit), accs[i].Account))
		require.True(t, funders[i].RegisterAsset(*asset2, ethchannel.NewNoOpDepositor(), accs[i].Account))
	}

	cb0 := ethchannel.NewContractBackend(
		sim.SimBackend,
		ethchannel.MakeChainID(big.NewInt(1337)),
		keystore.NewTransactor(*ksWallet, sim.SimBackend.Signer),
		TxFinalityDepth,
	)
	recvAddr := common.Address(*parts[0][test.BackendID].(*ethwallet.Address))
	adj := test.NewSimAdjudicator(cb0, adjAddr, recvAddr, accs[0].Account)

	// Coordinator account and SimCoordinator on chain 1.
	coordAcc := ksWallet.NewRandomAccount(rng).(*keystore.Account)
	sim.SimBackend.FundAddress(ctx, coordAcc.Account.Address)
	coordCB := ethchannel.NewContractBackend(
		sim.SimBackend,
		ethchannel.MakeChainID(big.NewInt(1337)),
		keystore.NewTransactor(*ksWallet, sim.SimBackend.Signer),
		TxFinalityDepth,
	)
	coord := test.NewSimCoordinator(coordCB, adjAddr, coordAcc.Account.Address, coordAcc.Account)

	return &coordTestSetup{
		sim:      sim,
		adjAddr:  adjAddr,
		adj:      adj,
		coord:    coord,
		coordAcc: coordAcc,
		funders:  funders,
		accs:     accs,
		parts:    parts,
		asset1:   asset1,
		asset2:   asset2,
	}
}

// newCoordParams creates a multi-ledger coordinated params/state pair for s.
func (s *coordTestSetup) newCoordParams(rng *rand.Rand) (*channel.Params, *channel.State) {
	return channeltest.NewRandomParamsAndState(
		rng,
		channeltest.WithChallengeDuration(60),
		channeltest.WithParts(s.parts),
		channeltest.WithAssets(s.asset1, s.asset2),
		channeltest.WithBackend(test.BackendID),
		channeltest.WithIsFinal(false),
		channeltest.WithoutApp(),
		channeltest.WithLedgerChannel(true),
		channeltest.WithVirtualChannel(false),
		channeltest.WithCoordinator(map[wallet.BackendID]wallet.Address{
			test.BackendID: s.coordAcc.Address(),
		}),
	)
}

// signCoordState returns the coordinator's signature over a channel state.
func signCoordState(t *testing.T, acc *keystore.Account, state *channel.State) wallet.Sig {
	t.Helper()
	sig, err := channel.Sign(acc, state, test.BackendID)
	require.NoError(t, err)
	return sig
}

// fundCoord funds both assets of a coordinated channel. asset2 deposits are
// no-ops so only asset1 (ETH on chain1) incurs a real transaction.
func (s *coordTestSetup) fund(ctx context.Context, t *testing.T, params *channel.Params, state *channel.State) {
	t.Helper()
	ct := pkgtest.NewConcurrent(t)
	n := len(s.funders)
	for i, funder := range s.funders {
		i, funder := i, funder
		go ct.StageN("funding", n, func(rt pkgtest.ConcT) {
			req := channel.NewFundingReq(params, state, channel.Index(i), state.Balances)
			require.NoError(rt, funder.Fund(ctx, *req))
		})
	}
	ct.Wait("funding")
}

// register signs and registers the channel state for participant 0.
func (s *coordTestSetup) register(ctx context.Context, t *testing.T, params *channel.Params, state *channel.State) channel.AdjudicatorReq {
	t.Helper()
	tx := testSignState(t, s.accs, state)
	req := channel.AdjudicatorReq{
		Params: params,
		Acc:    map[wallet.BackendID]wallet.Account{test.BackendID: s.accs[0]},
		Idx:    channel.Index(0),
		Tx:     tx,
	}
	require.NoError(t, s.adj.Register(ctx, req, nil))
	return req
}

// TestCoordinate_Basic tests the full Register → wait-for-timeout → Coordinate
// lifecycle for a two-asset multi-ledger coordinated channel.
func TestCoordinate_Basic(t *testing.T) {
	release := acquireHeavySimTestSlot(t)
	defer release()

	rng := pkgtest.Prng(t)
	s := newCoordTestSetup(t, rng, 2)
	params, state := s.newCoordParams(rng)

	ctx, cancel := context.WithTimeout(context.Background(), 4*defaultTxTimeout)
	defer cancel()

	s.fund(ctx, t, params, state)

	// Subscribe before Register to capture all events.
	sub, err := s.adj.Subscribe(ctx, params.ID())
	require.NoError(t, err)
	defer func() { require.NoError(t, sub.Close()) }()

	req := s.register(ctx, t, params, state)

	// Consume RegisteredEvent and advance simulated clock past the dispute timeout.
	regEvent := sub.Next()
	require.NotNil(t, regEvent)
	_, ok := regEvent.(*channel.RegisteredEvent)
	require.True(t, ok, "expected RegisteredEvent, got %T", regEvent)
	require.NoError(t, regEvent.Timeout().Wait(ctx))

	// Coordinate: coordinator signs both assets' states (single state here).
	sigs := []wallet.Sig{signCoordState(t, s.coordAcc, state)}
	require.NoError(t, s.coord.Coordinate(ctx, req, nil, sigs))

	// The subscription must deliver a CoordinatedEvent next.
	coordEvent := sub.Next()
	require.NotNil(t, coordEvent)
	_, ok = coordEvent.(*channel.CoordinatedEvent)
	assert.True(t, ok, "expected CoordinatedEvent, got %T", coordEvent)
	assert.Equal(t, state.Version, coordEvent.Version())
}

// TestCoordinate_Idempotent verifies that calling Coordinate twice on an already
// coordinated channel succeeds (benign-failure path in ensureCoordinated).
func TestCoordinate_Idempotent(t *testing.T) {
	release := acquireHeavySimTestSlot(t)
	defer release()

	rng := pkgtest.Prng(t)
	s := newCoordTestSetup(t, rng, 1)
	params, state := s.newCoordParams(rng)

	ctx, cancel := context.WithTimeout(context.Background(), 4*defaultTxTimeout)
	defer cancel()

	s.fund(ctx, t, params, state)

	sub, err := s.adj.Subscribe(ctx, params.ID())
	require.NoError(t, err)
	defer func() { require.NoError(t, sub.Close()) }()

	req := s.register(ctx, t, params, state)
	require.NoError(t, sub.Next().Timeout().Wait(ctx))

	sigs := []wallet.Sig{signCoordState(t, s.coordAcc, state)}
	require.NoError(t, s.coord.Coordinate(ctx, req, nil, sigs), "first Coordinate")
	assert.NoError(t, s.coord.Coordinate(ctx, req, nil, sigs), "second Coordinate should be idempotent")
}

// TestCoordinate_UnregisteredIsNoop verifies that Coordinate on a channel with no
// on-chain dispute record is silently ignored.
func TestCoordinate_UnregisteredIsNoop(t *testing.T) {
	rng := pkgtest.Prng(t)
	s := newCoordTestSetup(t, rng, 1)
	params, state := s.newCoordParams(rng)

	ctx, cancel := context.WithTimeout(context.Background(), defaultTxTimeout)
	defer cancel()

	// Fund but do NOT register.
	s.fund(ctx, t, params, state)

	tx := testSignState(t, s.accs, state)
	req := channel.AdjudicatorReq{
		Params: params,
		Acc:    map[wallet.BackendID]wallet.Account{test.BackendID: s.accs[0]},
		Idx:    channel.Index(0),
		Tx:     tx,
	}
	sigs := []wallet.Sig{signCoordState(t, s.coordAcc, state)}
	assert.NoError(t, s.coord.Coordinate(ctx, req, nil, sigs),
		"Coordinate with no on-chain dispute should be a no-op")
}

// TestCoordinate_Subscribe verifies that the coordinator's own subscription
// streams events in the correct order: RegisteredEvent → CoordinatedEvent.
func TestCoordinate_Subscribe(t *testing.T) {
	release := acquireHeavySimTestSlot(t)
	defer release()

	rng := pkgtest.Prng(t)
	s := newCoordTestSetup(t, rng, 1)
	params, state := s.newCoordParams(rng)

	ctx, cancel := context.WithTimeout(context.Background(), 4*defaultTxTimeout)
	defer cancel()

	s.fund(ctx, t, params, state)

	// Subscribe via the coordinator before anything is registered.
	coordSub, err := s.coord.Subscribe(ctx, params.ID())
	require.NoError(t, err)
	defer func() { require.NoError(t, coordSub.Close()) }()

	req := s.register(ctx, t, params, state)

	// First event from the coordinator sub must be a RegisteredEvent.
	e1 := coordSub.Next()
	require.NotNil(t, e1)
	_, ok := e1.(*channel.RegisteredEvent)
	require.True(t, ok, "first coordinator event should be RegisteredEvent, got %T", e1)

	// Advance simulated clock past the dispute timeout.
	require.NoError(t, e1.Timeout().Wait(ctx))

	sigs := []wallet.Sig{signCoordState(t, s.coordAcc, state)}
	require.NoError(t, s.coord.Coordinate(ctx, req, nil, sigs))

	// Second event must be a CoordinatedEvent.
	e2 := coordSub.Next()
	require.NotNil(t, e2)
	_, ok = e2.(*channel.CoordinatedEvent)
	assert.True(t, ok, "second coordinator event should be CoordinatedEvent, got %T", e2)
	assert.Equal(t, state.Version, e2.Version())
}

// TestCoordinate_CancelledContext verifies that Coordinate honours context
// cancellation: when the context is already done, Coordinate must return an error.
func TestCoordinate_CancelledContext(t *testing.T) {
	rng := pkgtest.Prng(t)
	s := newCoordTestSetup(t, rng, 1)
	params, state := s.newCoordParams(rng)

	fundCtx, fundCancel := context.WithTimeout(context.Background(), defaultTxTimeout)
	defer fundCancel()
	s.fund(fundCtx, t, params, state)

	tx := testSignState(t, s.accs, state)
	req := channel.AdjudicatorReq{
		Params: params,
		Acc:    map[wallet.BackendID]wallet.Account{test.BackendID: s.accs[0]},
		Idx:    channel.Index(0),
		Tx:     tx,
	}
	sigs := []wallet.Sig{signCoordState(t, s.coordAcc, state)}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTxTimeout)
	cancel() // cancel immediately

	assert.Error(t, s.coord.Coordinate(ctx, req, nil, sigs),
		"Coordinate with cancelled context should return error")
}

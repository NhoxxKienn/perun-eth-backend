package client

import (
	"context"
	"testing"
	"time"

	"github.com/perun-network/perun-eth-backend/client/test"
	ctest "perun.network/go-perun/client/test"
)

const (
	challengeDuration = 10 * uint64(time.Second/test.BlockInterval)
	testDuration      = 60 * time.Second
)

func TestMultiLedgerVirtualHappy(t *testing.T) {
	mls := test.SetupMultiLedgerVirtualTest(t, testDuration)

	ctx, cancel := context.WithTimeout(context.Background(), testDuration)
	defer cancel()

	ctest.TestMultiLedgerVirtualHappy(ctx, t, mls, challengeDuration)
}

func TestMultiLedgerVirtualDispute(t *testing.T) {
	mls := test.SetupMultiLedgerVirtualTest(t, testDuration)

	ctx, cancel := context.WithTimeout(context.Background(), testDuration)
	defer cancel()

	ctest.TestMultiLedgerVirtualDispute(ctx, t, mls, challengeDuration)
}

func TestMultiLedgerVirtualCoordinate(t *testing.T) {
	mls := test.SetupMultiLedgerVirtualTest(t, testDuration)

	ctx, cancel := context.WithTimeout(context.Background(), testDuration)
	defer cancel()

	ctest.TestMultiLedgerVirtualCoordinate(ctx, t, mls, challengeDuration)
}

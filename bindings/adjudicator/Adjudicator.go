// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package adjudicator

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// AdjudicatorSignedState is an auto generated low-level Go binding around an user-defined struct.
type AdjudicatorSignedState struct {
	Params ChannelParams
	State  ChannelState
	Sigs   [][]byte
}

// ChannelAllocation is an auto generated low-level Go binding around an user-defined struct.
type ChannelAllocation struct {
	Assets   []ChannelAsset
	Backends []*big.Int
	Balances [][]*big.Int
	Locked   []ChannelSubAlloc
}

// ChannelAsset is an auto generated low-level Go binding around an user-defined struct.
type ChannelAsset struct {
	ChainID   *big.Int
	EthHolder common.Address
	CcHolder  []byte
}

// ChannelParams is an auto generated low-level Go binding around an user-defined struct.
type ChannelParams struct {
	ChallengeDuration *big.Int
	Nonce             *big.Int
	Participants      []ChannelParticipant
	App               common.Address
	LedgerChannel     bool
	VirtualChannel    bool
	Coordinator       common.Address
}

// ChannelParticipant is an auto generated low-level Go binding around an user-defined struct.
type ChannelParticipant struct {
	EthAddress common.Address
	CcAddress  []byte
}

// ChannelState is an auto generated low-level Go binding around an user-defined struct.
type ChannelState struct {
	ChannelID [32]byte
	Version   uint64
	Outcome   ChannelAllocation
	AppData   []byte
	IsFinal   bool
}

// ChannelSubAlloc is an auto generated low-level Go binding around an user-defined struct.
type ChannelSubAlloc struct {
	ID       [32]byte
	Balances []*big.Int
	IndexMap []uint16
}

// AdjudicatorMetaData contains all meta data concerning the Adjudicator contract.
var AdjudicatorMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"phase\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"timeout\",\"type\":\"uint64\"}],\"name\":\"ChannelUpdate\",\"type\":\"event\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"channelID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State[]\",\"name\":\"subStates\",\"type\":\"tuple[]\"}],\"name\":\"conclude\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"sigs\",\"type\":\"bytes[]\"}],\"name\":\"concludeFinal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"sigs\",\"type\":\"bytes[]\"}],\"internalType\":\"structAdjudicator.SignedState\",\"name\":\"channel\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"sigs\",\"type\":\"bytes[]\"}],\"internalType\":\"structAdjudicator.SignedState[]\",\"name\":\"subChannels\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes[]\",\"name\":\"coordSigs\",\"type\":\"bytes[]\"}],\"name\":\"coordinate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"disputes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"timeout\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"challengeDuration\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"internalType\":\"uint8\",\"name\":\"phase\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"stateHash\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"hasApp\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"}],\"name\":\"hashState\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"stateOld\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"actorIdx\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"sig\",\"type\":\"bytes\"}],\"name\":\"progress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"sigs\",\"type\":\"bytes[]\"}],\"internalType\":\"structAdjudicator.SignedState\",\"name\":\"channel\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"challengeDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"ethAddress\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccAddress\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Participant[]\",\"name\":\"participants\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"app\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"ledgerChannel\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"virtualChannel\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"coordinator\",\"type\":\"address\"}],\"internalType\":\"structChannel.Params\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"channelID\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"chainID\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"ethHolder\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"ccHolder\",\"type\":\"bytes\"}],\"internalType\":\"structChannel.Asset[]\",\"name\":\"assets\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"backends\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[][]\",\"name\":\"balances\",\"type\":\"uint256[][]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"ID\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint16[]\",\"name\":\"indexMap\",\"type\":\"uint16[]\"}],\"internalType\":\"structChannel.SubAlloc[]\",\"name\":\"locked\",\"type\":\"tuple[]\"}],\"internalType\":\"structChannel.Allocation\",\"name\":\"outcome\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"appData\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"isFinal\",\"type\":\"bool\"}],\"internalType\":\"structChannel.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"sigs\",\"type\":\"bytes[]\"}],\"internalType\":\"structAdjudicator.SignedState[]\",\"name\":\"subChannels\",\"type\":\"tuple[]\"}],\"name\":\"register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080604052348015600e575f5ffd5b50613c098061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610085575f3560e01c806394f23fbe1161005857806394f23fbe146101725780639620eee314610185578063cd91b8ac14610198578063ec53f6c8146101ab575f5ffd5b806311be1997146100895780637a114d3d146101295780637a8380b21461014a5780637c39037d1461015f575b5f5ffd5b6100e3610097366004612a52565b5f602081905290815260409020805460018201546002909201546001600160401b0380831693600160401b8404821693600160801b81049092169260ff600160c01b9093048316921686565b604080516001600160401b0397881681529587166020870152939095169284019290925260ff166060830152608082015290151560a082015260c0015b60405180910390f35b61013c61013736600461308c565b6101be565b604051908152602001610120565b61015d6101583660046133bb565b6101d6565b005b61013c61016d36600461341e565b610212565b61015d61018036600461344f565b61021c565b61015d61019336600461350d565b6104a6565b61015d6101a6366004613610565b610502565b61015d6101b936600461369b565b61066c565b5f6101c882610707565b805190602001209050919050565b8151608001516102015760405162461bcd60e51b81526004016101f8906136f5565b60405180910390fd5b61020c82825f610730565b50505050565b5f6101c8826108a7565b5f610229845f01516108ba565b8054909150600160c01b900460ff166102905780546001600160401b031642101561028b5760405162461bcd60e51b81526020600482015260126024820152711d1a5b595bdd5d081b9bdd081c185cdcd95960721b60448201526064016101f8565b610326565b80545f19600160c01b90910460ff16016102ee5780546001600160401b0316421061028b5760405162461bcd60e51b815260206004820152600e60248201526d1d1a5b595bdd5d081c185cdcd95960921b60448201526064016101f8565b60405162461bcd60e51b815260206004820152600d60248201526c696e76616c696420706861736560981b60448201526064016101f8565b60608601516001600160a01b03166103705760405162461bcd60e51b815260206004820152600d60248201526c06d75737420686176652061707609c1b60448201526064016101f8565b85604001515183106103bc5760405162461bcd60e51b81526020600482015260156024820152746163746f72496478206f7574206f662072616e676560581b60448201526064016101f8565b6103c68685610912565b6103cf856101be565b8160010154146104135760405162461bcd60e51b815260206004820152600f60248201526e77726f6e67206f6c6420737461746560881b60448201526064016101f8565b61044661041f85610707565b83886040015186815181106104365761043661372d565b60200260200101515f015161095f565b6104865760405162461bcd60e51b8152602060048201526011602482015270696e76616c6964207369676e617475726560781b60448201526064016101f8565b610492868686866109e5565b61049e86856001610b2d565b505050505050565b82608001516104c75760405162461bcd60e51b81526004016101f8906136f5565b6104d18383610912565b6104db8383610ce4565b5f6104e783835f610f89565b508351604080860151519087015192935061020c92846112de565b82608001516105235760405162461bcd60e51b81526004016101f8906136f5565b6080820151151560011461056b5760405162461bcd60e51b815260206004820152600f60248201526e1cdd185d19481b9bdd08199a5b985b608a1b60448201526064016101f8565b60408201516060015151156105b55760405162461bcd60e51b815260206004820152601060248201526f686173207375622d6368616e6e656c7360801b60448201526064016101f8565b6105bf8383610912565b6105ca8383836113a7565b81515f908152602081905260409020600181015415801590610637578154600219600160c01b90910460ff16016106375760405162461bcd60e51b8152602060048201526011602482015270636f6e636c7564656420616c726561647960781b60448201526064016101f8565b61064385856003610b2d565b610665845f015185604001515f015187604001518760400151604001516112de565b5050505050565b82516080015161068e5760405162461bcd60e51b81526004016101f8906136f5565b61069f835f01518460200151610912565b81516106ac906001613755565b8151146106fb5760405162461bcd60e51b815260206004820152601960248201527f636f6f726453696773206c656e677468206d69736d617463680000000000000060448201526064016101f8565b6106658383835f61148f565b60608160405160200161071a9190613a1e565b6040516020818303038152906040529050919050565b6020830151604001518051606091839161074987611628565b6107568260400151611882565b93505f826060015190508651815111156107aa5760405162461bcd60e51b81526020600482015260156024820152741cdd5890da185b9b995b1cc81d1bdbc81cda1bdc9d605a1b60448201526064016101f8565b5f5b815181101561089b575f88866107c181613a30565b9750815181106107d3576107d361372d565b602002602001015190505f5f8484815181106107f1576107f161372d565b6020026020010151836020015191509150805f0151825f0151146108505760405162461bcd60e51b81526020600482015260166024820152751a5b9d985b1a59081cdd588b58da185b9b995b081a5960521b60448201526064016101f8565b606061085d848d8b610730565b604084015151909a5090915061087490889061196c565b610882836020015182611a0c565b61088c8a82611af1565b505050508060010190506107ac565b50505050935093915050565b60608160405160200161071a9190613b24565b5f818152602081905260409020600181015415158061090c5760405162461bcd60e51b815260206004820152600e60248201526d1b9bdd081c9959da5cdd195c995960921b60448201526064016101f8565b50919050565b61091b82610212565b81511461095b5760405162461bcd60e51b815260206004820152600e60248201526d696e76616c696420706172616d7360901b60448201526064016101f8565b5050565b5f5f6109be85805190602001206040517f19457468657265756d205369676e6564204d6573736167653a0a3332000000006020820152603c81018290525f90605c01604051602081830303815290604052805190602001209050919050565b90505f6109cb8286611b5f565b6001600160a01b0390811690851614925050509392505050565b60208301516109f5906001613b36565b6001600160401b031682602001516001600160401b031614610a595760405162461bcd60e51b815260206004820152601d60248201527f76657273696f6e206d75737420696e6372656d656e74206279206f6e6500000060448201526064016101f8565b608083015115610aab5760405162461bcd60e51b815260206004820181905260248201527f63616e6e6f742070726f67726573732066726f6d2066696e616c20737461746560448201526064016101f8565b610ac383604001518360400151866040015151611b83565b60608401516040516319e5ab7960e11b81526001600160a01b038216906333cb56f290610afa908890889088908890600401613b55565b5f6040518083038186803b158015610b10575f5ffd5b505afa158015610b22573d5f5f3e3d5ffd5b505050505050505050565b81515f908152602081815260409091206001810154855182549386015177ffffffffffffffffffffffffffffffff000000000000000019909416600160401b6001600160401b039283160267ffffffffffffffff60801b191617600160801b9190941602929092178155606085015190911515906001600160a01b0316151560028301805460ff1916911515919091179055826003811115610bd157610bd1613719565b825460ff91909116600160c01b0260ff60c01b19909116178255610bf4846101be565b6001830155608084015115610c2257815467ffffffffffffffff1916426001600160401b0316178255610c79565b801580610c3b5750815460ff600160c01b909104166001145b15610c79578154610c5c90600160401b90046001600160401b031642613b36565b825467ffffffffffffffff19166001600160401b03919091161782555b83516040805160c08101825284546001600160401b038082168352600160401b820481166020840152600160801b82041692820192909252600160c01b90910460ff908116606083015260018501546080830152600285015416151560a08201526106659190611e50565b5f610cf1825f01516108ba565b9050610cfc826101be565b816001015414610d3e5760405162461bcd60e51b815260206004820152600d60248201526c696e76616c696420737461746560981b60448201526064016101f8565b8054600219600160c01b90910460ff1601610d8f5760405162461bcd60e51b8152602060048201526011602482015270185b1c9958591e4818dbdb98db1d591959607a1b60448201526064016101f8565b8054600119600160c01b90910460ff1601610e035780546001600160401b0316421015610dfe5760405162461bcd60e51b815260206004820152601d60248201527f72656675746174696f6e2074696d656f7574206e6f742070617373656400000060448201526064016101f8565b610f0a565b610e0d8383611f41565b15610e5a5760405162461bcd60e51b815260206004820152601f60248201527f636f6f7264696e6174656420736574746c656d656e742072657175697265640060448201526064016101f8565b8054600160c01b900460ff16158015610e775750600281015460ff165b15610eb7578054610e9a906001600160401b03600160401b820481169116613b36565b815467ffffffffffffffff19166001600160401b03919091161781555b80546001600160401b0316421015610f0a5760405162461bcd60e51b81526020600482015260166024820152751d1a5b595bdd5d081b9bdd081c185cdcd959081e595d60521b60448201526064016101f8565b8054600360c01b60ff60c01b1982161780835583516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018401546080840152600284015416151560a0830152610f8491611e50565b505050565b60605f610f9585611f6f565b60408501515180516001600160401b03811115610fb457610fb4612a69565b604051908082528060200260200182016040528015610fe757816020015b6060815260200190600190039081610fd25790505b5092505f5b8151811015611108575f87604001516040015182815181106110105761101061372d565b6020026020010151905080516001600160401b0381111561103357611033612a69565b60405190808252806020026020018201604052801561105c578160200160208202803683370190505b5085838151811061106f5761106f61372d565b60209081029190910101525f5b81518110156110fe57886040015160400151838151811061109f5761109f61372d565b602002602001015181815181106110b8576110b861372d565b60200260200101518684815181106110d2576110d261372d565b602002602001015182815181106110eb576110eb61372d565b602090810291909101015260010161107c565b5050600101610fec565b506040860151606001518492505f5b81518110156112d3575f8282815181106111335761113361372d565b602002602001015190505f88868061114a90613a30565b97508151811061115c5761115c61372d565b60200260200101519050805f0151825f0151146111b35760405162461bcd60e51b81526020600482015260156024820152741a5b9d985b1a59081cdd5898da185b9b995b081a59605a1b60448201526064016101f8565b60606111c0828b89610f89565b60408501519098509091505f5b87518110156112c3575f5b82518110156112ba575f8483815181106111f4576111f461372d565b6020026020010151828151811061120d5761120d61372d565b602002602001015190505f84838151811061122a5761122a61372d565b60200260200101519050818d85815181106112475761124761372d565b60200260200101518261ffff16815181106112645761126461372d565b60200260200101516112769190613755565b8d85815181106112885761128861372d565b60200260200101518261ffff16815181106112a5576112a561372d565b602090810291909101015250506001016111d8565b506001016111cd565b5050505050806001019050611117565b505050935093915050565b5f5b8351811015610665575f8482815181106112fc576112fc61372d565b6020026020010151905046815f01510361139e5760208101516001600160a01b03161561139e5780602001516001600160a01b031663295482ce878686868151811061134a5761134a61372d565b60200260200101516040518463ffffffff1660e01b815260040161137093929190613b9f565b5f604051808303815f87803b158015611387575f5ffd5b505af1158015611399573d5f5f3e3d5ffd5b505050505b506001016112e0565b5f6113b183610707565b90508151846040015151146114085760405162461bcd60e51b815260206004820152601a60248201527f7369676e617475726573206c656e677468206d69736d6174636800000000000060448201526064016101f8565b5f5b825181101561066557611447828483815181106114295761142961372d565b6020026020010151876040015184815181106104365761043661372d565b6114875760405162461bcd60e51b8152602060048201526011602482015270696e76616c6964207369676e617475726560781b60448201526064016101f8565b60010161140a565b60208401516040015180518351606092849290916114c89089908890869081106114bb576114bb61372d565b6020026020010151612057565b6114d58260400151611882565b93505f826060015190508751815111156115295760405162461bcd60e51b81526020600482015260156024820152741cdd5890da185b9b995b1cc81d1bdbc81cda1bdc9d605a1b60448201526064016101f8565b5f5b815181101561161b575f898661154081613a30565b9750815181106115525761155261372d565b602002602001015190505f5f8484815181106115705761157061372d565b6020026020010151836020015191509150805f0151825f0151146115cf5760405162461bcd60e51b81526020600482015260166024820152751a5b9d985b1a59081cdd588b58da185b9b995b081a5960521b60448201526064016101f8565b60606115dd848e8e8c61148f565b604084015151909a509091506115f490889061196c565b611602836020015182611a0c565b61160c8a82611af1565b5050505080600101905061152b565b5050505094509492505050565b805160208201516116398282610912565b611648828285604001516113a7565b8160a00151156116e55760608201516001600160a01b03161561169f5760405162461bcd60e51b815260206004820152600f60248201526e063616e6e6f7420686176652061707608c1b60448201526064016101f8565b60408101516060015151156116e55760405162461bcd60e51b815260206004820152600c60248201526b199d5b991cc81b1bd8dad95960a21b60448201526064016101f8565b80515f90815260208181526040918290206001810154835160c08101855282546001600160401b038082168352600160401b8204811695830195909552600160801b810490941694810194909452600160c01b90920460ff90811660608501526080840183905260029091015416151560a0830152158015906118775761176b836101be565b82608001510361177c575050505050565b82602001516001600160401b031682604001516001600160401b0316106117d75760405162461bcd60e51b815260206004820152600f60248201526e34b73b30b634b2103b32b939b4b7b760891b60448201526064016101f8565b606082015160ff161561181e5760405162461bcd60e51b815260206004820152600f60248201526e696e636f727265637420706861736560881b60448201526064016101f8565b81516001600160401b031642106118775760405162461bcd60e51b815260206004820152601960248201527f72656675746174696f6e2074696d656f7574207061737365640000000000000060448201526064016101f8565b61066584845f610b2d565b606081516001600160401b0381111561189d5761189d612a69565b6040519080825280602002602001820160405280156118c6578160200160208202803683370190505b5090505f5b825181101561090c575f8382815181106118e7576118e761372d565b602002602001015190505f5f90505b8151811015611962578181815181106119115761191161372d565b602002602001015184848151811061192b5761192b61372d565b602002602001015161193d9190613755565b84848151811061194f5761194f61372d565b60209081029190910101526001016118f6565b50506001016118cb565b80518251146119bd5760405162461bcd60e51b815260206004820152601760248201527f41737365745b5d3a20756e657175616c206c656e67746800000000000000000060448201526064016101f8565b5f5b8251811015610f8457611a048382815181106119dd576119dd61372d565b60200260200101518383815181106119f7576119f761372d565b60200260200101516122b5565b6001016119bf565b8051825114611a5d5760405162461bcd60e51b815260206004820152601960248201527f75696e743235365b5d3a20756e657175616c206c656e6774680000000000000060448201526064016101f8565b5f5b8251811015610f8457818181518110611a7a57611a7a61372d565b6020026020010151838281518110611a9457611a9461372d565b602002602001015114611ae95760405162461bcd60e51b815260206004820152601760248201527f75696e743235365b5d3a20756e657175616c206974656d00000000000000000060448201526064016101f8565b600101611a5f565b5f5b8251811015610f8457818181518110611b0e57611b0e61372d565b6020026020010151838281518110611b2857611b2861372d565b6020026020010151611b3a9190613755565b838281518110611b4c57611b4c61372d565b6020908102919091010152600101611af3565b5f5f5f611b6c85856123ad565b91509150611b7981612418565b5090505b92915050565b81604001515183604001515114611bdc5760405162461bcd60e51b815260206004820152601860248201527f62616c616e636573206c656e677468206d69736d61746368000000000000000060448201526064016101f8565b81515183515114611c285760405162461bcd60e51b81526020600482015260166024820152750c2e6e6cae8e640d8cadccee8d040dad2e6dac2e8c6d60531b60448201526064016101f8565b611c3a836060015183606001516125d0565b5f5b82515181101561020c57611c7b845f01518281518110611c5e57611c5e61372d565b6020026020010151845f015183815181106119f7576119f761372d565b604084015180515f91829185919085908110611c9957611c9961372d565b60200260200101515114611cef5760405162461bcd60e51b815260206004820152601c60248201527f6f6c642062616c616e636573206c656e677468206d69736d617463680000000060448201526064016101f8565b8385604001518481518110611d0657611d0661372d565b60200260200101515114611d5c5760405162461bcd60e51b815260206004820152601c60248201527f6e65772062616c616e636573206c656e677468206d69736d617463680000000060448201526064016101f8565b5f5b84811015611df65786604001518481518110611d7c57611d7c61372d565b60200260200101518181518110611d9557611d9561372d565b602002602001015183611da89190613755565b925085604001518481518110611dc057611dc061372d565b60200260200101518181518110611dd957611dd961372d565b602002602001015182611dec9190613755565b9150600101611d5e565b50808214611e465760405162461bcd60e51b815260206004820152601860248201527f73756d206f662062616c616e636573206d69736d61746368000000000000000060448201526064016101f8565b5050600101611c3c565b5f82815260208181526040918290208351815485840151868601516060808901516001600160401b039586166fffffffffffffffffffffffffffffffff199095168517600160401b948716949094029390931768ffffffffffffffffff60801b1916600160801b9590921694850260ff60c01b191691909117600160c01b60ff9093169283021785556080880151600186015560a08801516002909501805460ff1916951515959095179094558551928352938201939093529283019190915283917f895ef5a5fc3efd313a300b006d6ce97ff0670dfe04f6eea90417edf924fa786b910160405180910390a25050565b5f611f588360c001516001600160a01b0316151590565b8015611f685750611f6882612670565b9392505050565b5f611f7c825f01516108ba565b9050611f87826101be565b816001015414611fc95760405162461bcd60e51b815260206004820152600d60248201526c696e76616c696420737461746560981b60448201526064016101f8565b805460ff600160c01b9091041660031461095b578054600360c01b60ff60c01b1982161780835583516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018401546080840152600284015416151560a083015261095b91611e50565b815160208301516120688282610912565b80515f90815260208190526040902060018101541515806120bc5760405162461bcd60e51b815260206004820152600e60248201526d1b9bdd081c9959da5cdd195c995960921b60448201526064016101f8565b81546120d390600160c01b900460ff168585612762565b6121115760405162461bcd60e51b815260206004820152600f60248201526e696e636f727265637420706861736560881b60448201526064016101f8565b81546001600160401b031642101561216b5760405162461bcd60e51b815260206004820152601d60248201527f72656675746174696f6e2074696d656f7574206e6f742070617373656400000060448201526064016101f8565b815460208401516001600160401b03600160801b9092048216911610156121c65760405162461bcd60e51b815260206004820152600f60248201526e34b73b30b634b2103b32b939b4b7b760891b60448201526064016101f8565b6121d5848488604001516113a7565b6121e0848487612781565b815460208401516001600160401b03600160801b90920482169116111561223b57602083015182546001600160401b03909116600160801b0267ffffffffffffffff60801b19909116178255612235836101be565b60018301555b8154600160c11b60ff60c01b1982161780845584516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018501546080840152600285015416151560a083015261049e91611e50565b80518251146122f85760405162461bcd60e51b815260206004820152600f60248201526e1d5b995c5d585b0818da185a5b9251608a1b60448201526064016101f8565b80602001516001600160a01b031682602001516001600160a01b0316146123555760405162461bcd60e51b81526020600482015260116024820152703ab732b8bab0b61032ba342437b63232b960791b60448201526064016101f8565b8060400151805190602001208260400151805190602001201461095b5760405162461bcd60e51b815260206004820152601060248201526f3ab732b8bab0b61031b1a437b63232b960811b60448201526064016101f8565b5f5f82516041036123e1576020830151604084015160608501515f1a6123d5878285856127e8565b94509450505050612411565b825160400361240a57602083015160408401516123ff8683836128cd565b935093505050612411565b505f905060025b9250929050565b5f81600481111561242b5761242b613719565b036124335750565b600181600481111561244757612447613719565b036124945760405162461bcd60e51b815260206004820152601860248201527f45434453413a20696e76616c6964207369676e6174757265000000000000000060448201526064016101f8565b60028160048111156124a8576124a8613719565b036124f55760405162461bcd60e51b815260206004820152601f60248201527f45434453413a20696e76616c6964207369676e6174757265206c656e6774680060448201526064016101f8565b600381600481111561250957612509613719565b036125615760405162461bcd60e51b815260206004820152602260248201527f45434453413a20696e76616c6964207369676e6174757265202773272076616c604482015261756560f01b60648201526084016101f8565b600481600481111561257557612575613719565b036125cd5760405162461bcd60e51b815260206004820152602260248201527f45434453413a20696e76616c6964207369676e6174757265202776272076616c604482015261756560f01b60648201526084016101f8565b50565b80518251146126215760405162461bcd60e51b815260206004820152601a60248201527f537562416c6c6f635b5d3a20756e657175616c206c656e67746800000000000060448201526064016101f8565b5f5b8251811015610f84576126688382815181106126415761264161372d565b602002602001015183838151811061265b5761265b61372d565b6020026020010151612905565b600101612623565b60408101518051515f91906001811161268c57505f9392505050565b80826020015151146126a157505f9392505050565b5f82602001515f815181106126b8576126b861372d565b602002602001015190505f835f01515f815181106126d8576126d861372d565b602090810291909101015151905060015b838110156127565782856020015182815181106127085761270861372d565b602002602001015114158061273c575081855f0151828151811061272e5761272e61372d565b60200260200101515f015114155b1561274e575060019695505050505050565b6001016126e9565b505f9695505050505050565b5f60ff841615801561277957506127798383611f41565b949350505050565b5f61278b83610707565b905061279c81838660c0015161095f565b61020c5760405162461bcd60e51b815260206004820152601d60248201527f696e76616c696420636f6f7264696e61746f72207369676e617475726500000060448201526064016101f8565b5f807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a083111561281d57505f905060036128c4565b8460ff16601b1415801561283557508460ff16601c14155b1561284557505f905060046128c4565b604080515f8082526020820180845289905260ff881692820192909252606081018690526080810185905260019060a0016020604051602081039080840390855afa158015612896573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166128be575f600192509250506128c4565b91505f90505b94509492505050565b5f806001600160ff1b038316816128e960ff86901c601b613755565b90506128f7878288856127e8565b935093505050935093915050565b805182511461294d5760405162461bcd60e51b815260206004820152601460248201527314dd58905b1b1bd8ce881d5b995c5d585b08125160621b60448201526064016101f8565b61295f82602001518260200151611a0c565b61095b8260400151826040015180518251146129bd5760405162461bcd60e51b815260206004820152601860248201527f75696e7431365b5d3a20756e657175616c206c656e677468000000000000000060448201526064016101f8565b5f5b8251811015610f84578181815181106129da576129da61372d565b602002602001015161ffff168382815181106129f8576129f861372d565b602002602001015161ffff1614612a4a5760405162461bcd60e51b815260206004820152601660248201527575696e7431365b5d3a20756e657175616c206974656d60501b60448201526064016101f8565b6001016129bf565b5f60208284031215612a62575f5ffd5b5035919050565b634e487b7160e01b5f52604160045260245ffd5b604051606081016001600160401b0381118282101715612a9f57612a9f612a69565b60405290565b604051608081016001600160401b0381118282101715612a9f57612a9f612a69565b60405160a081016001600160401b0381118282101715612a9f57612a9f612a69565b604080519081016001600160401b0381118282101715612a9f57612a9f612a69565b60405160e081016001600160401b0381118282101715612a9f57612a9f612a69565b604051601f8201601f191681016001600160401b0381118282101715612b5557612b55612a69565b604052919050565b5f6001600160401b03821115612b7557612b75612a69565b5060051b60200190565b80356001600160a01b0381168114612b95575f5ffd5b919050565b5f82601f830112612ba9575f5ffd5b81356001600160401b03811115612bc257612bc2612a69565b612bd5601f8201601f1916602001612b2d565b818152846020838601011115612be9575f5ffd5b816020850160208301375f918101602001919091529392505050565b5f82601f830112612c14575f5ffd5b8135612c27612c2282612b5d565b612b2d565b8082825260208201915060208360051b860101925085831115612c48575f5ffd5b602085015b83811015612cdb5780356001600160401b03811115612c6a575f5ffd5b86016060818903601f19011215612c7f575f5ffd5b612c87612a7d565b60208201358152612c9a60408301612b7f565b602082015260608201356001600160401b03811115612cb7575f5ffd5b612cc68a602083860101612b9a565b60408301525084525060209283019201612c4d565b5095945050505050565b5f82601f830112612cf4575f5ffd5b8135612d02612c2282612b5d565b8082825260208201915060208360051b860101925085831115612d23575f5ffd5b602085015b83811015612cdb578035835260209283019201612d28565b5f82601f830112612d4f575f5ffd5b8135612d5d612c2282612b5d565b8082825260208201915060208360051b860101925085831115612d7e575f5ffd5b602085015b83811015612cdb5780356001600160401b03811115612da0575f5ffd5b612daf886020838a0101612ce5565b84525060209283019201612d83565b5f82601f830112612dcd575f5ffd5b8135612ddb612c2282612b5d565b8082825260208201915060208360051b860101925085831115612dfc575f5ffd5b602085015b83811015612cdb5780356001600160401b03811115612e1e575f5ffd5b86016060818903601f19011215612e33575f5ffd5b612e3b612a7d565b6020820135815260408201356001600160401b03811115612e5a575f5ffd5b612e698a602083860101612ce5565b60208301525060608201356001600160401b03811115612e87575f5ffd5b60208184010192505088601f830112612e9e575f5ffd5b8135612eac612c2282612b5d565b8082825260208201915060208360051b86010192508b831115612ecd575f5ffd5b6020850194505b82851015612efe57843561ffff81168114612eed575f5ffd5b825260209485019490910190612ed4565b6040840152505084525060209283019201612e01565b5f60808284031215612f24575f5ffd5b612f2c612aa5565b905081356001600160401b03811115612f43575f5ffd5b612f4f84828501612c05565b82525060208201356001600160401b03811115612f6a575f5ffd5b612f7684828501612ce5565b60208301525060408201356001600160401b03811115612f94575f5ffd5b612fa084828501612d40565b60408301525060608201356001600160401b03811115612fbe575f5ffd5b612fca84828501612dbe565b60608301525092915050565b80358015158114612b95575f5ffd5b5f60a08284031215612ff5575f5ffd5b612ffd612ac7565b82358152905060208201356001600160401b038116811461301c575f5ffd5b602082015260408201356001600160401b03811115613039575f5ffd5b61304584828501612f14565b60408301525060608201356001600160401b03811115613063575f5ffd5b61306f84828501612b9a565b60608301525061308160808301612fd6565b608082015292915050565b5f6020828403121561309c575f5ffd5b81356001600160401b038111156130b1575f5ffd5b61277984828501612fe5565b5f82601f8301126130cc575f5ffd5b81356130da612c2282612b5d565b8082825260208201915060208360051b8601019250858311156130fb575f5ffd5b602085015b83811015612cdb5780356001600160401b0381111561311d575f5ffd5b86016040818903601f19011215613132575f5ffd5b61313a612ae9565b61314660208301612b7f565b815260408201356001600160401b03811115613160575f5ffd5b61316f8a602083860101612b9a565b6020830152508085525050602083019250602081019050613100565b5f60e0828403121561319b575f5ffd5b6131a3612b0b565b8235815260208084013590820152905060408201356001600160401b038111156131cb575f5ffd5b6131d7848285016130bd565b6040830152506131e960608301612b7f565b60608201526131fa60808301612fd6565b608082015261320b60a08301612fd6565b60a082015261321c60c08301612b7f565b60c082015292915050565b5f82601f830112613236575f5ffd5b8135613244612c2282612b5d565b8082825260208201915060208360051b860101925085831115613265575f5ffd5b602085015b83811015612cdb5780356001600160401b03811115613287575f5ffd5b613296886020838a0101612b9a565b8452506020928301920161326a565b5f606082840312156132b5575f5ffd5b6132bd612a7d565b905081356001600160401b038111156132d4575f5ffd5b6132e08482850161318b565b82525060208201356001600160401b038111156132fb575f5ffd5b61330784828501612fe5565b60208301525060408201356001600160401b03811115613325575f5ffd5b61333184828501613227565b60408301525092915050565b5f82601f83011261334c575f5ffd5b813561335a612c2282612b5d565b8082825260208201915060208360051b86010192508583111561337b575f5ffd5b602085015b83811015612cdb5780356001600160401b0381111561339d575f5ffd5b6133ac886020838a01016132a5565b84525060209283019201613380565b5f5f604083850312156133cc575f5ffd5b82356001600160401b038111156133e1575f5ffd5b6133ed858286016132a5565b92505060208301356001600160401b03811115613408575f5ffd5b6134148582860161333d565b9150509250929050565b5f6020828403121561342e575f5ffd5b81356001600160401b03811115613443575f5ffd5b6127798482850161318b565b5f5f5f5f5f60a08688031215613463575f5ffd5b85356001600160401b03811115613478575f5ffd5b6134848882890161318b565b95505060208601356001600160401b0381111561349f575f5ffd5b6134ab88828901612fe5565b94505060408601356001600160401b038111156134c6575f5ffd5b6134d288828901612fe5565b9350506060860135915060808601356001600160401b038111156134f4575f5ffd5b61350088828901612b9a565b9150509295509295909350565b5f5f5f6060848603121561351f575f5ffd5b83356001600160401b03811115613534575f5ffd5b6135408682870161318b565b93505060208401356001600160401b0381111561355b575f5ffd5b61356786828701612fe5565b92505060408401356001600160401b03811115613582575f5ffd5b8401601f81018613613592575f5ffd5b80356135a0612c2282612b5d565b8082825260208201915060208360051b8501019250888311156135c1575f5ffd5b602084015b838110156136015780356001600160401b038111156135e3575f5ffd5b6135f28b602083890101612fe5565b845250602092830192016135c6565b50809450505050509250925092565b5f5f5f60608486031215613622575f5ffd5b83356001600160401b03811115613637575f5ffd5b6136438682870161318b565b93505060208401356001600160401b0381111561365e575f5ffd5b61366a86828701612fe5565b92505060408401356001600160401b03811115613685575f5ffd5b61369186828701613227565b9150509250925092565b5f5f5f606084860312156136ad575f5ffd5b83356001600160401b038111156136c2575f5ffd5b6136ce868287016132a5565b93505060208401356001600160401b038111156136e9575f5ffd5b61366a8682870161333d565b6020808252600a90820152693737ba103632b233b2b960b11b604082015260600190565b634e487b7160e01b5f52602160045260245ffd5b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b80820180821115611b7d57611b7d613741565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b5f8151808452602084019350602083015f5b828110156137c65781518652602095860195909101906001016137a8565b5093949350505050565b5f82825180855260208501945060208160051b830101602085015f5b8381101561381e57601f19858403018852613808838351613796565b60209889019890935091909101906001016137ec565b50909695505050505050565b5f82825180855260208501945060208160051b830101602085015f5b8381101561381e57601f198584030188528151805184526020810151606060208601526138766060860182613796565b6040928301518682039387019390935282518082526020938401935f9350909101905b808310156138c05761ffff8451168252602082019150602084019350600183019250613899565b5060209a8b019a90955093909301925050600101613846565b805182526001600160401b0360208201511660208301525f604082015160a0604085015261012084018151608060a0870152818151808452610140880191506101408160051b89010193506020830192505f5b818110156139885788850361013f190183528351805186526020808201516001600160a01b03169087015260409081015160609187018290529061397290870182613768565b955050602093840193929092019160010161392c565b505050506020820151858203609f190160c08701526139a78282613796565b9150506040820151609f198683030160e08701526139c582826137d0565b91505060608201519150609f19858203016101008601526139e6818361382a565b91505060608301518482036060860152613a008282613768565b9150506080830151613a16608086018215159052565b509392505050565b602081525f611f6860208301846138d9565b5f60018201613a4157613a41613741565b5060010190565b5f82825180855260208501945060208160051b830101602085015f5b8381101561381e57848303601f19018852815180516001600160a01b03168452602090810151604091850182905290613a9f90850182613768565b6020998a0199909450929092019150600101613a64565b80518252602081015160208301525f604082015160e06040850152613ade60e0850182613a48565b905060018060a01b03606084015116606085015260808301511515608085015260a0830151151560a085015260c0830151613a1660c08601826001600160a01b03169052565b602081525f611f686020830184613ab6565b6001600160401b038181168382160190811115611b7d57611b7d613741565b608081525f613b676080830187613ab6565b8281036020840152613b7981876138d9565b90508281036040840152613b8d81866138d9565b91505082606083015295945050505050565b838152606060208201525f613bb76060830185613a48565b8281036040840152613bc98185613796565b969550505050505056fea264697066735822122027b5f3a0f234e39fd86621a19d384737a072ad6c8eee05ae65755a3499112f0964736f6c63430008220033",
}

// AdjudicatorABI is the input ABI used to generate the binding from.
// Deprecated: Use AdjudicatorMetaData.ABI instead.
var AdjudicatorABI = AdjudicatorMetaData.ABI

// AdjudicatorBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use AdjudicatorMetaData.Bin instead.
var AdjudicatorBin = AdjudicatorMetaData.Bin

// DeployAdjudicator deploys a new Ethereum contract, binding an instance of Adjudicator to it.
func DeployAdjudicator(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Adjudicator, error) {
	parsed, err := AdjudicatorMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(AdjudicatorBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Adjudicator{AdjudicatorCaller: AdjudicatorCaller{contract: contract}, AdjudicatorTransactor: AdjudicatorTransactor{contract: contract}, AdjudicatorFilterer: AdjudicatorFilterer{contract: contract}}, nil
}

// Adjudicator is an auto generated Go binding around an Ethereum contract.
type Adjudicator struct {
	AdjudicatorCaller     // Read-only binding to the contract
	AdjudicatorTransactor // Write-only binding to the contract
	AdjudicatorFilterer   // Log filterer for contract events
}

// AdjudicatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type AdjudicatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AdjudicatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AdjudicatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AdjudicatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AdjudicatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AdjudicatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AdjudicatorSession struct {
	Contract     *Adjudicator      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AdjudicatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AdjudicatorCallerSession struct {
	Contract *AdjudicatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// AdjudicatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AdjudicatorTransactorSession struct {
	Contract     *AdjudicatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// AdjudicatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type AdjudicatorRaw struct {
	Contract *Adjudicator // Generic contract binding to access the raw methods on
}

// AdjudicatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AdjudicatorCallerRaw struct {
	Contract *AdjudicatorCaller // Generic read-only contract binding to access the raw methods on
}

// AdjudicatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AdjudicatorTransactorRaw struct {
	Contract *AdjudicatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAdjudicator creates a new instance of Adjudicator, bound to a specific deployed contract.
func NewAdjudicator(address common.Address, backend bind.ContractBackend) (*Adjudicator, error) {
	contract, err := bindAdjudicator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Adjudicator{AdjudicatorCaller: AdjudicatorCaller{contract: contract}, AdjudicatorTransactor: AdjudicatorTransactor{contract: contract}, AdjudicatorFilterer: AdjudicatorFilterer{contract: contract}}, nil
}

// NewAdjudicatorCaller creates a new read-only instance of Adjudicator, bound to a specific deployed contract.
func NewAdjudicatorCaller(address common.Address, caller bind.ContractCaller) (*AdjudicatorCaller, error) {
	contract, err := bindAdjudicator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AdjudicatorCaller{contract: contract}, nil
}

// NewAdjudicatorTransactor creates a new write-only instance of Adjudicator, bound to a specific deployed contract.
func NewAdjudicatorTransactor(address common.Address, transactor bind.ContractTransactor) (*AdjudicatorTransactor, error) {
	contract, err := bindAdjudicator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AdjudicatorTransactor{contract: contract}, nil
}

// NewAdjudicatorFilterer creates a new log filterer instance of Adjudicator, bound to a specific deployed contract.
func NewAdjudicatorFilterer(address common.Address, filterer bind.ContractFilterer) (*AdjudicatorFilterer, error) {
	contract, err := bindAdjudicator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AdjudicatorFilterer{contract: contract}, nil
}

// bindAdjudicator binds a generic wrapper to an already deployed contract.
func bindAdjudicator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AdjudicatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Adjudicator *AdjudicatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Adjudicator.Contract.AdjudicatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Adjudicator *AdjudicatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Adjudicator.Contract.AdjudicatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Adjudicator *AdjudicatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Adjudicator.Contract.AdjudicatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Adjudicator *AdjudicatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Adjudicator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Adjudicator *AdjudicatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Adjudicator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Adjudicator *AdjudicatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Adjudicator.Contract.contract.Transact(opts, method, params...)
}

// ChannelID is a free data retrieval call binding the contract method 0x7c39037d.
//
// Solidity: function channelID((uint256,uint256,(address,bytes)[],address,bool,bool,address) params) pure returns(bytes32)
func (_Adjudicator *AdjudicatorCaller) ChannelID(opts *bind.CallOpts, params ChannelParams) ([32]byte, error) {
	var out []interface{}
	err := _Adjudicator.contract.Call(opts, &out, "channelID", params)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ChannelID is a free data retrieval call binding the contract method 0x7c39037d.
//
// Solidity: function channelID((uint256,uint256,(address,bytes)[],address,bool,bool,address) params) pure returns(bytes32)
func (_Adjudicator *AdjudicatorSession) ChannelID(params ChannelParams) ([32]byte, error) {
	return _Adjudicator.Contract.ChannelID(&_Adjudicator.CallOpts, params)
}

// ChannelID is a free data retrieval call binding the contract method 0x7c39037d.
//
// Solidity: function channelID((uint256,uint256,(address,bytes)[],address,bool,bool,address) params) pure returns(bytes32)
func (_Adjudicator *AdjudicatorCallerSession) ChannelID(params ChannelParams) ([32]byte, error) {
	return _Adjudicator.Contract.ChannelID(&_Adjudicator.CallOpts, params)
}

// Disputes is a free data retrieval call binding the contract method 0x11be1997.
//
// Solidity: function disputes(bytes32 ) view returns(uint64 timeout, uint64 challengeDuration, uint64 version, uint8 phase, bytes32 stateHash, bool hasApp)
func (_Adjudicator *AdjudicatorCaller) Disputes(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Timeout           uint64
	ChallengeDuration uint64
	Version           uint64
	Phase             uint8
	StateHash         [32]byte
	HasApp            bool
}, error) {
	var out []interface{}
	err := _Adjudicator.contract.Call(opts, &out, "disputes", arg0)

	outstruct := new(struct {
		Timeout           uint64
		ChallengeDuration uint64
		Version           uint64
		Phase             uint8
		StateHash         [32]byte
		HasApp            bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Timeout = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.ChallengeDuration = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Version = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.Phase = *abi.ConvertType(out[3], new(uint8)).(*uint8)
	outstruct.StateHash = *abi.ConvertType(out[4], new([32]byte)).(*[32]byte)
	outstruct.HasApp = *abi.ConvertType(out[5], new(bool)).(*bool)

	return *outstruct, err

}

// Disputes is a free data retrieval call binding the contract method 0x11be1997.
//
// Solidity: function disputes(bytes32 ) view returns(uint64 timeout, uint64 challengeDuration, uint64 version, uint8 phase, bytes32 stateHash, bool hasApp)
func (_Adjudicator *AdjudicatorSession) Disputes(arg0 [32]byte) (struct {
	Timeout           uint64
	ChallengeDuration uint64
	Version           uint64
	Phase             uint8
	StateHash         [32]byte
	HasApp            bool
}, error) {
	return _Adjudicator.Contract.Disputes(&_Adjudicator.CallOpts, arg0)
}

// Disputes is a free data retrieval call binding the contract method 0x11be1997.
//
// Solidity: function disputes(bytes32 ) view returns(uint64 timeout, uint64 challengeDuration, uint64 version, uint8 phase, bytes32 stateHash, bool hasApp)
func (_Adjudicator *AdjudicatorCallerSession) Disputes(arg0 [32]byte) (struct {
	Timeout           uint64
	ChallengeDuration uint64
	Version           uint64
	Phase             uint8
	StateHash         [32]byte
	HasApp            bool
}, error) {
	return _Adjudicator.Contract.Disputes(&_Adjudicator.CallOpts, arg0)
}

// HashState is a free data retrieval call binding the contract method 0x7a114d3d.
//
// Solidity: function hashState((bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state) pure returns(bytes32)
func (_Adjudicator *AdjudicatorCaller) HashState(opts *bind.CallOpts, state ChannelState) ([32]byte, error) {
	var out []interface{}
	err := _Adjudicator.contract.Call(opts, &out, "hashState", state)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// HashState is a free data retrieval call binding the contract method 0x7a114d3d.
//
// Solidity: function hashState((bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state) pure returns(bytes32)
func (_Adjudicator *AdjudicatorSession) HashState(state ChannelState) ([32]byte, error) {
	return _Adjudicator.Contract.HashState(&_Adjudicator.CallOpts, state)
}

// HashState is a free data retrieval call binding the contract method 0x7a114d3d.
//
// Solidity: function hashState((bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state) pure returns(bytes32)
func (_Adjudicator *AdjudicatorCallerSession) HashState(state ChannelState) ([32]byte, error) {
	return _Adjudicator.Contract.HashState(&_Adjudicator.CallOpts, state)
}

// Conclude is a paid mutator transaction binding the contract method 0x9620eee3.
//
// Solidity: function conclude((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool)[] subStates) returns()
func (_Adjudicator *AdjudicatorTransactor) Conclude(opts *bind.TransactOpts, params ChannelParams, state ChannelState, subStates []ChannelState) (*types.Transaction, error) {
	return _Adjudicator.contract.Transact(opts, "conclude", params, state, subStates)
}

// Conclude is a paid mutator transaction binding the contract method 0x9620eee3.
//
// Solidity: function conclude((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool)[] subStates) returns()
func (_Adjudicator *AdjudicatorSession) Conclude(params ChannelParams, state ChannelState, subStates []ChannelState) (*types.Transaction, error) {
	return _Adjudicator.Contract.Conclude(&_Adjudicator.TransactOpts, params, state, subStates)
}

// Conclude is a paid mutator transaction binding the contract method 0x9620eee3.
//
// Solidity: function conclude((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool)[] subStates) returns()
func (_Adjudicator *AdjudicatorTransactorSession) Conclude(params ChannelParams, state ChannelState, subStates []ChannelState) (*types.Transaction, error) {
	return _Adjudicator.Contract.Conclude(&_Adjudicator.TransactOpts, params, state, subStates)
}

// ConcludeFinal is a paid mutator transaction binding the contract method 0xcd91b8ac.
//
// Solidity: function concludeFinal((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, bytes[] sigs) returns()
func (_Adjudicator *AdjudicatorTransactor) ConcludeFinal(opts *bind.TransactOpts, params ChannelParams, state ChannelState, sigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.contract.Transact(opts, "concludeFinal", params, state, sigs)
}

// ConcludeFinal is a paid mutator transaction binding the contract method 0xcd91b8ac.
//
// Solidity: function concludeFinal((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, bytes[] sigs) returns()
func (_Adjudicator *AdjudicatorSession) ConcludeFinal(params ChannelParams, state ChannelState, sigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.ConcludeFinal(&_Adjudicator.TransactOpts, params, state, sigs)
}

// ConcludeFinal is a paid mutator transaction binding the contract method 0xcd91b8ac.
//
// Solidity: function concludeFinal((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, bytes[] sigs) returns()
func (_Adjudicator *AdjudicatorTransactorSession) ConcludeFinal(params ChannelParams, state ChannelState, sigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.ConcludeFinal(&_Adjudicator.TransactOpts, params, state, sigs)
}

// Coordinate is a paid mutator transaction binding the contract method 0xec53f6c8.
//
// Solidity: function coordinate(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels, bytes[] coordSigs) returns()
func (_Adjudicator *AdjudicatorTransactor) Coordinate(opts *bind.TransactOpts, channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState, coordSigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.contract.Transact(opts, "coordinate", channel, subChannels, coordSigs)
}

// Coordinate is a paid mutator transaction binding the contract method 0xec53f6c8.
//
// Solidity: function coordinate(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels, bytes[] coordSigs) returns()
func (_Adjudicator *AdjudicatorSession) Coordinate(channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState, coordSigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.Coordinate(&_Adjudicator.TransactOpts, channel, subChannels, coordSigs)
}

// Coordinate is a paid mutator transaction binding the contract method 0xec53f6c8.
//
// Solidity: function coordinate(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels, bytes[] coordSigs) returns()
func (_Adjudicator *AdjudicatorTransactorSession) Coordinate(channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState, coordSigs [][]byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.Coordinate(&_Adjudicator.TransactOpts, channel, subChannels, coordSigs)
}

// Progress is a paid mutator transaction binding the contract method 0x94f23fbe.
//
// Solidity: function progress((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) stateOld, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, uint256 actorIdx, bytes sig) returns()
func (_Adjudicator *AdjudicatorTransactor) Progress(opts *bind.TransactOpts, params ChannelParams, stateOld ChannelState, state ChannelState, actorIdx *big.Int, sig []byte) (*types.Transaction, error) {
	return _Adjudicator.contract.Transact(opts, "progress", params, stateOld, state, actorIdx, sig)
}

// Progress is a paid mutator transaction binding the contract method 0x94f23fbe.
//
// Solidity: function progress((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) stateOld, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, uint256 actorIdx, bytes sig) returns()
func (_Adjudicator *AdjudicatorSession) Progress(params ChannelParams, stateOld ChannelState, state ChannelState, actorIdx *big.Int, sig []byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.Progress(&_Adjudicator.TransactOpts, params, stateOld, state, actorIdx, sig)
}

// Progress is a paid mutator transaction binding the contract method 0x94f23fbe.
//
// Solidity: function progress((uint256,uint256,(address,bytes)[],address,bool,bool,address) params, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) stateOld, (bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool) state, uint256 actorIdx, bytes sig) returns()
func (_Adjudicator *AdjudicatorTransactorSession) Progress(params ChannelParams, stateOld ChannelState, state ChannelState, actorIdx *big.Int, sig []byte) (*types.Transaction, error) {
	return _Adjudicator.Contract.Progress(&_Adjudicator.TransactOpts, params, stateOld, state, actorIdx, sig)
}

// Register is a paid mutator transaction binding the contract method 0x7a8380b2.
//
// Solidity: function register(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels) returns()
func (_Adjudicator *AdjudicatorTransactor) Register(opts *bind.TransactOpts, channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState) (*types.Transaction, error) {
	return _Adjudicator.contract.Transact(opts, "register", channel, subChannels)
}

// Register is a paid mutator transaction binding the contract method 0x7a8380b2.
//
// Solidity: function register(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels) returns()
func (_Adjudicator *AdjudicatorSession) Register(channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState) (*types.Transaction, error) {
	return _Adjudicator.Contract.Register(&_Adjudicator.TransactOpts, channel, subChannels)
}

// Register is a paid mutator transaction binding the contract method 0x7a8380b2.
//
// Solidity: function register(((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[]) channel, ((uint256,uint256,(address,bytes)[],address,bool,bool,address),(bytes32,uint64,((uint256,address,bytes)[],uint256[],uint256[][],(bytes32,uint256[],uint16[])[]),bytes,bool),bytes[])[] subChannels) returns()
func (_Adjudicator *AdjudicatorTransactorSession) Register(channel AdjudicatorSignedState, subChannels []AdjudicatorSignedState) (*types.Transaction, error) {
	return _Adjudicator.Contract.Register(&_Adjudicator.TransactOpts, channel, subChannels)
}

// AdjudicatorChannelUpdateIterator is returned from FilterChannelUpdate and is used to iterate over the raw logs and unpacked data for ChannelUpdate events raised by the Adjudicator contract.
type AdjudicatorChannelUpdateIterator struct {
	Event *AdjudicatorChannelUpdate // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AdjudicatorChannelUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AdjudicatorChannelUpdate)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AdjudicatorChannelUpdate)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AdjudicatorChannelUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AdjudicatorChannelUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AdjudicatorChannelUpdate represents a ChannelUpdate event raised by the Adjudicator contract.
type AdjudicatorChannelUpdate struct {
	ChannelID [32]byte
	Version   uint64
	Phase     uint8
	Timeout   uint64
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterChannelUpdate is a free log retrieval operation binding the contract event 0x895ef5a5fc3efd313a300b006d6ce97ff0670dfe04f6eea90417edf924fa786b.
//
// Solidity: event ChannelUpdate(bytes32 indexed channelID, uint64 version, uint8 phase, uint64 timeout)
func (_Adjudicator *AdjudicatorFilterer) FilterChannelUpdate(opts *bind.FilterOpts, channelID [][32]byte) (*AdjudicatorChannelUpdateIterator, error) {

	var channelIDRule []interface{}
	for _, channelIDItem := range channelID {
		channelIDRule = append(channelIDRule, channelIDItem)
	}

	logs, sub, err := _Adjudicator.contract.FilterLogs(opts, "ChannelUpdate", channelIDRule)
	if err != nil {
		return nil, err
	}
	return &AdjudicatorChannelUpdateIterator{contract: _Adjudicator.contract, event: "ChannelUpdate", logs: logs, sub: sub}, nil
}

// WatchChannelUpdate is a free log subscription operation binding the contract event 0x895ef5a5fc3efd313a300b006d6ce97ff0670dfe04f6eea90417edf924fa786b.
//
// Solidity: event ChannelUpdate(bytes32 indexed channelID, uint64 version, uint8 phase, uint64 timeout)
func (_Adjudicator *AdjudicatorFilterer) WatchChannelUpdate(opts *bind.WatchOpts, sink chan<- *AdjudicatorChannelUpdate, channelID [][32]byte) (event.Subscription, error) {

	var channelIDRule []interface{}
	for _, channelIDItem := range channelID {
		channelIDRule = append(channelIDRule, channelIDItem)
	}

	logs, sub, err := _Adjudicator.contract.WatchLogs(opts, "ChannelUpdate", channelIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AdjudicatorChannelUpdate)
				if err := _Adjudicator.contract.UnpackLog(event, "ChannelUpdate", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseChannelUpdate is a log parse operation binding the contract event 0x895ef5a5fc3efd313a300b006d6ce97ff0670dfe04f6eea90417edf924fa786b.
//
// Solidity: event ChannelUpdate(bytes32 indexed channelID, uint64 version, uint8 phase, uint64 timeout)
func (_Adjudicator *AdjudicatorFilterer) ParseChannelUpdate(log types.Log) (*AdjudicatorChannelUpdate, error) {
	event := new(AdjudicatorChannelUpdate)
	if err := _Adjudicator.contract.UnpackLog(event, "ChannelUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

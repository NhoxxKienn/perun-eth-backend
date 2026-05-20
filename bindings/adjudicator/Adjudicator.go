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
	Bin: "0x6080604052348015600e575f5ffd5b50613c618061001c5f395ff3fe608060405234801561000f575f5ffd5b5060043610610085575f3560e01c806394f23fbe1161005857806394f23fbe146101725780639620eee314610185578063cd91b8ac14610198578063ec53f6c8146101ab575f5ffd5b806311be1997146100895780637a114d3d146101295780637a8380b21461014a5780637c39037d1461015f575b5f5ffd5b6100e3610097366004612a83565b5f602081905290815260409020805460018201546002909201546001600160401b0380831693600160401b8404821693600160801b81049092169260ff600160c01b9093048316921686565b604080516001600160401b0397881681529587166020870152939095169284019290925260ff166060830152608082015290151560a082015260c0015b60405180910390f35b61013c6101373660046130bd565b6101be565b604051908152602001610120565b61015d6101583660046133ec565b6101d6565b005b61013c61016d36600461344f565b610212565b61015d610180366004613480565b61021c565b61015d61019336600461353e565b6104a6565b61015d6101a6366004613641565b610502565b61015d6101b93660046136cc565b61066c565b5f6101c882610707565b805190602001209050919050565b8151608001516102015760405162461bcd60e51b81526004016101f890613726565b60405180910390fd5b61020c82825f610730565b50505050565b5f6101c8826108a7565b5f610229845f01516108ba565b8054909150600160c01b900460ff166102905780546001600160401b031642101561028b5760405162461bcd60e51b81526020600482015260126024820152711d1a5b595bdd5d081b9bdd081c185cdcd95960721b60448201526064016101f8565b610326565b80545f19600160c01b90910460ff16016102ee5780546001600160401b0316421061028b5760405162461bcd60e51b815260206004820152600e60248201526d1d1a5b595bdd5d081c185cdcd95960921b60448201526064016101f8565b60405162461bcd60e51b815260206004820152600d60248201526c696e76616c696420706861736560981b60448201526064016101f8565b60608601516001600160a01b03166103705760405162461bcd60e51b815260206004820152600d60248201526c06d75737420686176652061707609c1b60448201526064016101f8565b85604001515183106103bc5760405162461bcd60e51b81526020600482015260156024820152746163746f72496478206f7574206f662072616e676560581b60448201526064016101f8565b6103c68685610912565b6103cf856101be565b8160010154146104135760405162461bcd60e51b815260206004820152600f60248201526e77726f6e67206f6c6420737461746560881b60448201526064016101f8565b61044661041f85610707565b83886040015186815181106104365761043661375e565b60200260200101515f015161095f565b6104865760405162461bcd60e51b8152602060048201526011602482015270696e76616c6964207369676e617475726560781b60448201526064016101f8565b610492868686866109e5565b61049e86856001610b2d565b505050505050565b82608001516104c75760405162461bcd60e51b81526004016101f890613726565b6104d18383610912565b6104db8383610ce4565b5f6104e783835f610f69565b508351604080860151519087015192935061020c92846112be565b82608001516105235760405162461bcd60e51b81526004016101f890613726565b6080820151151560011461056b5760405162461bcd60e51b815260206004820152600f60248201526e1cdd185d19481b9bdd08199a5b985b608a1b60448201526064016101f8565b60408201516060015151156105b55760405162461bcd60e51b815260206004820152601060248201526f686173207375622d6368616e6e656c7360801b60448201526064016101f8565b6105bf8383610912565b6105ca838383611387565b81515f908152602081905260409020600181015415801590610637578154600219600160c01b90910460ff16016106375760405162461bcd60e51b8152602060048201526011602482015270636f6e636c7564656420616c726561647960781b60448201526064016101f8565b61064385856003610b2d565b610665845f015185604001515f015187604001518760400151604001516112be565b5050505050565b82516080015161068e5760405162461bcd60e51b81526004016101f890613726565b61069f835f01518460200151610912565b81516106ac906001613786565b8151146106fb5760405162461bcd60e51b815260206004820152601960248201527f636f6f726453696773206c656e677468206d69736d617463680000000000000060448201526064016101f8565b6106658383835f61146f565b60608160405160200161071a9190613a4f565b6040516020818303038152906040529050919050565b6020830151604001518051606091839161074987611608565b6107568260400151611862565b93505f826060015190508651815111156107aa5760405162461bcd60e51b81526020600482015260156024820152741cdd5890da185b9b995b1cc81d1bdbc81cda1bdc9d605a1b60448201526064016101f8565b5f5b815181101561089b575f88866107c181613a61565b9750815181106107d3576107d361375e565b602002602001015190505f5f8484815181106107f1576107f161375e565b6020026020010151836020015191509150805f0151825f0151146108505760405162461bcd60e51b81526020600482015260166024820152751a5b9d985b1a59081cdd588b58da185b9b995b081a5960521b60448201526064016101f8565b606061085d848d8b610730565b604084015151909a5090915061087490889061194c565b6108828360200151826119ec565b61088c8a82611ad1565b505050508060010190506107ac565b50505050935093915050565b60608160405160200161071a9190613b55565b5f818152602081905260409020600181015415158061090c5760405162461bcd60e51b815260206004820152600e60248201526d1b9bdd081c9959da5cdd195c995960921b60448201526064016101f8565b50919050565b61091b82610212565b81511461095b5760405162461bcd60e51b815260206004820152600e60248201526d696e76616c696420706172616d7360901b60448201526064016101f8565b5050565b5f5f6109be85805190602001206040517f19457468657265756d205369676e6564204d6573736167653a0a3332000000006020820152603c81018290525f90605c01604051602081830303815290604052805190602001209050919050565b90505f6109cb8286611b3f565b6001600160a01b0390811690851614925050509392505050565b60208301516109f5906001613b67565b6001600160401b031682602001516001600160401b031614610a595760405162461bcd60e51b815260206004820152601d60248201527f76657273696f6e206d75737420696e6372656d656e74206279206f6e6500000060448201526064016101f8565b608083015115610aab5760405162461bcd60e51b815260206004820181905260248201527f63616e6e6f742070726f67726573732066726f6d2066696e616c20737461746560448201526064016101f8565b610ac383604001518360400151866040015151611b63565b60608401516040516319e5ab7960e11b81526001600160a01b038216906333cb56f290610afa908890889088908890600401613b86565b5f6040518083038186803b158015610b10575f5ffd5b505afa158015610b22573d5f5f3e3d5ffd5b505050505050505050565b81515f908152602081815260409091206001810154855182549386015177ffffffffffffffffffffffffffffffff000000000000000019909416600160401b6001600160401b039283160267ffffffffffffffff60801b191617600160801b9190941602929092178155606085015190911515906001600160a01b0316151560028301805460ff1916911515919091179055826003811115610bd157610bd161374a565b825460ff91909116600160c01b0260ff60c01b19909116178255610bf4846101be565b6001830155608084015115610c2257815467ffffffffffffffff1916426001600160401b0316178255610c79565b801580610c3b5750815460ff600160c01b909104166001145b15610c79578154610c5c90600160401b90046001600160401b031642613b67565b825467ffffffffffffffff19166001600160401b03919091161782555b83516040805160c08101825284546001600160401b038082168352600160401b820481166020840152600160801b82041692820192909252600160c01b90910460ff908116606083015260018501546080830152600285015416151560a08201526106659190611e30565b5f610cf1825f01516108ba565b9050610cfc826101be565b816001015414610d1e5760405162461bcd60e51b81526004016101f890613bd0565b8054600219600160c01b90910460ff1601610d6f5760405162461bcd60e51b8152602060048201526011602482015270185b1c9958591e4818dbdb98db1d591959607a1b60448201526064016101f8565b8054600119600160c01b90910460ff1601610de35780546001600160401b0316421015610dde5760405162461bcd60e51b815260206004820152601d60248201527f72656675746174696f6e2074696d656f7574206e6f742070617373656400000060448201526064016101f8565b610eea565b610ded8383611f21565b15610e3a5760405162461bcd60e51b815260206004820152601f60248201527f636f6f7264696e6174656420736574746c656d656e742072657175697265640060448201526064016101f8565b8054600160c01b900460ff16158015610e575750600281015460ff165b15610e97578054610e7a906001600160401b03600160401b820481169116613b67565b815467ffffffffffffffff19166001600160401b03919091161781555b80546001600160401b0316421015610eea5760405162461bcd60e51b81526020600482015260166024820152751d1a5b595bdd5d081b9bdd081c185cdcd959081e595d60521b60448201526064016101f8565b8054600360c01b60ff60c01b1982161780835583516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018401546080840152600284015416151560a0830152610f6491611e30565b505050565b60605f610f7585611f4f565b60408501515180516001600160401b03811115610f9457610f94612a9a565b604051908082528060200260200182016040528015610fc757816020015b6060815260200190600190039081610fb25790505b5092505f5b81518110156110e8575f8760400151604001518281518110610ff057610ff061375e565b6020026020010151905080516001600160401b0381111561101357611013612a9a565b60405190808252806020026020018201604052801561103c578160200160208202803683370190505b5085838151811061104f5761104f61375e565b60209081029190910101525f5b81518110156110de57886040015160400151838151811061107f5761107f61375e565b602002602001015181815181106110985761109861375e565b60200260200101518684815181106110b2576110b261375e565b602002602001015182815181106110cb576110cb61375e565b602090810291909101015260010161105c565b5050600101610fcc565b506040860151606001518492505f5b81518110156112b3575f8282815181106111135761111361375e565b602002602001015190505f88868061112a90613a61565b97508151811061113c5761113c61375e565b60200260200101519050805f0151825f0151146111935760405162461bcd60e51b81526020600482015260156024820152741a5b9d985b1a59081cdd5898da185b9b995b081a59605a1b60448201526064016101f8565b60606111a0828b89610f69565b60408501519098509091505f5b87518110156112a3575f5b825181101561129a575f8483815181106111d4576111d461375e565b602002602001015182815181106111ed576111ed61375e565b602002602001015190505f84838151811061120a5761120a61375e565b60200260200101519050818d85815181106112275761122761375e565b60200260200101518261ffff16815181106112445761124461375e565b60200260200101516112569190613786565b8d85815181106112685761126861375e565b60200260200101518261ffff16815181106112855761128561375e565b602090810291909101015250506001016111b8565b506001016111ad565b50505050508060010190506110f7565b505050935093915050565b5f5b8351811015610665575f8482815181106112dc576112dc61375e565b6020026020010151905046815f01510361137e5760208101516001600160a01b03161561137e5780602001516001600160a01b031663295482ce878686868151811061132a5761132a61375e565b60200260200101516040518463ffffffff1660e01b815260040161135093929190613bf7565b5f604051808303815f87803b158015611367575f5ffd5b505af1158015611379573d5f5f3e3d5ffd5b505050505b506001016112c0565b5f61139183610707565b90508151846040015151146113e85760405162461bcd60e51b815260206004820152601a60248201527f7369676e617475726573206c656e677468206d69736d6174636800000000000060448201526064016101f8565b5f5b825181101561066557611427828483815181106114095761140961375e565b6020026020010151876040015184815181106104365761043661375e565b6114675760405162461bcd60e51b8152602060048201526011602482015270696e76616c6964207369676e617475726560781b60448201526064016101f8565b6001016113ea565b60208401516040015180518351606092849290916114a890899088908690811061149b5761149b61375e565b6020026020010151612017565b6114b58260400151611862565b93505f826060015190508751815111156115095760405162461bcd60e51b81526020600482015260156024820152741cdd5890da185b9b995b1cc81d1bdbc81cda1bdc9d605a1b60448201526064016101f8565b5f5b81518110156115fb575f898661152081613a61565b9750815181106115325761153261375e565b602002602001015190505f5f8484815181106115505761155061375e565b6020026020010151836020015191509150805f0151825f0151146115af5760405162461bcd60e51b81526020600482015260166024820152751a5b9d985b1a59081cdd588b58da185b9b995b081a5960521b60448201526064016101f8565b60606115bd848e8e8c61146f565b604084015151909a509091506115d490889061194c565b6115e28360200151826119ec565b6115ec8a82611ad1565b5050505080600101905061150b565b5050505094509492505050565b805160208201516116198282610912565b61162882828560400151611387565b8160a00151156116c55760608201516001600160a01b03161561167f5760405162461bcd60e51b815260206004820152600f60248201526e063616e6e6f7420686176652061707608c1b60448201526064016101f8565b60408101516060015151156116c55760405162461bcd60e51b815260206004820152600c60248201526b199d5b991cc81b1bd8dad95960a21b60448201526064016101f8565b80515f90815260208181526040918290206001810154835160c08101855282546001600160401b038082168352600160401b8204811695830195909552600160801b810490941694810194909452600160c01b90920460ff90811660608501526080840183905260029091015416151560a0830152158015906118575761174b836101be565b82608001510361175c575050505050565b82602001516001600160401b031682604001516001600160401b0316106117b75760405162461bcd60e51b815260206004820152600f60248201526e34b73b30b634b2103b32b939b4b7b760891b60448201526064016101f8565b606082015160ff16156117fe5760405162461bcd60e51b815260206004820152600f60248201526e696e636f727265637420706861736560881b60448201526064016101f8565b81516001600160401b031642106118575760405162461bcd60e51b815260206004820152601960248201527f72656675746174696f6e2074696d656f7574207061737365640000000000000060448201526064016101f8565b61066584845f610b2d565b606081516001600160401b0381111561187d5761187d612a9a565b6040519080825280602002602001820160405280156118a6578160200160208202803683370190505b5090505f5b825181101561090c575f8382815181106118c7576118c761375e565b602002602001015190505f5f90505b8151811015611942578181815181106118f1576118f161375e565b602002602001015184848151811061190b5761190b61375e565b602002602001015161191d9190613786565b84848151811061192f5761192f61375e565b60209081029190910101526001016118d6565b50506001016118ab565b805182511461199d5760405162461bcd60e51b815260206004820152601760248201527f41737365745b5d3a20756e657175616c206c656e67746800000000000000000060448201526064016101f8565b5f5b8251811015610f64576119e48382815181106119bd576119bd61375e565b60200260200101518383815181106119d7576119d761375e565b60200260200101516122ca565b60010161199f565b8051825114611a3d5760405162461bcd60e51b815260206004820152601960248201527f75696e743235365b5d3a20756e657175616c206c656e6774680000000000000060448201526064016101f8565b5f5b8251811015610f6457818181518110611a5a57611a5a61375e565b6020026020010151838281518110611a7457611a7461375e565b602002602001015114611ac95760405162461bcd60e51b815260206004820152601760248201527f75696e743235365b5d3a20756e657175616c206974656d00000000000000000060448201526064016101f8565b600101611a3f565b5f5b8251811015610f6457818181518110611aee57611aee61375e565b6020026020010151838281518110611b0857611b0861375e565b6020026020010151611b1a9190613786565b838281518110611b2c57611b2c61375e565b6020908102919091010152600101611ad3565b5f5f5f611b4c85856123c2565b91509150611b598161242d565b5090505b92915050565b81604001515183604001515114611bbc5760405162461bcd60e51b815260206004820152601860248201527f62616c616e636573206c656e677468206d69736d61746368000000000000000060448201526064016101f8565b81515183515114611c085760405162461bcd60e51b81526020600482015260166024820152750c2e6e6cae8e640d8cadccee8d040dad2e6dac2e8c6d60531b60448201526064016101f8565b611c1a836060015183606001516125e5565b5f5b82515181101561020c57611c5b845f01518281518110611c3e57611c3e61375e565b6020026020010151845f015183815181106119d7576119d761375e565b604084015180515f91829185919085908110611c7957611c7961375e565b60200260200101515114611ccf5760405162461bcd60e51b815260206004820152601c60248201527f6f6c642062616c616e636573206c656e677468206d69736d617463680000000060448201526064016101f8565b8385604001518481518110611ce657611ce661375e565b60200260200101515114611d3c5760405162461bcd60e51b815260206004820152601c60248201527f6e65772062616c616e636573206c656e677468206d69736d617463680000000060448201526064016101f8565b5f5b84811015611dd65786604001518481518110611d5c57611d5c61375e565b60200260200101518181518110611d7557611d7561375e565b602002602001015183611d889190613786565b925085604001518481518110611da057611da061375e565b60200260200101518181518110611db957611db961375e565b602002602001015182611dcc9190613786565b9150600101611d3e565b50808214611e265760405162461bcd60e51b815260206004820152601860248201527f73756d206f662062616c616e636573206d69736d61746368000000000000000060448201526064016101f8565b5050600101611c1c565b5f82815260208181526040918290208351815485840151868601516060808901516001600160401b039586166fffffffffffffffffffffffffffffffff199095168517600160401b948716949094029390931768ffffffffffffffffff60801b1916600160801b9590921694850260ff60c01b191691909117600160c01b60ff9093169283021785556080880151600186015560a08801516002909501805460ff1916951515959095179094558551928352938201939093529283019190915283917f895ef5a5fc3efd313a300b006d6ce97ff0670dfe04f6eea90417edf924fa786b910160405180910390a25050565b5f611f388360c001516001600160a01b0316151590565b8015611f485750611f4882612685565b9392505050565b5f611f5c825f01516108ba565b9050611f67826101be565b816001015414611f895760405162461bcd60e51b81526004016101f890613bd0565b805460ff600160c01b9091041660031461095b578054600360c01b60ff60c01b1982161780835583516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018401546080840152600284015416151560a083015261095b91611e30565b815160208301516120288282610912565b80515f908152602081905260409020600181015415158061207c5760405162461bcd60e51b815260206004820152600e60248201526d1b9bdd081c9959da5cdd195c995960921b60448201526064016101f8565b815461209390600160c01b900460ff168585612777565b6120d15760405162461bcd60e51b815260206004820152600f60248201526e696e636f727265637420706861736560881b60448201526064016101f8565b8154600160c01b900460ff1661228a5781546001600160401b031642101561213b5760405162461bcd60e51b815260206004820152601d60248201527f72656675746174696f6e2074696d656f7574206e6f742070617373656400000060448201526064016101f8565b815460208401516001600160401b03600160801b9092048216911610156121965760405162461bcd60e51b815260206004820152600f60248201526e34b73b30b634b2103b32b939b4b7b760891b60448201526064016101f8565b6121a584848860400151611387565b6121b08484876127b2565b815460208401516001600160401b03600160801b90920482169116111561220b57602083015182546001600160401b03909116600160801b0267ffffffffffffffff60801b19909116178255612205836101be565b60018301555b8154600160c11b60ff60c01b1982161780845584516040805160c0810182526001600160401b039485168152600160401b840485166020820152600160801b840490941690840152600160c01b90910460ff908116606084015260018501546080840152600285015416151560a083015261228591611e30565b61049e565b8154600119600160c01b90910460ff160161049e576122a8836101be565b82600101541461049e5760405162461bcd60e51b81526004016101f890613bd0565b805182511461230d5760405162461bcd60e51b815260206004820152600f60248201526e1d5b995c5d585b0818da185a5b9251608a1b60448201526064016101f8565b80602001516001600160a01b031682602001516001600160a01b03161461236a5760405162461bcd60e51b81526020600482015260116024820152703ab732b8bab0b61032ba342437b63232b960791b60448201526064016101f8565b8060400151805190602001208260400151805190602001201461095b5760405162461bcd60e51b815260206004820152601060248201526f3ab732b8bab0b61031b1a437b63232b960811b60448201526064016101f8565b5f5f82516041036123f6576020830151604084015160608501515f1a6123ea87828585612819565b94509450505050612426565b825160400361241f57602083015160408401516124148683836128fe565b935093505050612426565b505f905060025b9250929050565b5f8160048111156124405761244061374a565b036124485750565b600181600481111561245c5761245c61374a565b036124a95760405162461bcd60e51b815260206004820152601860248201527f45434453413a20696e76616c6964207369676e6174757265000000000000000060448201526064016101f8565b60028160048111156124bd576124bd61374a565b0361250a5760405162461bcd60e51b815260206004820152601f60248201527f45434453413a20696e76616c6964207369676e6174757265206c656e6774680060448201526064016101f8565b600381600481111561251e5761251e61374a565b036125765760405162461bcd60e51b815260206004820152602260248201527f45434453413a20696e76616c6964207369676e6174757265202773272076616c604482015261756560f01b60648201526084016101f8565b600481600481111561258a5761258a61374a565b036125e25760405162461bcd60e51b815260206004820152602260248201527f45434453413a20696e76616c6964207369676e6174757265202776272076616c604482015261756560f01b60648201526084016101f8565b50565b80518251146126365760405162461bcd60e51b815260206004820152601a60248201527f537562416c6c6f635b5d3a20756e657175616c206c656e67746800000000000060448201526064016101f8565b5f5b8251811015610f645761267d8382815181106126565761265661375e565b60200260200101518383815181106126705761267061375e565b6020026020010151612936565b600101612638565b60408101518051515f9190600181116126a157505f9392505050565b80826020015151146126b657505f9392505050565b5f82602001515f815181106126cd576126cd61375e565b602002602001015190505f835f01515f815181106126ed576126ed61375e565b602090810291909101015151905060015b8381101561276b57828560200151828151811061271d5761271d61375e565b6020026020010151141580612751575081855f015182815181106127435761274361375e565b60200260200101515f015114155b15612763575060019695505050505050565b6001016126fe565b505f9695505050505050565b5f60ff8416158061278b575060ff84166002145b80612799575060ff84166003145b80156127aa57506127aa8383611f21565b949350505050565b5f6127bc83610707565b90506127cd81838660c0015161095f565b61020c5760405162461bcd60e51b815260206004820152601d60248201527f696e76616c696420636f6f7264696e61746f72207369676e617475726500000060448201526064016101f8565b5f807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a083111561284e57505f905060036128f5565b8460ff16601b1415801561286657508460ff16601c14155b1561287657505f905060046128f5565b604080515f8082526020820180845289905260ff881692820192909252606081018690526080810185905260019060a0016020604051602081039080840390855afa1580156128c7573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b0381166128ef575f600192509250506128f5565b91505f90505b94509492505050565b5f806001600160ff1b0383168161291a60ff86901c601b613786565b905061292887828885612819565b935093505050935093915050565b805182511461297e5760405162461bcd60e51b815260206004820152601460248201527314dd58905b1b1bd8ce881d5b995c5d585b08125160621b60448201526064016101f8565b612990826020015182602001516119ec565b61095b8260400151826040015180518251146129ee5760405162461bcd60e51b815260206004820152601860248201527f75696e7431365b5d3a20756e657175616c206c656e677468000000000000000060448201526064016101f8565b5f5b8251811015610f6457818181518110612a0b57612a0b61375e565b602002602001015161ffff16838281518110612a2957612a2961375e565b602002602001015161ffff1614612a7b5760405162461bcd60e51b815260206004820152601660248201527575696e7431365b5d3a20756e657175616c206974656d60501b60448201526064016101f8565b6001016129f0565b5f60208284031215612a93575f5ffd5b5035919050565b634e487b7160e01b5f52604160045260245ffd5b604051606081016001600160401b0381118282101715612ad057612ad0612a9a565b60405290565b604051608081016001600160401b0381118282101715612ad057612ad0612a9a565b60405160a081016001600160401b0381118282101715612ad057612ad0612a9a565b604080519081016001600160401b0381118282101715612ad057612ad0612a9a565b60405160e081016001600160401b0381118282101715612ad057612ad0612a9a565b604051601f8201601f191681016001600160401b0381118282101715612b8657612b86612a9a565b604052919050565b5f6001600160401b03821115612ba657612ba6612a9a565b5060051b60200190565b80356001600160a01b0381168114612bc6575f5ffd5b919050565b5f82601f830112612bda575f5ffd5b81356001600160401b03811115612bf357612bf3612a9a565b612c06601f8201601f1916602001612b5e565b818152846020838601011115612c1a575f5ffd5b816020850160208301375f918101602001919091529392505050565b5f82601f830112612c45575f5ffd5b8135612c58612c5382612b8e565b612b5e565b8082825260208201915060208360051b860101925085831115612c79575f5ffd5b602085015b83811015612d0c5780356001600160401b03811115612c9b575f5ffd5b86016060818903601f19011215612cb0575f5ffd5b612cb8612aae565b60208201358152612ccb60408301612bb0565b602082015260608201356001600160401b03811115612ce8575f5ffd5b612cf78a602083860101612bcb565b60408301525084525060209283019201612c7e565b5095945050505050565b5f82601f830112612d25575f5ffd5b8135612d33612c5382612b8e565b8082825260208201915060208360051b860101925085831115612d54575f5ffd5b602085015b83811015612d0c578035835260209283019201612d59565b5f82601f830112612d80575f5ffd5b8135612d8e612c5382612b8e565b8082825260208201915060208360051b860101925085831115612daf575f5ffd5b602085015b83811015612d0c5780356001600160401b03811115612dd1575f5ffd5b612de0886020838a0101612d16565b84525060209283019201612db4565b5f82601f830112612dfe575f5ffd5b8135612e0c612c5382612b8e565b8082825260208201915060208360051b860101925085831115612e2d575f5ffd5b602085015b83811015612d0c5780356001600160401b03811115612e4f575f5ffd5b86016060818903601f19011215612e64575f5ffd5b612e6c612aae565b6020820135815260408201356001600160401b03811115612e8b575f5ffd5b612e9a8a602083860101612d16565b60208301525060608201356001600160401b03811115612eb8575f5ffd5b60208184010192505088601f830112612ecf575f5ffd5b8135612edd612c5382612b8e565b8082825260208201915060208360051b86010192508b831115612efe575f5ffd5b6020850194505b82851015612f2f57843561ffff81168114612f1e575f5ffd5b825260209485019490910190612f05565b6040840152505084525060209283019201612e32565b5f60808284031215612f55575f5ffd5b612f5d612ad6565b905081356001600160401b03811115612f74575f5ffd5b612f8084828501612c36565b82525060208201356001600160401b03811115612f9b575f5ffd5b612fa784828501612d16565b60208301525060408201356001600160401b03811115612fc5575f5ffd5b612fd184828501612d71565b60408301525060608201356001600160401b03811115612fef575f5ffd5b612ffb84828501612def565b60608301525092915050565b80358015158114612bc6575f5ffd5b5f60a08284031215613026575f5ffd5b61302e612af8565b82358152905060208201356001600160401b038116811461304d575f5ffd5b602082015260408201356001600160401b0381111561306a575f5ffd5b61307684828501612f45565b60408301525060608201356001600160401b03811115613094575f5ffd5b6130a084828501612bcb565b6060830152506130b260808301613007565b608082015292915050565b5f602082840312156130cd575f5ffd5b81356001600160401b038111156130e2575f5ffd5b6127aa84828501613016565b5f82601f8301126130fd575f5ffd5b813561310b612c5382612b8e565b8082825260208201915060208360051b86010192508583111561312c575f5ffd5b602085015b83811015612d0c5780356001600160401b0381111561314e575f5ffd5b86016040818903601f19011215613163575f5ffd5b61316b612b1a565b61317760208301612bb0565b815260408201356001600160401b03811115613191575f5ffd5b6131a08a602083860101612bcb565b6020830152508085525050602083019250602081019050613131565b5f60e082840312156131cc575f5ffd5b6131d4612b3c565b8235815260208084013590820152905060408201356001600160401b038111156131fc575f5ffd5b613208848285016130ee565b60408301525061321a60608301612bb0565b606082015261322b60808301613007565b608082015261323c60a08301613007565b60a082015261324d60c08301612bb0565b60c082015292915050565b5f82601f830112613267575f5ffd5b8135613275612c5382612b8e565b8082825260208201915060208360051b860101925085831115613296575f5ffd5b602085015b83811015612d0c5780356001600160401b038111156132b8575f5ffd5b6132c7886020838a0101612bcb565b8452506020928301920161329b565b5f606082840312156132e6575f5ffd5b6132ee612aae565b905081356001600160401b03811115613305575f5ffd5b613311848285016131bc565b82525060208201356001600160401b0381111561332c575f5ffd5b61333884828501613016565b60208301525060408201356001600160401b03811115613356575f5ffd5b61336284828501613258565b60408301525092915050565b5f82601f83011261337d575f5ffd5b813561338b612c5382612b8e565b8082825260208201915060208360051b8601019250858311156133ac575f5ffd5b602085015b83811015612d0c5780356001600160401b038111156133ce575f5ffd5b6133dd886020838a01016132d6565b845250602092830192016133b1565b5f5f604083850312156133fd575f5ffd5b82356001600160401b03811115613412575f5ffd5b61341e858286016132d6565b92505060208301356001600160401b03811115613439575f5ffd5b6134458582860161336e565b9150509250929050565b5f6020828403121561345f575f5ffd5b81356001600160401b03811115613474575f5ffd5b6127aa848285016131bc565b5f5f5f5f5f60a08688031215613494575f5ffd5b85356001600160401b038111156134a9575f5ffd5b6134b5888289016131bc565b95505060208601356001600160401b038111156134d0575f5ffd5b6134dc88828901613016565b94505060408601356001600160401b038111156134f7575f5ffd5b61350388828901613016565b9350506060860135915060808601356001600160401b03811115613525575f5ffd5b61353188828901612bcb565b9150509295509295909350565b5f5f5f60608486031215613550575f5ffd5b83356001600160401b03811115613565575f5ffd5b613571868287016131bc565b93505060208401356001600160401b0381111561358c575f5ffd5b61359886828701613016565b92505060408401356001600160401b038111156135b3575f5ffd5b8401601f810186136135c3575f5ffd5b80356135d1612c5382612b8e565b8082825260208201915060208360051b8501019250888311156135f2575f5ffd5b602084015b838110156136325780356001600160401b03811115613614575f5ffd5b6136238b602083890101613016565b845250602092830192016135f7565b50809450505050509250925092565b5f5f5f60608486031215613653575f5ffd5b83356001600160401b03811115613668575f5ffd5b613674868287016131bc565b93505060208401356001600160401b0381111561368f575f5ffd5b61369b86828701613016565b92505060408401356001600160401b038111156136b6575f5ffd5b6136c286828701613258565b9150509250925092565b5f5f5f606084860312156136de575f5ffd5b83356001600160401b038111156136f3575f5ffd5b6136ff868287016132d6565b93505060208401356001600160401b0381111561371a575f5ffd5b61369b8682870161336e565b6020808252600a90820152693737ba103632b233b2b960b11b604082015260600190565b634e487b7160e01b5f52602160045260245ffd5b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b80820180821115611b5d57611b5d613772565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b5f8151808452602084019350602083015f5b828110156137f75781518652602095860195909101906001016137d9565b5093949350505050565b5f82825180855260208501945060208160051b830101602085015f5b8381101561384f57601f198584030188526138398383516137c7565b602098890198909350919091019060010161381d565b50909695505050505050565b5f82825180855260208501945060208160051b830101602085015f5b8381101561384f57601f198584030188528151805184526020810151606060208601526138a760608601826137c7565b6040928301518682039387019390935282518082526020938401935f9350909101905b808310156138f15761ffff84511682526020820191506020840193506001830192506138ca565b5060209a8b019a90955093909301925050600101613877565b805182526001600160401b0360208201511660208301525f604082015160a0604085015261012084018151608060a0870152818151808452610140880191506101408160051b89010193506020830192505f5b818110156139b95788850361013f190183528351805186526020808201516001600160a01b0316908701526040908101516060918701829052906139a390870182613799565b955050602093840193929092019160010161395d565b505050506020820151858203609f190160c08701526139d882826137c7565b9150506040820151609f198683030160e08701526139f68282613801565b91505060608201519150609f1985820301610100860152613a17818361385b565b91505060608301518482036060860152613a318282613799565b9150506080830151613a47608086018215159052565b509392505050565b602081525f611f48602083018461390a565b5f60018201613a7257613a72613772565b5060010190565b5f82825180855260208501945060208160051b830101602085015f5b8381101561384f57848303601f19018852815180516001600160a01b03168452602090810151604091850182905290613ad090850182613799565b6020998a0199909450929092019150600101613a95565b80518252602081015160208301525f604082015160e06040850152613b0f60e0850182613a79565b905060018060a01b03606084015116606085015260808301511515608085015260a0830151151560a085015260c0830151613a4760c08601826001600160a01b03169052565b602081525f611f486020830184613ae7565b6001600160401b038181168382160190811115611b5d57611b5d613772565b608081525f613b986080830187613ae7565b8281036020840152613baa818761390a565b90508281036040840152613bbe818661390a565b91505082606083015295945050505050565b6020808252600d908201526c696e76616c696420737461746560981b604082015260600190565b838152606060208201525f613c0f6060830185613a79565b8281036040840152613c2181856137c7565b969550505050505056fea264697066735822122005eaa3e76c96f0a42c6bc2cdf98365e82f6d08430f49c074c9c960e9c599ed2264736f6c63430008220033",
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

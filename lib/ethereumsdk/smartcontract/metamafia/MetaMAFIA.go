// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package metamafia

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
)

// MetamafiaMetaData contains all meta data concerning the Metamafia contract.
var MetamafiaMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PausedUser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnpausedUser\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pausedUser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"unpauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MetamafiaABI is the input ABI used to generate the binding from.
// Deprecated: Use MetamafiaMetaData.ABI instead.
var MetamafiaABI = MetamafiaMetaData.ABI

// Metamafia is an auto generated Go binding around an Ethereum contract.
type Metamafia struct {
	MetamafiaCaller     // Read-only binding to the contract
	MetamafiaTransactor // Write-only binding to the contract
	MetamafiaFilterer   // Log filterer for contract events
}

// MetamafiaCaller is an auto generated read-only Go binding around an Ethereum contract.
type MetamafiaCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MetamafiaTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MetamafiaTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MetamafiaFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MetamafiaFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MetamafiaSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MetamafiaSession struct {
	Contract     *Metamafia        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MetamafiaCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MetamafiaCallerSession struct {
	Contract *MetamafiaCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// MetamafiaTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MetamafiaTransactorSession struct {
	Contract     *MetamafiaTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// MetamafiaRaw is an auto generated low-level Go binding around an Ethereum contract.
type MetamafiaRaw struct {
	Contract *Metamafia // Generic contract binding to access the raw methods on
}

// MetamafiaCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MetamafiaCallerRaw struct {
	Contract *MetamafiaCaller // Generic read-only contract binding to access the raw methods on
}

// MetamafiaTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MetamafiaTransactorRaw struct {
	Contract *MetamafiaTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMetamafia creates a new instance of Metamafia, bound to a specific deployed contract.
func NewMetamafia(address common.Address, backend bind.ContractBackend) (*Metamafia, error) {
	contract, err := bindMetamafia(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Metamafia{MetamafiaCaller: MetamafiaCaller{contract: contract}, MetamafiaTransactor: MetamafiaTransactor{contract: contract}, MetamafiaFilterer: MetamafiaFilterer{contract: contract}}, nil
}

// NewMetamafiaCaller creates a new read-only instance of Metamafia, bound to a specific deployed contract.
func NewMetamafiaCaller(address common.Address, caller bind.ContractCaller) (*MetamafiaCaller, error) {
	contract, err := bindMetamafia(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MetamafiaCaller{contract: contract}, nil
}

// NewMetamafiaTransactor creates a new write-only instance of Metamafia, bound to a specific deployed contract.
func NewMetamafiaTransactor(address common.Address, transactor bind.ContractTransactor) (*MetamafiaTransactor, error) {
	contract, err := bindMetamafia(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MetamafiaTransactor{contract: contract}, nil
}

// NewMetamafiaFilterer creates a new log filterer instance of Metamafia, bound to a specific deployed contract.
func NewMetamafiaFilterer(address common.Address, filterer bind.ContractFilterer) (*MetamafiaFilterer, error) {
	contract, err := bindMetamafia(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MetamafiaFilterer{contract: contract}, nil
}

// bindMetamafia binds a generic wrapper to an already deployed contract.
func bindMetamafia(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(MetamafiaABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Metamafia *MetamafiaRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Metamafia.Contract.MetamafiaCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Metamafia *MetamafiaRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Metamafia.Contract.MetamafiaTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Metamafia *MetamafiaRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Metamafia.Contract.MetamafiaTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Metamafia *MetamafiaCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Metamafia.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Metamafia *MetamafiaTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Metamafia.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Metamafia *MetamafiaTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Metamafia.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Metamafia *MetamafiaCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Metamafia *MetamafiaSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Metamafia.Contract.Allowance(&_Metamafia.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Metamafia *MetamafiaCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Metamafia.Contract.Allowance(&_Metamafia.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Metamafia *MetamafiaCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Metamafia *MetamafiaSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Metamafia.Contract.BalanceOf(&_Metamafia.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_Metamafia *MetamafiaCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _Metamafia.Contract.BalanceOf(&_Metamafia.CallOpts, account)
}

// Cap is a free data retrieval call binding the contract method 0x355274ea.
//
// Solidity: function cap() view returns(uint256)
func (_Metamafia *MetamafiaCaller) Cap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "cap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Cap is a free data retrieval call binding the contract method 0x355274ea.
//
// Solidity: function cap() view returns(uint256)
func (_Metamafia *MetamafiaSession) Cap() (*big.Int, error) {
	return _Metamafia.Contract.Cap(&_Metamafia.CallOpts)
}

// Cap is a free data retrieval call binding the contract method 0x355274ea.
//
// Solidity: function cap() view returns(uint256)
func (_Metamafia *MetamafiaCallerSession) Cap() (*big.Int, error) {
	return _Metamafia.Contract.Cap(&_Metamafia.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Metamafia *MetamafiaCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Metamafia *MetamafiaSession) Decimals() (uint8, error) {
	return _Metamafia.Contract.Decimals(&_Metamafia.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Metamafia *MetamafiaCallerSession) Decimals() (uint8, error) {
	return _Metamafia.Contract.Decimals(&_Metamafia.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Metamafia *MetamafiaCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Metamafia *MetamafiaSession) Name() (string, error) {
	return _Metamafia.Contract.Name(&_Metamafia.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Metamafia *MetamafiaCallerSession) Name() (string, error) {
	return _Metamafia.Contract.Name(&_Metamafia.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Metamafia *MetamafiaCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Metamafia *MetamafiaSession) Owner() (common.Address, error) {
	return _Metamafia.Contract.Owner(&_Metamafia.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Metamafia *MetamafiaCallerSession) Owner() (common.Address, error) {
	return _Metamafia.Contract.Owner(&_Metamafia.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Metamafia *MetamafiaCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Metamafia *MetamafiaSession) Paused() (bool, error) {
	return _Metamafia.Contract.Paused(&_Metamafia.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Metamafia *MetamafiaCallerSession) Paused() (bool, error) {
	return _Metamafia.Contract.Paused(&_Metamafia.CallOpts)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Metamafia *MetamafiaCaller) PausedUser(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "pausedUser", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Metamafia *MetamafiaSession) PausedUser(account common.Address) (bool, error) {
	return _Metamafia.Contract.PausedUser(&_Metamafia.CallOpts, account)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Metamafia *MetamafiaCallerSession) PausedUser(account common.Address) (bool, error) {
	return _Metamafia.Contract.PausedUser(&_Metamafia.CallOpts, account)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Metamafia *MetamafiaCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Metamafia *MetamafiaSession) Symbol() (string, error) {
	return _Metamafia.Contract.Symbol(&_Metamafia.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Metamafia *MetamafiaCallerSession) Symbol() (string, error) {
	return _Metamafia.Contract.Symbol(&_Metamafia.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Metamafia *MetamafiaCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Metamafia.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Metamafia *MetamafiaSession) TotalSupply() (*big.Int, error) {
	return _Metamafia.Contract.TotalSupply(&_Metamafia.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Metamafia *MetamafiaCallerSession) TotalSupply() (*big.Int, error) {
	return _Metamafia.Contract.TotalSupply(&_Metamafia.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Approve(&_Metamafia.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Approve(&_Metamafia.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Metamafia *MetamafiaTransactor) Burn(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "burn", amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Metamafia *MetamafiaSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Burn(&_Metamafia.TransactOpts, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Metamafia *MetamafiaTransactorSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Burn(&_Metamafia.TransactOpts, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaTransactor) BurnFrom(opts *bind.TransactOpts, account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "burnFrom", account, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaSession) BurnFrom(account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.BurnFrom(&_Metamafia.TransactOpts, account, amount)
}

// BurnFrom is a paid mutator transaction binding the contract method 0x79cc6790.
//
// Solidity: function burnFrom(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaTransactorSession) BurnFrom(account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.BurnFrom(&_Metamafia.TransactOpts, account, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Metamafia *MetamafiaTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Metamafia *MetamafiaSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.DecreaseAllowance(&_Metamafia.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_Metamafia *MetamafiaTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.DecreaseAllowance(&_Metamafia.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Metamafia *MetamafiaTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Metamafia *MetamafiaSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.IncreaseAllowance(&_Metamafia.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_Metamafia *MetamafiaTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.IncreaseAllowance(&_Metamafia.TransactOpts, spender, addedValue)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaTransactor) Mint(opts *bind.TransactOpts, account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "mint", account, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaSession) Mint(account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Mint(&_Metamafia.TransactOpts, account, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address account, uint256 amount) returns()
func (_Metamafia *MetamafiaTransactorSession) Mint(account common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Mint(&_Metamafia.TransactOpts, account, amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Metamafia *MetamafiaTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Metamafia *MetamafiaSession) Pause() (*types.Transaction, error) {
	return _Metamafia.Contract.Pause(&_Metamafia.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Metamafia *MetamafiaTransactorSession) Pause() (*types.Transaction, error) {
	return _Metamafia.Contract.Pause(&_Metamafia.TransactOpts)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Metamafia *MetamafiaTransactor) PauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "pauseUser", account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Metamafia *MetamafiaSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.PauseUser(&_Metamafia.TransactOpts, account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Metamafia *MetamafiaTransactorSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.PauseUser(&_Metamafia.TransactOpts, account)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Metamafia *MetamafiaTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Metamafia *MetamafiaSession) RenounceOwnership() (*types.Transaction, error) {
	return _Metamafia.Contract.RenounceOwnership(&_Metamafia.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Metamafia *MetamafiaTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Metamafia.Contract.RenounceOwnership(&_Metamafia.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Transfer(&_Metamafia.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.Transfer(&_Metamafia.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.TransferFrom(&_Metamafia.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_Metamafia *MetamafiaTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Metamafia.Contract.TransferFrom(&_Metamafia.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Metamafia *MetamafiaTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Metamafia *MetamafiaSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.TransferOwnership(&_Metamafia.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Metamafia *MetamafiaTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.TransferOwnership(&_Metamafia.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Metamafia *MetamafiaTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Metamafia *MetamafiaSession) Unpause() (*types.Transaction, error) {
	return _Metamafia.Contract.Unpause(&_Metamafia.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Metamafia *MetamafiaTransactorSession) Unpause() (*types.Transaction, error) {
	return _Metamafia.Contract.Unpause(&_Metamafia.TransactOpts)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Metamafia *MetamafiaTransactor) UnpauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Metamafia.contract.Transact(opts, "unpauseUser", account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Metamafia *MetamafiaSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.UnpauseUser(&_Metamafia.TransactOpts, account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Metamafia *MetamafiaTransactorSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Metamafia.Contract.UnpauseUser(&_Metamafia.TransactOpts, account)
}

// MetamafiaApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the Metamafia contract.
type MetamafiaApprovalIterator struct {
	Event *MetamafiaApproval // Event containing the contract specifics and raw log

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
func (it *MetamafiaApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaApproval)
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
		it.Event = new(MetamafiaApproval)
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
func (it *MetamafiaApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaApproval represents a Approval event raised by the Metamafia contract.
type MetamafiaApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Metamafia *MetamafiaFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*MetamafiaApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &MetamafiaApprovalIterator{contract: _Metamafia.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Metamafia *MetamafiaFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *MetamafiaApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaApproval)
				if err := _Metamafia.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Metamafia *MetamafiaFilterer) ParseApproval(log types.Log) (*MetamafiaApproval, error) {
	event := new(MetamafiaApproval)
	if err := _Metamafia.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Metamafia contract.
type MetamafiaOwnershipTransferredIterator struct {
	Event *MetamafiaOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MetamafiaOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaOwnershipTransferred)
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
		it.Event = new(MetamafiaOwnershipTransferred)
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
func (it *MetamafiaOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaOwnershipTransferred represents a OwnershipTransferred event raised by the Metamafia contract.
type MetamafiaOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Metamafia *MetamafiaFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MetamafiaOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MetamafiaOwnershipTransferredIterator{contract: _Metamafia.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Metamafia *MetamafiaFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MetamafiaOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaOwnershipTransferred)
				if err := _Metamafia.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Metamafia *MetamafiaFilterer) ParseOwnershipTransferred(log types.Log) (*MetamafiaOwnershipTransferred, error) {
	event := new(MetamafiaOwnershipTransferred)
	if err := _Metamafia.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Metamafia contract.
type MetamafiaPausedIterator struct {
	Event *MetamafiaPaused // Event containing the contract specifics and raw log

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
func (it *MetamafiaPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaPaused)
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
		it.Event = new(MetamafiaPaused)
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
func (it *MetamafiaPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaPaused represents a Paused event raised by the Metamafia contract.
type MetamafiaPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Metamafia *MetamafiaFilterer) FilterPaused(opts *bind.FilterOpts) (*MetamafiaPausedIterator, error) {

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &MetamafiaPausedIterator{contract: _Metamafia.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Metamafia *MetamafiaFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *MetamafiaPaused) (event.Subscription, error) {

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaPaused)
				if err := _Metamafia.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Metamafia *MetamafiaFilterer) ParsePaused(log types.Log) (*MetamafiaPaused, error) {
	event := new(MetamafiaPaused)
	if err := _Metamafia.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaPausedUserIterator is returned from FilterPausedUser and is used to iterate over the raw logs and unpacked data for PausedUser events raised by the Metamafia contract.
type MetamafiaPausedUserIterator struct {
	Event *MetamafiaPausedUser // Event containing the contract specifics and raw log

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
func (it *MetamafiaPausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaPausedUser)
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
		it.Event = new(MetamafiaPausedUser)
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
func (it *MetamafiaPausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaPausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaPausedUser represents a PausedUser event raised by the Metamafia contract.
type MetamafiaPausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPausedUser is a free log retrieval operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) FilterPausedUser(opts *bind.FilterOpts) (*MetamafiaPausedUserIterator, error) {

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return &MetamafiaPausedUserIterator{contract: _Metamafia.contract, event: "PausedUser", logs: logs, sub: sub}, nil
}

// WatchPausedUser is a free log subscription operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) WatchPausedUser(opts *bind.WatchOpts, sink chan<- *MetamafiaPausedUser) (event.Subscription, error) {

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaPausedUser)
				if err := _Metamafia.contract.UnpackLog(event, "PausedUser", log); err != nil {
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

// ParsePausedUser is a log parse operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) ParsePausedUser(log types.Log) (*MetamafiaPausedUser, error) {
	event := new(MetamafiaPausedUser)
	if err := _Metamafia.contract.UnpackLog(event, "PausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the Metamafia contract.
type MetamafiaTransferIterator struct {
	Event *MetamafiaTransfer // Event containing the contract specifics and raw log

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
func (it *MetamafiaTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaTransfer)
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
		it.Event = new(MetamafiaTransfer)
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
func (it *MetamafiaTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaTransfer represents a Transfer event raised by the Metamafia contract.
type MetamafiaTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Metamafia *MetamafiaFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*MetamafiaTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MetamafiaTransferIterator{contract: _Metamafia.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Metamafia *MetamafiaFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *MetamafiaTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaTransfer)
				if err := _Metamafia.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Metamafia *MetamafiaFilterer) ParseTransfer(log types.Log) (*MetamafiaTransfer, error) {
	event := new(MetamafiaTransfer)
	if err := _Metamafia.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Metamafia contract.
type MetamafiaUnpausedIterator struct {
	Event *MetamafiaUnpaused // Event containing the contract specifics and raw log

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
func (it *MetamafiaUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaUnpaused)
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
		it.Event = new(MetamafiaUnpaused)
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
func (it *MetamafiaUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaUnpaused represents a Unpaused event raised by the Metamafia contract.
type MetamafiaUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Metamafia *MetamafiaFilterer) FilterUnpaused(opts *bind.FilterOpts) (*MetamafiaUnpausedIterator, error) {

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &MetamafiaUnpausedIterator{contract: _Metamafia.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Metamafia *MetamafiaFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *MetamafiaUnpaused) (event.Subscription, error) {

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaUnpaused)
				if err := _Metamafia.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Metamafia *MetamafiaFilterer) ParseUnpaused(log types.Log) (*MetamafiaUnpaused, error) {
	event := new(MetamafiaUnpaused)
	if err := _Metamafia.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MetamafiaUnpausedUserIterator is returned from FilterUnpausedUser and is used to iterate over the raw logs and unpacked data for UnpausedUser events raised by the Metamafia contract.
type MetamafiaUnpausedUserIterator struct {
	Event *MetamafiaUnpausedUser // Event containing the contract specifics and raw log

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
func (it *MetamafiaUnpausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MetamafiaUnpausedUser)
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
		it.Event = new(MetamafiaUnpausedUser)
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
func (it *MetamafiaUnpausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MetamafiaUnpausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MetamafiaUnpausedUser represents a UnpausedUser event raised by the Metamafia contract.
type MetamafiaUnpausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpausedUser is a free log retrieval operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) FilterUnpausedUser(opts *bind.FilterOpts) (*MetamafiaUnpausedUserIterator, error) {

	logs, sub, err := _Metamafia.contract.FilterLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return &MetamafiaUnpausedUserIterator{contract: _Metamafia.contract, event: "UnpausedUser", logs: logs, sub: sub}, nil
}

// WatchUnpausedUser is a free log subscription operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) WatchUnpausedUser(opts *bind.WatchOpts, sink chan<- *MetamafiaUnpausedUser) (event.Subscription, error) {

	logs, sub, err := _Metamafia.contract.WatchLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MetamafiaUnpausedUser)
				if err := _Metamafia.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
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

// ParseUnpausedUser is a log parse operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Metamafia *MetamafiaFilterer) ParseUnpausedUser(log types.Log) (*MetamafiaUnpausedUser, error) {
	event := new(MetamafiaUnpausedUser)
	if err := _Metamafia.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

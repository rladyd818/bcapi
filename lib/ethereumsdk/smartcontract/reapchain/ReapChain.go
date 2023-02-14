// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package reapchain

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

// ReapchainMetaData contains all meta data concerning the Reapchain contract.
var ReapchainMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"PausedUser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PauserAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PauserRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"UnpausedUser\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"addPauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"success\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isPauser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"pauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"pausedUser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renouncePauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"unpauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ReapchainABI is the input ABI used to generate the binding from.
// Deprecated: Use ReapchainMetaData.ABI instead.
var ReapchainABI = ReapchainMetaData.ABI

// Reapchain is an auto generated Go binding around an Ethereum contract.
type Reapchain struct {
	ReapchainCaller     // Read-only binding to the contract
	ReapchainTransactor // Write-only binding to the contract
	ReapchainFilterer   // Log filterer for contract events
}

// ReapchainCaller is an auto generated read-only Go binding around an Ethereum contract.
type ReapchainCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReapchainTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ReapchainTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReapchainFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ReapchainFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReapchainSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ReapchainSession struct {
	Contract     *Reapchain        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ReapchainCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ReapchainCallerSession struct {
	Contract *ReapchainCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// ReapchainTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ReapchainTransactorSession struct {
	Contract     *ReapchainTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// ReapchainRaw is an auto generated low-level Go binding around an Ethereum contract.
type ReapchainRaw struct {
	Contract *Reapchain // Generic contract binding to access the raw methods on
}

// ReapchainCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ReapchainCallerRaw struct {
	Contract *ReapchainCaller // Generic read-only contract binding to access the raw methods on
}

// ReapchainTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ReapchainTransactorRaw struct {
	Contract *ReapchainTransactor // Generic write-only contract binding to access the raw methods on
}

// NewReapchain creates a new instance of Reapchain, bound to a specific deployed contract.
func NewReapchain(address common.Address, backend bind.ContractBackend) (*Reapchain, error) {
	contract, err := bindReapchain(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Reapchain{ReapchainCaller: ReapchainCaller{contract: contract}, ReapchainTransactor: ReapchainTransactor{contract: contract}, ReapchainFilterer: ReapchainFilterer{contract: contract}}, nil
}

// NewReapchainCaller creates a new read-only instance of Reapchain, bound to a specific deployed contract.
func NewReapchainCaller(address common.Address, caller bind.ContractCaller) (*ReapchainCaller, error) {
	contract, err := bindReapchain(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ReapchainCaller{contract: contract}, nil
}

// NewReapchainTransactor creates a new write-only instance of Reapchain, bound to a specific deployed contract.
func NewReapchainTransactor(address common.Address, transactor bind.ContractTransactor) (*ReapchainTransactor, error) {
	contract, err := bindReapchain(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ReapchainTransactor{contract: contract}, nil
}

// NewReapchainFilterer creates a new log filterer instance of Reapchain, bound to a specific deployed contract.
func NewReapchainFilterer(address common.Address, filterer bind.ContractFilterer) (*ReapchainFilterer, error) {
	contract, err := bindReapchain(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ReapchainFilterer{contract: contract}, nil
}

// bindReapchain binds a generic wrapper to an already deployed contract.
func bindReapchain(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(ReapchainABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Reapchain *ReapchainRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Reapchain.Contract.ReapchainCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Reapchain *ReapchainRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reapchain.Contract.ReapchainTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Reapchain *ReapchainRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Reapchain.Contract.ReapchainTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Reapchain *ReapchainCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Reapchain.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Reapchain *ReapchainTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reapchain.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Reapchain *ReapchainTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Reapchain.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Reapchain *ReapchainCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Reapchain *ReapchainSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Reapchain.Contract.Allowance(&_Reapchain.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_Reapchain *ReapchainCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _Reapchain.Contract.Allowance(&_Reapchain.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_Reapchain *ReapchainCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_Reapchain *ReapchainSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _Reapchain.Contract.BalanceOf(&_Reapchain.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_Reapchain *ReapchainCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _Reapchain.Contract.BalanceOf(&_Reapchain.CallOpts, owner)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Reapchain *ReapchainCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Reapchain *ReapchainSession) Decimals() (uint8, error) {
	return _Reapchain.Contract.Decimals(&_Reapchain.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_Reapchain *ReapchainCallerSession) Decimals() (uint8, error) {
	return _Reapchain.Contract.Decimals(&_Reapchain.CallOpts)
}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address account) view returns(bool)
func (_Reapchain *ReapchainCaller) IsPauser(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "isPauser", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address account) view returns(bool)
func (_Reapchain *ReapchainSession) IsPauser(account common.Address) (bool, error) {
	return _Reapchain.Contract.IsPauser(&_Reapchain.CallOpts, account)
}

// IsPauser is a free data retrieval call binding the contract method 0x46fbf68e.
//
// Solidity: function isPauser(address account) view returns(bool)
func (_Reapchain *ReapchainCallerSession) IsPauser(account common.Address) (bool, error) {
	return _Reapchain.Contract.IsPauser(&_Reapchain.CallOpts, account)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Reapchain *ReapchainCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Reapchain *ReapchainSession) Name() (string, error) {
	return _Reapchain.Contract.Name(&_Reapchain.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Reapchain *ReapchainCallerSession) Name() (string, error) {
	return _Reapchain.Contract.Name(&_Reapchain.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Reapchain *ReapchainCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Reapchain *ReapchainSession) Paused() (bool, error) {
	return _Reapchain.Contract.Paused(&_Reapchain.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Reapchain *ReapchainCallerSession) Paused() (bool, error) {
	return _Reapchain.Contract.Paused(&_Reapchain.CallOpts)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address _user) view returns(bool)
func (_Reapchain *ReapchainCaller) PausedUser(opts *bind.CallOpts, _user common.Address) (bool, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "pausedUser", _user)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address _user) view returns(bool)
func (_Reapchain *ReapchainSession) PausedUser(_user common.Address) (bool, error) {
	return _Reapchain.Contract.PausedUser(&_Reapchain.CallOpts, _user)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address _user) view returns(bool)
func (_Reapchain *ReapchainCallerSession) PausedUser(_user common.Address) (bool, error) {
	return _Reapchain.Contract.PausedUser(&_Reapchain.CallOpts, _user)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Reapchain *ReapchainCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Reapchain *ReapchainSession) Symbol() (string, error) {
	return _Reapchain.Contract.Symbol(&_Reapchain.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Reapchain *ReapchainCallerSession) Symbol() (string, error) {
	return _Reapchain.Contract.Symbol(&_Reapchain.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Reapchain *ReapchainCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Reapchain.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Reapchain *ReapchainSession) TotalSupply() (*big.Int, error) {
	return _Reapchain.Contract.TotalSupply(&_Reapchain.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_Reapchain *ReapchainCallerSession) TotalSupply() (*big.Int, error) {
	return _Reapchain.Contract.TotalSupply(&_Reapchain.CallOpts)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address account) returns()
func (_Reapchain *ReapchainTransactor) AddPauser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "addPauser", account)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address account) returns()
func (_Reapchain *ReapchainSession) AddPauser(account common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.AddPauser(&_Reapchain.TransactOpts, account)
}

// AddPauser is a paid mutator transaction binding the contract method 0x82dc1ec4.
//
// Solidity: function addPauser(address account) returns()
func (_Reapchain *ReapchainTransactorSession) AddPauser(account common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.AddPauser(&_Reapchain.TransactOpts, account)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Reapchain *ReapchainSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.Approve(&_Reapchain.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.Approve(&_Reapchain.TransactOpts, spender, value)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool success)
func (_Reapchain *ReapchainTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool success)
func (_Reapchain *ReapchainSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.DecreaseAllowance(&_Reapchain.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool success)
func (_Reapchain *ReapchainTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.DecreaseAllowance(&_Reapchain.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool success)
func (_Reapchain *ReapchainTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool success)
func (_Reapchain *ReapchainSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.IncreaseAllowance(&_Reapchain.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool success)
func (_Reapchain *ReapchainTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.IncreaseAllowance(&_Reapchain.TransactOpts, spender, addedValue)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Reapchain *ReapchainTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Reapchain *ReapchainSession) Pause() (*types.Transaction, error) {
	return _Reapchain.Contract.Pause(&_Reapchain.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Reapchain *ReapchainTransactorSession) Pause() (*types.Transaction, error) {
	return _Reapchain.Contract.Pause(&_Reapchain.TransactOpts)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address _user) returns()
func (_Reapchain *ReapchainTransactor) PauseUser(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "pauseUser", _user)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address _user) returns()
func (_Reapchain *ReapchainSession) PauseUser(_user common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.PauseUser(&_Reapchain.TransactOpts, _user)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address _user) returns()
func (_Reapchain *ReapchainTransactorSession) PauseUser(_user common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.PauseUser(&_Reapchain.TransactOpts, _user)
}

// RenouncePauser is a paid mutator transaction binding the contract method 0x6ef8d66d.
//
// Solidity: function renouncePauser() returns()
func (_Reapchain *ReapchainTransactor) RenouncePauser(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "renouncePauser")
}

// RenouncePauser is a paid mutator transaction binding the contract method 0x6ef8d66d.
//
// Solidity: function renouncePauser() returns()
func (_Reapchain *ReapchainSession) RenouncePauser() (*types.Transaction, error) {
	return _Reapchain.Contract.RenouncePauser(&_Reapchain.TransactOpts)
}

// RenouncePauser is a paid mutator transaction binding the contract method 0x6ef8d66d.
//
// Solidity: function renouncePauser() returns()
func (_Reapchain *ReapchainTransactorSession) RenouncePauser() (*types.Transaction, error) {
	return _Reapchain.Contract.RenouncePauser(&_Reapchain.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.Transfer(&_Reapchain.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.Transfer(&_Reapchain.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.TransferFrom(&_Reapchain.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_Reapchain *ReapchainTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _Reapchain.Contract.TransferFrom(&_Reapchain.TransactOpts, from, to, value)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Reapchain *ReapchainTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Reapchain *ReapchainSession) Unpause() (*types.Transaction, error) {
	return _Reapchain.Contract.Unpause(&_Reapchain.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Reapchain *ReapchainTransactorSession) Unpause() (*types.Transaction, error) {
	return _Reapchain.Contract.Unpause(&_Reapchain.TransactOpts)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address _user) returns()
func (_Reapchain *ReapchainTransactor) UnpauseUser(opts *bind.TransactOpts, _user common.Address) (*types.Transaction, error) {
	return _Reapchain.contract.Transact(opts, "unpauseUser", _user)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address _user) returns()
func (_Reapchain *ReapchainSession) UnpauseUser(_user common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.UnpauseUser(&_Reapchain.TransactOpts, _user)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address _user) returns()
func (_Reapchain *ReapchainTransactorSession) UnpauseUser(_user common.Address) (*types.Transaction, error) {
	return _Reapchain.Contract.UnpauseUser(&_Reapchain.TransactOpts, _user)
}

// ReapchainApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the Reapchain contract.
type ReapchainApprovalIterator struct {
	Event *ReapchainApproval // Event containing the contract specifics and raw log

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
func (it *ReapchainApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainApproval)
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
		it.Event = new(ReapchainApproval)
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
func (it *ReapchainApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainApproval represents a Approval event raised by the Reapchain contract.
type ReapchainApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Reapchain *ReapchainFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*ReapchainApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &ReapchainApprovalIterator{contract: _Reapchain.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_Reapchain *ReapchainFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ReapchainApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainApproval)
				if err := _Reapchain.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_Reapchain *ReapchainFilterer) ParseApproval(log types.Log) (*ReapchainApproval, error) {
	event := new(ReapchainApproval)
	if err := _Reapchain.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Reapchain contract.
type ReapchainPausedIterator struct {
	Event *ReapchainPaused // Event containing the contract specifics and raw log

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
func (it *ReapchainPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainPaused)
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
		it.Event = new(ReapchainPaused)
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
func (it *ReapchainPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainPaused represents a Paused event raised by the Reapchain contract.
type ReapchainPaused struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x9e87fac88ff661f02d44f95383c817fece4bce600a3dab7a54406878b965e752.
//
// Solidity: event Paused()
func (_Reapchain *ReapchainFilterer) FilterPaused(opts *bind.FilterOpts) (*ReapchainPausedIterator, error) {

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &ReapchainPausedIterator{contract: _Reapchain.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x9e87fac88ff661f02d44f95383c817fece4bce600a3dab7a54406878b965e752.
//
// Solidity: event Paused()
func (_Reapchain *ReapchainFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *ReapchainPaused) (event.Subscription, error) {

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainPaused)
				if err := _Reapchain.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x9e87fac88ff661f02d44f95383c817fece4bce600a3dab7a54406878b965e752.
//
// Solidity: event Paused()
func (_Reapchain *ReapchainFilterer) ParsePaused(log types.Log) (*ReapchainPaused, error) {
	event := new(ReapchainPaused)
	if err := _Reapchain.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainPausedUserIterator is returned from FilterPausedUser and is used to iterate over the raw logs and unpacked data for PausedUser events raised by the Reapchain contract.
type ReapchainPausedUserIterator struct {
	Event *ReapchainPausedUser // Event containing the contract specifics and raw log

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
func (it *ReapchainPausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainPausedUser)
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
		it.Event = new(ReapchainPausedUser)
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
func (it *ReapchainPausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainPausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainPausedUser represents a PausedUser event raised by the Reapchain contract.
type ReapchainPausedUser struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPausedUser is a free log retrieval operation binding the contract event 0x7f8a124e9caf40fb6766c0ef83b56076743409baa010cde8e7a972466bed1fcd.
//
// Solidity: event PausedUser(address _user)
func (_Reapchain *ReapchainFilterer) FilterPausedUser(opts *bind.FilterOpts) (*ReapchainPausedUserIterator, error) {

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return &ReapchainPausedUserIterator{contract: _Reapchain.contract, event: "PausedUser", logs: logs, sub: sub}, nil
}

// WatchPausedUser is a free log subscription operation binding the contract event 0x7f8a124e9caf40fb6766c0ef83b56076743409baa010cde8e7a972466bed1fcd.
//
// Solidity: event PausedUser(address _user)
func (_Reapchain *ReapchainFilterer) WatchPausedUser(opts *bind.WatchOpts, sink chan<- *ReapchainPausedUser) (event.Subscription, error) {

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainPausedUser)
				if err := _Reapchain.contract.UnpackLog(event, "PausedUser", log); err != nil {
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

// ParsePausedUser is a log parse operation binding the contract event 0x7f8a124e9caf40fb6766c0ef83b56076743409baa010cde8e7a972466bed1fcd.
//
// Solidity: event PausedUser(address _user)
func (_Reapchain *ReapchainFilterer) ParsePausedUser(log types.Log) (*ReapchainPausedUser, error) {
	event := new(ReapchainPausedUser)
	if err := _Reapchain.contract.UnpackLog(event, "PausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainPauserAddedIterator is returned from FilterPauserAdded and is used to iterate over the raw logs and unpacked data for PauserAdded events raised by the Reapchain contract.
type ReapchainPauserAddedIterator struct {
	Event *ReapchainPauserAdded // Event containing the contract specifics and raw log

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
func (it *ReapchainPauserAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainPauserAdded)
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
		it.Event = new(ReapchainPauserAdded)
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
func (it *ReapchainPauserAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainPauserAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainPauserAdded represents a PauserAdded event raised by the Reapchain contract.
type ReapchainPauserAdded struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPauserAdded is a free log retrieval operation binding the contract event 0x6719d08c1888103bea251a4ed56406bd0c3e69723c8a1686e017e7bbe159b6f8.
//
// Solidity: event PauserAdded(address indexed account)
func (_Reapchain *ReapchainFilterer) FilterPauserAdded(opts *bind.FilterOpts, account []common.Address) (*ReapchainPauserAddedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "PauserAdded", accountRule)
	if err != nil {
		return nil, err
	}
	return &ReapchainPauserAddedIterator{contract: _Reapchain.contract, event: "PauserAdded", logs: logs, sub: sub}, nil
}

// WatchPauserAdded is a free log subscription operation binding the contract event 0x6719d08c1888103bea251a4ed56406bd0c3e69723c8a1686e017e7bbe159b6f8.
//
// Solidity: event PauserAdded(address indexed account)
func (_Reapchain *ReapchainFilterer) WatchPauserAdded(opts *bind.WatchOpts, sink chan<- *ReapchainPauserAdded, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "PauserAdded", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainPauserAdded)
				if err := _Reapchain.contract.UnpackLog(event, "PauserAdded", log); err != nil {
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

// ParsePauserAdded is a log parse operation binding the contract event 0x6719d08c1888103bea251a4ed56406bd0c3e69723c8a1686e017e7bbe159b6f8.
//
// Solidity: event PauserAdded(address indexed account)
func (_Reapchain *ReapchainFilterer) ParsePauserAdded(log types.Log) (*ReapchainPauserAdded, error) {
	event := new(ReapchainPauserAdded)
	if err := _Reapchain.contract.UnpackLog(event, "PauserAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainPauserRemovedIterator is returned from FilterPauserRemoved and is used to iterate over the raw logs and unpacked data for PauserRemoved events raised by the Reapchain contract.
type ReapchainPauserRemovedIterator struct {
	Event *ReapchainPauserRemoved // Event containing the contract specifics and raw log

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
func (it *ReapchainPauserRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainPauserRemoved)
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
		it.Event = new(ReapchainPauserRemoved)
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
func (it *ReapchainPauserRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainPauserRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainPauserRemoved represents a PauserRemoved event raised by the Reapchain contract.
type ReapchainPauserRemoved struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPauserRemoved is a free log retrieval operation binding the contract event 0xcd265ebaf09df2871cc7bd4133404a235ba12eff2041bb89d9c714a2621c7c7e.
//
// Solidity: event PauserRemoved(address indexed account)
func (_Reapchain *ReapchainFilterer) FilterPauserRemoved(opts *bind.FilterOpts, account []common.Address) (*ReapchainPauserRemovedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "PauserRemoved", accountRule)
	if err != nil {
		return nil, err
	}
	return &ReapchainPauserRemovedIterator{contract: _Reapchain.contract, event: "PauserRemoved", logs: logs, sub: sub}, nil
}

// WatchPauserRemoved is a free log subscription operation binding the contract event 0xcd265ebaf09df2871cc7bd4133404a235ba12eff2041bb89d9c714a2621c7c7e.
//
// Solidity: event PauserRemoved(address indexed account)
func (_Reapchain *ReapchainFilterer) WatchPauserRemoved(opts *bind.WatchOpts, sink chan<- *ReapchainPauserRemoved, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "PauserRemoved", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainPauserRemoved)
				if err := _Reapchain.contract.UnpackLog(event, "PauserRemoved", log); err != nil {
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

// ParsePauserRemoved is a log parse operation binding the contract event 0xcd265ebaf09df2871cc7bd4133404a235ba12eff2041bb89d9c714a2621c7c7e.
//
// Solidity: event PauserRemoved(address indexed account)
func (_Reapchain *ReapchainFilterer) ParsePauserRemoved(log types.Log) (*ReapchainPauserRemoved, error) {
	event := new(ReapchainPauserRemoved)
	if err := _Reapchain.contract.UnpackLog(event, "PauserRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the Reapchain contract.
type ReapchainTransferIterator struct {
	Event *ReapchainTransfer // Event containing the contract specifics and raw log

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
func (it *ReapchainTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainTransfer)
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
		it.Event = new(ReapchainTransfer)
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
func (it *ReapchainTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainTransfer represents a Transfer event raised by the Reapchain contract.
type ReapchainTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Reapchain *ReapchainFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*ReapchainTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &ReapchainTransferIterator{contract: _Reapchain.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_Reapchain *ReapchainFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ReapchainTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainTransfer)
				if err := _Reapchain.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_Reapchain *ReapchainFilterer) ParseTransfer(log types.Log) (*ReapchainTransfer, error) {
	event := new(ReapchainTransfer)
	if err := _Reapchain.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Reapchain contract.
type ReapchainUnpausedIterator struct {
	Event *ReapchainUnpaused // Event containing the contract specifics and raw log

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
func (it *ReapchainUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainUnpaused)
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
		it.Event = new(ReapchainUnpaused)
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
func (it *ReapchainUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainUnpaused represents a Unpaused event raised by the Reapchain contract.
type ReapchainUnpaused struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0xa45f47fdea8a1efdd9029a5691c7f759c32b7c698632b563573e155625d16933.
//
// Solidity: event Unpaused()
func (_Reapchain *ReapchainFilterer) FilterUnpaused(opts *bind.FilterOpts) (*ReapchainUnpausedIterator, error) {

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &ReapchainUnpausedIterator{contract: _Reapchain.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0xa45f47fdea8a1efdd9029a5691c7f759c32b7c698632b563573e155625d16933.
//
// Solidity: event Unpaused()
func (_Reapchain *ReapchainFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *ReapchainUnpaused) (event.Subscription, error) {

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainUnpaused)
				if err := _Reapchain.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0xa45f47fdea8a1efdd9029a5691c7f759c32b7c698632b563573e155625d16933.
//
// Solidity: event Unpaused()
func (_Reapchain *ReapchainFilterer) ParseUnpaused(log types.Log) (*ReapchainUnpaused, error) {
	event := new(ReapchainUnpaused)
	if err := _Reapchain.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReapchainUnpausedUserIterator is returned from FilterUnpausedUser and is used to iterate over the raw logs and unpacked data for UnpausedUser events raised by the Reapchain contract.
type ReapchainUnpausedUserIterator struct {
	Event *ReapchainUnpausedUser // Event containing the contract specifics and raw log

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
func (it *ReapchainUnpausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReapchainUnpausedUser)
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
		it.Event = new(ReapchainUnpausedUser)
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
func (it *ReapchainUnpausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReapchainUnpausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReapchainUnpausedUser represents a UnpausedUser event raised by the Reapchain contract.
type ReapchainUnpausedUser struct {
	User common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterUnpausedUser is a free log retrieval operation binding the contract event 0xa0d94fc04c80f003b48a783ce73888e968d047f20aa82b15ea04a337adfdb54e.
//
// Solidity: event UnpausedUser(address _user)
func (_Reapchain *ReapchainFilterer) FilterUnpausedUser(opts *bind.FilterOpts) (*ReapchainUnpausedUserIterator, error) {

	logs, sub, err := _Reapchain.contract.FilterLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return &ReapchainUnpausedUserIterator{contract: _Reapchain.contract, event: "UnpausedUser", logs: logs, sub: sub}, nil
}

// WatchUnpausedUser is a free log subscription operation binding the contract event 0xa0d94fc04c80f003b48a783ce73888e968d047f20aa82b15ea04a337adfdb54e.
//
// Solidity: event UnpausedUser(address _user)
func (_Reapchain *ReapchainFilterer) WatchUnpausedUser(opts *bind.WatchOpts, sink chan<- *ReapchainUnpausedUser) (event.Subscription, error) {

	logs, sub, err := _Reapchain.contract.WatchLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReapchainUnpausedUser)
				if err := _Reapchain.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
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

// ParseUnpausedUser is a log parse operation binding the contract event 0xa0d94fc04c80f003b48a783ce73888e968d047f20aa82b15ea04a337adfdb54e.
//
// Solidity: event UnpausedUser(address _user)
func (_Reapchain *ReapchainFilterer) ParseUnpausedUser(log types.Log) (*ReapchainUnpausedUser, error) {
	event := new(ReapchainUnpausedUser)
	if err := _Reapchain.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

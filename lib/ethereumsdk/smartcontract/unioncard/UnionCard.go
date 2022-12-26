// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package unioncard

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

// UnioncardMetaData contains all meta data concerning the Unioncard contract.
var UnioncardMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PausedUser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"_value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"name\":\"PermanentURI\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"URI\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnpausedUser\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"address_\",\"type\":\"address\"}],\"name\":\"addOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"burnBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"exists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"}],\"name\":\"grade\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"grade_\",\"type\":\"uint8\"}],\"name\":\"lockGrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"uri_\",\"type\":\"string\"}],\"name\":\"lockUri\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"type_\",\"type\":\"uint8\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts_\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8[]\",\"name\":\"grades_\",\"type\":\"uint8[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pausedUser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"address_\",\"type\":\"address\"}],\"name\":\"removeOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"unpauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"}],\"name\":\"uri\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// UnioncardABI is the input ABI used to generate the binding from.
// Deprecated: Use UnioncardMetaData.ABI instead.
var UnioncardABI = UnioncardMetaData.ABI

// Unioncard is an auto generated Go binding around an Ethereum contract.
type Unioncard struct {
	UnioncardCaller     // Read-only binding to the contract
	UnioncardTransactor // Write-only binding to the contract
	UnioncardFilterer   // Log filterer for contract events
}

// UnioncardCaller is an auto generated read-only Go binding around an Ethereum contract.
type UnioncardCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UnioncardTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UnioncardTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UnioncardFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UnioncardFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UnioncardSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UnioncardSession struct {
	Contract     *Unioncard        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UnioncardCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UnioncardCallerSession struct {
	Contract *UnioncardCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// UnioncardTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UnioncardTransactorSession struct {
	Contract     *UnioncardTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// UnioncardRaw is an auto generated low-level Go binding around an Ethereum contract.
type UnioncardRaw struct {
	Contract *Unioncard // Generic contract binding to access the raw methods on
}

// UnioncardCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UnioncardCallerRaw struct {
	Contract *UnioncardCaller // Generic read-only contract binding to access the raw methods on
}

// UnioncardTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UnioncardTransactorRaw struct {
	Contract *UnioncardTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUnioncard creates a new instance of Unioncard, bound to a specific deployed contract.
func NewUnioncard(address common.Address, backend bind.ContractBackend) (*Unioncard, error) {
	contract, err := bindUnioncard(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Unioncard{UnioncardCaller: UnioncardCaller{contract: contract}, UnioncardTransactor: UnioncardTransactor{contract: contract}, UnioncardFilterer: UnioncardFilterer{contract: contract}}, nil
}

// NewUnioncardCaller creates a new read-only instance of Unioncard, bound to a specific deployed contract.
func NewUnioncardCaller(address common.Address, caller bind.ContractCaller) (*UnioncardCaller, error) {
	contract, err := bindUnioncard(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UnioncardCaller{contract: contract}, nil
}

// NewUnioncardTransactor creates a new write-only instance of Unioncard, bound to a specific deployed contract.
func NewUnioncardTransactor(address common.Address, transactor bind.ContractTransactor) (*UnioncardTransactor, error) {
	contract, err := bindUnioncard(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UnioncardTransactor{contract: contract}, nil
}

// NewUnioncardFilterer creates a new log filterer instance of Unioncard, bound to a specific deployed contract.
func NewUnioncardFilterer(address common.Address, filterer bind.ContractFilterer) (*UnioncardFilterer, error) {
	contract, err := bindUnioncard(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UnioncardFilterer{contract: contract}, nil
}

// bindUnioncard binds a generic wrapper to an already deployed contract.
func bindUnioncard(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(UnioncardABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Unioncard *UnioncardRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Unioncard.Contract.UnioncardCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Unioncard *UnioncardRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Unioncard.Contract.UnioncardTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Unioncard *UnioncardRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Unioncard.Contract.UnioncardTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Unioncard *UnioncardCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Unioncard.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Unioncard *UnioncardTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Unioncard.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Unioncard *UnioncardTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Unioncard.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Unioncard *UnioncardCaller) BalanceOf(opts *bind.CallOpts, account common.Address, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "balanceOf", account, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Unioncard *UnioncardSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _Unioncard.Contract.BalanceOf(&_Unioncard.CallOpts, account, id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Unioncard *UnioncardCallerSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _Unioncard.Contract.BalanceOf(&_Unioncard.CallOpts, account, id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Unioncard *UnioncardCaller) BalanceOfBatch(opts *bind.CallOpts, accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "balanceOfBatch", accounts, ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Unioncard *UnioncardSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _Unioncard.Contract.BalanceOfBatch(&_Unioncard.CallOpts, accounts, ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Unioncard *UnioncardCallerSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _Unioncard.Contract.BalanceOfBatch(&_Unioncard.CallOpts, accounts, ids)
}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Unioncard *UnioncardCaller) Exists(opts *bind.CallOpts, id *big.Int) (bool, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "exists", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Unioncard *UnioncardSession) Exists(id *big.Int) (bool, error) {
	return _Unioncard.Contract.Exists(&_Unioncard.CallOpts, id)
}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Unioncard *UnioncardCallerSession) Exists(id *big.Int) (bool, error) {
	return _Unioncard.Contract.Exists(&_Unioncard.CallOpts, id)
}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Unioncard *UnioncardCaller) Grade(opts *bind.CallOpts, id_ *big.Int) (uint8, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "grade", id_)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Unioncard *UnioncardSession) Grade(id_ *big.Int) (uint8, error) {
	return _Unioncard.Contract.Grade(&_Unioncard.CallOpts, id_)
}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Unioncard *UnioncardCallerSession) Grade(id_ *big.Int) (uint8, error) {
	return _Unioncard.Contract.Grade(&_Unioncard.CallOpts, id_)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Unioncard *UnioncardCaller) IsApprovedForAll(opts *bind.CallOpts, account common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "isApprovedForAll", account, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Unioncard *UnioncardSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _Unioncard.Contract.IsApprovedForAll(&_Unioncard.CallOpts, account, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Unioncard *UnioncardCallerSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _Unioncard.Contract.IsApprovedForAll(&_Unioncard.CallOpts, account, operator)
}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Unioncard *UnioncardCaller) LastId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "lastId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Unioncard *UnioncardSession) LastId() (*big.Int, error) {
	return _Unioncard.Contract.LastId(&_Unioncard.CallOpts)
}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Unioncard *UnioncardCallerSession) LastId() (*big.Int, error) {
	return _Unioncard.Contract.LastId(&_Unioncard.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Unioncard *UnioncardCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Unioncard *UnioncardSession) Name() (string, error) {
	return _Unioncard.Contract.Name(&_Unioncard.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Unioncard *UnioncardCallerSession) Name() (string, error) {
	return _Unioncard.Contract.Name(&_Unioncard.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Unioncard *UnioncardCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Unioncard *UnioncardSession) Paused() (bool, error) {
	return _Unioncard.Contract.Paused(&_Unioncard.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Unioncard *UnioncardCallerSession) Paused() (bool, error) {
	return _Unioncard.Contract.Paused(&_Unioncard.CallOpts)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Unioncard *UnioncardCaller) PausedUser(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "pausedUser", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Unioncard *UnioncardSession) PausedUser(account common.Address) (bool, error) {
	return _Unioncard.Contract.PausedUser(&_Unioncard.CallOpts, account)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Unioncard *UnioncardCallerSession) PausedUser(account common.Address) (bool, error) {
	return _Unioncard.Contract.PausedUser(&_Unioncard.CallOpts, account)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Unioncard *UnioncardCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Unioncard *UnioncardSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Unioncard.Contract.SupportsInterface(&_Unioncard.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Unioncard *UnioncardCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Unioncard.Contract.SupportsInterface(&_Unioncard.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Unioncard *UnioncardCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Unioncard *UnioncardSession) Symbol() (string, error) {
	return _Unioncard.Contract.Symbol(&_Unioncard.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Unioncard *UnioncardCallerSession) Symbol() (string, error) {
	return _Unioncard.Contract.Symbol(&_Unioncard.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Unioncard *UnioncardCaller) TotalSupply(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "totalSupply", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Unioncard *UnioncardSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _Unioncard.Contract.TotalSupply(&_Unioncard.CallOpts, id)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Unioncard *UnioncardCallerSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _Unioncard.Contract.TotalSupply(&_Unioncard.CallOpts, id)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Unioncard *UnioncardCaller) Uri(opts *bind.CallOpts, id_ *big.Int) (string, error) {
	var out []interface{}
	err := _Unioncard.contract.Call(opts, &out, "uri", id_)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Unioncard *UnioncardSession) Uri(id_ *big.Int) (string, error) {
	return _Unioncard.Contract.Uri(&_Unioncard.CallOpts, id_)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Unioncard *UnioncardCallerSession) Uri(id_ *big.Int) (string, error) {
	return _Unioncard.Contract.Uri(&_Unioncard.CallOpts, id_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Unioncard *UnioncardTransactor) AddOwner(opts *bind.TransactOpts, address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "addOwner", address_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Unioncard *UnioncardSession) AddOwner(address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.AddOwner(&_Unioncard.TransactOpts, address_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Unioncard *UnioncardTransactorSession) AddOwner(address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.AddOwner(&_Unioncard.TransactOpts, address_)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Unioncard *UnioncardTransactor) Burn(opts *bind.TransactOpts, account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "burn", account, id, value)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Unioncard *UnioncardSession) Burn(account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Unioncard.Contract.Burn(&_Unioncard.TransactOpts, account, id, value)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Unioncard *UnioncardTransactorSession) Burn(account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Unioncard.Contract.Burn(&_Unioncard.TransactOpts, account, id, value)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Unioncard *UnioncardTransactor) BurnBatch(opts *bind.TransactOpts, account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "burnBatch", account, ids, values)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Unioncard *UnioncardSession) BurnBatch(account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Unioncard.Contract.BurnBatch(&_Unioncard.TransactOpts, account, ids, values)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Unioncard *UnioncardTransactorSession) BurnBatch(account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Unioncard.Contract.BurnBatch(&_Unioncard.TransactOpts, account, ids, values)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Unioncard *UnioncardTransactor) LockGrade(opts *bind.TransactOpts, id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "lockGrade", id_, grade_)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Unioncard *UnioncardSession) LockGrade(id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.LockGrade(&_Unioncard.TransactOpts, id_, grade_)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Unioncard *UnioncardTransactorSession) LockGrade(id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.LockGrade(&_Unioncard.TransactOpts, id_, grade_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Unioncard *UnioncardTransactor) LockUri(opts *bind.TransactOpts, id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "lockUri", id_, uri_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Unioncard *UnioncardSession) LockUri(id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Unioncard.Contract.LockUri(&_Unioncard.TransactOpts, id_, uri_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Unioncard *UnioncardTransactorSession) LockUri(id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Unioncard.Contract.LockUri(&_Unioncard.TransactOpts, id_, uri_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Unioncard *UnioncardTransactor) Mint(opts *bind.TransactOpts, to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "mint", to_, amount_, type_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Unioncard *UnioncardSession) Mint(to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.Mint(&_Unioncard.TransactOpts, to_, amount_, type_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Unioncard *UnioncardTransactorSession) Mint(to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.Mint(&_Unioncard.TransactOpts, to_, amount_, type_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Unioncard *UnioncardTransactor) MintBatch(opts *bind.TransactOpts, to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "mintBatch", to_, amounts_, grades_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Unioncard *UnioncardSession) MintBatch(to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.MintBatch(&_Unioncard.TransactOpts, to_, amounts_, grades_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Unioncard *UnioncardTransactorSession) MintBatch(to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Unioncard.Contract.MintBatch(&_Unioncard.TransactOpts, to_, amounts_, grades_)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Unioncard *UnioncardTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Unioncard *UnioncardSession) Pause() (*types.Transaction, error) {
	return _Unioncard.Contract.Pause(&_Unioncard.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Unioncard *UnioncardTransactorSession) Pause() (*types.Transaction, error) {
	return _Unioncard.Contract.Pause(&_Unioncard.TransactOpts)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Unioncard *UnioncardTransactor) PauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "pauseUser", account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Unioncard *UnioncardSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.PauseUser(&_Unioncard.TransactOpts, account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Unioncard *UnioncardTransactorSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.PauseUser(&_Unioncard.TransactOpts, account)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Unioncard *UnioncardTransactor) RemoveOwner(opts *bind.TransactOpts, address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "removeOwner", address_)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Unioncard *UnioncardSession) RemoveOwner(address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.RemoveOwner(&_Unioncard.TransactOpts, address_)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Unioncard *UnioncardTransactorSession) RemoveOwner(address_ common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.RemoveOwner(&_Unioncard.TransactOpts, address_)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Unioncard *UnioncardTransactor) SafeBatchTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "safeBatchTransferFrom", from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Unioncard *UnioncardSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.Contract.SafeBatchTransferFrom(&_Unioncard.TransactOpts, from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Unioncard *UnioncardTransactorSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.Contract.SafeBatchTransferFrom(&_Unioncard.TransactOpts, from, to, ids, amounts, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Unioncard *UnioncardTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "safeTransferFrom", from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Unioncard *UnioncardSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.Contract.SafeTransferFrom(&_Unioncard.TransactOpts, from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Unioncard *UnioncardTransactorSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Unioncard.Contract.SafeTransferFrom(&_Unioncard.TransactOpts, from, to, id, amount, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Unioncard *UnioncardTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Unioncard *UnioncardSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _Unioncard.Contract.SetApprovalForAll(&_Unioncard.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Unioncard *UnioncardTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _Unioncard.Contract.SetApprovalForAll(&_Unioncard.TransactOpts, operator, approved)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Unioncard *UnioncardTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Unioncard *UnioncardSession) Unpause() (*types.Transaction, error) {
	return _Unioncard.Contract.Unpause(&_Unioncard.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Unioncard *UnioncardTransactorSession) Unpause() (*types.Transaction, error) {
	return _Unioncard.Contract.Unpause(&_Unioncard.TransactOpts)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Unioncard *UnioncardTransactor) UnpauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Unioncard.contract.Transact(opts, "unpauseUser", account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Unioncard *UnioncardSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.UnpauseUser(&_Unioncard.TransactOpts, account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Unioncard *UnioncardTransactorSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Unioncard.Contract.UnpauseUser(&_Unioncard.TransactOpts, account)
}

// UnioncardApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the Unioncard contract.
type UnioncardApprovalForAllIterator struct {
	Event *UnioncardApprovalForAll // Event containing the contract specifics and raw log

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
func (it *UnioncardApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardApprovalForAll)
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
		it.Event = new(UnioncardApprovalForAll)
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
func (it *UnioncardApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardApprovalForAll represents a ApprovalForAll event raised by the Unioncard contract.
type UnioncardApprovalForAll struct {
	Account  common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_Unioncard *UnioncardFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, operator []common.Address) (*UnioncardApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &UnioncardApprovalForAllIterator{contract: _Unioncard.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_Unioncard *UnioncardFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *UnioncardApprovalForAll, account []common.Address, operator []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardApprovalForAll)
				if err := _Unioncard.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_Unioncard *UnioncardFilterer) ParseApprovalForAll(log types.Log) (*UnioncardApprovalForAll, error) {
	event := new(UnioncardApprovalForAll)
	if err := _Unioncard.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Unioncard contract.
type UnioncardPausedIterator struct {
	Event *UnioncardPaused // Event containing the contract specifics and raw log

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
func (it *UnioncardPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardPaused)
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
		it.Event = new(UnioncardPaused)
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
func (it *UnioncardPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardPaused represents a Paused event raised by the Unioncard contract.
type UnioncardPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Unioncard *UnioncardFilterer) FilterPaused(opts *bind.FilterOpts) (*UnioncardPausedIterator, error) {

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &UnioncardPausedIterator{contract: _Unioncard.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Unioncard *UnioncardFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *UnioncardPaused) (event.Subscription, error) {

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardPaused)
				if err := _Unioncard.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Unioncard *UnioncardFilterer) ParsePaused(log types.Log) (*UnioncardPaused, error) {
	event := new(UnioncardPaused)
	if err := _Unioncard.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardPausedUserIterator is returned from FilterPausedUser and is used to iterate over the raw logs and unpacked data for PausedUser events raised by the Unioncard contract.
type UnioncardPausedUserIterator struct {
	Event *UnioncardPausedUser // Event containing the contract specifics and raw log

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
func (it *UnioncardPausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardPausedUser)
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
		it.Event = new(UnioncardPausedUser)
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
func (it *UnioncardPausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardPausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardPausedUser represents a PausedUser event raised by the Unioncard contract.
type UnioncardPausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPausedUser is a free log retrieval operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Unioncard *UnioncardFilterer) FilterPausedUser(opts *bind.FilterOpts) (*UnioncardPausedUserIterator, error) {

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return &UnioncardPausedUserIterator{contract: _Unioncard.contract, event: "PausedUser", logs: logs, sub: sub}, nil
}

// WatchPausedUser is a free log subscription operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Unioncard *UnioncardFilterer) WatchPausedUser(opts *bind.WatchOpts, sink chan<- *UnioncardPausedUser) (event.Subscription, error) {

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardPausedUser)
				if err := _Unioncard.contract.UnpackLog(event, "PausedUser", log); err != nil {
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
func (_Unioncard *UnioncardFilterer) ParsePausedUser(log types.Log) (*UnioncardPausedUser, error) {
	event := new(UnioncardPausedUser)
	if err := _Unioncard.contract.UnpackLog(event, "PausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardPermanentURIIterator is returned from FilterPermanentURI and is used to iterate over the raw logs and unpacked data for PermanentURI events raised by the Unioncard contract.
type UnioncardPermanentURIIterator struct {
	Event *UnioncardPermanentURI // Event containing the contract specifics and raw log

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
func (it *UnioncardPermanentURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardPermanentURI)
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
		it.Event = new(UnioncardPermanentURI)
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
func (it *UnioncardPermanentURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardPermanentURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardPermanentURI represents a PermanentURI event raised by the Unioncard contract.
type UnioncardPermanentURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterPermanentURI is a free log retrieval operation binding the contract event 0xa109ba539900bf1b633f956d63c96fc89b814c7287f7aa50a9216d0b55657207.
//
// Solidity: event PermanentURI(string _value, uint256 indexed _id)
func (_Unioncard *UnioncardFilterer) FilterPermanentURI(opts *bind.FilterOpts, _id []*big.Int) (*UnioncardPermanentURIIterator, error) {

	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "PermanentURI", _idRule)
	if err != nil {
		return nil, err
	}
	return &UnioncardPermanentURIIterator{contract: _Unioncard.contract, event: "PermanentURI", logs: logs, sub: sub}, nil
}

// WatchPermanentURI is a free log subscription operation binding the contract event 0xa109ba539900bf1b633f956d63c96fc89b814c7287f7aa50a9216d0b55657207.
//
// Solidity: event PermanentURI(string _value, uint256 indexed _id)
func (_Unioncard *UnioncardFilterer) WatchPermanentURI(opts *bind.WatchOpts, sink chan<- *UnioncardPermanentURI, _id []*big.Int) (event.Subscription, error) {

	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "PermanentURI", _idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardPermanentURI)
				if err := _Unioncard.contract.UnpackLog(event, "PermanentURI", log); err != nil {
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

// ParsePermanentURI is a log parse operation binding the contract event 0xa109ba539900bf1b633f956d63c96fc89b814c7287f7aa50a9216d0b55657207.
//
// Solidity: event PermanentURI(string _value, uint256 indexed _id)
func (_Unioncard *UnioncardFilterer) ParsePermanentURI(log types.Log) (*UnioncardPermanentURI, error) {
	event := new(UnioncardPermanentURI)
	if err := _Unioncard.contract.UnpackLog(event, "PermanentURI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the Unioncard contract.
type UnioncardTransferBatchIterator struct {
	Event *UnioncardTransferBatch // Event containing the contract specifics and raw log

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
func (it *UnioncardTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardTransferBatch)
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
		it.Event = new(UnioncardTransferBatch)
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
func (it *UnioncardTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardTransferBatch represents a TransferBatch event raised by the Unioncard contract.
type UnioncardTransferBatch struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Ids      []*big.Int
	Values   []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTransferBatch is a free log retrieval operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_Unioncard *UnioncardFilterer) FilterTransferBatch(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*UnioncardTransferBatchIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &UnioncardTransferBatchIterator{contract: _Unioncard.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_Unioncard *UnioncardFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *UnioncardTransferBatch, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardTransferBatch)
				if err := _Unioncard.contract.UnpackLog(event, "TransferBatch", log); err != nil {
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

// ParseTransferBatch is a log parse operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_Unioncard *UnioncardFilterer) ParseTransferBatch(log types.Log) (*UnioncardTransferBatch, error) {
	event := new(UnioncardTransferBatch)
	if err := _Unioncard.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardTransferSingleIterator is returned from FilterTransferSingle and is used to iterate over the raw logs and unpacked data for TransferSingle events raised by the Unioncard contract.
type UnioncardTransferSingleIterator struct {
	Event *UnioncardTransferSingle // Event containing the contract specifics and raw log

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
func (it *UnioncardTransferSingleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardTransferSingle)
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
		it.Event = new(UnioncardTransferSingle)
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
func (it *UnioncardTransferSingleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardTransferSingleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardTransferSingle represents a TransferSingle event raised by the Unioncard contract.
type UnioncardTransferSingle struct {
	Operator common.Address
	From     common.Address
	To       common.Address
	Id       *big.Int
	Value    *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTransferSingle is a free log retrieval operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_Unioncard *UnioncardFilterer) FilterTransferSingle(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*UnioncardTransferSingleIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &UnioncardTransferSingleIterator{contract: _Unioncard.contract, event: "TransferSingle", logs: logs, sub: sub}, nil
}

// WatchTransferSingle is a free log subscription operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_Unioncard *UnioncardFilterer) WatchTransferSingle(opts *bind.WatchOpts, sink chan<- *UnioncardTransferSingle, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardTransferSingle)
				if err := _Unioncard.contract.UnpackLog(event, "TransferSingle", log); err != nil {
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

// ParseTransferSingle is a log parse operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_Unioncard *UnioncardFilterer) ParseTransferSingle(log types.Log) (*UnioncardTransferSingle, error) {
	event := new(UnioncardTransferSingle)
	if err := _Unioncard.contract.UnpackLog(event, "TransferSingle", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardURIIterator is returned from FilterURI and is used to iterate over the raw logs and unpacked data for URI events raised by the Unioncard contract.
type UnioncardURIIterator struct {
	Event *UnioncardURI // Event containing the contract specifics and raw log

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
func (it *UnioncardURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardURI)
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
		it.Event = new(UnioncardURI)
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
func (it *UnioncardURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardURI represents a URI event raised by the Unioncard contract.
type UnioncardURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterURI is a free log retrieval operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_Unioncard *UnioncardFilterer) FilterURI(opts *bind.FilterOpts, id []*big.Int) (*UnioncardURIIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return &UnioncardURIIterator{contract: _Unioncard.contract, event: "URI", logs: logs, sub: sub}, nil
}

// WatchURI is a free log subscription operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_Unioncard *UnioncardFilterer) WatchURI(opts *bind.WatchOpts, sink chan<- *UnioncardURI, id []*big.Int) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardURI)
				if err := _Unioncard.contract.UnpackLog(event, "URI", log); err != nil {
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

// ParseURI is a log parse operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_Unioncard *UnioncardFilterer) ParseURI(log types.Log) (*UnioncardURI, error) {
	event := new(UnioncardURI)
	if err := _Unioncard.contract.UnpackLog(event, "URI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Unioncard contract.
type UnioncardUnpausedIterator struct {
	Event *UnioncardUnpaused // Event containing the contract specifics and raw log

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
func (it *UnioncardUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardUnpaused)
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
		it.Event = new(UnioncardUnpaused)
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
func (it *UnioncardUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardUnpaused represents a Unpaused event raised by the Unioncard contract.
type UnioncardUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Unioncard *UnioncardFilterer) FilterUnpaused(opts *bind.FilterOpts) (*UnioncardUnpausedIterator, error) {

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &UnioncardUnpausedIterator{contract: _Unioncard.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Unioncard *UnioncardFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *UnioncardUnpaused) (event.Subscription, error) {

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardUnpaused)
				if err := _Unioncard.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Unioncard *UnioncardFilterer) ParseUnpaused(log types.Log) (*UnioncardUnpaused, error) {
	event := new(UnioncardUnpaused)
	if err := _Unioncard.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// UnioncardUnpausedUserIterator is returned from FilterUnpausedUser and is used to iterate over the raw logs and unpacked data for UnpausedUser events raised by the Unioncard contract.
type UnioncardUnpausedUserIterator struct {
	Event *UnioncardUnpausedUser // Event containing the contract specifics and raw log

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
func (it *UnioncardUnpausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(UnioncardUnpausedUser)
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
		it.Event = new(UnioncardUnpausedUser)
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
func (it *UnioncardUnpausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *UnioncardUnpausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// UnioncardUnpausedUser represents a UnpausedUser event raised by the Unioncard contract.
type UnioncardUnpausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpausedUser is a free log retrieval operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Unioncard *UnioncardFilterer) FilterUnpausedUser(opts *bind.FilterOpts) (*UnioncardUnpausedUserIterator, error) {

	logs, sub, err := _Unioncard.contract.FilterLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return &UnioncardUnpausedUserIterator{contract: _Unioncard.contract, event: "UnpausedUser", logs: logs, sub: sub}, nil
}

// WatchUnpausedUser is a free log subscription operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Unioncard *UnioncardFilterer) WatchUnpausedUser(opts *bind.WatchOpts, sink chan<- *UnioncardUnpausedUser) (event.Subscription, error) {

	logs, sub, err := _Unioncard.contract.WatchLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(UnioncardUnpausedUser)
				if err := _Unioncard.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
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
func (_Unioncard *UnioncardFilterer) ParseUnpausedUser(log types.Log) (*UnioncardUnpausedUser, error) {
	event := new(UnioncardUnpausedUser)
	if err := _Unioncard.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

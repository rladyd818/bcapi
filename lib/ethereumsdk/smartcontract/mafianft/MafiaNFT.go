// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package mafianft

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

// MafianftMetaData contains all meta data concerning the Mafianft contract.
var MafianftMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"PausedUser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"_value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"name\":\"PermanentURI\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"URI\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnpausedUser\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"address_\",\"type\":\"address\"}],\"name\":\"addOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"values\",\"type\":\"uint256[]\"}],\"name\":\"burnBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"exists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"}],\"name\":\"grade\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"grade_\",\"type\":\"uint8\"}],\"name\":\"lockGrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"uri_\",\"type\":\"string\"}],\"name\":\"lockUri\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount_\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"type_\",\"type\":\"uint8\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to_\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts_\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8[]\",\"name\":\"grades_\",\"type\":\"uint8[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"pausedUser\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"address_\",\"type\":\"address\"}],\"name\":\"removeOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"unpauseUser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id_\",\"type\":\"uint256\"}],\"name\":\"uri\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MafianftABI is the input ABI used to generate the binding from.
// Deprecated: Use MafianftMetaData.ABI instead.
var MafianftABI = MafianftMetaData.ABI

// Mafianft is an auto generated Go binding around an Ethereum contract.
type Mafianft struct {
	MafianftCaller     // Read-only binding to the contract
	MafianftTransactor // Write-only binding to the contract
	MafianftFilterer   // Log filterer for contract events
}

// MafianftCaller is an auto generated read-only Go binding around an Ethereum contract.
type MafianftCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MafianftTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MafianftTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MafianftFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MafianftFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MafianftSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MafianftSession struct {
	Contract     *Mafianft         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MafianftCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MafianftCallerSession struct {
	Contract *MafianftCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// MafianftTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MafianftTransactorSession struct {
	Contract     *MafianftTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// MafianftRaw is an auto generated low-level Go binding around an Ethereum contract.
type MafianftRaw struct {
	Contract *Mafianft // Generic contract binding to access the raw methods on
}

// MafianftCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MafianftCallerRaw struct {
	Contract *MafianftCaller // Generic read-only contract binding to access the raw methods on
}

// MafianftTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MafianftTransactorRaw struct {
	Contract *MafianftTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMafianft creates a new instance of Mafianft, bound to a specific deployed contract.
func NewMafianft(address common.Address, backend bind.ContractBackend) (*Mafianft, error) {
	contract, err := bindMafianft(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Mafianft{MafianftCaller: MafianftCaller{contract: contract}, MafianftTransactor: MafianftTransactor{contract: contract}, MafianftFilterer: MafianftFilterer{contract: contract}}, nil
}

// NewMafianftCaller creates a new read-only instance of Mafianft, bound to a specific deployed contract.
func NewMafianftCaller(address common.Address, caller bind.ContractCaller) (*MafianftCaller, error) {
	contract, err := bindMafianft(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MafianftCaller{contract: contract}, nil
}

// NewMafianftTransactor creates a new write-only instance of Mafianft, bound to a specific deployed contract.
func NewMafianftTransactor(address common.Address, transactor bind.ContractTransactor) (*MafianftTransactor, error) {
	contract, err := bindMafianft(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MafianftTransactor{contract: contract}, nil
}

// NewMafianftFilterer creates a new log filterer instance of Mafianft, bound to a specific deployed contract.
func NewMafianftFilterer(address common.Address, filterer bind.ContractFilterer) (*MafianftFilterer, error) {
	contract, err := bindMafianft(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MafianftFilterer{contract: contract}, nil
}

// bindMafianft binds a generic wrapper to an already deployed contract.
func bindMafianft(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(MafianftABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Mafianft *MafianftRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Mafianft.Contract.MafianftCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Mafianft *MafianftRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mafianft.Contract.MafianftTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Mafianft *MafianftRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Mafianft.Contract.MafianftTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Mafianft *MafianftCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Mafianft.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Mafianft *MafianftTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mafianft.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Mafianft *MafianftTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Mafianft.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Mafianft *MafianftCaller) BalanceOf(opts *bind.CallOpts, account common.Address, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "balanceOf", account, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Mafianft *MafianftSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _Mafianft.Contract.BalanceOf(&_Mafianft.CallOpts, account, id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_Mafianft *MafianftCallerSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _Mafianft.Contract.BalanceOf(&_Mafianft.CallOpts, account, id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Mafianft *MafianftCaller) BalanceOfBatch(opts *bind.CallOpts, accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "balanceOfBatch", accounts, ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Mafianft *MafianftSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _Mafianft.Contract.BalanceOfBatch(&_Mafianft.CallOpts, accounts, ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[])
func (_Mafianft *MafianftCallerSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _Mafianft.Contract.BalanceOfBatch(&_Mafianft.CallOpts, accounts, ids)
}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Mafianft *MafianftCaller) Exists(opts *bind.CallOpts, id *big.Int) (bool, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "exists", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Mafianft *MafianftSession) Exists(id *big.Int) (bool, error) {
	return _Mafianft.Contract.Exists(&_Mafianft.CallOpts, id)
}

// Exists is a free data retrieval call binding the contract method 0x4f558e79.
//
// Solidity: function exists(uint256 id) view returns(bool)
func (_Mafianft *MafianftCallerSession) Exists(id *big.Int) (bool, error) {
	return _Mafianft.Contract.Exists(&_Mafianft.CallOpts, id)
}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Mafianft *MafianftCaller) Grade(opts *bind.CallOpts, id_ *big.Int) (uint8, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "grade", id_)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Mafianft *MafianftSession) Grade(id_ *big.Int) (uint8, error) {
	return _Mafianft.Contract.Grade(&_Mafianft.CallOpts, id_)
}

// Grade is a free data retrieval call binding the contract method 0x11ae1579.
//
// Solidity: function grade(uint256 id_) view returns(uint8)
func (_Mafianft *MafianftCallerSession) Grade(id_ *big.Int) (uint8, error) {
	return _Mafianft.Contract.Grade(&_Mafianft.CallOpts, id_)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Mafianft *MafianftCaller) IsApprovedForAll(opts *bind.CallOpts, account common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "isApprovedForAll", account, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Mafianft *MafianftSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _Mafianft.Contract.IsApprovedForAll(&_Mafianft.CallOpts, account, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address account, address operator) view returns(bool)
func (_Mafianft *MafianftCallerSession) IsApprovedForAll(account common.Address, operator common.Address) (bool, error) {
	return _Mafianft.Contract.IsApprovedForAll(&_Mafianft.CallOpts, account, operator)
}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Mafianft *MafianftCaller) LastId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "lastId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Mafianft *MafianftSession) LastId() (*big.Int, error) {
	return _Mafianft.Contract.LastId(&_Mafianft.CallOpts)
}

// LastId is a free data retrieval call binding the contract method 0xc1292cc3.
//
// Solidity: function lastId() view returns(uint256)
func (_Mafianft *MafianftCallerSession) LastId() (*big.Int, error) {
	return _Mafianft.Contract.LastId(&_Mafianft.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Mafianft *MafianftCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Mafianft *MafianftSession) Name() (string, error) {
	return _Mafianft.Contract.Name(&_Mafianft.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_Mafianft *MafianftCallerSession) Name() (string, error) {
	return _Mafianft.Contract.Name(&_Mafianft.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Mafianft *MafianftCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Mafianft *MafianftSession) Paused() (bool, error) {
	return _Mafianft.Contract.Paused(&_Mafianft.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Mafianft *MafianftCallerSession) Paused() (bool, error) {
	return _Mafianft.Contract.Paused(&_Mafianft.CallOpts)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Mafianft *MafianftCaller) PausedUser(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "pausedUser", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Mafianft *MafianftSession) PausedUser(account common.Address) (bool, error) {
	return _Mafianft.Contract.PausedUser(&_Mafianft.CallOpts, account)
}

// PausedUser is a free data retrieval call binding the contract method 0xe06d86c0.
//
// Solidity: function pausedUser(address account) view returns(bool)
func (_Mafianft *MafianftCallerSession) PausedUser(account common.Address) (bool, error) {
	return _Mafianft.Contract.PausedUser(&_Mafianft.CallOpts, account)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Mafianft *MafianftCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Mafianft *MafianftSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Mafianft.Contract.SupportsInterface(&_Mafianft.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Mafianft *MafianftCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Mafianft.Contract.SupportsInterface(&_Mafianft.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Mafianft *MafianftCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Mafianft *MafianftSession) Symbol() (string, error) {
	return _Mafianft.Contract.Symbol(&_Mafianft.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_Mafianft *MafianftCallerSession) Symbol() (string, error) {
	return _Mafianft.Contract.Symbol(&_Mafianft.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Mafianft *MafianftCaller) TotalSupply(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "totalSupply", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Mafianft *MafianftSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _Mafianft.Contract.TotalSupply(&_Mafianft.CallOpts, id)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_Mafianft *MafianftCallerSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _Mafianft.Contract.TotalSupply(&_Mafianft.CallOpts, id)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Mafianft *MafianftCaller) Uri(opts *bind.CallOpts, id_ *big.Int) (string, error) {
	var out []interface{}
	err := _Mafianft.contract.Call(opts, &out, "uri", id_)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Mafianft *MafianftSession) Uri(id_ *big.Int) (string, error) {
	return _Mafianft.Contract.Uri(&_Mafianft.CallOpts, id_)
}

// Uri is a free data retrieval call binding the contract method 0x0e89341c.
//
// Solidity: function uri(uint256 id_) view returns(string)
func (_Mafianft *MafianftCallerSession) Uri(id_ *big.Int) (string, error) {
	return _Mafianft.Contract.Uri(&_Mafianft.CallOpts, id_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Mafianft *MafianftTransactor) AddOwner(opts *bind.TransactOpts, address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "addOwner", address_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Mafianft *MafianftSession) AddOwner(address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.AddOwner(&_Mafianft.TransactOpts, address_)
}

// AddOwner is a paid mutator transaction binding the contract method 0x7065cb48.
//
// Solidity: function addOwner(address address_) returns()
func (_Mafianft *MafianftTransactorSession) AddOwner(address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.AddOwner(&_Mafianft.TransactOpts, address_)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Mafianft *MafianftTransactor) Burn(opts *bind.TransactOpts, account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "burn", account, id, value)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Mafianft *MafianftSession) Burn(account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Mafianft.Contract.Burn(&_Mafianft.TransactOpts, account, id, value)
}

// Burn is a paid mutator transaction binding the contract method 0xf5298aca.
//
// Solidity: function burn(address account, uint256 id, uint256 value) returns()
func (_Mafianft *MafianftTransactorSession) Burn(account common.Address, id *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Mafianft.Contract.Burn(&_Mafianft.TransactOpts, account, id, value)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Mafianft *MafianftTransactor) BurnBatch(opts *bind.TransactOpts, account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "burnBatch", account, ids, values)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Mafianft *MafianftSession) BurnBatch(account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Mafianft.Contract.BurnBatch(&_Mafianft.TransactOpts, account, ids, values)
}

// BurnBatch is a paid mutator transaction binding the contract method 0x6b20c454.
//
// Solidity: function burnBatch(address account, uint256[] ids, uint256[] values) returns()
func (_Mafianft *MafianftTransactorSession) BurnBatch(account common.Address, ids []*big.Int, values []*big.Int) (*types.Transaction, error) {
	return _Mafianft.Contract.BurnBatch(&_Mafianft.TransactOpts, account, ids, values)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Mafianft *MafianftTransactor) LockGrade(opts *bind.TransactOpts, id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "lockGrade", id_, grade_)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Mafianft *MafianftSession) LockGrade(id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.LockGrade(&_Mafianft.TransactOpts, id_, grade_)
}

// LockGrade is a paid mutator transaction binding the contract method 0xe811cc2d.
//
// Solidity: function lockGrade(uint256 id_, uint8 grade_) returns()
func (_Mafianft *MafianftTransactorSession) LockGrade(id_ *big.Int, grade_ uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.LockGrade(&_Mafianft.TransactOpts, id_, grade_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Mafianft *MafianftTransactor) LockUri(opts *bind.TransactOpts, id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "lockUri", id_, uri_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Mafianft *MafianftSession) LockUri(id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Mafianft.Contract.LockUri(&_Mafianft.TransactOpts, id_, uri_)
}

// LockUri is a paid mutator transaction binding the contract method 0x8b507ae7.
//
// Solidity: function lockUri(uint256 id_, string uri_) returns()
func (_Mafianft *MafianftTransactorSession) LockUri(id_ *big.Int, uri_ string) (*types.Transaction, error) {
	return _Mafianft.Contract.LockUri(&_Mafianft.TransactOpts, id_, uri_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Mafianft *MafianftTransactor) Mint(opts *bind.TransactOpts, to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "mint", to_, amount_, type_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Mafianft *MafianftSession) Mint(to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.Mint(&_Mafianft.TransactOpts, to_, amount_, type_)
}

// Mint is a paid mutator transaction binding the contract method 0x6112e8ac.
//
// Solidity: function mint(address to_, uint256 amount_, uint8 type_) returns(uint256)
func (_Mafianft *MafianftTransactorSession) Mint(to_ common.Address, amount_ *big.Int, type_ uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.Mint(&_Mafianft.TransactOpts, to_, amount_, type_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Mafianft *MafianftTransactor) MintBatch(opts *bind.TransactOpts, to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "mintBatch", to_, amounts_, grades_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Mafianft *MafianftSession) MintBatch(to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.MintBatch(&_Mafianft.TransactOpts, to_, amounts_, grades_)
}

// MintBatch is a paid mutator transaction binding the contract method 0x03052173.
//
// Solidity: function mintBatch(address to_, uint256[] amounts_, uint8[] grades_) returns()
func (_Mafianft *MafianftTransactorSession) MintBatch(to_ common.Address, amounts_ []*big.Int, grades_ []uint8) (*types.Transaction, error) {
	return _Mafianft.Contract.MintBatch(&_Mafianft.TransactOpts, to_, amounts_, grades_)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Mafianft *MafianftTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Mafianft *MafianftSession) Pause() (*types.Transaction, error) {
	return _Mafianft.Contract.Pause(&_Mafianft.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Mafianft *MafianftTransactorSession) Pause() (*types.Transaction, error) {
	return _Mafianft.Contract.Pause(&_Mafianft.TransactOpts)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Mafianft *MafianftTransactor) PauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "pauseUser", account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Mafianft *MafianftSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.PauseUser(&_Mafianft.TransactOpts, account)
}

// PauseUser is a paid mutator transaction binding the contract method 0xbfcb9079.
//
// Solidity: function pauseUser(address account) returns()
func (_Mafianft *MafianftTransactorSession) PauseUser(account common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.PauseUser(&_Mafianft.TransactOpts, account)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Mafianft *MafianftTransactor) RemoveOwner(opts *bind.TransactOpts, address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "removeOwner", address_)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Mafianft *MafianftSession) RemoveOwner(address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.RemoveOwner(&_Mafianft.TransactOpts, address_)
}

// RemoveOwner is a paid mutator transaction binding the contract method 0x173825d9.
//
// Solidity: function removeOwner(address address_) returns()
func (_Mafianft *MafianftTransactorSession) RemoveOwner(address_ common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.RemoveOwner(&_Mafianft.TransactOpts, address_)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Mafianft *MafianftTransactor) SafeBatchTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "safeBatchTransferFrom", from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Mafianft *MafianftSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.Contract.SafeBatchTransferFrom(&_Mafianft.TransactOpts, from, to, ids, amounts, data)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0x2eb2c2d6.
//
// Solidity: function safeBatchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts, bytes data) returns()
func (_Mafianft *MafianftTransactorSession) SafeBatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.Contract.SafeBatchTransferFrom(&_Mafianft.TransactOpts, from, to, ids, amounts, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Mafianft *MafianftTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "safeTransferFrom", from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Mafianft *MafianftSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.Contract.SafeTransferFrom(&_Mafianft.TransactOpts, from, to, id, amount, data)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0xf242432a.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 id, uint256 amount, bytes data) returns()
func (_Mafianft *MafianftTransactorSession) SafeTransferFrom(from common.Address, to common.Address, id *big.Int, amount *big.Int, data []byte) (*types.Transaction, error) {
	return _Mafianft.Contract.SafeTransferFrom(&_Mafianft.TransactOpts, from, to, id, amount, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Mafianft *MafianftTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Mafianft *MafianftSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _Mafianft.Contract.SetApprovalForAll(&_Mafianft.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_Mafianft *MafianftTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _Mafianft.Contract.SetApprovalForAll(&_Mafianft.TransactOpts, operator, approved)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Mafianft *MafianftTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Mafianft *MafianftSession) Unpause() (*types.Transaction, error) {
	return _Mafianft.Contract.Unpause(&_Mafianft.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Mafianft *MafianftTransactorSession) Unpause() (*types.Transaction, error) {
	return _Mafianft.Contract.Unpause(&_Mafianft.TransactOpts)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Mafianft *MafianftTransactor) UnpauseUser(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _Mafianft.contract.Transact(opts, "unpauseUser", account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Mafianft *MafianftSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.UnpauseUser(&_Mafianft.TransactOpts, account)
}

// UnpauseUser is a paid mutator transaction binding the contract method 0x8622878d.
//
// Solidity: function unpauseUser(address account) returns()
func (_Mafianft *MafianftTransactorSession) UnpauseUser(account common.Address) (*types.Transaction, error) {
	return _Mafianft.Contract.UnpauseUser(&_Mafianft.TransactOpts, account)
}

// MafianftApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the Mafianft contract.
type MafianftApprovalForAllIterator struct {
	Event *MafianftApprovalForAll // Event containing the contract specifics and raw log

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
func (it *MafianftApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftApprovalForAll)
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
		it.Event = new(MafianftApprovalForAll)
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
func (it *MafianftApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftApprovalForAll represents a ApprovalForAll event raised by the Mafianft contract.
type MafianftApprovalForAll struct {
	Account  common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_Mafianft *MafianftFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, operator []common.Address) (*MafianftApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &MafianftApprovalForAllIterator{contract: _Mafianft.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed operator, bool approved)
func (_Mafianft *MafianftFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *MafianftApprovalForAll, account []common.Address, operator []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "ApprovalForAll", accountRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftApprovalForAll)
				if err := _Mafianft.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseApprovalForAll(log types.Log) (*MafianftApprovalForAll, error) {
	event := new(MafianftApprovalForAll)
	if err := _Mafianft.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Mafianft contract.
type MafianftPausedIterator struct {
	Event *MafianftPaused // Event containing the contract specifics and raw log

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
func (it *MafianftPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftPaused)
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
		it.Event = new(MafianftPaused)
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
func (it *MafianftPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftPaused represents a Paused event raised by the Mafianft contract.
type MafianftPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Mafianft *MafianftFilterer) FilterPaused(opts *bind.FilterOpts) (*MafianftPausedIterator, error) {

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &MafianftPausedIterator{contract: _Mafianft.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Mafianft *MafianftFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *MafianftPaused) (event.Subscription, error) {

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftPaused)
				if err := _Mafianft.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParsePaused(log types.Log) (*MafianftPaused, error) {
	event := new(MafianftPaused)
	if err := _Mafianft.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftPausedUserIterator is returned from FilterPausedUser and is used to iterate over the raw logs and unpacked data for PausedUser events raised by the Mafianft contract.
type MafianftPausedUserIterator struct {
	Event *MafianftPausedUser // Event containing the contract specifics and raw log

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
func (it *MafianftPausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftPausedUser)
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
		it.Event = new(MafianftPausedUser)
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
func (it *MafianftPausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftPausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftPausedUser represents a PausedUser event raised by the Mafianft contract.
type MafianftPausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPausedUser is a free log retrieval operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Mafianft *MafianftFilterer) FilterPausedUser(opts *bind.FilterOpts) (*MafianftPausedUserIterator, error) {

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return &MafianftPausedUserIterator{contract: _Mafianft.contract, event: "PausedUser", logs: logs, sub: sub}, nil
}

// WatchPausedUser is a free log subscription operation binding the contract event 0x0a1f38aaeaf01b33796793e0bd855d6e98b3d7839e9fa7688c306f045fe5ea74.
//
// Solidity: event PausedUser(address sender, address account)
func (_Mafianft *MafianftFilterer) WatchPausedUser(opts *bind.WatchOpts, sink chan<- *MafianftPausedUser) (event.Subscription, error) {

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "PausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftPausedUser)
				if err := _Mafianft.contract.UnpackLog(event, "PausedUser", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParsePausedUser(log types.Log) (*MafianftPausedUser, error) {
	event := new(MafianftPausedUser)
	if err := _Mafianft.contract.UnpackLog(event, "PausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftPermanentURIIterator is returned from FilterPermanentURI and is used to iterate over the raw logs and unpacked data for PermanentURI events raised by the Mafianft contract.
type MafianftPermanentURIIterator struct {
	Event *MafianftPermanentURI // Event containing the contract specifics and raw log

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
func (it *MafianftPermanentURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftPermanentURI)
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
		it.Event = new(MafianftPermanentURI)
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
func (it *MafianftPermanentURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftPermanentURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftPermanentURI represents a PermanentURI event raised by the Mafianft contract.
type MafianftPermanentURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterPermanentURI is a free log retrieval operation binding the contract event 0xa109ba539900bf1b633f956d63c96fc89b814c7287f7aa50a9216d0b55657207.
//
// Solidity: event PermanentURI(string _value, uint256 indexed _id)
func (_Mafianft *MafianftFilterer) FilterPermanentURI(opts *bind.FilterOpts, _id []*big.Int) (*MafianftPermanentURIIterator, error) {

	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "PermanentURI", _idRule)
	if err != nil {
		return nil, err
	}
	return &MafianftPermanentURIIterator{contract: _Mafianft.contract, event: "PermanentURI", logs: logs, sub: sub}, nil
}

// WatchPermanentURI is a free log subscription operation binding the contract event 0xa109ba539900bf1b633f956d63c96fc89b814c7287f7aa50a9216d0b55657207.
//
// Solidity: event PermanentURI(string _value, uint256 indexed _id)
func (_Mafianft *MafianftFilterer) WatchPermanentURI(opts *bind.WatchOpts, sink chan<- *MafianftPermanentURI, _id []*big.Int) (event.Subscription, error) {

	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "PermanentURI", _idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftPermanentURI)
				if err := _Mafianft.contract.UnpackLog(event, "PermanentURI", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParsePermanentURI(log types.Log) (*MafianftPermanentURI, error) {
	event := new(MafianftPermanentURI)
	if err := _Mafianft.contract.UnpackLog(event, "PermanentURI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the Mafianft contract.
type MafianftTransferBatchIterator struct {
	Event *MafianftTransferBatch // Event containing the contract specifics and raw log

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
func (it *MafianftTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftTransferBatch)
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
		it.Event = new(MafianftTransferBatch)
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
func (it *MafianftTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftTransferBatch represents a TransferBatch event raised by the Mafianft contract.
type MafianftTransferBatch struct {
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
func (_Mafianft *MafianftFilterer) FilterTransferBatch(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*MafianftTransferBatchIterator, error) {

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

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MafianftTransferBatchIterator{contract: _Mafianft.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed operator, address indexed from, address indexed to, uint256[] ids, uint256[] values)
func (_Mafianft *MafianftFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *MafianftTransferBatch, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "TransferBatch", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftTransferBatch)
				if err := _Mafianft.contract.UnpackLog(event, "TransferBatch", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseTransferBatch(log types.Log) (*MafianftTransferBatch, error) {
	event := new(MafianftTransferBatch)
	if err := _Mafianft.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftTransferSingleIterator is returned from FilterTransferSingle and is used to iterate over the raw logs and unpacked data for TransferSingle events raised by the Mafianft contract.
type MafianftTransferSingleIterator struct {
	Event *MafianftTransferSingle // Event containing the contract specifics and raw log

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
func (it *MafianftTransferSingleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftTransferSingle)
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
		it.Event = new(MafianftTransferSingle)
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
func (it *MafianftTransferSingleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftTransferSingleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftTransferSingle represents a TransferSingle event raised by the Mafianft contract.
type MafianftTransferSingle struct {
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
func (_Mafianft *MafianftFilterer) FilterTransferSingle(opts *bind.FilterOpts, operator []common.Address, from []common.Address, to []common.Address) (*MafianftTransferSingleIterator, error) {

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

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MafianftTransferSingleIterator{contract: _Mafianft.contract, event: "TransferSingle", logs: logs, sub: sub}, nil
}

// WatchTransferSingle is a free log subscription operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed operator, address indexed from, address indexed to, uint256 id, uint256 value)
func (_Mafianft *MafianftFilterer) WatchTransferSingle(opts *bind.WatchOpts, sink chan<- *MafianftTransferSingle, operator []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "TransferSingle", operatorRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftTransferSingle)
				if err := _Mafianft.contract.UnpackLog(event, "TransferSingle", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseTransferSingle(log types.Log) (*MafianftTransferSingle, error) {
	event := new(MafianftTransferSingle)
	if err := _Mafianft.contract.UnpackLog(event, "TransferSingle", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftURIIterator is returned from FilterURI and is used to iterate over the raw logs and unpacked data for URI events raised by the Mafianft contract.
type MafianftURIIterator struct {
	Event *MafianftURI // Event containing the contract specifics and raw log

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
func (it *MafianftURIIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftURI)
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
		it.Event = new(MafianftURI)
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
func (it *MafianftURIIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftURIIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftURI represents a URI event raised by the Mafianft contract.
type MafianftURI struct {
	Value string
	Id    *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterURI is a free log retrieval operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_Mafianft *MafianftFilterer) FilterURI(opts *bind.FilterOpts, id []*big.Int) (*MafianftURIIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return &MafianftURIIterator{contract: _Mafianft.contract, event: "URI", logs: logs, sub: sub}, nil
}

// WatchURI is a free log subscription operation binding the contract event 0x6bb7ff708619ba0610cba295a58592e0451dee2622938c8755667688daf3529b.
//
// Solidity: event URI(string value, uint256 indexed id)
func (_Mafianft *MafianftFilterer) WatchURI(opts *bind.WatchOpts, sink chan<- *MafianftURI, id []*big.Int) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "URI", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftURI)
				if err := _Mafianft.contract.UnpackLog(event, "URI", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseURI(log types.Log) (*MafianftURI, error) {
	event := new(MafianftURI)
	if err := _Mafianft.contract.UnpackLog(event, "URI", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Mafianft contract.
type MafianftUnpausedIterator struct {
	Event *MafianftUnpaused // Event containing the contract specifics and raw log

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
func (it *MafianftUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftUnpaused)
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
		it.Event = new(MafianftUnpaused)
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
func (it *MafianftUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftUnpaused represents a Unpaused event raised by the Mafianft contract.
type MafianftUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Mafianft *MafianftFilterer) FilterUnpaused(opts *bind.FilterOpts) (*MafianftUnpausedIterator, error) {

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &MafianftUnpausedIterator{contract: _Mafianft.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Mafianft *MafianftFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *MafianftUnpaused) (event.Subscription, error) {

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftUnpaused)
				if err := _Mafianft.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseUnpaused(log types.Log) (*MafianftUnpaused, error) {
	event := new(MafianftUnpaused)
	if err := _Mafianft.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MafianftUnpausedUserIterator is returned from FilterUnpausedUser and is used to iterate over the raw logs and unpacked data for UnpausedUser events raised by the Mafianft contract.
type MafianftUnpausedUserIterator struct {
	Event *MafianftUnpausedUser // Event containing the contract specifics and raw log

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
func (it *MafianftUnpausedUserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MafianftUnpausedUser)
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
		it.Event = new(MafianftUnpausedUser)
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
func (it *MafianftUnpausedUserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MafianftUnpausedUserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MafianftUnpausedUser represents a UnpausedUser event raised by the Mafianft contract.
type MafianftUnpausedUser struct {
	Sender  common.Address
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpausedUser is a free log retrieval operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Mafianft *MafianftFilterer) FilterUnpausedUser(opts *bind.FilterOpts) (*MafianftUnpausedUserIterator, error) {

	logs, sub, err := _Mafianft.contract.FilterLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return &MafianftUnpausedUserIterator{contract: _Mafianft.contract, event: "UnpausedUser", logs: logs, sub: sub}, nil
}

// WatchUnpausedUser is a free log subscription operation binding the contract event 0xa3432749976453ca38a4e312fd1199ce89f10593653ef62ddd4e91329559c044.
//
// Solidity: event UnpausedUser(address sender, address account)
func (_Mafianft *MafianftFilterer) WatchUnpausedUser(opts *bind.WatchOpts, sink chan<- *MafianftUnpausedUser) (event.Subscription, error) {

	logs, sub, err := _Mafianft.contract.WatchLogs(opts, "UnpausedUser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MafianftUnpausedUser)
				if err := _Mafianft.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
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
func (_Mafianft *MafianftFilterer) ParseUnpausedUser(log types.Log) (*MafianftUnpausedUser, error) {
	event := new(MafianftUnpausedUser)
	if err := _Mafianft.contract.UnpackLog(event, "UnpausedUser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

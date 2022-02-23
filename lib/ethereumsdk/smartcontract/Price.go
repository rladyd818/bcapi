// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Price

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

// PriceMetaData contains all meta data concerning the Price contract.
var PriceMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"getPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newPrice\",\"type\":\"uint256\"}],\"name\":\"setPrice\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
	Bin: "0x6080604052606460005534801561001557600080fd5b50610150806100256000396000f3fe6080604052600436106100295760003560e01c806391b7f5ed1461002e57806398d5fdca1461004a575b600080fd5b610048600480360381019061004391906100c3565b610075565b005b34801561005657600080fd5b5061005f61007f565b60405161006c91906100ff565b60405180910390f35b8060008190555050565b60008054905090565b600080fd5b6000819050919050565b6100a08161008d565b81146100ab57600080fd5b50565b6000813590506100bd81610097565b92915050565b6000602082840312156100d9576100d8610088565b5b60006100e7848285016100ae565b91505092915050565b6100f98161008d565b82525050565b600060208201905061011460008301846100f0565b9291505056fea2646970667358221220fa55ce72656e60d09ff5914e8af41e31487db1ac292c5a80e207df3574f001de64736f6c634300080b0033",
}

// PriceABI is the input ABI used to generate the binding from.
// Deprecated: Use PriceMetaData.ABI instead.
var PriceABI = PriceMetaData.ABI

// PriceBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use PriceMetaData.Bin instead.
var PriceBin = PriceMetaData.Bin

// DeployPrice deploys a new Ethereum contract, binding an instance of Price to it.
func DeployPrice(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Price, error) {
	parsed, err := PriceMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(PriceBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Price{PriceCaller: PriceCaller{contract: contract}, PriceTransactor: PriceTransactor{contract: contract}, PriceFilterer: PriceFilterer{contract: contract}}, nil
}

// Price is an auto generated Go binding around an Ethereum contract.
type Price struct {
	PriceCaller     // Read-only binding to the contract
	PriceTransactor // Write-only binding to the contract
	PriceFilterer   // Log filterer for contract events
}

// PriceCaller is an auto generated read-only Go binding around an Ethereum contract.
type PriceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PriceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PriceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PriceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PriceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PriceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PriceSession struct {
	Contract     *Price            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PriceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PriceCallerSession struct {
	Contract *PriceCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PriceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PriceTransactorSession struct {
	Contract     *PriceTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PriceRaw is an auto generated low-level Go binding around an Ethereum contract.
type PriceRaw struct {
	Contract *Price // Generic contract binding to access the raw methods on
}

// PriceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PriceCallerRaw struct {
	Contract *PriceCaller // Generic read-only contract binding to access the raw methods on
}

// PriceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PriceTransactorRaw struct {
	Contract *PriceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPrice creates a new instance of Price, bound to a specific deployed contract.
func NewPrice(address common.Address, backend bind.ContractBackend) (*Price, error) {
	contract, err := bindPrice(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Price{PriceCaller: PriceCaller{contract: contract}, PriceTransactor: PriceTransactor{contract: contract}, PriceFilterer: PriceFilterer{contract: contract}}, nil
}

// NewPriceCaller creates a new read-only instance of Price, bound to a specific deployed contract.
func NewPriceCaller(address common.Address, caller bind.ContractCaller) (*PriceCaller, error) {
	contract, err := bindPrice(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PriceCaller{contract: contract}, nil
}

// NewPriceTransactor creates a new write-only instance of Price, bound to a specific deployed contract.
func NewPriceTransactor(address common.Address, transactor bind.ContractTransactor) (*PriceTransactor, error) {
	contract, err := bindPrice(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PriceTransactor{contract: contract}, nil
}

// NewPriceFilterer creates a new log filterer instance of Price, bound to a specific deployed contract.
func NewPriceFilterer(address common.Address, filterer bind.ContractFilterer) (*PriceFilterer, error) {
	contract, err := bindPrice(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PriceFilterer{contract: contract}, nil
}

// bindPrice binds a generic wrapper to an already deployed contract.
func bindPrice(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(PriceABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Price *PriceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Price.Contract.PriceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Price *PriceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Price.Contract.PriceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Price *PriceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Price.Contract.PriceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Price *PriceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Price.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Price *PriceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Price.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Price *PriceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Price.Contract.contract.Transact(opts, method, params...)
}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256)
func (_Price *PriceCaller) GetPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Price.contract.Call(opts, &out, "getPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256)
func (_Price *PriceSession) GetPrice() (*big.Int, error) {
	return _Price.Contract.GetPrice(&_Price.CallOpts)
}

// GetPrice is a free data retrieval call binding the contract method 0x98d5fdca.
//
// Solidity: function getPrice() view returns(uint256)
func (_Price *PriceCallerSession) GetPrice() (*big.Int, error) {
	return _Price.Contract.GetPrice(&_Price.CallOpts)
}

// SetPrice is a paid mutator transaction binding the contract method 0x91b7f5ed.
//
// Solidity: function setPrice(uint256 newPrice) payable returns()
func (_Price *PriceTransactor) SetPrice(opts *bind.TransactOpts, newPrice *big.Int) (*types.Transaction, error) {
	return _Price.contract.Transact(opts, "setPrice", newPrice)
}

// SetPrice is a paid mutator transaction binding the contract method 0x91b7f5ed.
//
// Solidity: function setPrice(uint256 newPrice) payable returns()
func (_Price *PriceSession) SetPrice(newPrice *big.Int) (*types.Transaction, error) {
	return _Price.Contract.SetPrice(&_Price.TransactOpts, newPrice)
}

// SetPrice is a paid mutator transaction binding the contract method 0x91b7f5ed.
//
// Solidity: function setPrice(uint256 newPrice) payable returns()
func (_Price *PriceTransactorSession) SetPrice(newPrice *big.Int) (*types.Transaction, error) {
	return _Price.Contract.SetPrice(&_Price.TransactOpts, newPrice)
}

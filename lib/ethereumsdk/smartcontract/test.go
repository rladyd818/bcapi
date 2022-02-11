// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package smartcontract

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

// TestMetaData contains all meta data concerning the Test contract.
var TestMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"echidna_test_pass\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"echidna_test_sender\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"setFail\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sender\",\"type\":\"address\"}],\"name\":\"setSender\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405260016000806101000a81548160ff0219169083151502179055504260015560405180606001604052806201000073ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020016202000073ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200172a329c0648769a73afac7f9381e08fb43dbea7073ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681525060029060036100ea92919061013e565b5033600560006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555034801561013857600080fd5b506101d8565b82600381019282156101aa579160200282015b828111156101a95782518260006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555091602001919060010190610151565b5b5090506101b791906101bb565b5090565b5b808211156101d45760008160009055506001016101bc565b5090565b610445806101e76000396000f3fe608060405234801561001057600080fd5b506004361061004c5760003560e01c80633c24328d146100515780634aeb4daa1461005b578063977e9a6814610079578063ced32b0c14610097575b600080fd5b6100596100b3565b005b6100636100f2565b604051610070919061025d565b60405180910390f35b610081610108565b60405161008e919061025d565b60405180910390f35b6100b160048036038101906100ac91906102db565b6101c6565b005b600062093a809050806001546100c99190610341565b4210156100d557600080fd5b60008060006101000a81548160ff02191690831515021790555050565b60008060009054906101000a900460ff16905090565b6000805b60038110156101bd576002816003811061012957610128610397565b5b0160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1614156101aa5760019150506101c3565b80806101b5906103c6565b91505061010c565b50600090505b90565b3373ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16146101fe57600080fd5b33600560006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555050565b60008115159050919050565b61025781610242565b82525050565b6000602082019050610272600083018461024e565b92915050565b600080fd5b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b60006102a88261027d565b9050919050565b6102b88161029d565b81146102c357600080fd5b50565b6000813590506102d5816102af565b92915050565b6000602082840312156102f1576102f0610278565b5b60006102ff848285016102c6565b91505092915050565b6000819050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b600061034c82610308565b915061035783610308565b9250827fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff0382111561038c5761038b610312565b5b828201905092915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052603260045260246000fd5b60006103d182610308565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff82141561040457610403610312565b5b60018201905091905056fea2646970667358221220c45db1234e4bf5e95aad4a41a685e5efa5a18a49bd8b9522017b8d8b83e9469564736f6c634300080b0033",
}

// TestABI is the input ABI used to generate the binding from.
// Deprecated: Use TestMetaData.ABI instead.
var TestABI = TestMetaData.ABI

// TestBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use TestMetaData.Bin instead.
var TestBin = TestMetaData.Bin

// DeployTest deploys a new Ethereum contract, binding an instance of Test to it.
func DeployTest(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Test, error) {
	parsed, err := TestMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(TestBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Test{TestCaller: TestCaller{contract: contract}, TestTransactor: TestTransactor{contract: contract}, TestFilterer: TestFilterer{contract: contract}}, nil
}

// Test is an auto generated Go binding around an Ethereum contract.
type Test struct {
	TestCaller     // Read-only binding to the contract
	TestTransactor // Write-only binding to the contract
	TestFilterer   // Log filterer for contract events
}

// TestCaller is an auto generated read-only Go binding around an Ethereum contract.
type TestCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TestTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TestFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TestSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TestSession struct {
	Contract     *Test             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TestCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TestCallerSession struct {
	Contract *TestCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// TestTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TestTransactorSession struct {
	Contract     *TestTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TestRaw is an auto generated low-level Go binding around an Ethereum contract.
type TestRaw struct {
	Contract *Test // Generic contract binding to access the raw methods on
}

// TestCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TestCallerRaw struct {
	Contract *TestCaller // Generic read-only contract binding to access the raw methods on
}

// TestTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TestTransactorRaw struct {
	Contract *TestTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTest creates a new instance of Test, bound to a specific deployed contract.
func NewTest(address common.Address, backend bind.ContractBackend) (*Test, error) {
	contract, err := bindTest(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Test{TestCaller: TestCaller{contract: contract}, TestTransactor: TestTransactor{contract: contract}, TestFilterer: TestFilterer{contract: contract}}, nil
}

// NewTestCaller creates a new read-only instance of Test, bound to a specific deployed contract.
func NewTestCaller(address common.Address, caller bind.ContractCaller) (*TestCaller, error) {
	contract, err := bindTest(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TestCaller{contract: contract}, nil
}

// NewTestTransactor creates a new write-only instance of Test, bound to a specific deployed contract.
func NewTestTransactor(address common.Address, transactor bind.ContractTransactor) (*TestTransactor, error) {
	contract, err := bindTest(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TestTransactor{contract: contract}, nil
}

// NewTestFilterer creates a new log filterer instance of Test, bound to a specific deployed contract.
func NewTestFilterer(address common.Address, filterer bind.ContractFilterer) (*TestFilterer, error) {
	contract, err := bindTest(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TestFilterer{contract: contract}, nil
}

// bindTest binds a generic wrapper to an already deployed contract.
func bindTest(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := abi.JSON(strings.NewReader(TestABI))
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Test *TestRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Test.Contract.TestCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Test *TestRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Test.Contract.TestTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Test *TestRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Test.Contract.TestTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Test *TestCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Test.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Test *TestTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Test.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Test *TestTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Test.Contract.contract.Transact(opts, method, params...)
}

// EchidnaTestPass is a free data retrieval call binding the contract method 0x4aeb4daa.
//
// Solidity: function echidna_test_pass() view returns(bool)
func (_Test *TestCaller) EchidnaTestPass(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Test.contract.Call(opts, &out, "echidna_test_pass")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// EchidnaTestPass is a free data retrieval call binding the contract method 0x4aeb4daa.
//
// Solidity: function echidna_test_pass() view returns(bool)
func (_Test *TestSession) EchidnaTestPass() (bool, error) {
	return _Test.Contract.EchidnaTestPass(&_Test.CallOpts)
}

// EchidnaTestPass is a free data retrieval call binding the contract method 0x4aeb4daa.
//
// Solidity: function echidna_test_pass() view returns(bool)
func (_Test *TestCallerSession) EchidnaTestPass() (bool, error) {
	return _Test.Contract.EchidnaTestPass(&_Test.CallOpts)
}

// EchidnaTestSender is a free data retrieval call binding the contract method 0x977e9a68.
//
// Solidity: function echidna_test_sender() view returns(bool)
func (_Test *TestCaller) EchidnaTestSender(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Test.contract.Call(opts, &out, "echidna_test_sender")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// EchidnaTestSender is a free data retrieval call binding the contract method 0x977e9a68.
//
// Solidity: function echidna_test_sender() view returns(bool)
func (_Test *TestSession) EchidnaTestSender() (bool, error) {
	return _Test.Contract.EchidnaTestSender(&_Test.CallOpts)
}

// EchidnaTestSender is a free data retrieval call binding the contract method 0x977e9a68.
//
// Solidity: function echidna_test_sender() view returns(bool)
func (_Test *TestCallerSession) EchidnaTestSender() (bool, error) {
	return _Test.Contract.EchidnaTestSender(&_Test.CallOpts)
}

// SetFail is a paid mutator transaction binding the contract method 0x3c24328d.
//
// Solidity: function setFail() returns()
func (_Test *TestTransactor) SetFail(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Test.contract.Transact(opts, "setFail")
}

// SetFail is a paid mutator transaction binding the contract method 0x3c24328d.
//
// Solidity: function setFail() returns()
func (_Test *TestSession) SetFail() (*types.Transaction, error) {
	return _Test.Contract.SetFail(&_Test.TransactOpts)
}

// SetFail is a paid mutator transaction binding the contract method 0x3c24328d.
//
// Solidity: function setFail() returns()
func (_Test *TestTransactorSession) SetFail() (*types.Transaction, error) {
	return _Test.Contract.SetFail(&_Test.TransactOpts)
}

// SetSender is a paid mutator transaction binding the contract method 0xced32b0c.
//
// Solidity: function setSender(address _sender) returns()
func (_Test *TestTransactor) SetSender(opts *bind.TransactOpts, _sender common.Address) (*types.Transaction, error) {
	return _Test.contract.Transact(opts, "setSender", _sender)
}

// SetSender is a paid mutator transaction binding the contract method 0xced32b0c.
//
// Solidity: function setSender(address _sender) returns()
func (_Test *TestSession) SetSender(_sender common.Address) (*types.Transaction, error) {
	return _Test.Contract.SetSender(&_Test.TransactOpts, _sender)
}

// SetSender is a paid mutator transaction binding the contract method 0xced32b0c.
//
// Solidity: function setSender(address _sender) returns()
func (_Test *TestTransactorSession) SetSender(_sender common.Address) (*types.Transaction, error) {
	return _Test.Contract.SetSender(&_Test.TransactOpts, _sender)
}

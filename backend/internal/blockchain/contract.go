// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package blockchain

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

// ServiceExchangeMetaData contains all meta data concerning the ServiceExchange contract.
var ServiceExchangeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_serviceId\",\"type\":\"uint256\"}],\"name\":\"completeWork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_serviceId\",\"type\":\"uint256\"}],\"name\":\"confirmAndPay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"giveTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_username\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_password\",\"type\":\"string\"}],\"name\":\"login\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"logout\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"client\",\"type\":\"address\"}],\"name\":\"OrderStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"client\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"PaymentMade\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_price\",\"type\":\"uint256\"}],\"name\":\"postService\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_username\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_password\",\"type\":\"string\"}],\"name\":\"register\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"name\":\"ServicePosted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_serviceId\",\"type\":\"uint256\"}],\"name\":\"startOrder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"username\",\"type\":\"string\"}],\"name\":\"UserLoggedIn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"}],\"name\":\"UserLoggedOut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"username\",\"type\":\"string\"}],\"name\":\"UserRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"}],\"name\":\"WorkCompleted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAvailableServices\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMyOrders\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMyServices\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMyStatus\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"isRegistered\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isLoggedIn\",\"type\":\"bool\"},{\"internalType\":\"string\",\"name\":\"username\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMyTransactionHistory\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"serviceIds\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"bool[]\",\"name\":\"isProvider\",\"type\":\"bool[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_username\",\"type\":\"string\"}],\"name\":\"getUserByUsername\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"isRegistered\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"registeredAt\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nextId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"services\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"provider\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"client\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"},{\"internalType\":\"enumServiceExchange.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"createdAt\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"name\":\"usernameToAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"users\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"isRegistered\",\"type\":\"bool\"},{\"internalType\":\"string\",\"name\":\"username\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"passwordHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"registeredAt\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isLoggedIn\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// ServiceExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use ServiceExchangeMetaData.ABI instead.
var ServiceExchangeABI = ServiceExchangeMetaData.ABI

// ServiceExchange is an auto generated Go binding around an Ethereum contract.
type ServiceExchange struct {
	ServiceExchangeCaller     // Read-only binding to the contract
	ServiceExchangeTransactor // Write-only binding to the contract
	ServiceExchangeFilterer   // Log filterer for contract events
}

// ServiceExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type ServiceExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ServiceExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ServiceExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ServiceExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ServiceExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ServiceExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ServiceExchangeSession struct {
	Contract     *ServiceExchange  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ServiceExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ServiceExchangeCallerSession struct {
	Contract *ServiceExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// ServiceExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ServiceExchangeTransactorSession struct {
	Contract     *ServiceExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// ServiceExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type ServiceExchangeRaw struct {
	Contract *ServiceExchange // Generic contract binding to access the raw methods on
}

// ServiceExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ServiceExchangeCallerRaw struct {
	Contract *ServiceExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// ServiceExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ServiceExchangeTransactorRaw struct {
	Contract *ServiceExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewServiceExchange creates a new instance of ServiceExchange, bound to a specific deployed contract.
func NewServiceExchange(address common.Address, backend bind.ContractBackend) (*ServiceExchange, error) {
	contract, err := bindServiceExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ServiceExchange{ServiceExchangeCaller: ServiceExchangeCaller{contract: contract}, ServiceExchangeTransactor: ServiceExchangeTransactor{contract: contract}, ServiceExchangeFilterer: ServiceExchangeFilterer{contract: contract}}, nil
}

// NewServiceExchangeCaller creates a new read-only instance of ServiceExchange, bound to a specific deployed contract.
func NewServiceExchangeCaller(address common.Address, caller bind.ContractCaller) (*ServiceExchangeCaller, error) {
	contract, err := bindServiceExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeCaller{contract: contract}, nil
}

// NewServiceExchangeTransactor creates a new write-only instance of ServiceExchange, bound to a specific deployed contract.
func NewServiceExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*ServiceExchangeTransactor, error) {
	contract, err := bindServiceExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeTransactor{contract: contract}, nil
}

// NewServiceExchangeFilterer creates a new log filterer instance of ServiceExchange, bound to a specific deployed contract.
func NewServiceExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*ServiceExchangeFilterer, error) {
	contract, err := bindServiceExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeFilterer{contract: contract}, nil
}

// bindServiceExchange binds a generic wrapper to an already deployed contract.
func bindServiceExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ServiceExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ServiceExchange *ServiceExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ServiceExchange.Contract.ServiceExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ServiceExchange *ServiceExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ServiceExchange.Contract.ServiceExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ServiceExchange *ServiceExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ServiceExchange.Contract.ServiceExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ServiceExchange *ServiceExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ServiceExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ServiceExchange *ServiceExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ServiceExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ServiceExchange *ServiceExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ServiceExchange.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ServiceExchange *ServiceExchangeCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ServiceExchange *ServiceExchangeSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _ServiceExchange.Contract.Allowance(&_ServiceExchange.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ServiceExchange *ServiceExchangeCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _ServiceExchange.Contract.Allowance(&_ServiceExchange.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ServiceExchange *ServiceExchangeCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ServiceExchange *ServiceExchangeSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _ServiceExchange.Contract.BalanceOf(&_ServiceExchange.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ServiceExchange *ServiceExchangeCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _ServiceExchange.Contract.BalanceOf(&_ServiceExchange.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ServiceExchange *ServiceExchangeCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ServiceExchange *ServiceExchangeSession) Decimals() (uint8, error) {
	return _ServiceExchange.Contract.Decimals(&_ServiceExchange.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ServiceExchange *ServiceExchangeCallerSession) Decimals() (uint8, error) {
	return _ServiceExchange.Contract.Decimals(&_ServiceExchange.CallOpts)
}

// GetAvailableServices is a free data retrieval call binding the contract method 0x3aa3ae04.
//
// Solidity: function getAvailableServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCaller) GetAvailableServices(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getAvailableServices")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetAvailableServices is a free data retrieval call binding the contract method 0x3aa3ae04.
//
// Solidity: function getAvailableServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeSession) GetAvailableServices() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetAvailableServices(&_ServiceExchange.CallOpts)
}

// GetAvailableServices is a free data retrieval call binding the contract method 0x3aa3ae04.
//
// Solidity: function getAvailableServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCallerSession) GetAvailableServices() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetAvailableServices(&_ServiceExchange.CallOpts)
}

// GetMyOrders is a free data retrieval call binding the contract method 0xbab5933a.
//
// Solidity: function getMyOrders() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCaller) GetMyOrders(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getMyOrders")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetMyOrders is a free data retrieval call binding the contract method 0xbab5933a.
//
// Solidity: function getMyOrders() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeSession) GetMyOrders() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetMyOrders(&_ServiceExchange.CallOpts)
}

// GetMyOrders is a free data retrieval call binding the contract method 0xbab5933a.
//
// Solidity: function getMyOrders() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCallerSession) GetMyOrders() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetMyOrders(&_ServiceExchange.CallOpts)
}

// GetMyServices is a free data retrieval call binding the contract method 0xdbf96d65.
//
// Solidity: function getMyServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCaller) GetMyServices(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getMyServices")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetMyServices is a free data retrieval call binding the contract method 0xdbf96d65.
//
// Solidity: function getMyServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeSession) GetMyServices() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetMyServices(&_ServiceExchange.CallOpts)
}

// GetMyServices is a free data retrieval call binding the contract method 0xdbf96d65.
//
// Solidity: function getMyServices() view returns(uint256[])
func (_ServiceExchange *ServiceExchangeCallerSession) GetMyServices() ([]*big.Int, error) {
	return _ServiceExchange.Contract.GetMyServices(&_ServiceExchange.CallOpts)
}

// GetMyStatus is a free data retrieval call binding the contract method 0x52e3b413.
//
// Solidity: function getMyStatus() view returns(bool isRegistered, bool isLoggedIn, string username, uint256 balance)
func (_ServiceExchange *ServiceExchangeCaller) GetMyStatus(opts *bind.CallOpts) (struct {
	IsRegistered bool
	IsLoggedIn   bool
	Username     string
	Balance      *big.Int
}, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getMyStatus")

	outstruct := new(struct {
		IsRegistered bool
		IsLoggedIn   bool
		Username     string
		Balance      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.IsRegistered = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.IsLoggedIn = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.Username = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.Balance = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetMyStatus is a free data retrieval call binding the contract method 0x52e3b413.
//
// Solidity: function getMyStatus() view returns(bool isRegistered, bool isLoggedIn, string username, uint256 balance)
func (_ServiceExchange *ServiceExchangeSession) GetMyStatus() (struct {
	IsRegistered bool
	IsLoggedIn   bool
	Username     string
	Balance      *big.Int
}, error) {
	return _ServiceExchange.Contract.GetMyStatus(&_ServiceExchange.CallOpts)
}

// GetMyStatus is a free data retrieval call binding the contract method 0x52e3b413.
//
// Solidity: function getMyStatus() view returns(bool isRegistered, bool isLoggedIn, string username, uint256 balance)
func (_ServiceExchange *ServiceExchangeCallerSession) GetMyStatus() (struct {
	IsRegistered bool
	IsLoggedIn   bool
	Username     string
	Balance      *big.Int
}, error) {
	return _ServiceExchange.Contract.GetMyStatus(&_ServiceExchange.CallOpts)
}

// GetMyTransactionHistory is a free data retrieval call binding the contract method 0x34a505f4.
//
// Solidity: function getMyTransactionHistory() view returns(uint256[] serviceIds, uint256[] amounts, bool[] isProvider)
func (_ServiceExchange *ServiceExchangeCaller) GetMyTransactionHistory(opts *bind.CallOpts) (struct {
	ServiceIds []*big.Int
	Amounts    []*big.Int
	IsProvider []bool
}, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getMyTransactionHistory")

	outstruct := new(struct {
		ServiceIds []*big.Int
		Amounts    []*big.Int
		IsProvider []bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ServiceIds = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.Amounts = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)
	outstruct.IsProvider = *abi.ConvertType(out[2], new([]bool)).(*[]bool)

	return *outstruct, err

}

// GetMyTransactionHistory is a free data retrieval call binding the contract method 0x34a505f4.
//
// Solidity: function getMyTransactionHistory() view returns(uint256[] serviceIds, uint256[] amounts, bool[] isProvider)
func (_ServiceExchange *ServiceExchangeSession) GetMyTransactionHistory() (struct {
	ServiceIds []*big.Int
	Amounts    []*big.Int
	IsProvider []bool
}, error) {
	return _ServiceExchange.Contract.GetMyTransactionHistory(&_ServiceExchange.CallOpts)
}

// GetMyTransactionHistory is a free data retrieval call binding the contract method 0x34a505f4.
//
// Solidity: function getMyTransactionHistory() view returns(uint256[] serviceIds, uint256[] amounts, bool[] isProvider)
func (_ServiceExchange *ServiceExchangeCallerSession) GetMyTransactionHistory() (struct {
	ServiceIds []*big.Int
	Amounts    []*big.Int
	IsProvider []bool
}, error) {
	return _ServiceExchange.Contract.GetMyTransactionHistory(&_ServiceExchange.CallOpts)
}

// GetUserByUsername is a free data retrieval call binding the contract method 0x9f42af63.
//
// Solidity: function getUserByUsername(string _username) view returns(address userAddress, bool isRegistered, uint256 registeredAt)
func (_ServiceExchange *ServiceExchangeCaller) GetUserByUsername(opts *bind.CallOpts, _username string) (struct {
	UserAddress  common.Address
	IsRegistered bool
	RegisteredAt *big.Int
}, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "getUserByUsername", _username)

	outstruct := new(struct {
		UserAddress  common.Address
		IsRegistered bool
		RegisteredAt *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.UserAddress = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.IsRegistered = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.RegisteredAt = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetUserByUsername is a free data retrieval call binding the contract method 0x9f42af63.
//
// Solidity: function getUserByUsername(string _username) view returns(address userAddress, bool isRegistered, uint256 registeredAt)
func (_ServiceExchange *ServiceExchangeSession) GetUserByUsername(_username string) (struct {
	UserAddress  common.Address
	IsRegistered bool
	RegisteredAt *big.Int
}, error) {
	return _ServiceExchange.Contract.GetUserByUsername(&_ServiceExchange.CallOpts, _username)
}

// GetUserByUsername is a free data retrieval call binding the contract method 0x9f42af63.
//
// Solidity: function getUserByUsername(string _username) view returns(address userAddress, bool isRegistered, uint256 registeredAt)
func (_ServiceExchange *ServiceExchangeCallerSession) GetUserByUsername(_username string) (struct {
	UserAddress  common.Address
	IsRegistered bool
	RegisteredAt *big.Int
}, error) {
	return _ServiceExchange.Contract.GetUserByUsername(&_ServiceExchange.CallOpts, _username)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ServiceExchange *ServiceExchangeCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ServiceExchange *ServiceExchangeSession) Name() (string, error) {
	return _ServiceExchange.Contract.Name(&_ServiceExchange.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ServiceExchange *ServiceExchangeCallerSession) Name() (string, error) {
	return _ServiceExchange.Contract.Name(&_ServiceExchange.CallOpts)
}

// NextId is a free data retrieval call binding the contract method 0x61b8ce8c.
//
// Solidity: function nextId() view returns(uint256)
func (_ServiceExchange *ServiceExchangeCaller) NextId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "nextId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NextId is a free data retrieval call binding the contract method 0x61b8ce8c.
//
// Solidity: function nextId() view returns(uint256)
func (_ServiceExchange *ServiceExchangeSession) NextId() (*big.Int, error) {
	return _ServiceExchange.Contract.NextId(&_ServiceExchange.CallOpts)
}

// NextId is a free data retrieval call binding the contract method 0x61b8ce8c.
//
// Solidity: function nextId() view returns(uint256)
func (_ServiceExchange *ServiceExchangeCallerSession) NextId() (*big.Int, error) {
	return _ServiceExchange.Contract.NextId(&_ServiceExchange.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ServiceExchange *ServiceExchangeCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ServiceExchange *ServiceExchangeSession) Owner() (common.Address, error) {
	return _ServiceExchange.Contract.Owner(&_ServiceExchange.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ServiceExchange *ServiceExchangeCallerSession) Owner() (common.Address, error) {
	return _ServiceExchange.Contract.Owner(&_ServiceExchange.CallOpts)
}

// Services is a free data retrieval call binding the contract method 0xc22c4f43.
//
// Solidity: function services(uint256 ) view returns(uint256 id, string description, address provider, address client, uint256 price, uint8 status, uint256 createdAt)
func (_ServiceExchange *ServiceExchangeCaller) Services(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Id          *big.Int
	Description string
	Provider    common.Address
	Client      common.Address
	Price       *big.Int
	Status      uint8
	CreatedAt   *big.Int
}, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "services", arg0)

	outstruct := new(struct {
		Id          *big.Int
		Description string
		Provider    common.Address
		Client      common.Address
		Price       *big.Int
		Status      uint8
		CreatedAt   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Id = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Description = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Provider = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Client = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	outstruct.Price = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Status = *abi.ConvertType(out[5], new(uint8)).(*uint8)
	outstruct.CreatedAt = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Services is a free data retrieval call binding the contract method 0xc22c4f43.
//
// Solidity: function services(uint256 ) view returns(uint256 id, string description, address provider, address client, uint256 price, uint8 status, uint256 createdAt)
func (_ServiceExchange *ServiceExchangeSession) Services(arg0 *big.Int) (struct {
	Id          *big.Int
	Description string
	Provider    common.Address
	Client      common.Address
	Price       *big.Int
	Status      uint8
	CreatedAt   *big.Int
}, error) {
	return _ServiceExchange.Contract.Services(&_ServiceExchange.CallOpts, arg0)
}

// Services is a free data retrieval call binding the contract method 0xc22c4f43.
//
// Solidity: function services(uint256 ) view returns(uint256 id, string description, address provider, address client, uint256 price, uint8 status, uint256 createdAt)
func (_ServiceExchange *ServiceExchangeCallerSession) Services(arg0 *big.Int) (struct {
	Id          *big.Int
	Description string
	Provider    common.Address
	Client      common.Address
	Price       *big.Int
	Status      uint8
	CreatedAt   *big.Int
}, error) {
	return _ServiceExchange.Contract.Services(&_ServiceExchange.CallOpts, arg0)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ServiceExchange *ServiceExchangeCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ServiceExchange *ServiceExchangeSession) Symbol() (string, error) {
	return _ServiceExchange.Contract.Symbol(&_ServiceExchange.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ServiceExchange *ServiceExchangeCallerSession) Symbol() (string, error) {
	return _ServiceExchange.Contract.Symbol(&_ServiceExchange.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ServiceExchange *ServiceExchangeCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ServiceExchange *ServiceExchangeSession) TotalSupply() (*big.Int, error) {
	return _ServiceExchange.Contract.TotalSupply(&_ServiceExchange.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ServiceExchange *ServiceExchangeCallerSession) TotalSupply() (*big.Int, error) {
	return _ServiceExchange.Contract.TotalSupply(&_ServiceExchange.CallOpts)
}

// UsernameToAddress is a free data retrieval call binding the contract method 0xf825f143.
//
// Solidity: function usernameToAddress(string ) view returns(address)
func (_ServiceExchange *ServiceExchangeCaller) UsernameToAddress(opts *bind.CallOpts, arg0 string) (common.Address, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "usernameToAddress", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UsernameToAddress is a free data retrieval call binding the contract method 0xf825f143.
//
// Solidity: function usernameToAddress(string ) view returns(address)
func (_ServiceExchange *ServiceExchangeSession) UsernameToAddress(arg0 string) (common.Address, error) {
	return _ServiceExchange.Contract.UsernameToAddress(&_ServiceExchange.CallOpts, arg0)
}

// UsernameToAddress is a free data retrieval call binding the contract method 0xf825f143.
//
// Solidity: function usernameToAddress(string ) view returns(address)
func (_ServiceExchange *ServiceExchangeCallerSession) UsernameToAddress(arg0 string) (common.Address, error) {
	return _ServiceExchange.Contract.UsernameToAddress(&_ServiceExchange.CallOpts, arg0)
}

// Users is a free data retrieval call binding the contract method 0xa87430ba.
//
// Solidity: function users(address ) view returns(bool isRegistered, string username, bytes32 passwordHash, uint256 registeredAt, bool isLoggedIn)
func (_ServiceExchange *ServiceExchangeCaller) Users(opts *bind.CallOpts, arg0 common.Address) (struct {
	IsRegistered bool
	Username     string
	PasswordHash [32]byte
	RegisteredAt *big.Int
	IsLoggedIn   bool
}, error) {
	var out []interface{}
	err := _ServiceExchange.contract.Call(opts, &out, "users", arg0)

	outstruct := new(struct {
		IsRegistered bool
		Username     string
		PasswordHash [32]byte
		RegisteredAt *big.Int
		IsLoggedIn   bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.IsRegistered = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Username = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.PasswordHash = *abi.ConvertType(out[2], new([32]byte)).(*[32]byte)
	outstruct.RegisteredAt = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IsLoggedIn = *abi.ConvertType(out[4], new(bool)).(*bool)

	return *outstruct, err

}

// Users is a free data retrieval call binding the contract method 0xa87430ba.
//
// Solidity: function users(address ) view returns(bool isRegistered, string username, bytes32 passwordHash, uint256 registeredAt, bool isLoggedIn)
func (_ServiceExchange *ServiceExchangeSession) Users(arg0 common.Address) (struct {
	IsRegistered bool
	Username     string
	PasswordHash [32]byte
	RegisteredAt *big.Int
	IsLoggedIn   bool
}, error) {
	return _ServiceExchange.Contract.Users(&_ServiceExchange.CallOpts, arg0)
}

// Users is a free data retrieval call binding the contract method 0xa87430ba.
//
// Solidity: function users(address ) view returns(bool isRegistered, string username, bytes32 passwordHash, uint256 registeredAt, bool isLoggedIn)
func (_ServiceExchange *ServiceExchangeCallerSession) Users(arg0 common.Address) (struct {
	IsRegistered bool
	Username     string
	PasswordHash [32]byte
	RegisteredAt *big.Int
	IsLoggedIn   bool
}, error) {
	return _ServiceExchange.Contract.Users(&_ServiceExchange.CallOpts, arg0)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Approve(&_ServiceExchange.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Approve(&_ServiceExchange.TransactOpts, spender, value)
}

// CompleteWork is a paid mutator transaction binding the contract method 0x4e533b78.
//
// Solidity: function completeWork(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactor) CompleteWork(opts *bind.TransactOpts, _serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "completeWork", _serviceId)
}

// CompleteWork is a paid mutator transaction binding the contract method 0x4e533b78.
//
// Solidity: function completeWork(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeSession) CompleteWork(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.CompleteWork(&_ServiceExchange.TransactOpts, _serviceId)
}

// CompleteWork is a paid mutator transaction binding the contract method 0x4e533b78.
//
// Solidity: function completeWork(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) CompleteWork(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.CompleteWork(&_ServiceExchange.TransactOpts, _serviceId)
}

// ConfirmAndPay is a paid mutator transaction binding the contract method 0x93bb2284.
//
// Solidity: function confirmAndPay(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactor) ConfirmAndPay(opts *bind.TransactOpts, _serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "confirmAndPay", _serviceId)
}

// ConfirmAndPay is a paid mutator transaction binding the contract method 0x93bb2284.
//
// Solidity: function confirmAndPay(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeSession) ConfirmAndPay(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.ConfirmAndPay(&_ServiceExchange.TransactOpts, _serviceId)
}

// ConfirmAndPay is a paid mutator transaction binding the contract method 0x93bb2284.
//
// Solidity: function confirmAndPay(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) ConfirmAndPay(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.ConfirmAndPay(&_ServiceExchange.TransactOpts, _serviceId)
}

// GiveTokens is a paid mutator transaction binding the contract method 0x68dc9528.
//
// Solidity: function giveTokens(address to, uint256 amount) returns()
func (_ServiceExchange *ServiceExchangeTransactor) GiveTokens(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "giveTokens", to, amount)
}

// GiveTokens is a paid mutator transaction binding the contract method 0x68dc9528.
//
// Solidity: function giveTokens(address to, uint256 amount) returns()
func (_ServiceExchange *ServiceExchangeSession) GiveTokens(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.GiveTokens(&_ServiceExchange.TransactOpts, to, amount)
}

// GiveTokens is a paid mutator transaction binding the contract method 0x68dc9528.
//
// Solidity: function giveTokens(address to, uint256 amount) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) GiveTokens(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.GiveTokens(&_ServiceExchange.TransactOpts, to, amount)
}

// Login is a paid mutator transaction binding the contract method 0x58467dbc.
//
// Solidity: function login(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeTransactor) Login(opts *bind.TransactOpts, _username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "login", _username, _password)
}

// Login is a paid mutator transaction binding the contract method 0x58467dbc.
//
// Solidity: function login(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeSession) Login(_username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Login(&_ServiceExchange.TransactOpts, _username, _password)
}

// Login is a paid mutator transaction binding the contract method 0x58467dbc.
//
// Solidity: function login(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) Login(_username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Login(&_ServiceExchange.TransactOpts, _username, _password)
}

// Logout is a paid mutator transaction binding the contract method 0x1f3c99c3.
//
// Solidity: function logout() returns()
func (_ServiceExchange *ServiceExchangeTransactor) Logout(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "logout")
}

// Logout is a paid mutator transaction binding the contract method 0x1f3c99c3.
//
// Solidity: function logout() returns()
func (_ServiceExchange *ServiceExchangeSession) Logout() (*types.Transaction, error) {
	return _ServiceExchange.Contract.Logout(&_ServiceExchange.TransactOpts)
}

// Logout is a paid mutator transaction binding the contract method 0x1f3c99c3.
//
// Solidity: function logout() returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) Logout() (*types.Transaction, error) {
	return _ServiceExchange.Contract.Logout(&_ServiceExchange.TransactOpts)
}

// PostService is a paid mutator transaction binding the contract method 0x5f639556.
//
// Solidity: function postService(string _description, uint256 _price) returns()
func (_ServiceExchange *ServiceExchangeTransactor) PostService(opts *bind.TransactOpts, _description string, _price *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "postService", _description, _price)
}

// PostService is a paid mutator transaction binding the contract method 0x5f639556.
//
// Solidity: function postService(string _description, uint256 _price) returns()
func (_ServiceExchange *ServiceExchangeSession) PostService(_description string, _price *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.PostService(&_ServiceExchange.TransactOpts, _description, _price)
}

// PostService is a paid mutator transaction binding the contract method 0x5f639556.
//
// Solidity: function postService(string _description, uint256 _price) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) PostService(_description string, _price *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.PostService(&_ServiceExchange.TransactOpts, _description, _price)
}

// Register is a paid mutator transaction binding the contract method 0x3ffbd47f.
//
// Solidity: function register(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeTransactor) Register(opts *bind.TransactOpts, _username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "register", _username, _password)
}

// Register is a paid mutator transaction binding the contract method 0x3ffbd47f.
//
// Solidity: function register(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeSession) Register(_username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Register(&_ServiceExchange.TransactOpts, _username, _password)
}

// Register is a paid mutator transaction binding the contract method 0x3ffbd47f.
//
// Solidity: function register(string _username, string _password) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) Register(_username string, _password string) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Register(&_ServiceExchange.TransactOpts, _username, _password)
}

// StartOrder is a paid mutator transaction binding the contract method 0x7d41fdd9.
//
// Solidity: function startOrder(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactor) StartOrder(opts *bind.TransactOpts, _serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "startOrder", _serviceId)
}

// StartOrder is a paid mutator transaction binding the contract method 0x7d41fdd9.
//
// Solidity: function startOrder(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeSession) StartOrder(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.StartOrder(&_ServiceExchange.TransactOpts, _serviceId)
}

// StartOrder is a paid mutator transaction binding the contract method 0x7d41fdd9.
//
// Solidity: function startOrder(uint256 _serviceId) returns()
func (_ServiceExchange *ServiceExchangeTransactorSession) StartOrder(_serviceId *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.StartOrder(&_ServiceExchange.TransactOpts, _serviceId)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Transfer(&_ServiceExchange.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.Transfer(&_ServiceExchange.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.TransferFrom(&_ServiceExchange.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_ServiceExchange *ServiceExchangeTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _ServiceExchange.Contract.TransferFrom(&_ServiceExchange.TransactOpts, from, to, value)
}

// ServiceExchangeApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the ServiceExchange contract.
type ServiceExchangeApprovalIterator struct {
	Event *ServiceExchangeApproval // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeApproval)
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
		it.Event = new(ServiceExchangeApproval)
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
func (it *ServiceExchangeApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeApproval represents a Approval event raised by the ServiceExchange contract.
type ServiceExchangeApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ServiceExchange *ServiceExchangeFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*ServiceExchangeApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeApprovalIterator{contract: _ServiceExchange.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ServiceExchange *ServiceExchangeFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ServiceExchangeApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeApproval)
				if err := _ServiceExchange.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_ServiceExchange *ServiceExchangeFilterer) ParseApproval(log types.Log) (*ServiceExchangeApproval, error) {
	event := new(ServiceExchangeApproval)
	if err := _ServiceExchange.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeOrderStartedIterator is returned from FilterOrderStarted and is used to iterate over the raw logs and unpacked data for OrderStarted events raised by the ServiceExchange contract.
type ServiceExchangeOrderStartedIterator struct {
	Event *ServiceExchangeOrderStarted // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeOrderStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeOrderStarted)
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
		it.Event = new(ServiceExchangeOrderStarted)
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
func (it *ServiceExchangeOrderStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeOrderStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeOrderStarted represents a OrderStarted event raised by the ServiceExchange contract.
type ServiceExchangeOrderStarted struct {
	Id     *big.Int
	Client common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrderStarted is a free log retrieval operation binding the contract event 0x67667b27340cf3c30d243c5eab33341b273cfa2b706b76a684c967c8e8242996.
//
// Solidity: event OrderStarted(uint256 id, address client)
func (_ServiceExchange *ServiceExchangeFilterer) FilterOrderStarted(opts *bind.FilterOpts) (*ServiceExchangeOrderStartedIterator, error) {

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "OrderStarted")
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeOrderStartedIterator{contract: _ServiceExchange.contract, event: "OrderStarted", logs: logs, sub: sub}, nil
}

// WatchOrderStarted is a free log subscription operation binding the contract event 0x67667b27340cf3c30d243c5eab33341b273cfa2b706b76a684c967c8e8242996.
//
// Solidity: event OrderStarted(uint256 id, address client)
func (_ServiceExchange *ServiceExchangeFilterer) WatchOrderStarted(opts *bind.WatchOpts, sink chan<- *ServiceExchangeOrderStarted) (event.Subscription, error) {

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "OrderStarted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeOrderStarted)
				if err := _ServiceExchange.contract.UnpackLog(event, "OrderStarted", log); err != nil {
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

// ParseOrderStarted is a log parse operation binding the contract event 0x67667b27340cf3c30d243c5eab33341b273cfa2b706b76a684c967c8e8242996.
//
// Solidity: event OrderStarted(uint256 id, address client)
func (_ServiceExchange *ServiceExchangeFilterer) ParseOrderStarted(log types.Log) (*ServiceExchangeOrderStarted, error) {
	event := new(ServiceExchangeOrderStarted)
	if err := _ServiceExchange.contract.UnpackLog(event, "OrderStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangePaymentMadeIterator is returned from FilterPaymentMade and is used to iterate over the raw logs and unpacked data for PaymentMade events raised by the ServiceExchange contract.
type ServiceExchangePaymentMadeIterator struct {
	Event *ServiceExchangePaymentMade // Event containing the contract specifics and raw log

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
func (it *ServiceExchangePaymentMadeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangePaymentMade)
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
		it.Event = new(ServiceExchangePaymentMade)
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
func (it *ServiceExchangePaymentMadeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangePaymentMadeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangePaymentMade represents a PaymentMade event raised by the ServiceExchange contract.
type ServiceExchangePaymentMade struct {
	Id       *big.Int
	Client   common.Address
	Provider common.Address
	Amount   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPaymentMade is a free log retrieval operation binding the contract event 0xd51bb0381ff8d9476c9493a30eafdb1966dca4b0c0db1a2d4e244a3a8b16ffb8.
//
// Solidity: event PaymentMade(uint256 id, address client, address provider, uint256 amount)
func (_ServiceExchange *ServiceExchangeFilterer) FilterPaymentMade(opts *bind.FilterOpts) (*ServiceExchangePaymentMadeIterator, error) {

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "PaymentMade")
	if err != nil {
		return nil, err
	}
	return &ServiceExchangePaymentMadeIterator{contract: _ServiceExchange.contract, event: "PaymentMade", logs: logs, sub: sub}, nil
}

// WatchPaymentMade is a free log subscription operation binding the contract event 0xd51bb0381ff8d9476c9493a30eafdb1966dca4b0c0db1a2d4e244a3a8b16ffb8.
//
// Solidity: event PaymentMade(uint256 id, address client, address provider, uint256 amount)
func (_ServiceExchange *ServiceExchangeFilterer) WatchPaymentMade(opts *bind.WatchOpts, sink chan<- *ServiceExchangePaymentMade) (event.Subscription, error) {

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "PaymentMade")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangePaymentMade)
				if err := _ServiceExchange.contract.UnpackLog(event, "PaymentMade", log); err != nil {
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

// ParsePaymentMade is a log parse operation binding the contract event 0xd51bb0381ff8d9476c9493a30eafdb1966dca4b0c0db1a2d4e244a3a8b16ffb8.
//
// Solidity: event PaymentMade(uint256 id, address client, address provider, uint256 amount)
func (_ServiceExchange *ServiceExchangeFilterer) ParsePaymentMade(log types.Log) (*ServiceExchangePaymentMade, error) {
	event := new(ServiceExchangePaymentMade)
	if err := _ServiceExchange.contract.UnpackLog(event, "PaymentMade", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeServicePostedIterator is returned from FilterServicePosted and is used to iterate over the raw logs and unpacked data for ServicePosted events raised by the ServiceExchange contract.
type ServiceExchangeServicePostedIterator struct {
	Event *ServiceExchangeServicePosted // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeServicePostedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeServicePosted)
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
		it.Event = new(ServiceExchangeServicePosted)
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
func (it *ServiceExchangeServicePostedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeServicePostedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeServicePosted represents a ServicePosted event raised by the ServiceExchange contract.
type ServiceExchangeServicePosted struct {
	Id          *big.Int
	Provider    common.Address
	Description string
	Price       *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterServicePosted is a free log retrieval operation binding the contract event 0x2944879aeade21a4b521c02ba9ad01cbe1e1bf613d1fe48bc5eaa5e8f170d964.
//
// Solidity: event ServicePosted(uint256 id, address provider, string description, uint256 price)
func (_ServiceExchange *ServiceExchangeFilterer) FilterServicePosted(opts *bind.FilterOpts) (*ServiceExchangeServicePostedIterator, error) {

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "ServicePosted")
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeServicePostedIterator{contract: _ServiceExchange.contract, event: "ServicePosted", logs: logs, sub: sub}, nil
}

// WatchServicePosted is a free log subscription operation binding the contract event 0x2944879aeade21a4b521c02ba9ad01cbe1e1bf613d1fe48bc5eaa5e8f170d964.
//
// Solidity: event ServicePosted(uint256 id, address provider, string description, uint256 price)
func (_ServiceExchange *ServiceExchangeFilterer) WatchServicePosted(opts *bind.WatchOpts, sink chan<- *ServiceExchangeServicePosted) (event.Subscription, error) {

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "ServicePosted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeServicePosted)
				if err := _ServiceExchange.contract.UnpackLog(event, "ServicePosted", log); err != nil {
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

// ParseServicePosted is a log parse operation binding the contract event 0x2944879aeade21a4b521c02ba9ad01cbe1e1bf613d1fe48bc5eaa5e8f170d964.
//
// Solidity: event ServicePosted(uint256 id, address provider, string description, uint256 price)
func (_ServiceExchange *ServiceExchangeFilterer) ParseServicePosted(log types.Log) (*ServiceExchangeServicePosted, error) {
	event := new(ServiceExchangeServicePosted)
	if err := _ServiceExchange.contract.UnpackLog(event, "ServicePosted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the ServiceExchange contract.
type ServiceExchangeTransferIterator struct {
	Event *ServiceExchangeTransfer // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeTransfer)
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
		it.Event = new(ServiceExchangeTransfer)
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
func (it *ServiceExchangeTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeTransfer represents a Transfer event raised by the ServiceExchange contract.
type ServiceExchangeTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ServiceExchange *ServiceExchangeFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*ServiceExchangeTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeTransferIterator{contract: _ServiceExchange.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ServiceExchange *ServiceExchangeFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ServiceExchangeTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeTransfer)
				if err := _ServiceExchange.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_ServiceExchange *ServiceExchangeFilterer) ParseTransfer(log types.Log) (*ServiceExchangeTransfer, error) {
	event := new(ServiceExchangeTransfer)
	if err := _ServiceExchange.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeUserLoggedInIterator is returned from FilterUserLoggedIn and is used to iterate over the raw logs and unpacked data for UserLoggedIn events raised by the ServiceExchange contract.
type ServiceExchangeUserLoggedInIterator struct {
	Event *ServiceExchangeUserLoggedIn // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeUserLoggedInIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeUserLoggedIn)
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
		it.Event = new(ServiceExchangeUserLoggedIn)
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
func (it *ServiceExchangeUserLoggedInIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeUserLoggedInIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeUserLoggedIn represents a UserLoggedIn event raised by the ServiceExchange contract.
type ServiceExchangeUserLoggedIn struct {
	UserAddress common.Address
	Username    string
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUserLoggedIn is a free log retrieval operation binding the contract event 0xfd7a49bf0be38d61ec3404f450519a68eb8bdd1edb8729b6c5f8c139e9dafeaf.
//
// Solidity: event UserLoggedIn(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) FilterUserLoggedIn(opts *bind.FilterOpts, userAddress []common.Address) (*ServiceExchangeUserLoggedInIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "UserLoggedIn", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeUserLoggedInIterator{contract: _ServiceExchange.contract, event: "UserLoggedIn", logs: logs, sub: sub}, nil
}

// WatchUserLoggedIn is a free log subscription operation binding the contract event 0xfd7a49bf0be38d61ec3404f450519a68eb8bdd1edb8729b6c5f8c139e9dafeaf.
//
// Solidity: event UserLoggedIn(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) WatchUserLoggedIn(opts *bind.WatchOpts, sink chan<- *ServiceExchangeUserLoggedIn, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "UserLoggedIn", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeUserLoggedIn)
				if err := _ServiceExchange.contract.UnpackLog(event, "UserLoggedIn", log); err != nil {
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

// ParseUserLoggedIn is a log parse operation binding the contract event 0xfd7a49bf0be38d61ec3404f450519a68eb8bdd1edb8729b6c5f8c139e9dafeaf.
//
// Solidity: event UserLoggedIn(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) ParseUserLoggedIn(log types.Log) (*ServiceExchangeUserLoggedIn, error) {
	event := new(ServiceExchangeUserLoggedIn)
	if err := _ServiceExchange.contract.UnpackLog(event, "UserLoggedIn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeUserLoggedOutIterator is returned from FilterUserLoggedOut and is used to iterate over the raw logs and unpacked data for UserLoggedOut events raised by the ServiceExchange contract.
type ServiceExchangeUserLoggedOutIterator struct {
	Event *ServiceExchangeUserLoggedOut // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeUserLoggedOutIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeUserLoggedOut)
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
		it.Event = new(ServiceExchangeUserLoggedOut)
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
func (it *ServiceExchangeUserLoggedOutIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeUserLoggedOutIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeUserLoggedOut represents a UserLoggedOut event raised by the ServiceExchange contract.
type ServiceExchangeUserLoggedOut struct {
	UserAddress common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUserLoggedOut is a free log retrieval operation binding the contract event 0xc6ef449222bae3754898fc5fa944d52dfc53c0ee1fdd7d733fbb422ac5e2b8c8.
//
// Solidity: event UserLoggedOut(address indexed userAddress)
func (_ServiceExchange *ServiceExchangeFilterer) FilterUserLoggedOut(opts *bind.FilterOpts, userAddress []common.Address) (*ServiceExchangeUserLoggedOutIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "UserLoggedOut", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeUserLoggedOutIterator{contract: _ServiceExchange.contract, event: "UserLoggedOut", logs: logs, sub: sub}, nil
}

// WatchUserLoggedOut is a free log subscription operation binding the contract event 0xc6ef449222bae3754898fc5fa944d52dfc53c0ee1fdd7d733fbb422ac5e2b8c8.
//
// Solidity: event UserLoggedOut(address indexed userAddress)
func (_ServiceExchange *ServiceExchangeFilterer) WatchUserLoggedOut(opts *bind.WatchOpts, sink chan<- *ServiceExchangeUserLoggedOut, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "UserLoggedOut", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeUserLoggedOut)
				if err := _ServiceExchange.contract.UnpackLog(event, "UserLoggedOut", log); err != nil {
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

// ParseUserLoggedOut is a log parse operation binding the contract event 0xc6ef449222bae3754898fc5fa944d52dfc53c0ee1fdd7d733fbb422ac5e2b8c8.
//
// Solidity: event UserLoggedOut(address indexed userAddress)
func (_ServiceExchange *ServiceExchangeFilterer) ParseUserLoggedOut(log types.Log) (*ServiceExchangeUserLoggedOut, error) {
	event := new(ServiceExchangeUserLoggedOut)
	if err := _ServiceExchange.contract.UnpackLog(event, "UserLoggedOut", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeUserRegisteredIterator is returned from FilterUserRegistered and is used to iterate over the raw logs and unpacked data for UserRegistered events raised by the ServiceExchange contract.
type ServiceExchangeUserRegisteredIterator struct {
	Event *ServiceExchangeUserRegistered // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeUserRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeUserRegistered)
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
		it.Event = new(ServiceExchangeUserRegistered)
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
func (it *ServiceExchangeUserRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeUserRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeUserRegistered represents a UserRegistered event raised by the ServiceExchange contract.
type ServiceExchangeUserRegistered struct {
	UserAddress common.Address
	Username    string
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUserRegistered is a free log retrieval operation binding the contract event 0x48cac28ad4dc618e15f4c2dd5e97751182f166de97b25618318b2112aa951a2f.
//
// Solidity: event UserRegistered(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) FilterUserRegistered(opts *bind.FilterOpts, userAddress []common.Address) (*ServiceExchangeUserRegisteredIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "UserRegistered", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeUserRegisteredIterator{contract: _ServiceExchange.contract, event: "UserRegistered", logs: logs, sub: sub}, nil
}

// WatchUserRegistered is a free log subscription operation binding the contract event 0x48cac28ad4dc618e15f4c2dd5e97751182f166de97b25618318b2112aa951a2f.
//
// Solidity: event UserRegistered(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) WatchUserRegistered(opts *bind.WatchOpts, sink chan<- *ServiceExchangeUserRegistered, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "UserRegistered", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeUserRegistered)
				if err := _ServiceExchange.contract.UnpackLog(event, "UserRegistered", log); err != nil {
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

// ParseUserRegistered is a log parse operation binding the contract event 0x48cac28ad4dc618e15f4c2dd5e97751182f166de97b25618318b2112aa951a2f.
//
// Solidity: event UserRegistered(address indexed userAddress, string username)
func (_ServiceExchange *ServiceExchangeFilterer) ParseUserRegistered(log types.Log) (*ServiceExchangeUserRegistered, error) {
	event := new(ServiceExchangeUserRegistered)
	if err := _ServiceExchange.contract.UnpackLog(event, "UserRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ServiceExchangeWorkCompletedIterator is returned from FilterWorkCompleted and is used to iterate over the raw logs and unpacked data for WorkCompleted events raised by the ServiceExchange contract.
type ServiceExchangeWorkCompletedIterator struct {
	Event *ServiceExchangeWorkCompleted // Event containing the contract specifics and raw log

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
func (it *ServiceExchangeWorkCompletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ServiceExchangeWorkCompleted)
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
		it.Event = new(ServiceExchangeWorkCompleted)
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
func (it *ServiceExchangeWorkCompletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ServiceExchangeWorkCompletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ServiceExchangeWorkCompleted represents a WorkCompleted event raised by the ServiceExchange contract.
type ServiceExchangeWorkCompleted struct {
	Id       *big.Int
	Provider common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWorkCompleted is a free log retrieval operation binding the contract event 0xf2063f41103e70b2ce51ce8728d30addd447c937a45db5098291a80d419ea366.
//
// Solidity: event WorkCompleted(uint256 id, address provider)
func (_ServiceExchange *ServiceExchangeFilterer) FilterWorkCompleted(opts *bind.FilterOpts) (*ServiceExchangeWorkCompletedIterator, error) {

	logs, sub, err := _ServiceExchange.contract.FilterLogs(opts, "WorkCompleted")
	if err != nil {
		return nil, err
	}
	return &ServiceExchangeWorkCompletedIterator{contract: _ServiceExchange.contract, event: "WorkCompleted", logs: logs, sub: sub}, nil
}

// WatchWorkCompleted is a free log subscription operation binding the contract event 0xf2063f41103e70b2ce51ce8728d30addd447c937a45db5098291a80d419ea366.
//
// Solidity: event WorkCompleted(uint256 id, address provider)
func (_ServiceExchange *ServiceExchangeFilterer) WatchWorkCompleted(opts *bind.WatchOpts, sink chan<- *ServiceExchangeWorkCompleted) (event.Subscription, error) {

	logs, sub, err := _ServiceExchange.contract.WatchLogs(opts, "WorkCompleted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ServiceExchangeWorkCompleted)
				if err := _ServiceExchange.contract.UnpackLog(event, "WorkCompleted", log); err != nil {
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

// ParseWorkCompleted is a log parse operation binding the contract event 0xf2063f41103e70b2ce51ce8728d30addd447c937a45db5098291a80d419ea366.
//
// Solidity: event WorkCompleted(uint256 id, address provider)
func (_ServiceExchange *ServiceExchangeFilterer) ParseWorkCompleted(log types.Log) (*ServiceExchangeWorkCompleted, error) {
	event := new(ServiceExchangeWorkCompleted)
	if err := _ServiceExchange.contract.UnpackLog(event, "WorkCompleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

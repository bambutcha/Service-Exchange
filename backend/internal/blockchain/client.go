package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"service-exchange/internal/config"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	conn         *ethclient.Client
	contractAddr common.Address
	auth         *bind.TransactOpts
	callOpts     *bind.CallOpts
}

func NewClient(cfg *config.Config) (*Client, error) {
	if cfg.RPCURL == "" {
		return nil, fmt.Errorf("RPC_URL is empty")
	}
	// Логируем URL для отладки
	fmt.Printf("[DEBUG] Connecting to RPC: %s\n", cfg.RPCURL)
	conn, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to dial RPC URL %s: %w", cfg.RPCURL, err)
	}
	fmt.Printf("[DEBUG] Connected to RPC: %s\n", cfg.RPCURL)

	contractAddr := common.HexToAddress(cfg.ContractAddress)

	var auth *bind.TransactOpts
	if cfg.PrivateKey != "" {
		privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(cfg.PrivateKey, "0x"))
		if err != nil {
			return nil, err
		}

		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			return nil, err
		}
		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
		nonce, err := conn.PendingNonceAt(context.Background(), fromAddress)
		if err != nil {
			return nil, err
		}

		chainID, err := conn.ChainID(context.Background())
		if err != nil {
			return nil, err
		}

		auth, err = bind.NewKeyedTransactorWithChainID(privateKey, chainID)
		if err != nil {
			return nil, err
		}
		auth.Nonce = big.NewInt(int64(nonce))
		auth.Value = big.NewInt(0)
		auth.GasLimit = uint64(300000)
		gasPrice, err := conn.SuggestGasPrice(context.Background())
		if err != nil {
			return nil, err
		}
		auth.GasPrice = gasPrice
	}

	return &Client{
		conn:         conn,
		contractAddr: contractAddr,
		auth:         auth,
		callOpts:     &bind.CallOpts{Context: context.Background()},
	}, nil
}

func (c *Client) SetAuth(privateKeyHex string) error {
	// Нормализуем приватный ключ: убираем пробелы, префикс 0x
	key := strings.TrimSpace(privateKeyHex)
	key = strings.TrimPrefix(key, "0x")
	
	// Проверяем длину (должно быть 64 символа для 256 бит)
	if len(key) != 64 {
		return fmt.Errorf("invalid private key length: got %d, expected 64 hex characters (256 bits)", len(key))
	}
	
	privateKey, err := crypto.HexToECDSA(key)
	if err != nil {
		return fmt.Errorf("invalid private key format: %w", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return err
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := c.conn.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return err
	}

	chainID, err := c.conn.ChainID(context.Background())
	if err != nil {
		return err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return err
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)
	auth.GasLimit = uint64(300000)
	gasPrice, err := c.conn.SuggestGasPrice(context.Background())
	if err != nil {
		return err
	}
	auth.GasPrice = gasPrice

	c.auth = auth
	c.callOpts = &bind.CallOpts{Context: context.Background(), From: fromAddress}
	return nil
}

func (c *Client) GetContractAddress() common.Address {
	return c.contractAddr
}

func (c *Client) GetClient() *ethclient.Client {
	return c.conn
}

func (c *Client) GetAuth() *bind.TransactOpts {
	return c.auth
}

func (c *Client) GetCallOpts() *bind.CallOpts {
	return c.callOpts
}

func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

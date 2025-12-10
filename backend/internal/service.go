package internal

import (
	"context"
	"math/big"
	"net/http"
	"service-exchange/internal/blockchain"
	"service-exchange/internal/models"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	bc *blockchain.Client
}

func NewServiceHandler(bc *blockchain.Client) *ServiceHandler {
	return &ServiceHandler{bc: bc}
}

func (h *ServiceHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	// Обновляем nonce перед транзакцией
	auth := h.bc.GetAuth()
	if auth != nil && auth.From != (common.Address{}) {
		nonce, err := h.bc.GetClient().PendingNonceAt(context.Background(), auth.From)
		if err == nil {
			auth.Nonce = big.NewInt(int64(nonce))
		}
		gasPrice, err := h.bc.GetClient().SuggestGasPrice(context.Background())
		if err == nil {
			auth.GasPrice = gasPrice
		}
	}

	tx, err := contract.Register(auth, req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	tx, err := contract.Login(h.bc.GetAuth(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) Logout(c *gin.Context) {
	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	auth := h.bc.GetAuth()
	if auth != nil && auth.From != (common.Address{}) {
		nonce, err := h.bc.GetClient().PendingNonceAt(context.Background(), auth.From)
		if err == nil {
			auth.Nonce = big.NewInt(int64(nonce))
		}
		gasPrice, err := h.bc.GetClient().SuggestGasPrice(context.Background())
		if err == nil {
			auth.GasPrice = gasPrice
		}
	}

	tx, err := contract.Logout(auth)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) GetStatus(c *gin.Context) {
	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	result, err := contract.GetMyStatus(h.bc.GetCallOpts())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.UserStatus{
		IsRegistered: result.IsRegistered,
		IsLoggedIn:   result.IsLoggedIn,
		Username:     result.Username,
		Balance:      result.Balance.String(),
	})
}

func (h *ServiceHandler) PostService(c *gin.Context) {
	var req models.PostServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	price, ok := new(big.Int).SetString(req.Price, 10)
	if !ok {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid price"})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	tx, err := contract.PostService(h.bc.GetAuth(), req.Description, price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) StartOrder(c *gin.Context) {
	serviceIDStr := c.Param("id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid service ID"})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	tx, err := contract.StartOrder(h.bc.GetAuth(), big.NewInt(int64(serviceID)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) GetAvailableServices(c *gin.Context) {
	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	serviceIDs, err := contract.GetAvailableServices(h.bc.GetCallOpts())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	services := make([]models.Service, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		svc, err := contract.Services(h.bc.GetCallOpts(), id)
		if err != nil {
			continue
		}
		services = append(services, models.Service{
			ID:          id.String(),
			Description: svc.Description,
			Provider:    svc.Provider.Hex(),
			Client:      svc.Client.Hex(),
			Price:       svc.Price.String(),
			Status:      statusToString(svc.Status),
			CreatedAt:   svc.CreatedAt.String(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"services": services})
}

func (h *ServiceHandler) GetMyServices(c *gin.Context) {
	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	serviceIDs, err := contract.GetMyServices(h.bc.GetCallOpts())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	services := make([]models.Service, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		svc, err := contract.Services(h.bc.GetCallOpts(), id)
		if err != nil {
			continue
		}
		services = append(services, models.Service{
			ID:          id.String(),
			Description: svc.Description,
			Provider:    svc.Provider.Hex(),
			Client:      svc.Client.Hex(),
			Price:       svc.Price.String(),
			Status:      statusToString(svc.Status),
			CreatedAt:   svc.CreatedAt.String(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"services": services})
}

func (h *ServiceHandler) GetMyOrders(c *gin.Context) {
	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	serviceIDs, err := contract.GetMyOrders(h.bc.GetCallOpts())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	services := make([]models.Service, 0, len(serviceIDs))
	for _, id := range serviceIDs {
		svc, err := contract.Services(h.bc.GetCallOpts(), id)
		if err != nil {
			continue
		}
		services = append(services, models.Service{
			ID:          id.String(),
			Description: svc.Description,
			Provider:    svc.Provider.Hex(),
			Client:      svc.Client.Hex(),
			Price:       svc.Price.String(),
			Status:      statusToString(svc.Status),
			CreatedAt:   svc.CreatedAt.String(),
		})
	}

	c.JSON(http.StatusOK, gin.H{"services": services})
}

func (h *ServiceHandler) CompleteWork(c *gin.Context) {
	serviceIDStr := c.Param("id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid service ID"})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	auth := h.bc.GetAuth()
	if auth != nil && auth.From != (common.Address{}) {
		nonce, err := h.bc.GetClient().PendingNonceAt(context.Background(), auth.From)
		if err == nil {
			auth.Nonce = big.NewInt(int64(nonce))
		}
		gasPrice, err := h.bc.GetClient().SuggestGasPrice(context.Background())
		if err == nil {
			auth.GasPrice = gasPrice
		}
	}

	tx, err := contract.CompleteWork(auth, big.NewInt(int64(serviceID)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) ConfirmAndPay(c *gin.Context) {
	serviceIDStr := c.Param("id")
	serviceID, err := strconv.ParseUint(serviceIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid service ID"})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	auth := h.bc.GetAuth()
	if auth != nil && auth.From != (common.Address{}) {
		nonce, err := h.bc.GetClient().PendingNonceAt(context.Background(), auth.From)
		if err == nil {
			auth.Nonce = big.NewInt(int64(nonce))
		}
		gasPrice, err := h.bc.GetClient().SuggestGasPrice(context.Background())
		if err == nil {
			auth.GasPrice = gasPrice
		}
	}

	tx, err := contract.ConfirmAndPay(auth, big.NewInt(int64(serviceID)))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func (h *ServiceHandler) GiveTokens(c *gin.Context) {
	var req models.GiveTokensRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	privateKey := c.GetHeader("X-Private-Key")
	if privateKey == "" {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Private key required"})
		return
	}

	if err := h.bc.SetAuth(privateKey); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	contract, err := blockchain.NewServiceExchange(h.bc.GetContractAddress(), h.bc.GetClient())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	toAddress := common.HexToAddress(req.To)
	amount, ok := new(big.Int).SetString(req.Amount, 10)
	if !ok {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid amount"})
		return
	}

	auth := h.bc.GetAuth()
	if auth != nil && auth.From != (common.Address{}) {
		nonce, err := h.bc.GetClient().PendingNonceAt(context.Background(), auth.From)
		if err == nil {
			auth.Nonce = big.NewInt(int64(nonce))
		}
		gasPrice, err := h.bc.GetClient().SuggestGasPrice(context.Background())
		if err == nil {
			auth.GasPrice = gasPrice
		}
	}

	tx, err := contract.GiveTokens(auth, toAddress, amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"txHash": tx.Hash().Hex()})
}

func statusToString(status uint8) string {
	switch status {
	case 0:
		return "Available"
	case 1:
		return "InProgress"
	case 2:
		return "Completed"
	case 3:
		return "Paid"
	default:
		return "Unknown"
	}
}


package models

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type PostServiceRequest struct {
	Description string `json:"description" binding:"required"`
	Price       string `json:"price" binding:"required"`
}

type Service struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Provider    string `json:"provider"`
	Client      string `json:"client"`
	Price       string `json:"price"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
}

type UserStatus struct {
	IsRegistered bool   `json:"isRegistered"`
	IsLoggedIn   bool   `json:"isLoggedIn"`
	Username     string `json:"username"`
	Balance      string `json:"balance"`
}

type Transaction struct {
	ServiceID string `json:"serviceId"`
	Amount    string `json:"amount"`
	IsProvider bool  `json:"isProvider"`
}

type GiveTokensRequest struct {
	To     string `json:"to" binding:"required"`
	Amount string `json:"amount" binding:"required"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}


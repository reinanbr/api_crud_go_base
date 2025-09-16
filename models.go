package main

import (
	"time"
)

// User representa um usuário no sistema
type User struct {
	ID           int     `json:"id" db:"id"`
	Username     string  `json:"username" db:"username"`
	PasswordHash string  `json:"-" db:"password_hash"` // "-" para não incluir no JSON
	Balance      float64 `json:"balance" db:"balance"`
}

// Transaction representa uma transação financeira
type Transaction struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Type      string    `json:"type" db:"type"` // "buy" ou "sell"
	Amount    float64   `json:"amount" db:"amount"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
}

// RegisterRequest representa o payload para registro de usuário
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginRequest representa o payload para login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse representa a resposta do login
type LoginResponse struct {
	Token   string `json:"token"`
	User    User   `json:"user"`
	Message string `json:"message"`
}

// TransactionRequest representa o payload para transações
type TransactionRequest struct {
	Amount float64 `json:"amount"`
}

// BalanceResponse representa a resposta do saldo
type BalanceResponse struct {
	Balance float64 `json:"balance"`
	UserID  int     `json:"user_id"`
}

// ErrorResponse representa uma resposta de erro
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// SuccessResponse representa uma resposta de sucesso
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// API representa a estrutura principal da API
type API struct {
	db *Database
}

// NewAPI cria uma nova instância da API
func NewAPI(db *Database) *API {
	return &API{db: db}
}

// respondJSON envia uma resposta JSON
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError envia uma resposta de erro JSON
func respondError(w http.ResponseWriter, status int, message string) {
	response := ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	}
	respondJSON(w, status, response)
}

// RegisterHandler manipula o registro de novos usuários
// POST /register
func (api *API) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Validações básicas
	if strings.TrimSpace(req.Username) == "" {
		respondError(w, http.StatusBadRequest, "Username é obrigatório")
		return
	}

	if len(req.Password) < 6 {
		respondError(w, http.StatusBadRequest, "Senha deve ter pelo menos 6 caracteres")
		return
	}

	// Verifica se o usuário já existe
	if _, err := api.db.GetUserByUsername(req.Username); err == nil {
		respondError(w, http.StatusConflict, "Username já existe")
		return
	}

	// Gera o hash da senha
	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		log.Printf("Erro ao gerar hash da senha: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro interno do servidor")
		return
	}

	// Cria o usuário
	user := &User{
		Username:     req.Username,
		PasswordHash: passwordHash,
		Balance:      0.0, // Saldo inicial é zero
	}

	if err := api.db.CreateUser(user); err != nil {
		log.Printf("Erro ao criar usuário: %v", err)
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			respondError(w, http.StatusConflict, "Username já existe")
		} else {
			respondError(w, http.StatusInternalServerError, "Erro ao criar usuário")
		}
		return
	}

	// Resposta de sucesso
	response := SuccessResponse{
		Message: "Usuário criado com sucesso",
		Data: map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"balance":  user.Balance,
		},
	}

	respondJSON(w, http.StatusCreated, response)
}

// LoginHandler manipula o login de usuários
// POST /login
func (api *API) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Validações básicas
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		respondError(w, http.StatusBadRequest, "Username e senha são obrigatórios")
		return
	}

	// Busca o usuário no banco de dados
	user, err := api.db.GetUserByUsername(req.Username)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Credenciais inválidas")
		return
	}

	// Verifica a senha
	if err := CheckPassword(req.Password, user.PasswordHash); err != nil {
		respondError(w, http.StatusUnauthorized, "Credenciais inválidas")
		return
	}

	// Gera o token JWT
	token, err := GenerateJWT(user)
	if err != nil {
		log.Printf("Erro ao gerar token JWT: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro interno do servidor")
		return
	}

	// Resposta de sucesso
	response := LoginResponse{
		Token: token,
		User: User{
			ID:       user.ID,
			Username: user.Username,
			Balance:  user.Balance,
		},
		Message: "Login realizado com sucesso",
	}

	respondJSON(w, http.StatusOK, response)
}

// BalanceHandler retorna o saldo do usuário logado
// GET /balance
func (api *API) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	// Extrai o ID do usuário do request (adicionado pelo middleware)
	userID, err := GetUserIDFromRequest(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Usuário não autenticado")
		return
	}

	// Busca o usuário no banco de dados
	user, err := api.db.GetUserByID(userID)
	if err != nil {
		log.Printf("Erro ao buscar usuário: %v", err)
		respondError(w, http.StatusNotFound, "Usuário não encontrado")
		return
	}

	// Resposta de sucesso
	response := BalanceResponse{
		Balance: user.Balance,
		UserID:  user.ID,
	}

	respondJSON(w, http.StatusOK, response)
}

// BuyHandler registra uma compra
// POST /buy
func (api *API) BuyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	// Extrai o ID do usuário do request
	userID, err := GetUserIDFromRequest(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Usuário não autenticado")
		return
	}

	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Validações
	if req.Amount <= 0 {
		respondError(w, http.StatusBadRequest, "Valor deve ser maior que zero")
		return
	}

	// Cria a transação (que já valida o saldo e atualiza atomicamente)
	transaction, err := api.db.CreateTransaction(userID, "buy", req.Amount)
	if err != nil {
		log.Printf("Erro ao criar transação de compra: %v", err)
		if strings.Contains(err.Error(), "saldo insuficiente") {
			respondError(w, http.StatusBadRequest, "Saldo insuficiente")
		} else {
			respondError(w, http.StatusInternalServerError, "Erro ao processar compra")
		}
		return
	}

	// Busca o saldo atualizado
	user, err := api.db.GetUserByID(userID)
	if err != nil {
		log.Printf("Erro ao buscar saldo atualizado: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro ao buscar saldo atualizado")
		return
	}

	// Resposta de sucesso
	response := SuccessResponse{
		Message: "Compra realizada com sucesso",
		Data: map[string]interface{}{
			"transaction":  transaction,
			"new_balance":  user.Balance,
			"amount_spent": req.Amount,
		},
	}

	respondJSON(w, http.StatusOK, response)
}

// SellHandler registra uma venda
// POST /sell
func (api *API) SellHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	// Extrai o ID do usuário do request
	userID, err := GetUserIDFromRequest(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Usuário não autenticado")
		return
	}

	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	// Validações
	if req.Amount <= 0 {
		respondError(w, http.StatusBadRequest, "Valor deve ser maior que zero")
		return
	}

	// Cria a transação de venda
	transaction, err := api.db.CreateTransaction(userID, "sell", req.Amount)
	if err != nil {
		log.Printf("Erro ao criar transação de venda: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro ao processar venda")
		return
	}

	// Busca o saldo atualizado
	user, err := api.db.GetUserByID(userID)
	if err != nil {
		log.Printf("Erro ao buscar saldo atualizado: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro ao buscar saldo atualizado")
		return
	}

	// Resposta de sucesso
	response := SuccessResponse{
		Message: "Venda realizada com sucesso",
		Data: map[string]interface{}{
			"transaction":   transaction,
			"new_balance":   user.Balance,
			"amount_earned": req.Amount,
		},
	}

	respondJSON(w, http.StatusOK, response)
}

// TransactionsHandler retorna o histórico de transações do usuário
// GET /transactions
func (api *API) TransactionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	// Extrai o ID do usuário do request
	userID, err := GetUserIDFromRequest(r)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "Usuário não autenticado")
		return
	}

	// Busca as transações do usuário
	transactions, err := api.db.GetTransactionsByUserID(userID)
	if err != nil {
		log.Printf("Erro ao buscar transações: %v", err)
		respondError(w, http.StatusInternalServerError, "Erro ao buscar histórico de transações")
		return
	}

	// Resposta de sucesso
	response := SuccessResponse{
		Message: "Histórico de transações recuperado com sucesso",
		Data: map[string]interface{}{
			"transactions": transactions,
			"total":        len(transactions),
		},
	}

	respondJSON(w, http.StatusOK, response)
}

// HealthHandler endpoint de saúde da API
// GET /health
func (api *API) HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Método não permitido")
		return
	}

	response := map[string]interface{}{
		"status":    "ok",
		"message":   "API está funcionando",
		"timestamp": time.Now().UnixMilli(),
	}

	respondJSON(w, http.StatusOK, response)
}

// jsonTime retorna o timestamp atual em milissegundos
func jsonTime() int64 {
	return time.Now().UnixMilli()
}

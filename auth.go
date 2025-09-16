package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Chave secreta para assinar os tokens JWT (em produção, isso deve vir de variável de ambiente)
var jwtSecret = []byte("sua-chave-secreta-super-segura-aqui")

// Claims customizadas para o JWT
type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// HashPassword gera um hash da senha usando bcrypt
func HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("erro ao gerar hash da senha: %v", err)
	}
	return string(hashedBytes), nil
}

// CheckPassword verifica se a senha corresponde ao hash
func CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// GenerateJWT gera um token JWT para o usuário
func GenerateJWT(user *User) (string, error) {
	// Define as claims do token
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Token expira em 24 horas
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "api-crud-go",
			Subject:   fmt.Sprintf("%d", user.ID),
		},
	}

	// Cria o token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Assina o token com a chave secreta
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", fmt.Errorf("erro ao assinar token: %v", err)
	}

	return tokenString, nil
}

// ValidateJWT valida um token JWT e retorna as claims
func ValidateJWT(tokenString string) (*Claims, error) {
	claims := &Claims{}

	// Parse do token
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Verifica se o método de assinatura é o esperado
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de assinatura inesperado: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("erro ao fazer parse do token: %v", err)
	}

	// Verifica se o token é válido
	if !token.Valid {
		return nil, fmt.Errorf("token inválido")
	}

	return claims, nil
}

// ExtractTokenFromHeader extrai o token JWT do header Authorization
func ExtractTokenFromHeader(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("header Authorization não encontrado")
	}

	// Verifica se o header tem o formato "Bearer <token>"
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("formato de Authorization inválido")
	}

	return parts[1], nil
}

// JWTMiddleware é um middleware que valida tokens JWT
func JWTMiddleware(next http.HandlerFunc, db *Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extrai o token do header
		tokenString, err := ExtractTokenFromHeader(r)
		if err != nil {
			http.Error(w, fmt.Sprintf("Token não fornecido: %v", err), http.StatusUnauthorized)
			return
		}

		// Valida o token
		claims, err := ValidateJWT(tokenString)
		if err != nil {
			http.Error(w, fmt.Sprintf("Token inválido: %v", err), http.StatusUnauthorized)
			return
		}

		// Verifica se o usuário ainda existe no banco de dados
		_, err = db.GetUserByID(claims.UserID)
		if err != nil {
			http.Error(w, "Usuário não encontrado", http.StatusUnauthorized)
			return
		}

		// Adiciona as claims ao contexto da requisição
		// Como o Go não tem um sistema de contexto integrado no http.Request,
		// vamos usar um método simples para passar o userID
		r.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
		r.Header.Set("X-Username", claims.Username)

		// Chama o próximo handler
		next.ServeHTTP(w, r)
	}
}

// GetUserIDFromRequest extrai o ID do usuário do request (adicionado pelo middleware)
func GetUserIDFromRequest(r *http.Request) (int, error) {
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		return 0, fmt.Errorf("ID do usuário não encontrado no request")
	}

	var userID int
	_, err := fmt.Sscanf(userIDStr, "%d", &userID)
	if err != nil {
		return 0, fmt.Errorf("erro ao converter ID do usuário: %v", err)
	}

	return userID, nil
}

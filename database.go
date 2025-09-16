package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Database representa a conexão com o banco de dados
type Database struct {
	db *sql.DB
}

// NewDatabase cria uma nova instância do banco de dados
func NewDatabase(dbPath string) (*Database, error) {
	// Configurações otimizadas para SQLite
	connectionString := dbPath + "?_journal_mode=WAL&_synchronous=NORMAL&_cache_size=10000&_temp_store=memory&_busy_timeout=5000"

	db, err := sql.Open("sqlite3", connectionString)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco de dados: %v", err)
	}

	// Configurações de pool de conexões para melhor concorrência
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(0)

	// Testa a conexão
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao conectar com banco de dados: %v", err)
	}

	database := &Database{db: db}

	// Executa as migrations
	if err := database.migrate(); err != nil {
		return nil, fmt.Errorf("erro ao executar migrations: %v", err)
	}

	return database, nil
}

// migrate executa as migrations do banco de dados
func (d *Database) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			balance REAL DEFAULT 0.0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('buy', 'sell')),
			amount REAL NOT NULL,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_timestamp ON transactions(timestamp)`,
	}

	for _, query := range queries {
		if _, err := d.db.Exec(query); err != nil {
			return fmt.Errorf("erro ao executar query de migração: %v", err)
		}
	}

	log.Println("Migrations executadas com sucesso")
	return nil
}

// CreateUser cria um novo usuário no banco de dados
func (d *Database) CreateUser(user *User) error {
	query := `INSERT INTO users (username, password_hash, balance) VALUES (?, ?, ?)`
	result, err := d.db.Exec(query, user.Username, user.PasswordHash, user.Balance)
	if err != nil {
		return fmt.Errorf("erro ao criar usuário: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("erro ao obter ID do usuário criado: %v", err)
	}

	user.ID = int(id)
	return nil
}

// GetUserByUsername busca um usuário pelo username
func (d *Database) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	query := `SELECT id, username, password_hash, balance FROM users WHERE username = ?`

	err := d.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Balance,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("usuário não encontrado")
		}
		return nil, fmt.Errorf("erro ao buscar usuário: %v", err)
	}

	return user, nil
}

// GetUserByID busca um usuário pelo ID
func (d *Database) GetUserByID(id int) (*User, error) {
	user := &User{}
	query := `SELECT id, username, password_hash, balance FROM users WHERE id = ?`

	err := d.db.QueryRow(query, id).Scan(
		&user.ID, &user.Username, &user.PasswordHash, &user.Balance,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("usuário não encontrado")
		}
		return nil, fmt.Errorf("erro ao buscar usuário: %v", err)
	}

	return user, nil
}

// UpdateUserBalance atualiza o saldo do usuário
func (d *Database) UpdateUserBalance(userID int, newBalance float64) error {
	query := `UPDATE users SET balance = ? WHERE id = ?`
	_, err := d.db.Exec(query, newBalance, userID)
	if err != nil {
		return fmt.Errorf("erro ao atualizar saldo: %v", err)
	}
	return nil
}

// CreateTransaction cria uma nova transação e atualiza o saldo do usuário
// Esta função garante atomicidade usando transações do banco de dados
func (d *Database) CreateTransaction(userID int, transactionType string, amount float64) (*Transaction, error) {
	// Inicia uma transação IMMEDIATE para reduzir lock contention
	tx, err := d.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("erro ao iniciar transação: %v", err)
	}
	defer tx.Rollback() // Rollback caso algo dê errado

	// Executar PRAGMA para otimizar a transação
	if _, err := tx.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return nil, fmt.Errorf("erro ao configurar busy_timeout: %v", err)
	}

	// Busca o saldo atual do usuário
	var currentBalance float64
	query := `SELECT balance FROM users WHERE id = ?`
	err = tx.QueryRow(query, userID).Scan(&currentBalance)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar saldo atual: %v", err)
	}

	// Calcula o novo saldo baseado no tipo de transação
	var newBalance float64
	if transactionType == "buy" {
		if currentBalance < amount {
			return nil, fmt.Errorf("saldo insuficiente")
		}
		newBalance = currentBalance - amount
	} else if transactionType == "sell" {
		newBalance = currentBalance + amount
	} else {
		return nil, fmt.Errorf("tipo de transação inválido")
	}

	// Atualiza o saldo do usuário
	updateQuery := `UPDATE users SET balance = ? WHERE id = ?`
	_, err = tx.Exec(updateQuery, newBalance, userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao atualizar saldo: %v", err)
	}

	// Cria a transação
	insertQuery := `INSERT INTO transactions (user_id, type, amount, timestamp) VALUES (?, ?, ?, ?)`
	now := time.Now()
	result, err := tx.Exec(insertQuery, userID, transactionType, amount, now)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar transação: %v", err)
	}

	transactionID, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("erro ao obter ID da transação: %v", err)
	}

	// Commit da transação
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("erro ao confirmar transação: %v", err)
	}

	// Retorna a transação criada
	transaction := &Transaction{
		ID:        int(transactionID),
		UserID:    userID,
		Type:      transactionType,
		Amount:    amount,
		Timestamp: now,
	}

	return transaction, nil
}

// GetTransactionsByUserID busca todas as transações de um usuário
func (d *Database) GetTransactionsByUserID(userID int) ([]Transaction, error) {
	query := `SELECT id, user_id, type, amount, timestamp FROM transactions WHERE user_id = ? ORDER BY timestamp DESC`

	rows, err := d.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar transações: %v", err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		err := rows.Scan(&t.ID, &t.UserID, &t.Type, &t.Amount, &t.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear transação: %v", err)
		}
		transactions = append(transactions, t)
	}

	return transactions, nil
}

// Close fecha a conexão com o banco de dados
func (d *Database) Close() error {
	return d.db.Close()
}

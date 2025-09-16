package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"
)

func main() {
	// Configura o logger
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Conecta com o banco de dados
	db, err := NewDatabase("./api_crud.db")
	if err != nil {
		log.Fatalf("Erro ao conectar com o banco de dados: %v", err)
	}
	defer db.Close()

	log.Println("Banco de dados conectado com sucesso")

	// Cria a instância da API
	api := NewAPI(db)

	// Configura as rotas usando Gorilla Mux
	router := mux.NewRouter()

	// Middleware para CORS (Cross-Origin Resource Sharing)
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Headers CORS
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			// Chama o próximo handler
			next.ServeHTTP(w, r)
		})
	})

	// Middleware para logging das requisições
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
			next.ServeHTTP(w, r)
		})
	})

	// Rotas públicas (sem autenticação)
	router.HandleFunc("/register", api.RegisterHandler)
	router.HandleFunc("/login", api.LoginHandler)
	router.HandleFunc("/health", api.HealthHandler)

	// Rotas protegidas (com autenticação JWT)
	router.HandleFunc("/balance", JWTMiddleware(api.BalanceHandler, db))
	router.HandleFunc("/buy", JWTMiddleware(api.BuyHandler, db))
	router.HandleFunc("/sell", JWTMiddleware(api.SellHandler, db))
	router.HandleFunc("/transactions", JWTMiddleware(api.TransactionsHandler, db))

	// Rota para servir arquivos estáticos (opcional)
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	// Porta do servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Configura o servidor HTTP
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Canal para capturar sinais do sistema
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Goroutine para iniciar o servidor
	go func() {
		log.Printf("Servidor iniciado na porta %s", port)
		log.Printf("Acesse: http://localhost:%s", port)
		log.Println("Endpoints disponíveis:")
		log.Println("  POST   /register     - Registrar novo usuário")
		log.Println("  POST   /login        - Fazer login")
		log.Println("  GET    /health       - Verificar saúde da API")
		log.Println("  GET    /balance      - Consultar saldo (autenticado)")
		log.Println("  POST   /buy          - Realizar compra (autenticado)")
		log.Println("  POST   /sell         - Realizar venda (autenticado)")
		log.Println("  GET    /transactions - Histórico de transações (autenticado)")
		log.Println("---")
		log.Println("Para parar o servidor, pressione Ctrl+C")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro ao iniciar servidor: %v", err)
		}
	}()

	// Espera por sinal de interrupção
	<-sigChan
	log.Println("\nRecebido sinal de interrupção, parando servidor...")

	// Graceful shutdown (não implementado aqui para simplicidade)
	log.Println("Servidor parado")
}

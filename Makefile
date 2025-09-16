# Makefile para API CRUD Go

# Variáveis
APP_NAME=api_crud_go_base
GO_VERSION=1.21
PORT=8080

# Comandos de build
.PHONY: build
build:
	@echo "🔨 Compilando aplicação..."
	go build -o $(APP_NAME)
	@echo "✅ Compilação concluída!"

.PHONY: run
run:
	@echo "🚀 Executando aplicação..."
	go run .

.PHONY: dev
dev:
	@echo "🔧 Executando em modo desenvolvimento com auto-reload..."
	@command -v air >/dev/null 2>&1 || { echo "Instalando air para auto-reload..."; go install github.com/cosmtrek/air@latest; }
	air

.PHONY: clean
clean:
	@echo "🧹 Limpando arquivos gerados..."
	rm -f $(APP_NAME)
	rm -f api_crud.db
	@echo "✅ Limpeza concluída!"

.PHONY: deps
deps:
	@echo "📦 Baixando dependências..."
	go mod tidy
	go mod download
	@echo "✅ Dependências atualizadas!"

.PHONY: test
test:
	@echo "🧪 Executando testes da aplicação..."
	go test -v ./...

.PHONY: test-api
test-api:
	@echo "🚀 Executando testes da API..."
	@if ! pgrep -f $(APP_NAME) > /dev/null; then \
		echo "❌ API não está rodando. Execute 'make run' primeiro!"; \
		exit 1; \
	fi
	./test_api.sh

.PHONY: start-background
start-background: build
	@echo "🚀 Iniciando API em background..."
	nohup ./$(APP_NAME) > api.log 2>&1 &
	@echo "✅ API iniciada em background (PID: $$!)"
	@echo "📄 Logs em: api.log"

.PHONY: stop
stop:
	@echo "🛑 Parando API..."
	@pkill -f $(APP_NAME) || echo "Nenhum processo encontrado"
	@echo "✅ API parada!"

.PHONY: restart
restart: stop start-background

.PHONY: logs
logs:
	@echo "📄 Mostrando logs da API..."
	tail -f api.log

.PHONY: install-tools
install-tools:
	@echo "🔧 Instalando ferramentas de desenvolvimento..."
	go install github.com/cosmtrek/air@latest
	@echo "✅ Ferramentas instaladas!"

.PHONY: format
format:
	@echo "📝 Formatando código..."
	go fmt ./...
	@echo "✅ Código formatado!"

.PHONY: lint
lint:
	@echo "🔍 Executando linter..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "Instalando golangci-lint..."; go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; }
	golangci-lint run
	@echo "✅ Linting concluído!"

.PHONY: db-reset
db-reset:
	@echo "🗃️ Resetando banco de dados..."
	rm -f api_crud.db
	@echo "✅ Banco de dados resetado!"

.PHONY: docker-build
docker-build:
	@echo "🐳 Construindo imagem Docker..."
	docker build -t $(APP_NAME) .
	@echo "✅ Imagem Docker criada!"

.PHONY: docker-run
docker-run:
	@echo "🐳 Executando container Docker..."
	docker run -p $(PORT):$(PORT) --name $(APP_NAME)-container $(APP_NAME)

.PHONY: help
help:
	@echo "🚀 API CRUD Go - Comandos disponíveis:"
	@echo ""
	@echo "📦 Build e Execução:"
	@echo "  make build          - Compilar aplicação"
	@echo "  make run            - Executar aplicação"
	@echo "  make dev            - Executar com auto-reload"
	@echo "  make start-background - Iniciar em background"
	@echo "  make stop           - Parar aplicação"
	@echo "  make restart        - Reiniciar aplicação"
	@echo ""
	@echo "🧪 Testes:"
	@echo "  make test           - Executar testes unitários"
	@echo "  make test-api       - Testar endpoints da API"
	@echo ""
	@echo "🔧 Desenvolvimento:"
	@echo "  make deps           - Atualizar dependências"
	@echo "  make format         - Formatar código"
	@echo "  make lint           - Executar linter"
	@echo "  make install-tools  - Instalar ferramentas dev"
	@echo ""
	@echo "🗃️ Banco de Dados:"
	@echo "  make db-reset       - Resetar banco SQLite"
	@echo ""
	@echo "🐳 Docker:"
	@echo "  make docker-build   - Construir imagem Docker"
	@echo "  make docker-run     - Executar container"
	@echo ""
	@echo "🧹 Utilitários:"
	@echo "  make clean          - Limpar arquivos gerados"
	@echo "  make logs           - Mostrar logs da API"
	@echo "  make help           - Mostrar esta ajuda"

# Comando padrão
.DEFAULT_GOAL := help

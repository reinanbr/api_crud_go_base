# API CRUD Go com Teste de Carga Gatling

Este projeto implementa uma API REST completa em Go com autenticação JWT, banco de dados SQLite e teste de carga usando Gatling.

## 📋 Funcionalidades

- **API REST** com endpoints CRUD para usuários e transações
- **Autenticação JWT** para rotas protegidas
- **Banco de dados SQLite** com transações atômicas
- **Validação de dados** e tratamento de erros
- **Teste de carga** para 10.000 registros simultâneos
- **Middleware** de CORS e logging

## 🛠️ Tecnologias Utilizadas

### Backend (Go)
- **Go 1.21+**
- **Gorilla Mux** - Router HTTP robusto
- **SQLite3** - Banco de dados leve
- **JWT (golang-jwt/jwt)** - Autenticação por tokens
- **bcrypt** - Hash de senhas

### Teste de Carga
- **Gatling** - Framework de teste de performance

## 📊 Modelos de Dados

### User
```go
type User struct {
    ID           int     `json:"id"`
    Username     string  `json:"username"`
    PasswordHash string  `json:"-"`
    Balance      float64 `json:"balance"`
}
```

### Transaction
```go
type Transaction struct {
    ID        int       `json:"id"`
    UserID    int       `json:"user_id"`
    Type      string    `json:"type"` // "buy" ou "sell"
    Amount    float64   `json:"amount"`
    Timestamp time.Time `json:"timestamp"`
}
```

## 🚀 Configuração e Instalação

### Pré-requisitos
- Go 1.21 ou superior
- Git
- Gatling (para testes de carga)

### 1. Clonar e Configurar o Projeto

```bash
# Navegar para o diretório do projeto
cd /home/jezuis/Desktop/std/apis/go/api_crud_go_base

# Baixar dependências
go mod tidy

# Verificar se tudo está funcionando
go build -o api_crud_go_base
```

### 2. Executar a Aplicação

```bash
# Executar a aplicação
go run .

# Ou executar o binário compilado
./api_crud_go_base
```

A API estará disponível em: `http://localhost:8080`

### 3. Testar os Endpoints

#### Endpoints Públicos

**Verificar saúde da API:**
```bash
curl -X GET http://localhost:8080/health
```

**Registrar novo usuário:**
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username": "usuario1", "password": "senha123"}'
```

**Fazer login:**
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username": "usuario1", "password": "senha123"}'
```

#### Endpoints Protegidos (com JWT)

**Consultar saldo:**
```bash
curl -X GET http://localhost:8080/balance \
  -H "Authorization: Bearer SEU_TOKEN_JWT_AQUI"
```

**Realizar venda (adicionar saldo):**
```bash
curl -X POST http://localhost:8080/sell \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer SEU_TOKEN_JWT_AQUI" \
  -d '{"amount": 100.0}'
```

**Realizar compra (debitar saldo):**
```bash
curl -X POST http://localhost:8080/buy \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer SEU_TOKEN_JWT_AQUI" \
  -d '{"amount": 50.0}'
```

**Consultar histórico de transações:**
```bash
curl -X GET http://localhost:8080/transactions \
  -H "Authorization: Bearer SEU_TOKEN_JWT_AQUI"
```

## 📈 Teste de Carga com Gatling

### Instalação do Gatling

#### Ubuntu/Debian:
```bash
# Instalar Java (necessário para Gatling)
sudo apt update
sudo apt install openjdk-11-jdk

# Baixar Gatling
wget https://repo1.maven.org/maven2/io/gatling/highcharts/gatling-charts-highcharts-bundle/3.9.5/gatling-charts-highcharts-bundle-3.9.5-bundle.zip

# Extrair
unzip gatling-charts-highcharts-bundle-3.9.5-bundle.zip
cd gatling-charts-highcharts-bundle-3.9.5
```

#### macOS (com Homebrew):
```bash
brew install gatling
```

### Executar o Teste de Carga

1. **Certifique-se de que a API está rodando:**
```bash
go run .
```

2. **Copiar os arquivos de teste para o diretório do Gatling:**
```bash
# Copiar para o diretório de simulações do Gatling
cp gatling/*.scala /path/to/gatling/user-files/simulations/
```

3. **Executar o teste focado em registros (10.000 usuários):**
```bash
# Navegar para o diretório do Gatling
cd /path/to/gatling

# Executar teste de registro
./bin/gatling.sh -s computerdatabase.RegisterOnlyLoadTest
```

4. **Executar o teste completo (opcional):**
```bash
./bin/gatling.sh -s computerdatabase.ApiCrudLoadTest
```

### Cenários de Teste

#### Teste Principal: RegisterOnlyLoadTest
- **Objetivo:** 10.000 registros simultâneos
- **Duração:** 30 segundos
- **Validações:** 
  - Status HTTP 200/201
  - Taxa de sucesso > 95%
  - Tempo de resposta médio < 5s

#### Teste Completo: ApiCrudLoadTest
- **Fluxo:** Registro → Login → Consulta saldo → Venda → Compra → Histórico
- **Usuários:** 1.000 (configurável)
- **Duração:** 60 segundos

### Interpretação dos Resultados

O Gatling gerará um relatório HTML detalhado com:
- **Tempo de resposta** (mínimo, máximo, médio, percentis)
- **Taxa de transferência** (requests/segundo)
- **Taxa de erro** (%)
- **Gráficos** de performance ao longo do tempo

## 🗂️ Estrutura do Projeto

```
api_crud_go_base/
├── go.mod                    # Dependências do Go
├── main.go                   # Servidor principal e rotas
├── models.go                 # Definições de structs e tipos
├── database.go               # Camada de banco de dados
├── auth.go                   # Autenticação JWT e middleware
├── handlers.go               # Handlers dos endpoints
├── gatling/                  # Scripts de teste de carga
│   ├── ApiCrudLoadTest.scala
│   └── RegisterOnlyLoadTest.scala
├── api_crud.db              # Banco SQLite (criado automaticamente)
└── README.md                # Esta documentação
```

## 🔧 Configuração do Banco de Dados

O banco SQLite é criado automaticamente com as seguintes tabelas:

```sql
-- Tabela de usuários
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    balance REAL DEFAULT 0.0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tabela de transações
CREATE TABLE transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    type TEXT NOT NULL CHECK(type IN ('buy', 'sell')),
    amount REAL NOT NULL,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);
```

## 🔐 Segurança

- **Senhas hasheadas** com bcrypt (custo 12)
- **Tokens JWT** com expiração de 24 horas
- **Validação de entrada** em todos os endpoints
- **Middleware de autenticação** para rotas protegidas
- **Transações atômicas** no banco de dados

## ⚡ Performance e Otimizações

- **Índices** nas colunas mais consultadas
- **Transações de banco** para operações atômicas
- **Connection pooling** do SQLite
- **CORS configurado** para desenvolvimento
- **Middleware de logging** para monitoramento

## 🐛 Tratamento de Erros

A API possui tratamento robusto de erros com:
- **Códigos HTTP apropriados**
- **Mensagens de erro descritivas**
- **Logging detalhado** para debug
- **Validação de dados** de entrada

## 📝 Variáveis de Ambiente

```bash
# Porta do servidor (padrão: 8080)
export PORT=8080

# Em produção, configure uma chave JWT segura
export JWT_SECRET="sua-chave-super-secreta-de-producao"
```

## 🚀 Deploy em Produção

Para produção, considere:

1. **Usar PostgreSQL** ao invés de SQLite
2. **Configurar HTTPS** com certificados SSL
3. **Implementar rate limiting**
4. **Usar Docker** para containerização
5. **Configurar monitoring** e logs estruturados
6. **Implementar graceful shutdown**

## 📊 Métricas Esperadas do Teste de Carga

Com a configuração atual, esperamos:
- **Throughput:** ~330 requests/segundo
- **Tempo de resposta médio:** < 2 segundos
- **Taxa de sucesso:** > 95%
- **Tempo máximo:** < 10 segundos

## 🆘 Troubleshooting

### Erro: "database is locked"
```bash
# Parar a aplicação e remover o banco
rm api_crud.db
go run .
```

### Erro: "port already in use"
```bash
# Verificar processo usando a porta
lsof -i :8080
# Matar o processo ou usar outra porta
export PORT=8081
```

### Erro no Gatling: "Connection refused"
```bash
# Verificar se a API está rodando
curl http://localhost:8080/health
```

## 👥 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature
3. Commit suas mudanças
4. Abra um Pull Request

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo LICENSE para mais detalhes.

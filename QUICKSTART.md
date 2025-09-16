# 🚀 Início Rápido - API CRUD Go

## ⚡ Executar em 30 segundos

```bash
# 1. Baixar dependências
go mod tidy

# 2. Executar API
go run .

# 3. Testar (em outro terminal)
./test_api.sh
```

## 🧪 Teste de Carga Gatling

### Pré-requisitos
- Java 11+
- Gatling 3.9+

### Executar
```bash
# 1. Iniciar API
make start-background

# 2. Instalar Gatling (se não instalado)
wget https://repo1.maven.org/maven2/io/gatling/highcharts/gatling-charts-highcharts-bundle/3.9.5/gatling-charts-highcharts-bundle-3.9.5-bundle.zip
unzip gatling-charts-highcharts-bundle-3.9.5-bundle.zip
cd gatling-charts-highcharts-bundle-3.9.5

# 3. Copiar scripts de teste
cp ../gatling/*.scala user-files/simulations/

# 4. Executar teste (10.000 registros em 30s)
./bin/gatling.sh -s computerdatabase.RegisterOnlyLoadTest
```

## 📋 Endpoints da API

| Método | Endpoint | Descrição | Autenticação |
|--------|----------|-----------|--------------|
| GET | `/health` | Status da API | ❌ |
| POST | `/register` | Registrar usuário | ❌ |
| POST | `/login` | Login | ❌ |
| GET | `/balance` | Consultar saldo | ✅ |
| POST | `/buy` | Realizar compra | ✅ |
| POST | `/sell` | Realizar venda | ✅ |
| GET | `/transactions` | Histórico | ✅ |

## 📦 Comandos Úteis

```bash
make help           # Ver todos os comandos
make run            # Executar API
make test-api       # Testar endpoints
make start-background # Executar em background
make stop           # Parar API
make clean          # Limpar arquivos
```

## 🐳 Docker

```bash
# Construir imagem
docker build -t api-crud-go .

# Executar container
docker run -p 8080:8080 api-crud-go

# Ou usar docker-compose
docker-compose up -d
```

## 📊 Resultados Esperados

- **10.000 registros** em 30 segundos
- **Taxa de sucesso** > 95%
- **Tempo médio** < 2 segundos
- **Throughput** ~330 req/s

Veja o `README.md` completo para instruções detalhadas!

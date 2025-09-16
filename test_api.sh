#!/bin/bash

# Script de teste da API CRUD Go
# Execute este script para testar todos os endpoints

echo "🚀 Iniciando testes da API CRUD Go..."
echo "========================================="

# Definir URL base
BASE_URL="http://localhost:8080"

# Cores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Função para teste com output colorido
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4
    local headers=$5
    
    echo -e "\n${YELLOW}🧪 Testando: $description${NC}"
    echo "Endpoint: $method $endpoint"
    
    if [ -n "$data" ]; then
        if [ -n "$headers" ]; then
            response=$(curl -s -w "HTTPSTATUS:%{http_code}" -X $method $BASE_URL$endpoint -H "Content-Type: application/json" -H "$headers" -d "$data")
        else
            response=$(curl -s -w "HTTPSTATUS:%{http_code}" -X $method $BASE_URL$endpoint -H "Content-Type: application/json" -d "$data")
        fi
    else
        if [ -n "$headers" ]; then
            response=$(curl -s -w "HTTPSTATUS:%{http_code}" -X $method $BASE_URL$endpoint -H "$headers")
        else
            response=$(curl -s -w "HTTPSTATUS:%{http_code}" -X $method $BASE_URL$endpoint)
        fi
    fi
    
    http_code=$(echo $response | tr -d '\n' | sed -e 's/.*HTTPSTATUS://')
    body=$(echo $response | sed -e 's/HTTPSTATUS\:.*//g')
    
    if [[ $http_code -ge 200 && $http_code -lt 300 ]]; then
        echo -e "${GREEN}✅ Sucesso ($http_code)${NC}"
    else
        echo -e "${RED}❌ Erro ($http_code)${NC}"
    fi
    
    echo "Resposta: $body" | jq '.' 2>/dev/null || echo "Resposta: $body"
    echo "----------------------------------------"
}

# Verificar se a API está rodando
echo -e "${YELLOW}🔍 Verificando se a API está rodando...${NC}"
if ! curl -s $BASE_URL/health > /dev/null; then
    echo -e "${RED}❌ API não está rodando. Execute 'go run .' primeiro!${NC}"
    exit 1
fi
echo -e "${GREEN}✅ API está rodando!${NC}"

# 1. Testar health check
test_endpoint "GET" "/health" "" "Health Check"

# 2. Registrar usuário
USERNAME="testuser_$(date +%s)"
PASSWORD="password123"
test_endpoint "POST" "/register" "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" "Registrar usuário"

# 3. Fazer login e capturar token
echo -e "\n${YELLOW}🔑 Fazendo login e capturando token...${NC}"
login_response=$(curl -s -X POST $BASE_URL/login -H "Content-Type: application/json" -d "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}")
TOKEN=$(echo $login_response | jq -r '.token' 2>/dev/null)

if [ "$TOKEN" != "null" ] && [ -n "$TOKEN" ]; then
    echo -e "${GREEN}✅ Token obtido com sucesso!${NC}"
    echo "Token: ${TOKEN:0:50}..."
else
    echo -e "${RED}❌ Erro ao obter token${NC}"
    echo "Resposta do login: $login_response"
    exit 1
fi

# 4. Testar endpoints autenticados
test_endpoint "GET" "/balance" "" "Consultar saldo" "Authorization: Bearer $TOKEN"

test_endpoint "POST" "/sell" "{\"amount\":100.50}" "Realizar venda (+100.50)" "Authorization: Bearer $TOKEN"

test_endpoint "GET" "/balance" "" "Consultar saldo após venda" "Authorization: Bearer $TOKEN"

test_endpoint "POST" "/buy" "{\"amount\":30.25}" "Realizar compra (-30.25)" "Authorization: Bearer $TOKEN"

test_endpoint "GET" "/balance" "" "Consultar saldo após compra" "Authorization: Bearer $TOKEN"

test_endpoint "GET" "/transactions" "" "Histórico de transações" "Authorization: Bearer $TOKEN"

# 5. Testar casos de erro
echo -e "\n${YELLOW}🚨 Testando casos de erro...${NC}"

test_endpoint "POST" "/register" "{\"username\":\"$USERNAME\",\"password\":\"$PASSWORD\"}" "Registrar usuário duplicado (deve falhar)"

test_endpoint "POST" "/login" "{\"username\":\"$USERNAME\",\"password\":\"senhaerrada\"}" "Login com senha errada (deve falhar)"

test_endpoint "GET" "/balance" "" "Acessar endpoint protegido sem token (deve falhar)"

test_endpoint "POST" "/buy" "{\"amount\":10000}" "Compra com valor maior que saldo (deve falhar)" "Authorization: Bearer $TOKEN"

echo -e "\n${GREEN}🎉 Testes concluídos!${NC}"
echo -e "Usuário criado para testes: ${YELLOW}$USERNAME${NC}"

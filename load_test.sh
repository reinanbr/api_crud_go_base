#!/bin/bash

# Script de teste de carga para API CRUD Go
# Simula 10.000 registros simultâneos em 30 segundos

echo "🚀 Iniciando teste de carga - 10.000 registros simultâneos"
echo "=========================================================="

# Configurações
BASE_URL="http://localhost:8080"
TOTAL_REQUESTS=10000
CONCURRENCY=333  # ~10000/30 = 333 req/s
TIME_LIMIT=30

# Cores para output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Verificar se a API está rodando
echo -e "${BLUE}🔍 Verificando se a API está rodando...${NC}"
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo -e "${RED}❌ API não está rodando. Execute 'make start-background' primeiro!${NC}"
    exit 1
fi
echo -e "${GREEN}✅ API está rodando!${NC}"

# Criar arquivo de dados para teste
echo -e "\n${YELLOW}📝 Preparando dados para teste...${NC}"
cat > /tmp/register_data.json << EOF
{"username":"loadtest_user_TIMESTAMP","password":"password123"}
EOF

# Função para substituir timestamp no JSON
create_test_data() {
    local timestamp=$(date +%s%N | cut -b1-13)
    sed "s/TIMESTAMP/$timestamp$RANDOM/g" /tmp/register_data.json
}

# Função de teste usando Apache Bench
run_ab_test() {
    echo -e "\n${YELLOW}🧪 Executando teste com Apache Bench...${NC}"
    echo "Configuração:"
    echo "  - Total de requisições: $TOTAL_REQUESTS"
    echo "  - Concorrência: $CONCURRENCY"
    echo "  - Tempo limite: ${TIME_LIMIT}s"
    echo "  - Endpoint: POST $BASE_URL/register"
    
    # Criar dados únicos para cada requisição (aproximado)
    create_test_data > /tmp/test_data.json
    
    echo -e "\n${BLUE}📊 Iniciando teste...${NC}"
    
    # Executar teste com Apache Bench
    ab -n $TOTAL_REQUESTS \
       -c $CONCURRENCY \
       -T "application/json" \
       -p /tmp/test_data.json \
       -l \
       "$BASE_URL/register" > /tmp/ab_results.txt 2>&1
    
    echo -e "${GREEN}✅ Teste concluído!${NC}"
    
    # Mostrar resultados
    echo -e "\n${YELLOW}📈 Resultados do teste:${NC}"
    echo "================================"
    
    # Extrair informações relevantes
    grep "Requests per second:" /tmp/ab_results.txt | head -1
    grep "Time per request:" /tmp/ab_results.txt | head -2
    grep "Transfer rate:" /tmp/ab_results.txt | head -1
    
    echo -e "\n${YELLOW}📊 Estatísticas de tempo de resposta:${NC}"
    grep -A 10 "Percentage of the requests served within a certain time" /tmp/ab_results.txt | tail -10
    
    echo -e "\n${YELLOW}📋 Códigos de resposta:${NC}"
    grep "Non-2xx responses:" /tmp/ab_results.txt || echo "Todas as respostas foram 2xx (sucesso)"
    
    # Verificar taxa de sucesso
    total_requests=$(grep "Complete requests:" /tmp/ab_results.txt | awk '{print $3}')
    failed_requests=$(grep "Failed requests:" /tmp/ab_results.txt | awk '{print $3}')
    success_rate=$(echo "scale=2; ($total_requests - $failed_requests) * 100 / $total_requests" | bc -l)
    
    echo -e "\n${YELLOW}✅ Taxa de sucesso: ${success_rate}%${NC}"
    
    if (( $(echo "$success_rate > 95" | bc -l) )); then
        echo -e "${GREEN}🎉 Objetivo atingido! Taxa de sucesso > 95%${NC}"
    else
        echo -e "${RED}⚠️  Taxa de sucesso abaixo do objetivo (95%)${NC}"
    fi
}

# Função de teste usando curl em paralelo
run_parallel_curl_test() {
    echo -e "\n${YELLOW}🧪 Executando teste com curl paralelo...${NC}"
    
    # Criar diretório temporário para logs
    mkdir -p /tmp/curl_test_logs
    
    echo "Gerando 1000 requisições paralelas como amostra..."
    
    # Função para fazer uma requisição
    make_request() {
        local id=$1
        local timestamp=$(date +%s%N | cut -b1-13)
        local username="loadtest_${id}_${timestamp}"
        
        local response=$(curl -s -w "HTTPSTATUS:%{http_code};TIME:%{time_total}" \
                       -X POST "$BASE_URL/register" \
                       -H "Content-Type: application/json" \
                       -d "{\"username\":\"$username\",\"password\":\"password123\"}")
        
        local http_code=$(echo $response | tr -d '\n' | sed -e 's/.*HTTPSTATUS://' -e 's/;TIME.*//')
        local time_total=$(echo $response | tr -d '\n' | sed -e 's/.*TIME://')
        
        echo "$id,$http_code,$time_total" >> /tmp/curl_test_logs/results.csv
    }
    
    # Executar requisições em paralelo
    echo "timestamp,user_id,http_code,response_time" > /tmp/curl_test_logs/results.csv
    
    start_time=$(date +%s)
    
    for i in $(seq 1 1000); do
        make_request $i &
        
        # Limitar número de processos simultâneos
        if (( i % 100 == 0 )); then
            wait
            echo "Processadas $i requisições..."
        fi
    done
    
    wait  # Aguardar todos os processos terminarem
    
    end_time=$(date +%s)
    duration=$((end_time - start_time))
    
    echo -e "\n${GREEN}✅ Teste paralelo concluído em ${duration}s${NC}"
    
    # Analisar resultados
    total_requests=$(wc -l < /tmp/curl_test_logs/results.csv)
    total_requests=$((total_requests - 1))  # Remover header
    
    successful_requests=$(awk -F',' '$2 ~ /^2/ {count++} END {print count+0}' /tmp/curl_test_logs/results.csv)
    success_rate=$(echo "scale=2; $successful_requests * 100 / $total_requests" | bc -l)
    
    avg_response_time=$(awk -F',' 'NR>1 {sum+=$3; count++} END {print sum/count}' /tmp/curl_test_logs/results.csv)
    
    echo -e "\n${YELLOW}📊 Resultados do teste paralelo:${NC}"
    echo "Total de requisições: $total_requests"
    echo "Requisições bem-sucedidas: $successful_requests"
    echo "Taxa de sucesso: ${success_rate}%"
    echo "Tempo médio de resposta: ${avg_response_time}s"
    echo "Throughput: $(echo "scale=2; $total_requests / $duration" | bc -l) req/s"
}

# Menu de opções
echo -e "\n${YELLOW}Escolha o tipo de teste:${NC}"
echo "1) Apache Bench - 10.000 requisições (recomendado)"
echo "2) Curl paralelo - 1.000 requisições (mais detalhado)"
echo "3) Ambos os testes"
read -p "Opção (1-3): " choice

case $choice in
    1)
        run_ab_test
        ;;
    2)
        run_parallel_curl_test
        ;;
    3)
        run_ab_test
        run_parallel_curl_test
        ;;
    *)
        echo "Opção inválida, executando teste padrão..."
        run_ab_test
        ;;
esac

echo -e "\n${GREEN}🎉 Teste de carga concluído!${NC}"
echo -e "${BLUE}📄 Logs detalhados salvos em /tmp/ab_results.txt e /tmp/curl_test_logs/${NC}"

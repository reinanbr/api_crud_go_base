#!/usr/bin/env python3
"""
Teste de carga para API CRUD Go
Simula 10.000 registros simultâneos com dados únicos
"""

import asyncio
import aiohttp
import time
import statistics
import json
from concurrent.futures import ThreadPoolExecutor
import threading

class LoadTester:
    def __init__(self, base_url="http://localhost:8080", max_concurrent=500):
        self.base_url = base_url
        self.max_concurrent = max_concurrent
        self.results = []
        self.lock = threading.Lock()
        
    async def make_request(self, session, user_id):
        """Faz uma requisição de registro"""
        url = f"{self.base_url}/register"
        username = f"loadtest_user_{user_id}_{int(time.time() * 1000000)}"
        data = {
            "username": username,
            "password": "password123"
        }
        
        start_time = time.time()
        try:
            async with session.post(url, json=data) as response:
                response_time = time.time() - start_time
                content = await response.text()
                
                with self.lock:
                    self.results.append({
                        'user_id': user_id,
                        'status_code': response.status,
                        'response_time': response_time,
                        'success': 200 <= response.status < 300,
                        'content_length': len(content)
                    })
                
                return {
                    'user_id': user_id,
                    'status_code': response.status,
                    'response_time': response_time,
                    'success': 200 <= response.status < 300
                }
                
        except Exception as e:
            response_time = time.time() - start_time
            with self.lock:
                self.results.append({
                    'user_id': user_id,
                    'status_code': 0,
                    'response_time': response_time,
                    'success': False,
                    'error': str(e)
                })
            return {
                'user_id': user_id,
                'status_code': 0,
                'response_time': response_time,
                'success': False,
                'error': str(e)
            }

    async def run_load_test(self, total_requests=10000, duration_seconds=30):
        """Executa o teste de carga"""
        print(f"🚀 Iniciando teste de carga asyncio")
        print(f"📊 Configuração:")
        print(f"   - Total de requisições: {total_requests}")
        print(f"   - Duração alvo: {duration_seconds}s")
        print(f"   - Concorrência máxima: {self.max_concurrent}")
        print(f"   - Endpoint: POST {self.base_url}/register")
        
        # Verificar se API está funcionando
        try:
            async with aiohttp.ClientSession() as session:
                async with session.get(f"{self.base_url}/health") as response:
                    if response.status != 200:
                        print("❌ API não está respondendo corretamente")
                        return
                    print("✅ API está funcionando")
        except Exception as e:
            print(f"❌ Erro ao conectar com API: {e}")
            return
        
        # Configurar semáforo para limitar concorrência
        semaphore = asyncio.Semaphore(self.max_concurrent)
        
        async def controlled_request(session, user_id):
            async with semaphore:
                return await self.make_request(session, user_id)
        
        start_time = time.time()
        
        # Criar sessão HTTP
        connector = aiohttp.TCPConnector(limit=self.max_concurrent, limit_per_host=self.max_concurrent)
        timeout = aiohttp.ClientTimeout(total=60)
        
        async with aiohttp.ClientSession(connector=connector, timeout=timeout) as session:
            # Criar tarefas
            tasks = []
            for i in range(total_requests):
                task = asyncio.create_task(controlled_request(session, i + 1))
                tasks.append(task)
                
                # Controlar taxa de criação de tarefas
                if (i + 1) % 1000 == 0:
                    await asyncio.sleep(0.1)  # Pequena pausa a cada 1000 tarefas
            
            print(f"\n📤 Enviando {len(tasks)} requisições...")
            
            # Executar todas as tarefas
            await asyncio.gather(*tasks, return_exceptions=True)
        
        end_time = time.time()
        total_duration = end_time - start_time
        
        # Analisar resultados
        self.analyze_results(total_duration)
    
    def analyze_results(self, duration):
        """Analisa e exibe os resultados do teste"""
        print(f"\n📊 RESULTADOS DO TESTE DE CARGA")
        print("=" * 50)
        
        total_requests = len(self.results)
        successful_requests = sum(1 for r in self.results if r['success'])
        failed_requests = total_requests - successful_requests
        
        success_rate = (successful_requests / total_requests) * 100 if total_requests > 0 else 0
        throughput = total_requests / duration if duration > 0 else 0
        
        response_times = [r['response_time'] for r in self.results]
        
        print(f"⏱️  Duração total: {duration:.2f}s")
        print(f"📈 Total de requisições: {total_requests}")
        print(f"✅ Requisições bem-sucedidas: {successful_requests}")
        print(f"❌ Requisições falharam: {failed_requests}")
        print(f"📊 Taxa de sucesso: {success_rate:.2f}%")
        print(f"🚀 Throughput: {throughput:.2f} req/s")
        
        if response_times:
            print(f"\n⏰ TEMPOS DE RESPOSTA:")
            print(f"   Mínimo: {min(response_times):.3f}s")
            print(f"   Máximo: {max(response_times):.3f}s")
            print(f"   Médio: {statistics.mean(response_times):.3f}s")
            print(f"   Mediana: {statistics.median(response_times):.3f}s")
            
            if len(response_times) > 1:
                print(f"   Desvio padrão: {statistics.stdev(response_times):.3f}s")
            
            # Percentis
            sorted_times = sorted(response_times)
            n = len(sorted_times)
            print(f"\n📊 PERCENTIS:")
            for p in [50, 75, 90, 95, 99]:
                idx = int((p / 100) * n) - 1
                if idx >= 0:
                    print(f"   {p}%: {sorted_times[idx]:.3f}s")
        
        # Análise de códigos de status
        status_codes = {}
        for r in self.results:
            code = r['status_code']
            status_codes[code] = status_codes.get(code, 0) + 1
        
        print(f"\n📋 CÓDIGOS DE RESPOSTA:")
        for code, count in sorted(status_codes.items()):
            percentage = (count / total_requests) * 100
            if code == 201:
                status = "✅ Created"
            elif code == 200:
                status = "✅ OK"
            elif code == 409:
                status = "⚠️  Conflict (username duplicado)"
            elif code == 0:
                status = "❌ Connection Error"
            else:
                status = "❓ Other"
            print(f"   {code}: {count} ({percentage:.1f}%) - {status}")
        
        # Validação dos objetivos
        print(f"\n🎯 VALIDAÇÃO DOS OBJETIVOS:")
        if success_rate >= 95:
            print(f"✅ Taxa de sucesso: {success_rate:.2f}% (≥ 95%)")
        else:
            print(f"❌ Taxa de sucesso: {success_rate:.2f}% (< 95%)")
        
        avg_response_time = statistics.mean(response_times) if response_times else 0
        if avg_response_time <= 2.0:
            print(f"✅ Tempo médio de resposta: {avg_response_time:.3f}s (≤ 2.0s)")
        else:
            print(f"❌ Tempo médio de resposta: {avg_response_time:.3f}s (> 2.0s)")
        
        if throughput >= 300:
            print(f"✅ Throughput: {throughput:.2f} req/s (≥ 300 req/s)")
        else:
            print(f"⚠️  Throughput: {throughput:.2f} req/s (< 300 req/s)")

def main():
    print("🧪 Teste de Carga Python - API CRUD Go")
    print("=" * 40)
    
    # Opções de teste
    print("\nEscolha o tipo de teste:")
    print("1) Teste rápido - 1.000 requisições")
    print("2) Teste médio - 5.000 requisições") 
    print("3) Teste completo - 10.000 requisições (como solicitado)")
    
    try:
        choice = input("Opção (1-3): ").strip()
        
        configs = {
            '1': (1000, 500),
            '2': (5000, 500),
            '3': (10000, 500)
        }
        
        if choice in configs:
            total_requests, max_concurrent = configs[choice]
        else:
            print("Opção inválida, usando teste completo...")
            total_requests, max_concurrent = 10000, 500
        
        tester = LoadTester(max_concurrent=max_concurrent)
        asyncio.run(tester.run_load_test(total_requests=total_requests))
        
    except KeyboardInterrupt:
        print("\n⚠️ Teste interrompido pelo usuário")
    except Exception as e:
        print(f"\n❌ Erro durante o teste: {e}")

if __name__ == "__main__":
    main()

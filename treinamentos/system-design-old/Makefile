# ============================================================
# System Design on AWS - Makefile
# ============================================================
# Uso: make <comando>
# ============================================================

.PHONY: setup install install-go site lab-go lab0 lab0-test lab0-go lab0-test-go lab1-sync lab1-async lab1-compare lab1-sync-go lab1-async-go lab1-compare-go lab2-strong-go lab2-eventual-go lab2-compare-go lab3-go lab4-single lab4-scaled lab4-down lab4-go lab4-bench-go lab5-go lab5-test-go lab6-go redis-up redis-down lab7-session-go lab7-pubsub-go lab7-leaderboard-go lab7-rate-limit-go lab7-cdn-go lab8-auth-go lab8-rate-limit-go lab8-tenant-go lab9-metrics-go lab9-logging-go lab9-tracing-go test-labs-go projeto-up projeto-down help clean

PYTHON = python3
PIP = pip
GO = go
GO_LABS_DIR = labs-golang
PORT ?= 8765
export GOCACHE := /tmp/system-design-go-build-cache

# --- Setup ---
setup:
	chmod +x setup.sh && ./setup.sh

install:
	$(PIP) install -r requirements.txt

install-go:
	find $(GO_LABS_DIR) -name go.mod -execdir $(GO) mod download \;

site:
	$(PYTHON) -m http.server $(PORT)

lab-go:
	cd $(GO_LABS_DIR) && $(GO) run ./$(LAB)

# --- Fase 0: Fundamentos dos 7 Pilares ---
lab0:
	uvicorn labs.lab_00_monolito:app --host 0.0.0.0 --port 8000 --workers 1

lab0-test:
	$(PYTHON) labs/lab_00_load_test.py $(CLIENTS) $(REQUESTS)

lab0-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_00_monolito

lab0-test-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_00_load_test $(CLIENTS) $(REQUESTS)

lab0-test-light:
	$(PYTHON) labs/lab_00_load_test.py 10 5

lab0-test-medium:
	$(PYTHON) labs/lab_00_load_test.py 50 5

lab0-test-heavy:
	$(PYTHON) labs/lab_00_load_test.py 200 5

# --- Fase 1: Comunicacao ---
lab1-sync:
	uvicorn labs.lab_01_sincrono:app --port 8001 --workers 1

lab1-async:
	uvicorn labs.lab_01_assincrono:app --port 8002 --workers 1

lab1-compare:
	$(PYTHON) labs/lab_01_comparacao.py

lab1-sync-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_01_sincrono

lab1-async-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_01_assincrono

lab1-compare-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_01_comparacao

# --- Fase 2: Consistencia ---
lab2-strong-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_02_strong_consistency

lab2-eventual-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_02_eventual_consistency

lab2-compare-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_02_comparacao

# --- Fase 3: Disponibilidade, Confiabilidade e Tolerancia a Falhas ---
lab3-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_03_escudo

# --- Fase 4: Escalabilidade (Docker) ---
lab4-single:
	cd labs && docker compose -f lab_04_docker-compose-single.yml up --build

lab4-scaled:
	cd labs && docker compose -f lab_04_docker-compose-scaled.yml up --build

lab4-down:
	cd labs && docker compose -f lab_04_docker-compose-single.yml down 2>/dev/null; \
	cd labs && docker compose -f lab_04_docker-compose-scaled.yml down 2>/dev/null

lab4-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_04_app

lab4-bench-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_04_benchmark $(REQUESTS) $(CONCURRENCY) $(URL)

# --- Fase 5: Trade-offs e Manutenibilidade ---
lab5-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_05_cap_theorem CP

lab5-test-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_05_cap_test

# --- Fase 6: Performance e Cache ---
lab6-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_06_cache

# --- Fase 7: Redis ---
redis-up:
	docker run --name redis-lab -p 6379:6379 -d redis:7-alpine

redis-down:
	docker stop redis-lab && docker rm redis-lab

lab7-session-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_07_session_store

lab7-pubsub-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_07_pubsub

lab7-leaderboard-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_07_leaderboard

lab7-rate-limit-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_07_rate_limiter

lab7-cdn-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_07_mini_cdn

# --- Fase 8: Seguranca e Fronteiras de Confianca ---
lab8-auth-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_08_auth_middleware

lab8-rate-limit-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_08_rate_limiter

lab8-tenant-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_08_multi_tenant

# --- Fase 9: Observabilidade e Operacao ---
lab9-metrics-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_09_metricas

lab9-logging-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_09_structured_logging

lab9-tracing-go:
	cd $(GO_LABS_DIR) && $(GO) run ./lab_09_tracing

test-labs-go:
	find $(GO_LABS_DIR) -name go.mod -execdir $(GO) test -vet=off ./... \;

# --- Desafio Final ---
projeto-up:
	cd desafio-final/projeto && docker compose up --build

projeto-down:
	cd desafio-final/projeto && docker compose down

# --- Utilidades ---
clean:
	find . -name "*.pyc" -delete
	find . -name "__pycache__" -type d -exec rm -rf {} + 2>/dev/null || true
	find . -name "pizzaria.db" -delete 2>/dev/null || true

help:
	@echo "============================================================"
	@echo "  System Design on AWS - Comandos Disponiveis"
	@echo "============================================================"
	@echo ""
	@echo "  Setup:"
	@echo "    make setup          - Verifica ambiente e instala deps"
	@echo "    make install        - Instala dependencias Python"
	@echo "    make install-go     - Baixa dependencias Go da trilha alternativa"
	@echo "    make site           - Sobe o site em http://localhost:8765/site/"
	@echo "    make site PORT=8766 - Sobe o site em outra porta"
	@echo "    make lab-go LAB=lab_06_cache - Executa qualquer lab Go"
	@echo ""
	@echo "  Fase 0 - Fundamentos dos 7 Pilares:"
	@echo "    make lab0           - Sobe o servidor monolito (porta 8000)"
	@echo "    make lab0-go        - Sobe o servidor monolito em Go"
	@echo "    make lab0-test-light  - Load test: 10 clientes"
	@echo "    make lab0-test-medium - Load test: 50 clientes"
	@echo "    make lab0-test-heavy  - Load test: 200 clientes"
	@echo "    make lab0-test-go CLIENTS=10 REQUESTS=5 - Load test Go"
	@echo ""
	@echo "  Fase 1 - Comunicacao:"
	@echo "    make lab1-sync      - Servidor sincrono (porta 8001)"
	@echo "    make lab1-async     - Servidor assincrono (porta 8002)"
	@echo "    make lab1-compare   - Compara performance"
	@echo "    make lab1-sync-go   - Servidor sincrono em Go"
	@echo "    make lab1-async-go  - Servidor assincrono em Go"
	@echo "    make lab1-compare-go - Comparacao em Go"
	@echo ""
	@echo "  Fases 2-7 em Go:"
	@echo "    make lab2-strong-go / lab2-eventual-go / lab2-compare-go"
	@echo "    make lab3-go / lab4-go / lab4-bench-go"
	@echo "    make lab5-go / lab5-test-go / lab6-go"
	@echo "    make lab7-session-go / lab7-pubsub-go / lab7-leaderboard-go"
	@echo "    make lab7-rate-limit-go / lab7-cdn-go"
	@echo "    make lab8-auth-go / lab8-rate-limit-go / lab8-tenant-go"
	@echo "    make lab9-metrics-go / lab9-logging-go / lab9-tracing-go"
	@echo "    make test-labs-go   - Compila/testa todos os modulos Go"
	@echo ""
	@echo "  Fase 4 - Escalabilidade:"
	@echo "    make lab4-single    - Docker: 1 instancia"
	@echo "    make lab4-scaled    - Docker: 4 instancias + nginx"
	@echo ""
	@echo "  Redis (Fase 7):"
	@echo "    make redis-up       - Sobe Redis via Docker"
	@echo "    make redis-down     - Para Redis"
	@echo ""
	@echo "  Utilidades:"
	@echo "    make clean          - Remove arquivos temporarios"
	@echo "    make help           - Mostra esta ajuda"
	@echo "============================================================"

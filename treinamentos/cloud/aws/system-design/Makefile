# ============================================================
# System Design on AWS - Makefile
# ============================================================
# Uso: make <comando>
# ============================================================

.PHONY: setup lab0 lab0-test lab1-sync lab1-async lab1-compare help clean

PYTHON = python3
PIP = pip

# --- Setup ---
setup:
	chmod +x setup.sh && ./setup.sh

install:
	$(PIP) install -r requirements.txt

# --- Fase 0: O Alicerce ---
lab0:
	uvicorn labs.lab_00_monolito:app --host 0.0.0.0 --port 8000 --workers 1

lab0-test:
	$(PYTHON) labs/lab_00_load_test.py $(CLIENTS) $(REQUESTS)

lab0-test-light:
	$(PYTHON) labs/lab_00_load_test.py 10 5

lab0-test-medium:
	$(PYTHON) labs/lab_00_load_test.py 50 5

lab0-test-heavy:
	$(PYTHON) labs/lab_00_load_test.py 200 5

# --- Fase 1: A Conversa ---
lab1-sync:
	uvicorn labs.lab_01_sincrono:app --port 8001 --workers 1

lab1-async:
	uvicorn labs.lab_01_assincrono:app --port 8002 --workers 1

lab1-compare:
	$(PYTHON) labs/lab_01_comparacao.py

# --- Fase 4: O Crescimento (Docker) ---
lab4-single:
	cd labs/fase-04 && docker compose -f docker-compose-single.yml up --build

lab4-scaled:
	cd labs/fase-04 && docker compose -f docker-compose-scaled.yml up --build

lab4-down:
	cd labs/fase-04 && docker compose -f docker-compose-single.yml down 2>/dev/null; \
	cd labs/fase-04 && docker compose -f docker-compose-scaled.yml down 2>/dev/null

# --- Fase 7: Redis ---
redis-up:
	docker run --name redis-lab -p 6379:6379 -d redis:7-alpine

redis-down:
	docker stop redis-lab && docker rm redis-lab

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
	@echo ""
	@echo "  Fase 0 - O Alicerce:"
	@echo "    make lab0           - Sobe o servidor monolito (porta 8000)"
	@echo "    make lab0-test-light  - Load test: 10 clientes"
	@echo "    make lab0-test-medium - Load test: 50 clientes"
	@echo "    make lab0-test-heavy  - Load test: 200 clientes"
	@echo ""
	@echo "  Fase 1 - A Conversa:"
	@echo "    make lab1-sync      - Servidor sincrono (porta 8001)"
	@echo "    make lab1-async     - Servidor assincrono (porta 8002)"
	@echo "    make lab1-compare   - Compara performance"
	@echo ""
	@echo "  Fase 4 - O Crescimento:"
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

#!/bin/bash
# ============================================================
# System Design on AWS - Verificacao de Ambiente
# ============================================================
# Execute: chmod +x setup.sh && ./setup.sh
# ============================================================

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

ERRORS=0
WARNINGS=0

echo "============================================================"
echo "  System Design on AWS - Verificacao de Ambiente"
echo "============================================================"
echo ""

# --- Python ---
echo -n "[1/8] Python 3.10+... "
if command -v python3 &> /dev/null; then
    PY_VERSION=$(python3 -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")')
    PY_MAJOR=$(echo $PY_VERSION | cut -d. -f1)
    PY_MINOR=$(echo $PY_VERSION | cut -d. -f2)
    if [ "$PY_MAJOR" -ge 3 ] && [ "$PY_MINOR" -ge 10 ]; then
        echo -e "${GREEN}OK${NC} (Python $PY_VERSION)"
    else
        echo -e "${RED}ERRO${NC} (Python $PY_VERSION - precisa 3.10+)"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo -e "${RED}ERRO${NC} (nao encontrado)"
    ERRORS=$((ERRORS + 1))
fi

# --- Docker ---
echo -n "[2/8] Docker... "
if command -v docker &> /dev/null; then
    DOCKER_VERSION=$(docker --version | grep -oP '\d+\.\d+\.\d+' | head -1)
    echo -e "${GREEN}OK${NC} (Docker $DOCKER_VERSION)"
else
    echo -e "${RED}ERRO${NC} (nao encontrado - necessario para Labs 4, 6, 7 e Desafio Final)"
    ERRORS=$((ERRORS + 1))
fi

# --- Docker Compose ---
echo -n "[3/8] Docker Compose... "
if docker compose version &> /dev/null; then
    COMPOSE_VERSION=$(docker compose version --short 2>/dev/null || echo "v2+")
    echo -e "${GREEN}OK${NC} ($COMPOSE_VERSION)"
elif command -v docker-compose &> /dev/null; then
    COMPOSE_VERSION=$(docker-compose --version | grep -oP '\d+\.\d+\.\d+' | head -1)
    echo -e "${YELLOW}AVISO${NC} (docker-compose v1 $COMPOSE_VERSION - recomendado v2)"
    WARNINGS=$((WARNINGS + 1))
else
    echo -e "${RED}ERRO${NC} (nao encontrado)"
    ERRORS=$((ERRORS + 1))
fi

# --- AWS CLI ---
echo -n "[4/8] AWS CLI... "
if command -v aws &> /dev/null; then
    AWS_VERSION=$(aws --version 2>&1 | grep -oP 'aws-cli/\K[\d.]+')
    echo -e "${GREEN}OK${NC} (aws-cli $AWS_VERSION)"
else
    echo -e "${YELLOW}AVISO${NC} (nao encontrado - necessario para desafios com LocalStack)"
    WARNINGS=$((WARNINGS + 1))
fi

# --- Git ---
echo -n "[5/8] Git... "
if command -v git &> /dev/null; then
    GIT_VERSION=$(git --version | grep -oP '\d+\.\d+\.\d+')
    echo -e "${GREEN}OK${NC} (Git $GIT_VERSION)"
else
    echo -e "${YELLOW}AVISO${NC} (nao encontrado)"
    WARNINGS=$((WARNINGS + 1))
fi

# --- Go ---
echo -n "[6/8] Go 1.26+... "
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | grep -oP 'go\K\d+\.\d+(\.\d+)?')
    echo -e "${GREEN}OK${NC} (Go $GO_VERSION)"
else
    echo -e "${YELLOW}AVISO${NC} (nao encontrado - necessario para a trilha Go em labs-golang/)"
    WARNINGS=$((WARNINGS + 1))
fi

# --- Portas livres ---
echo -n "[7/8] Portas livres (8000-8003, 6379, 5432, 8080)... "
PORTS_IN_USE=""
for PORT in 8000 8001 8002 8003 8080 6379 5432; do
    if ss -tlnp 2>/dev/null | grep -q ":$PORT " || lsof -i :$PORT &>/dev/null; then
        PORTS_IN_USE="$PORTS_IN_USE $PORT"
    fi
done
if [ -z "$PORTS_IN_USE" ]; then
    echo -e "${GREEN}OK${NC} (todas livres)"
else
    echo -e "${YELLOW}AVISO${NC} (portas em uso:$PORTS_IN_USE)"
    WARNINGS=$((WARNINGS + 1))
fi

# --- Dependencias Python ---
echo -n "[8/8] Dependencias Python... "
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -f "$SCRIPT_DIR/requirements.txt" ]; then
    # Tenta instalar
    if pip install -r "$SCRIPT_DIR/requirements.txt" --quiet 2>/dev/null; then
        echo -e "${GREEN}OK${NC} (instaladas)"
    else
        echo -e "${YELLOW}AVISO${NC} (falha ao instalar - rode: pip install -r requirements.txt)"
        WARNINGS=$((WARNINGS + 1))
    fi
else
    echo -e "${RED}ERRO${NC} (requirements.txt nao encontrado)"
    ERRORS=$((ERRORS + 1))
fi

# --- Cria estrutura de diretorios ---
echo ""
echo "Criando estrutura de diretorios..."
mkdir -p "$SCRIPT_DIR/labs"
mkdir -p "$SCRIPT_DIR/labs-golang"
mkdir -p "$SCRIPT_DIR/exercicios"
echo -e "${GREEN}OK${NC} labs/, labs-golang/ e exercicios/ criados"

# --- Resultado ---
echo ""
echo "============================================================"
if [ $ERRORS -eq 0 ] && [ $WARNINGS -eq 0 ]; then
    echo -e "  ${GREEN}AMBIENTE PRONTO!${NC} Pode comecar pela Fase 0."
elif [ $ERRORS -eq 0 ]; then
    echo -e "  ${YELLOW}AMBIENTE OK com $WARNINGS aviso(s).${NC}"
    echo "  Os labs principais vao funcionar."
else
    echo -e "  ${RED}$ERRORS erro(s) e $WARNINGS aviso(s) encontrados.${NC}"
    echo "  Corrija os erros antes de comecar."
fi
echo "============================================================"
echo ""
echo "Proximos passos:"
echo "  1. Leia o README.md principal"
echo "  2. Comece pela Fase 0: fase-00-fundamentos-7-pilares/README.md"
echo "  3. Execute os labs na ordem"
echo "  4. Opcional: rode as versoes Go em labs-golang/"
echo ""

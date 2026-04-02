"""
LAB 0: O Monolito que Quebra
============================
Vamos criar uma API simples e bombardear ela com requests
para ver onde e como ela falha.

Feynman diria: "Para entender algo, primeiro quebre."
"""

from fastapi import FastAPI
from fastapi.responses import JSONResponse
import time
import random
import sqlite3
import os

app = FastAPI(title="Pizzaria Monolito v1")

# Simula um banco de dados
DB_PATH = "pizzaria.db"

def init_db():
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS pedidos (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            pizza TEXT NOT NULL,
            status TEXT DEFAULT 'recebido',
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    """)
    # Insere pizzas no cardapio
    cursor.execute("""
        CREATE TABLE IF NOT EXISTS cardapio (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            nome TEXT NOT NULL,
            preco REAL NOT NULL,
            tempo_preparo INTEGER NOT NULL
        )
    """)
    cursor.execute("SELECT COUNT(*) FROM cardapio")
    if cursor.fetchone()[0] == 0:
        pizzas = [
            ("Margherita", 35.90, 15),
            ("Calabresa", 39.90, 18),
            ("Quatro Queijos", 42.90, 20),
            ("Portuguesa", 44.90, 22),
            ("Frango com Catupiry", 41.90, 19),
        ]
        cursor.executemany(
            "INSERT INTO cardapio (nome, preco, tempo_preparo) VALUES (?, ?, ?)",
            pizzas
        )
    conn.commit()
    conn.close()

init_db()


@app.get("/cardapio")
def listar_cardapio():
    """Lista todas as pizzas disponiveis."""
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("SELECT nome, preco, tempo_preparo FROM cardapio")
    pizzas = [
        {"nome": row[0], "preco": row[1], "tempo_preparo_min": row[2]}
        for row in cursor.fetchall()
    ]
    conn.close()
    return {"cardapio": pizzas}


@app.post("/pedido/{pizza}")
def fazer_pedido(pizza: str):
    """
    Faz um pedido de pizza.
    PROBLEMA INTENCIONAL: Esta funcao simula processamento pesado
    (preparar a pizza leva tempo!)
    """
    # Simula o tempo de preparacao (BLOQUEANTE!)
    tempo_preparo = random.uniform(0.5, 2.0)
    time.sleep(tempo_preparo)

    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute(
        "INSERT INTO pedidos (pizza, status) VALUES (?, ?)",
        (pizza, "preparando")
    )
    pedido_id = cursor.lastrowid
    conn.commit()
    conn.close()

    return {
        "pedido_id": pedido_id,
        "pizza": pizza,
        "status": "preparando",
        "tempo_estimado": f"{tempo_preparo:.1f}s"
    }


@app.get("/pedidos")
def listar_pedidos():
    """Lista todos os pedidos."""
    conn = sqlite3.connect(DB_PATH)
    cursor = conn.cursor()
    cursor.execute("SELECT id, pizza, status, created_at FROM pedidos")
    pedidos = [
        {"id": row[0], "pizza": row[1], "status": row[2], "criado_em": row[3]}
        for row in cursor.fetchall()
    ]
    conn.close()
    return {"total": len(pedidos), "pedidos": pedidos}


@app.get("/health")
def health_check():
    """Verifica se o sistema esta saudavel."""
    return {"status": "ok", "versao": "monolito-v1"}

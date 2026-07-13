"""
LAB 3: Disponibilidade, Confiabilidade e Tolerancia a Falhas
==============================================
Simula um sistema com:
- 3 servidores de aplicacao (threads)
- 1 load balancer com health checks
- Mecanismo de failover automatico
- Medicao de disponibilidade em tempo real
"""

import threading
import time
import random
import statistics
from dataclasses import dataclass, field
from typing import Optional


# =============================================================
# PARTE 1: Servidor de Aplicacao
# =============================================================

@dataclass
class AppServer:
    """Simula um servidor de aplicacao."""
    name: str
    port: int
    is_healthy: bool = True
    is_running: bool = True
    requests_handled: int = 0
    requests_failed: int = 0
    total_response_time: float = 0.0
    _lock: threading.Lock = field(default_factory=threading.Lock)

    def handle_request(self, request_id: int) -> dict:
        """Processa uma requisicao."""
        with self._lock:
            if not self.is_running or not self.is_healthy:
                self.requests_failed += 1
                return {
                    "server": self.name,
                    "request_id": request_id,
                    "status": "ERROR",
                    "message": f"{self.name} esta fora do ar!"
                }

            # Simula tempo de processamento (10ms a 100ms)
            process_time = random.uniform(0.01, 0.1)
            time.sleep(process_time)

            self.requests_handled += 1
            self.total_response_time += process_time

            return {
                "server": self.name,
                "request_id": request_id,
                "status": "OK",
                "response_time_ms": f"{process_time*1000:.1f}ms"
            }

    def health_check(self) -> bool:
        """Retorna True se o servidor esta saudavel."""
        return self.is_running and self.is_healthy

    def kill(self):
        """Simula uma falha no servidor."""
        self.is_running = False
        print(f"\n  [FALHA] {self.name} CAIU! (simulando crash)")

    def revive(self):
        """Reinicia o servidor."""
        self.is_running = True
        self.is_healthy = True
        print(f"\n  [RECOVERY] {self.name} voltou!")

    def get_stats(self) -> dict:
        """Retorna estatisticas do servidor."""
        total = self.requests_handled + self.requests_failed
        avg_time = (self.total_response_time / self.requests_handled * 1000
                    if self.requests_handled > 0 else 0)
        return {
            "name": self.name,
            "status": "UP" if self.health_check() else "DOWN",
            "handled": self.requests_handled,
            "failed": self.requests_failed,
            "avg_response_ms": f"{avg_time:.1f}ms"
        }


# =============================================================
# PARTE 2: Load Balancer com Health Checks
# =============================================================

class LoadBalancer:
    """
    Load Balancer simples com:
    - Round-robin entre servidores saudaveis
    - Health checks periodicos
    - Failover automatico
    """

    def __init__(self, servers: list, health_check_interval: float = 1.0):
        self.servers = servers
        self.healthy_servers: list = list(servers)
        self.current_index = 0
        self.health_check_interval = health_check_interval
        self._lock = threading.Lock()
        self._running = True

        # Metricas do LB
        self.total_requests = 0
        self.successful_requests = 0
        self.failed_requests = 0
        self.failover_events = 0

        # Inicia thread de health check
        self._health_thread = threading.Thread(
            target=self._run_health_checks,
            daemon=True
        )
        self._health_thread.start()

    def _run_health_checks(self):
        """Thread que verifica a saude dos servidores periodicamente."""
        while self._running:
            with self._lock:
                previously_healthy = set(s.name for s in self.healthy_servers)
                self.healthy_servers = [s for s in self.servers if s.health_check()]
                currently_healthy = set(s.name for s in self.healthy_servers)

                # Detecta failover
                removed = previously_healthy - currently_healthy
                added = currently_healthy - previously_healthy

                for name in removed:
                    print(f"  [HEALTH CHECK] {name} removido do pool (UNHEALTHY)")
                    self.failover_events += 1
                for name in added:
                    print(f"  [HEALTH CHECK] {name} adicionado ao pool (HEALTHY)")

            time.sleep(self.health_check_interval)

    def route_request(self, request_id: int) -> dict:
        """Roteia uma requisicao para o proximo servidor saudavel."""
        with self._lock:
            self.total_requests += 1

            if not self.healthy_servers:
                self.failed_requests += 1
                return {
                    "status": "ERROR",
                    "message": "TODOS os servidores estao fora do ar!",
                    "request_id": request_id
                }

            # Round-robin
            server = self.healthy_servers[self.current_index % len(self.healthy_servers)]
            self.current_index += 1

        # Processa fora do lock (nao bloqueia outras requests)
        result = server.handle_request(request_id)

        with self._lock:
            if result["status"] == "OK":
                self.successful_requests += 1
            else:
                self.failed_requests += 1

        return result

    def get_availability(self) -> float:
        """Calcula a disponibilidade atual."""
        if self.total_requests == 0:
            return 100.0
        return (self.successful_requests / self.total_requests) * 100

    def stop(self):
        """Para o load balancer."""
        self._running = False


# =============================================================
# PARTE 3: Gerador de Carga
# =============================================================

def generate_load(lb: LoadBalancer, requests_per_second: int,
                  duration_seconds: int, results: list):
    """Gera carga constante no load balancer."""
    interval = 1.0 / requests_per_second
    request_id = 0

    end_time = time.time() + duration_seconds
    while time.time() < end_time:
        request_id += 1
        result = lb.route_request(request_id)
        results.append(result)
        time.sleep(interval)

    return results


# =============================================================
# PARTE 4: Cenarios de Teste
# =============================================================

def print_separator(title: str):
    print(f"\n{'='*60}")
    print(f"  {title}")
    print(f"{'='*60}")


def print_server_stats(servers: list):
    print(f"\n  {'Server':<12} {'Status':<8} {'Handled':<10} {'Failed':<10} {'Avg Time'}")
    print(f"  {'-'*12} {'-'*8} {'-'*10} {'-'*10} {'-'*10}")
    for s in servers:
        stats = s.get_stats()
        print(f"  {stats['name']:<12} {stats['status']:<8} "
              f"{stats['handled']:<10} {stats['failed']:<10} {stats['avg_response_ms']}")


def cenario_1_sem_redundancia():
    """Cenario 1: Servidor unico - sem redundancia."""
    print_separator("CENARIO 1: Servidor Unico (Sem Redundancia)")
    print("  Um unico servidor. Se cair, tudo para.\n")

    server = AppServer(name="Server-Solo", port=8001)
    lb = LoadBalancer([server], health_check_interval=0.5)
    results = []

    # Fase 1: trafego normal por 3 segundos
    print("  [Fase 1] Trafego normal por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 1: {lb.get_availability():.2f}%")

    # Fase 2: servidor cai, trafego continua por 3 segundos
    server.kill()
    print("  [Fase 2] Servidor caiu! Trafego continua por 3s...")

    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print_server_stats([server])
    lb.stop()

    return lb.get_availability()


def cenario_2_com_redundancia():
    """Cenario 2: 3 servidores com load balancer e failover."""
    print_separator("CENARIO 2: 3 Servidores (Com Redundancia + Failover)")
    print("  Tres servidores atras de um Load Balancer.")
    print("  Se um cair, os outros assumem automaticamente.\n")

    servers = [
        AppServer(name="Server-1", port=8001),
        AppServer(name="Server-2", port=8002),
        AppServer(name="Server-3", port=8003),
    ]
    lb = LoadBalancer(servers, health_check_interval=0.5)
    results = []

    # Fase 1: trafego normal por 3 segundos
    print("  [Fase 1] Trafego normal por 3s (3 servidores ativos)...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 1: {lb.get_availability():.2f}%")

    # Fase 2: mata 1 servidor, trafego continua
    servers[1].kill()
    time.sleep(1)  # Espera health check detectar

    print("  [Fase 2] Server-2 caiu! Trafego continua por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"  Disponibilidade apos fase 2: {lb.get_availability():.2f}%")

    # Fase 3: mata mais 1 servidor
    servers[2].kill()
    time.sleep(1)

    print("  [Fase 3] Server-3 tambem caiu! So Server-1 resta. Trafego por 3s...")
    t = threading.Thread(
        target=generate_load,
        args=(lb, 10, 3, results)
    )
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print_server_stats(servers)
    lb.stop()

    return lb.get_availability()


def cenario_3_failover_e_recovery():
    """Cenario 3: Failover + Recovery automatico."""
    print_separator("CENARIO 3: Failover + Recovery")
    print("  Servidor cai, trafego redistribui, servidor volta.\n")

    servers = [
        AppServer(name="Primary", port=8001),
        AppServer(name="Secondary", port=8002),
        AppServer(name="Tertiary", port=8003),
    ]
    lb = LoadBalancer(servers, health_check_interval=0.5)
    results = []

    # Fase 1: tudo normal
    print("  [Fase 1] Tudo normal por 2s...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    # Fase 2: mata Primary
    servers[0].kill()
    time.sleep(1)
    print("  [Fase 2] Primary caiu! Trafego por 2s com 2 servidores...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    # Fase 3: Primary volta
    servers[0].revive()
    time.sleep(1)
    print("  [Fase 3] Primary voltou! Trafego por 2s com 3 servidores...")
    t = threading.Thread(target=generate_load, args=(lb, 10, 2, results))
    t.start()
    t.join()

    print(f"\n  Disponibilidade FINAL: {lb.get_availability():.2f}%")
    print(f"  Eventos de failover: {lb.failover_events}")
    print_server_stats(servers)
    lb.stop()

    return lb.get_availability()


# =============================================================
# PARTE 5: Comparacao Final
# =============================================================

def main():
    print("\n" + "=" * 60)
    print("  LAB 3: DISPONIBILIDADE E FALHAS")
    print("  Disponibilidade, Redundancia e Failover")
    print("=" * 60)

    # Roda os 3 cenarios
    avail_1 = cenario_1_sem_redundancia()
    print()
    avail_2 = cenario_2_com_redundancia()
    print()
    avail_3 = cenario_3_failover_e_recovery()

    # Comparacao final
    print_separator("COMPARACAO FINAL")
    print(f"""
  +-----------------------------------+-------------------+
  | Cenario                           | Disponibilidade   |
  +-----------------------------------+-------------------+
  | 1 servidor (sem redundancia)      | {avail_1:>15.2f}%  |
  +-----------------------------------+-------------------+
  | 3 servidores (com failover)       | {avail_2:>15.2f}%  |
  +-----------------------------------+-------------------+
  | 3 servidores (failover+recovery)  | {avail_3:>15.2f}%  |
  +-----------------------------------+-------------------+

  Conclusao:
  - Sem redundancia, uma falha = downtime TOTAL
  - Com redundancia + failover, o sistema sobrevive a falhas
  - Com recovery, a disponibilidade se mantem proxima de 100%

  Isso e o poder do "Escudo": REDUNDANCIA + HEALTH CHECKS + FAILOVER
    """)


if __name__ == "__main__":
    main()

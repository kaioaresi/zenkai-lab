// Exercicio 05 — CRD Controller
// Dificuldade: Medio
//
// OBJETIVO:
// Estender o operator do ex_04 para que o CronBackup controller
// crie Jobs do Kubernetes quando chegar a hora do backup.
//
// REQUISITOS:
// 1. Reutilizar o CRD CronBackup do exercicio anterior
// 2. No Reconcile(), verificar se e hora de executar o backup:
//    - Comparar time.Now() com Status.NextBackup
//    - Se passou do horario, criar um Job do Kubernetes
// 3. O Job deve:
//    - Ter o nome: cronbackup-{nome}-{timestamp}
//    - Usar a imagem "postgres:16-alpine" (para pg_dump)
//    - Ter o comando: pg_dump -h {host} -U {user} {database} > /backup/dump.sql
//    - Ter owner reference apontando para o CronBackup
// 4. Apos criar o Job, atualizar o status:
//    - LastBackup = time.Now()
//    - NextBackup = proximo horario do cron
//    - BackupCount++
// 5. Implementar limpeza de backups antigos (baseado em Retention)
//    - Deletar Jobs mais antigos que Retention dias
//
// DICA:
// - Use batchv1.Job para definir o Job
// - Owner references fazem o GC automatico quando o CronBackup e deletado
// - ctrl.SetControllerReference(cronbackup, job, scheme) define o owner
// - Liste jobs com label selector para encontrar os pertencentes a este CronBackup
//
// REFERENCIA:
// Veja lab_01_operator.go (reconcileDeployment) para criar recursos filhos.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 05 — Implemente o CRD Controller!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Reutilizar CRD do ex_04
	// TODO: Implementar logica de verificacao de horario
	// TODO: Criar Job do Kubernetes com as specs corretas
	// TODO: Definir owner reference
	// TODO: Atualizar status apos criacao do Job
	// TODO: Implementar limpeza de Jobs antigos
}

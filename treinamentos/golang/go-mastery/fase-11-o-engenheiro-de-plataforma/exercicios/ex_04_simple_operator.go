// Exercicio 04 — Simple Operator
// Dificuldade: Facil
//
// OBJETIVO:
// Criar a estrutura basica de um operator que gerencia um recurso customizado
// "CronBackup". O operator deve observar o CRD e logar as acoes de reconciliacao.
//
// REQUISITOS:
// 1. Definir o CRD CronBackup com:
//    Spec:
//    - Schedule string (formato cron, ex: "0 2 * * *")
//    - Database string (nome do banco)
//    - Retention int (dias para manter backups)
//    - Storage string (destino: s3://bucket/path)
//    Status:
//    - Phase string (Pending, Active, Failed)
//    - LastBackup time.Time
//    - NextBackup time.Time
//    - BackupCount int
// 2. Implementar o Reconciler com logica basica:
//    - Logar quando um CronBackup e criado/atualizado/deletado
//    - Atualizar o status com Phase = "Active"
//    - Calcular NextBackup baseado no Schedule
// 3. Adicionar um finalizer para logar cleanup na delecao
//
// DICA:
// - Comece definindo os structs (nao precisa conectar ao cluster)
// - O reconciler pode ser testado com mocks
// - Para parsear cron, use github.com/robfig/cron/v3
//
// REFERENCIA:
// Veja lab_01_operator.go para a estrutura completa de um operator.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 04 — Implemente o Simple Operator!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir structs CronBackup, CronBackupSpec, CronBackupStatus
	// TODO: Definir CronBackupReconciler
	// TODO: Implementar metodo Reconcile()
	// TODO: Implementar handleDeletion() com finalizer
	// TODO: Demonstrar criando instancias e logando acoes
}

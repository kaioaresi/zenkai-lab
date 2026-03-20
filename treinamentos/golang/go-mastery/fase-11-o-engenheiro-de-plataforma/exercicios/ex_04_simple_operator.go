// Exercício 04 — Simple Operator
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar a estrutura básica de um operator que gerência um recurso customizado
// "CronBackup". O operator deve observar o CRD e logar as ações de reconciliação.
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
// 2. Implementar o Reconciler com lógica básica:
//    - Logar quando um CronBackup e criado/atualizado/deletado
//    - Atualizar o status com Phase = "Active"
//    - Calcular NextBackup baseado no Schedule
// 3. Adicionar um finalizer para logar cleanup na deleção
//
// DICA:
// - Comece definindo os structs (não precisa conectar ao cluster)
// - O reconciler pode ser testado com mocks
// - Para parsear cron, use github.com/robfig/cron/v3
//
// REFERENCIA:
// Veja lab_01_operator.go para a estrutura completa de um operator.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 04 — Implemente o Simple Operator!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir structs CronBackup, CronBackupSpec, CronBackupStatus
	// TODO: Definir CronBackupReconciler
	// TODO: Implementar método Reconcile()
	// TODO: Implementar handleDeletion() com finalizer
	// TODO: Demonstrar criando instancias e logando ações
}

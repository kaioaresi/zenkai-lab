// Exercício 06 — Fuzz Testing (ESQUELETO)
//
// TODO: Implemente o fuzz test abaixo.
//
// Execute: go test -fuzz=FuzzParseConfig -fuzztime=10s ex_06_fuzz.go ex_06_fuzz_test.go

package main

import "testing"

// FuzzParseConfig testa ParseConfig com inputs aleatórios
func FuzzParseConfig(f *testing.F) {
	// TODO: Adicione seed corpus — inputs conhecidos que servem como ponto de partida
	// f.Add([]byte(`{"name":"app","port":8080,"debug":false,"version":"1.0"}`))
	// f.Add([]byte(`{}`))
	// f.Add([]byte(`{"name":"","port":0}`))
	// f.Add([]byte(`invalid json`))
	// f.Add([]byte(``))
	// f.Add([]byte(`null`))
	// f.Add([]byte(`{"name":"x","port":-1}`))
	// f.Add([]byte(`{"name":"x","port":99999}`))

	// TODO: Implemente a função de fuzz
	// f.Fuzz(func(t *testing.T, data []byte) {
	//     // ParseConfig NÃO deve dar panic com NENHUM input
	//     // Erros são esperados — o importante é não crashar
	//     config, err := ParseConfig(data)
	//     if err != nil {
	//         return // Erro é ok, desde que não seja panic
	//     }
	//     // Se não deu erro, validar que os campos fazem sentido
	//     if config.Name == "" {
	//         t.Error("ParseConfig retornou sucesso mas Name está vazio")
	//     }
	//     if config.Port < 1 || config.Port > 65535 {
	//         t.Errorf("ParseConfig retornou sucesso mas Port=%d é inválido", config.Port)
	//     }
	// })
}

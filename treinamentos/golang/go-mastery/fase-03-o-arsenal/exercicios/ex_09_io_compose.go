// Exercício 09 — Composição de io.Reader/io.Writer
// Objetivo: Construir um pipeline de processamento usando io.TeeReader,
// io.MultiWriter e transformações de dados
//
// Execute: go run ex_09_io_compose.go
//
// Requisitos:
//   1. Pipeline: ler dados → contar bytes → transformar → escrever
//
//   2. Implementar countingReader (wrapper de io.Reader que conta bytes lidos):
//      - type countingReader struct { reader io.Reader; count int64 }
//      - func (cr *countingReader) Read(p []byte) (int, error)
//
//   3. Implementar uppercaseWriter (wrapper de io.Writer que converte para uppercase):
//      - type uppercaseWriter struct { writer io.Writer }
//      - func (uw *uppercaseWriter) Write(p []byte) (int, error)
//
//   4. Pipeline completo:
//      a. Criar input com strings.NewReader
//      b. Envolver com countingReader para contar bytes
//      c. Usar io.TeeReader para copiar para um log buffer
//      d. Ler tudo do TeeReader
//      e. Escrever resultado via io.MultiWriter para:
//         - Um buffer de saída (bytes.Buffer)
//         - O uppercaseWriter wrapping outro buffer
//
//   5. Exibir:
//      - Bytes lidos
//      - Conteúdo do log (cópia via TeeReader)
//      - Saída normal
//      - Saída uppercase
//
// Saída esperada:
//   === Pipeline de IO ===
//   Input:     "hello world from go io pipeline"
//   Bytes:     30
//   Log (tee): "hello world from go io pipeline"
//   Output:    "hello world from go io pipeline"
//   Upper:     "HELLO WORLD FROM GO IO PIPELINE"
//
// Dicas:
//   - countingReader.Read: chama reader.Read e soma n ao count
//   - uppercaseWriter.Write: bytes.ToUpper(p) antes de escrever
//   - io.TeeReader(reader, writer) — tudo lido também é escrito
//   - io.MultiWriter(w1, w2) — escreve em ambos simultaneamente
//   - io.ReadAll para consumir um reader inteiro

package main

import (
	"fmt"
)

// TODO: type countingReader struct { ... }
// TODO: func (cr *countingReader) Read(p []byte) (int, error) { ... }

// TODO: type uppercaseWriter struct { ... }
// TODO: func (uw *uppercaseWriter) Write(p []byte) (int, error) { ... }

func main() {
	fmt.Println("=== Pipeline de IO ===\n")

	// TODO: Criar input reader
	// TODO: Envolver com countingReader
	// TODO: Criar TeeReader com log buffer
	// TODO: Ler tudo
	// TODO: Escrever via MultiWriter para output + uppercaseWriter
	// TODO: Exibir resultados

	fmt.Println("Implementar o pipeline de IO!")
}

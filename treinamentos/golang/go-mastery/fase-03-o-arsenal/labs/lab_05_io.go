// Lab 05 — io.Reader e io.Writer em Go
// Objetivo: Dominar as interfaces fundamentais de I/O — io.Reader, io.Writer,
// io.Copy, bytes.Buffer, io.TeeReader, io.MultiReader/MultiWriter, io.Pipe
// Composição de readers para pipelines de processamento
//
// Execute: go run lab_05_io.go

package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
)

func main() {
	fmt.Println("=== io.Reader e io.Writer em Go ===\n")

	// ============================================================
	// 1. AS INTERFACES FUNDAMENTAIS
	// ============================================================

	fmt.Println("--- 1. io.Reader e io.Writer ---")
	fmt.Println("  io.Reader: Read(p []byte) (n int, err error)")
	fmt.Println("  io.Writer: Write(p []byte) (n int, err error)")
	fmt.Println("  Qualquer tipo que implemente esses métodos funciona!")
	fmt.Println("  Exemplos: os.File, bytes.Buffer, net.Conn, http.Response.Body")

	// ============================================================
	// 2. strings.NewReader — String como io.Reader
	// ============================================================

	fmt.Println("\n--- 2. strings.NewReader ---")

	reader := strings.NewReader("Olá, io.Reader!")

	// Ler tudo de um reader
	buf := make([]byte, 4) // buffer pequeno para ver múltiplas leituras
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			fmt.Printf("  Leu %d bytes: %q\n", n, buf[:n])
		}
		if err == io.EOF {
			fmt.Println("  → EOF (fim da leitura)")
			break
		}
		if err != nil {
			fmt.Printf("  Erro: %v\n", err)
			break
		}
	}

	// ============================================================
	// 3. bytes.Buffer — Reader + Writer em memória
	// ============================================================

	fmt.Println("\n--- 3. bytes.Buffer (Reader + Writer) ---")

	var buffer bytes.Buffer

	// Escrever no buffer (io.Writer)
	buffer.WriteString("primeira ")
	buffer.WriteString("segunda ")
	fmt.Fprintf(&buffer, "formatada=%d", 42)
	fmt.Printf("  Buffer após escrita: %q (%d bytes)\n", buffer.String(), buffer.Len())

	// Ler do buffer (io.Reader)
	lido := make([]byte, 9)
	n, _ := buffer.Read(lido)
	fmt.Printf("  Leu %d bytes: %q\n", n, lido[:n])
	fmt.Printf("  Restante: %q\n", buffer.String())

	// ReadString até delimitador
	buffer.Reset()
	buffer.WriteString("linha1\nlinha2\nlinha3\n")
	for {
		line, err := buffer.ReadString('\n')
		if len(line) > 0 {
			fmt.Printf("  Linha: %q\n", strings.TrimRight(line, "\n"))
		}
		if err != nil {
			break
		}
	}

	// ============================================================
	// 4. io.Copy — Copiar entre Reader e Writer
	// ============================================================

	fmt.Println("\n--- 4. io.Copy ---")

	src := strings.NewReader("dados para copiar via io.Copy")
	var dst bytes.Buffer

	written, err := io.Copy(&dst, src)
	fmt.Printf("  Copiou %d bytes: %q\n", written, dst.String())
	if err != nil {
		fmt.Printf("  Erro: %v\n", err)
	}

	// io.Copy para /dev/null (descartar)
	src2 := strings.NewReader("descartado")
	discarded, _ := io.Copy(io.Discard, src2)
	fmt.Printf("  Descartou %d bytes para io.Discard\n", discarded)

	// ============================================================
	// 5. io.TeeReader — Ler e copiar simultaneamente
	// ============================================================

	fmt.Println("\n--- 5. io.TeeReader (ler + copiar) ---")

	original := strings.NewReader("dados originais para tee")
	var copia bytes.Buffer

	// TeeReader: tudo que é lido de tee também é escrito em copia
	tee := io.TeeReader(original, &copia)

	// Ler do tee (consome o reader original E escreve na copia)
	resultado, _ := io.ReadAll(tee)
	fmt.Printf("  Lido do tee:  %q\n", resultado)
	fmt.Printf("  Cópia:        %q\n", copia.String())
	fmt.Println("  Útil para: logging, checksum enquanto processa, debug")

	// ============================================================
	// 6. io.MultiReader — Combinar múltiplos readers
	// ============================================================

	fmt.Println("\n--- 6. io.MultiReader ---")

	header := strings.NewReader("--- HEADER ---\n")
	body := strings.NewReader("conteúdo do corpo\n")
	footer := strings.NewReader("--- FOOTER ---\n")

	// Concatena readers em sequência
	combined := io.MultiReader(header, body, footer)
	all, _ := io.ReadAll(combined)
	fmt.Printf("  MultiReader:\n%s", indentStr(string(all), "    "))

	// ============================================================
	// 7. io.MultiWriter — Escrever em múltiplos destinos
	// ============================================================

	fmt.Println("\n--- 7. io.MultiWriter ---")

	var log1, log2 bytes.Buffer

	// Escreve simultaneamente em stdout e dois buffers
	multi := io.MultiWriter(&log1, &log2)
	fmt.Fprintf(multi, "mensagem para múltiplos destinos")

	fmt.Printf("  log1: %q\n", log1.String())
	fmt.Printf("  log2: %q\n", log2.String())
	fmt.Println("  Útil para: escrever em arquivo + stdout, logging múltiplo")

	// ============================================================
	// 8. io.LimitReader — Limitar bytes lidos
	// ============================================================

	fmt.Println("\n--- 8. io.LimitReader ---")

	bigReader := strings.NewReader("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	limited := io.LimitReader(bigReader, 10) // máximo 10 bytes
	limitedData, _ := io.ReadAll(limited)
	fmt.Printf("  LimitReader(26 bytes, limit=10): %q\n", limitedData)
	fmt.Println("  Útil para: proteger contra payloads enormes")

	// ============================================================
	// 9. io.Pipe — Conectar goroutines via Reader/Writer
	// ============================================================

	fmt.Println("\n--- 9. io.Pipe (conectar goroutines) ---")

	pr, pw := io.Pipe()

	var wg sync.WaitGroup
	wg.Add(1)

	// Goroutine escritora
	go func() {
		defer pw.Close() // Fecha o writer quando terminar
		for i := 1; i <= 3; i++ {
			fmt.Fprintf(pw, "mensagem %d\n", i)
		}
	}()

	// Goroutine leitora (main)
	go func() {
		defer wg.Done()
		data, _ := io.ReadAll(pr)
		fmt.Printf("  Pipe recebeu:\n%s", indentStr(string(data), "    "))
	}()

	wg.Wait()
	fmt.Println("  Útil para: conectar produtor/consumidor sem buffer intermediário")

	// ============================================================
	// 10. COMPOSIÇÃO — Pipeline de processamento
	// ============================================================

	fmt.Println("\n--- 10. Composição de Readers (Pipeline) ---")

	// Simular pipeline: ler → contar bytes → transformar
	input := strings.NewReader("hello world from go io pipeline")

	// Passo 1: TeeReader para contar bytes enquanto lê
	var byteCounter countingWriter
	teeInput := io.TeeReader(input, &byteCounter)

	// Passo 2: Ler tudo e transformar
	rawData, _ := io.ReadAll(teeInput)
	upper := strings.ToUpper(string(rawData))

	// Passo 3: Escrever resultado em múltiplos destinos
	var output, backup bytes.Buffer
	multiOut := io.MultiWriter(&output, &backup)
	fmt.Fprint(multiOut, upper)

	fmt.Printf("  Input:     %q\n", string(rawData))
	fmt.Printf("  Bytes:     %d\n", byteCounter.count)
	fmt.Printf("  Output:    %q\n", output.String())
	fmt.Printf("  Backup:    %q\n", backup.String())

	// ============================================================
	// 11. IMPLEMENTANDO io.Reader CUSTOMIZADO
	// ============================================================

	fmt.Println("\n--- 11. Reader Customizado ---")

	// Reader que gera dados infinitos (como /dev/zero)
	zeros := &zeroReader{}
	limited2 := io.LimitReader(zeros, 10)
	zeroData, _ := io.ReadAll(limited2)
	fmt.Printf("  ZeroReader (10 bytes): %v\n", zeroData)

	// Reader que repete uma string
	repeater := &repeatReader{data: []byte("Go! "), remaining: 3}
	repData, _ := io.ReadAll(repeater)
	fmt.Printf("  RepeatReader: %q\n", repData)

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("Lição: io.Reader e io.Writer são as interfaces mais importantes de Go.")
	fmt.Println("Compose-os como LEGO: TeeReader, MultiWriter, Pipe, LimitReader.")
	fmt.Println("Qualquer tipo com Read/Write funciona em todo o ecossistema.")
}

// ============================================================
// TIPOS AUXILIARES
// ============================================================

// countingWriter conta bytes escritos (implementa io.Writer)
type countingWriter struct {
	count int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n := len(p)
	cw.count += int64(n)
	return n, nil
}

// zeroReader gera bytes zero infinitamente (implementa io.Reader)
type zeroReader struct{}

func (z *zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

// repeatReader repete data N vezes (implementa io.Reader)
type repeatReader struct {
	data      []byte
	remaining int
	pos       int
}

func (r *repeatReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 && r.pos == 0 {
		return 0, io.EOF
	}
	n := 0
	for n < len(p) {
		if r.pos >= len(r.data) {
			r.remaining--
			r.pos = 0
			if r.remaining <= 0 {
				break
			}
		}
		copied := copy(p[n:], r.data[r.pos:])
		r.pos += copied
		n += copied
	}
	return n, nil
}

// indentStr adiciona prefixo a cada linha
func indentStr(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = prefix + line
		}
	}
	return strings.Join(lines, "\n")
}

// Compile-time check: garantir que tipos implementam interfaces
var _ io.Writer = (*countingWriter)(nil)
var _ io.Reader = (*zeroReader)(nil)
var _ io.Reader = (*repeatReader)(nil)

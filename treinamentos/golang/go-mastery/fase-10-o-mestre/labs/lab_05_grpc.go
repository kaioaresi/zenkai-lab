// Lab 05 — gRPC: Comunicacao entre Servicos
// Objetivo: Entender gRPC com Protocol Buffers, server/client patterns,
// e interceptors (middleware para gRPC).
//
// Execute: go run lab_05_grpc.go
//
// Nota: Este lab demonstra conceitos e patterns.
// Para gRPC real, instale: protoc, protoc-gen-go, protoc-gen-go-grpc

package main

import (
	"context"
	"fmt"
	"time"
)

// ============================================================
// 1. PROTOBUF — Definicao do servico (.proto)
// ============================================================

func explainProto() {
	fmt.Println("--- 1. Definicao Protobuf (.proto) ---")
	fmt.Println(`
  // task_service.proto
  syntax = "proto3";

  package taskpb;

  option go_package = "github.com/user/app/gen/taskpb";

  // Mensagens (como structs Go)
  message Task {
    string id = 1;
    string title = 2;
    string description = 3;
    TaskStatus status = 4;
    google.protobuf.Timestamp created_at = 5;
  }

  enum TaskStatus {
    TASK_STATUS_UNSPECIFIED = 0;
    TASK_STATUS_PENDING = 1;
    TASK_STATUS_IN_PROGRESS = 2;
    TASK_STATUS_COMPLETED = 3;
  }

  // Requests e Responses
  message CreateTaskRequest {
    string title = 1;
    string description = 2;
  }

  message CreateTaskResponse {
    Task task = 1;
  }

  message GetTaskRequest {
    string id = 1;
  }

  message ListTasksRequest {
    int32 page_size = 1;
    string page_token = 2;
  }

  message ListTasksResponse {
    repeated Task tasks = 1;
    string next_page_token = 2;
  }

  // Servico (define os RPCs)
  service TaskService {
    rpc CreateTask(CreateTaskRequest) returns (CreateTaskResponse);
    rpc GetTask(GetTaskRequest) returns (Task);
    rpc ListTasks(ListTasksRequest) returns (ListTasksResponse);
    rpc WatchTasks(ListTasksRequest) returns (stream Task); // Server streaming
  }

  // Gerar codigo Go:
  // protoc --go_out=. --go-grpc_out=. task_service.proto
  //
  // Gera:
  //   gen/taskpb/task_service.pb.go      (mensagens)
  //   gen/taskpb/task_service_grpc.pb.go  (server/client interfaces)
`)
}

// ============================================================
// 2. SIMULACAO — Server Implementation
// ============================================================

// Task simula a mensagem protobuf
type Task struct {
	ID          string
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
}

// TaskServiceServer simula a interface gerada pelo protoc
type TaskServiceServer interface {
	CreateTask(ctx context.Context, req *CreateTaskRequest) (*Task, error)
	GetTask(ctx context.Context, req *GetTaskRequest) (*Task, error)
	ListTasks(ctx context.Context, req *ListTasksRequest) ([]*Task, error)
}

type CreateTaskRequest struct {
	Title       string
	Description string
}

type GetTaskRequest struct {
	ID string
}

type ListTasksRequest struct {
	PageSize int
}

// taskServer implementa TaskServiceServer
type taskServer struct {
	tasks  map[string]*Task
	nextID int
}

func newTaskServer() *taskServer {
	return &taskServer{
		tasks: make(map[string]*Task),
	}
}

func (s *taskServer) CreateTask(_ context.Context, req *CreateTaskRequest) (*Task, error) {
	s.nextID++
	task := &Task{
		ID:          fmt.Sprintf("task-%d", s.nextID),
		Title:       req.Title,
		Description: req.Description,
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}
	s.tasks[task.ID] = task
	return task, nil
}

func (s *taskServer) GetTask(_ context.Context, req *GetTaskRequest) (*Task, error) {
	task, ok := s.tasks[req.ID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", req.ID)
	}
	return task, nil
}

func (s *taskServer) ListTasks(_ context.Context, _ *ListTasksRequest) ([]*Task, error) {
	result := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	return result, nil
}

// ============================================================
// 3. INTERCEPTOR (middleware para gRPC)
// ============================================================

// Interceptor simula um gRPC interceptor
type Interceptor func(ctx context.Context, method string, req any, handler func(ctx context.Context) (any, error)) (any, error)

// LoggingInterceptor loga cada chamada RPC
func LoggingInterceptor(ctx context.Context, method string, req any, handler func(ctx context.Context) (any, error)) (any, error) {
	start := time.Now()
	fmt.Printf("  [gRPC] -> %s\n", method)

	resp, err := handler(ctx)

	duration := time.Since(start)
	if err != nil {
		fmt.Printf("  [gRPC] <- %s ERROR: %v (%v)\n", method, err, duration)
	} else {
		fmt.Printf("  [gRPC] <- %s OK (%v)\n", method, duration)
	}
	return resp, err
}

// ============================================================
// 4. CLIENT PATTERN
// ============================================================

func explainClient() {
	fmt.Println("--- 4. Client Pattern ---")
	fmt.Println(`
  // Conectar ao servidor gRPC
  conn, err := grpc.NewClient("localhost:50051",
      grpc.WithTransportCredentials(insecure.NewCredentials()),
  )
  if err != nil {
      log.Fatal(err)
  }
  defer conn.Close()

  // Criar client tipado (gerado pelo protoc)
  client := taskpb.NewTaskServiceClient(conn)

  // Chamar RPC como se fosse funcao local
  ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
  defer cancel()

  resp, err := client.CreateTask(ctx, &taskpb.CreateTaskRequest{
      Title:       "Aprender gRPC",
      Description: "Estudar protobuf e server/client patterns",
  })
  if err != nil {
      log.Fatal(err)
  }
  fmt.Printf("Task criada: %s\n", resp.Task.Id)

  // Server streaming
  stream, err := client.WatchTasks(ctx, &taskpb.ListTasksRequest{})
  for {
      task, err := stream.Recv()
      if err == io.EOF { break }
      fmt.Printf("Nova task: %s\n", task.Title)
  }
`)
}

// ============================================================
// 5. SERVER SETUP
// ============================================================

func explainServerSetup() {
	fmt.Println("--- 5. Server Setup ---")
	fmt.Println(`
  // Criar listener TCP
  lis, err := net.Listen("tcp", ":50051")
  if err != nil {
      log.Fatal(err)
  }

  // Criar servidor gRPC com interceptors
  srv := grpc.NewServer(
      grpc.ChainUnaryInterceptor(
          LoggingInterceptor,    // Log de cada chamada
          AuthInterceptor,       // Autenticacao
          RecoveryInterceptor,   // Recuperar de panics
      ),
  )

  // Registrar implementacao do servico
  taskpb.RegisterTaskServiceServer(srv, newTaskServer())

  // Habilitar reflection (para grpcurl/grpcui)
  reflection.Register(srv)

  // Iniciar servidor
  log.Printf("gRPC server listening on :50051")
  if err := srv.Serve(lis); err != nil {
      log.Fatal(err)
  }

  // Ferramentas uteis:
  // grpcurl -plaintext localhost:50051 list
  // grpcurl -plaintext localhost:50051 taskpb.TaskService/ListTasks
  // grpcui -plaintext localhost:50051  (interface web)
`)
}

func main() {
	fmt.Println("=== gRPC: Comunicacao entre Servicos ===\n")

	// 1. Protobuf
	explainProto()

	// 2. Server simulado
	fmt.Println("--- 2. Server Implementation (simulado) ---")
	server := newTaskServer()
	ctx := context.Background()

	// 3. Usar com interceptor
	fmt.Println("\n--- 3. Chamadas com Interceptor ---")

	// CreateTask com interceptor
	resp, err := LoggingInterceptor(ctx, "TaskService/CreateTask",
		&CreateTaskRequest{Title: "Aprender gRPC", Description: "Protobuf + Go"},
		func(ctx context.Context) (any, error) {
			return server.CreateTask(ctx, &CreateTaskRequest{
				Title:       "Aprender gRPC",
				Description: "Protobuf + Go",
			})
		})
	if err == nil {
		task := resp.(*Task)
		fmt.Printf("  Task criada: [%s] %s\n\n", task.ID, task.Title)
	}

	// Criar mais uma
	LoggingInterceptor(ctx, "TaskService/CreateTask",
		nil,
		func(ctx context.Context) (any, error) {
			return server.CreateTask(ctx, &CreateTaskRequest{
				Title:       "Implementar API",
				Description: "REST + gRPC",
			})
		})
	fmt.Println()

	// ListTasks
	resp, _ = LoggingInterceptor(ctx, "TaskService/ListTasks",
		nil,
		func(ctx context.Context) (any, error) {
			return server.ListTasks(ctx, &ListTasksRequest{PageSize: 10})
		})
	if tasks, ok := resp.([]*Task); ok {
		fmt.Printf("  Total de tasks: %d\n", len(tasks))
		for _, t := range tasks {
			fmt.Printf("    [%s] %s — %s\n", t.ID, t.Title, t.Status)
		}
	}

	// GetTask com erro
	fmt.Println()
	LoggingInterceptor(ctx, "TaskService/GetTask",
		nil,
		func(ctx context.Context) (any, error) {
			return server.GetTask(ctx, &GetTaskRequest{ID: "task-999"})
		})

	// 4. Client
	fmt.Println()
	explainClient()

	// 5. Server setup
	explainServerSetup()

	// 6. gRPC vs REST
	fmt.Println("--- 6. gRPC vs REST ---")
	fmt.Println(`
  REST:                          gRPC:
  - JSON (texto)                 - Protobuf (binario, 10x menor)
  - HTTP/1.1                     - HTTP/2 (multiplexing)
  - Unidirecional                - Bidirecional (streaming)
  - Schema informal (OpenAPI)    - Schema obrigatorio (.proto)
  - Browser-friendly             - Precisa de proxy (grpc-web)
  - Facil de debugar (curl)      - Precisa de grpcurl

  Quando usar gRPC:
  - Comunicacao entre microservicos (interno)
  - Alta performance necessaria
  - Streaming de dados
  - Contratos fortes entre times

  Quando usar REST:
  - APIs publicas
  - Integracao com browsers
  - Simplicidade > performance
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  gRPC = Protobuf + HTTP/2 + code generation")
	fmt.Println("  .proto define o contrato (mensagens + servico)")
	fmt.Println("  protoc gera server interface + client automaticamente")
	fmt.Println("  Interceptors = middleware (logging, auth, recovery)")
}

// Lab 02 — Terraform Provider SDK
// Objetivo: Entender como criar um Terraform provider customizado usando o Plugin Framework.
// Vamos criar um provider fictício "mycloud" que gerência servidores virtuais.
//
// Pré-requisitos:
//   - Terraform >= 1.5 instalado
//   - Conhecimento básico de HCL e terraform plan/apply
//
// Este lab demonstra a estrutura completa de um provider.
// Para compilar e testar de verdade, você precisará do go.mod com as dependências.
//
// Execute: go run lab_02_terraform.go (modo demonstração)

package main

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ============================================================
// PASSO 1: Definir o Provider
// ============================================================
// O provider é o ponto de entrada. Ele define:
// - Schema de configuração (api_key, endpoint)
// - Lista de resources (CRUD)
// - Lista de data sources (read-only)

// MyCloudProvider implementa a interface provider.Provider
type MyCloudProvider struct {
	version string
}

// Metadata define o nome do provider (prefixo dos recursos)
func (p *MyCloudProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mycloud" // Recursos serao: mycloud_server, mycloud_database, etc.
	resp.Version = p.version
}

// Schema define os campos de configuração do provider
func (p *MyCloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provider para gerenciar recursos na MyCloud.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Description: "Chave de API para autenticação",
				Required:    true,
				Sensitive:   true, // Não aparece no plan/state em texto claro
			},
			"endpoint": schema.StringAttribute{
				Description: "Endpoint da API (padrão: https://api.mycloud.com)",
				Optional:    true,
			},
		},
	}
}

// Configure é chamado após validar o schema — cria o cliente da API
func (p *MyCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	fmt.Println("[Provider] Configurando MyCloud provider...")

	// TODO: Extrair valores do schema e criar o cliente da API
	// var config MyCloudProviderModel
	// req.Config.Get(ctx, &config)
	// client := api.NewClient(config.APIKey.ValueString(), config.Endpoint.ValueString())
	// resp.DataSourceData = client
	// resp.ResourceData = client
}

// Resources retorna a lista de todos os recursos CRUD
func (p *MyCloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewServerResource,
		// TODO: Adicionar mais recursos aqui
		// NewDatabaseResource,
		// NewLoadBalancerResource,
	}
}

// DataSources retorna a lista de data sources (read-only)
func (p *MyCloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// TODO: Adicionar data sources aqui
		// NewImageDataSource,
		// NewRegionDataSource,
	}
}

// ============================================================
// PASSO 2: Definir um Resource (CRUD completo)
// ============================================================
// Um resource representa algo que o Terraform gerência.
// Ele implementa Create, Read, Update, Delete.

// ServerResource gerência servidores virtuais na MyCloud
type ServerResource struct {
	// client *api.Client // Em produção, seria o cliente da API
}

// ServerModel mapeia os campos do HCL para tipos Go
type ServerModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	CPUs   types.Int64  `tfsdk:"cpus"`
	Memory types.Int64  `tfsdk:"memory_mb"`
	Image  types.String `tfsdk:"image"`
	Region types.String `tfsdk:"region"`
	Status types.String `tfsdk:"status"`
	IP     types.String `tfsdk:"ip_address"`
}

func NewServerResource() resource.Resource {
	return &ServerResource{}
}

func (r *ServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_server" // mycloud_server
}

// Schema define os campos do recurso no HCL
func (r *ServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resourceschema.Schema{
		Description: "Gerencia um servidor virtual na MyCloud.",
		Attributes: map[string]resourceschema.Attribute{
			"id": resourceschema.StringAttribute{
				Description: "Identificador único do servidor",
				Computed:    true, // Gerado pela API, não pelo usuario
			},
			"name": resourceschema.StringAttribute{
				Description: "Nome do servidor",
				Required:    true,
			},
			"cpus": resourceschema.Int64Attribute{
				Description: "Numero de CPUs virtuais",
				Required:    true,
			},
			"memory_mb": resourceschema.Int64Attribute{
				Description: "Memória RAM em MB",
				Required:    true,
			},
			"image": resourceschema.StringAttribute{
				Description: "Imagem do sistema operacional (ex: ubuntu-22.04)",
				Required:    true,
			},
			"region": resourceschema.StringAttribute{
				Description: "Região onde o servidor será criado",
				Optional:    true,
				Computed:    true, // Se não informado, usa padrão
			},
			"status": resourceschema.StringAttribute{
				Description: "Status atual do servidor",
				Computed:    true,
			},
			"ip_address": resourceschema.StringAttribute{
				Description: "Endereço IP público do servidor",
				Computed:    true,
			},
		},
	}
}

// ============================================================
// PASSO 3: Implementar CRUD
// ============================================================

// Create é chamado quando: terraform apply (recurso novo)
func (r *ServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	fmt.Println("[Create] Criando servidor...")

	var plan ServerModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Chamar a API real para criar o servidor
	// server, err := r.client.CreateServer(api.CreateServerRequest{
	//     Name:   plan.Name.ValueString(),
	//     CPUs:   int(plan.CPUs.ValueInt64()),
	//     Memory: int(plan.Memory.ValueInt64()),
	//     Image:  plan.Image.ValueString(),
	// })

	// Simular resposta da API
	plan.ID = types.StringValue("srv-12345")
	plan.Status = types.StringValue("running")
	plan.IP = types.StringValue("203.0.113.42")
	if plan.Region.IsNull() {
		plan.Region = types.StringValue("us-east-1")
	}

	fmt.Printf("[Create] Servidor criado: %s (ID: %s, IP: %s)\n",
		plan.Name.ValueString(), plan.ID.ValueString(), plan.IP.ValueString())

	// Salvar no state
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

// Read é chamado quando: terraform plan (sincronizar state com realidade)
func (r *ServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	fmt.Println("[Read] Lendo estado atual do servidor...")

	var state ServerModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Chamar API para obter estado atual
	// server, err := r.client.GetServer(state.ID.ValueString())
	// if err != nil {
	//     resp.State.RemoveResource(ctx) // Recurso não existe mais
	//     return
	// }

	fmt.Printf("[Read] Servidor %s: status=%s\n",
		state.ID.ValueString(), state.Status.ValueString())

	// Atualizar state com dados atuais
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

// Update é chamado quando: terraform apply (recurso existente com mudanças)
func (r *ServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	fmt.Println("[Update] Atualizando servidor...")

	var plan ServerModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	var state ServerModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Manter o ID do state (não muda)
	plan.ID = state.ID

	// TODO: Chamar API para atualizar
	// _, err := r.client.UpdateServer(plan.ID.ValueString(), ...)

	fmt.Printf("[Update] Servidor %s atualizado: cpus=%d, memory=%d\n",
		plan.ID.ValueString(), plan.CPUs.ValueInt64(), plan.Memory.ValueInt64())

	plan.Status = types.StringValue("running")
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

// Delete é chamado quando: terraform destroy
func (r *ServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	fmt.Println("[Delete] Deletando servidor...")

	var state ServerModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: Chamar API para deletar
	// err := r.client.DeleteServer(state.ID.ValueString())

	fmt.Printf("[Delete] Servidor %s deletado\n", state.ID.ValueString())
	// O state é removido automaticamente ao retornar sem erro
}

// ============================================================
// PASSO 4: Demonstração
// ============================================================

func main() {
	fmt.Println("=== Lab 02: Terraform Provider SDK ===\n")

	fmt.Println("--- Estrutura de um Provider ---")
	fmt.Println(`
  Um Terraform provider tem 3 componentes principais:

  1. PROVIDER — Configuração global (autenticação, endpoint)
     terraform {
       required_providers {
         mycloud = { source = "registry.terraform.io/myorg/mycloud" }
       }
     }
     provider "mycloud" {
       api_key  = var.api_key
       endpoint = "https://api.mycloud.com"
     }

  2. RESOURCE — CRUD de um recurso
     resource "mycloud_server" "web" {
       name      = "web-server"
       cpus      = 4
       memory_mb = 8192
       image     = "ubuntu-22.04"
     }

  3. DATA SOURCE — Leitura de dados existentes
     data "mycloud_image" "ubuntu" {
       name = "ubuntu-22.04"
     }
`)

	fmt.Println("--- Ciclo de Vida CRUD ---")
	fmt.Println(`
  terraform plan  → chama Read() para sincronizar state
  terraform apply → chama Create() ou Update() conforme necessário
  terraform destroy → chama Delete()

  Fluxo completo:
  1. Plan: Read state atual → comparar com config HCL → mostrar diff
  2. Apply: Executar Create/Update conforme o diff
  3. Destroy: Executar Delete para cada recurso
`)

	// Simular ciclo CRUD
	fmt.Println("--- Simulação de CRUD ---")

	server := ServerModel{
		Name:   types.StringValue("meu-servidor"),
		CPUs:   types.Int64Value(4),
		Memory: types.Int64Value(8192),
		Image:  types.StringValue("ubuntu-22.04"),
	}

	fmt.Printf("\nServidor planejado:\n")
	fmt.Printf("  Nome:    %s\n", server.Name.ValueString())
	fmt.Printf("  CPUs:    %d\n", server.CPUs.ValueInt64())
	fmt.Printf("  Memória: %d MB\n", server.Memory.ValueInt64())
	fmt.Printf("  Imagem:  %s\n", server.Image.ValueString())

	// Simular Create
	server.ID = types.StringValue("srv-67890")
	server.Status = types.StringValue("running")
	server.IP = types.StringValue("203.0.113.100")
	server.Region = types.StringValue("sa-east-1")

	fmt.Printf("\nServidor criado:\n")
	fmt.Printf("  ID:     %s\n", server.ID.ValueString())
	fmt.Printf("  Status: %s\n", server.Status.ValueString())
	fmt.Printf("  IP:     %s\n", server.IP.ValueString())
	fmt.Printf("  Região: %s\n", server.Region.ValueString())

	fmt.Println("\n=== Lab 02 concluído! ===")
	fmt.Println("Para criar um provider real:")
	fmt.Println("  1. terraform-plugin-framework como dependência")
	fmt.Println("  2. Implementar provider.Provider interface")
	fmt.Println("  3. Implementar resource.Resource para cada recurso")
	fmt.Println("  4. Compilar e instalar em ~/.terraform.d/plugins/")
}

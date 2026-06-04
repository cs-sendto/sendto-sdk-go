# Sendto SDK Go

SDK em Go para consumir a API da Sendto.

## Estrutura

```text
.
├── .github
│   └── workflows
│       └── ci.yml
├── .gitignore
├── Makefile
├── accounts.go
├── agents.go
├── client.go
├── client_test.go
├── examples
│   ├── README.md
│   ├── accounts
│   │   └── main.go
│   └── agents
│       └── main.go
├── go.mod
├── internal
│   └── testutil
│       └── server.go
└── README.md
```

O pacote público fica na raiz do módulo para manter o import simples:

```go
import sendto "github.com/cs-sendto/sendto-sdk-go"
```

A pasta `internal/` guarda apenas código de suporte que não deve ser importado por consumidores do SDK. A pasta `examples/` contém programas executáveis de demonstração.

## Instalação

```bash
go get github.com/cs-sendto/sendto-sdk-go
```

## Cliente

```go
package main

import (
	"context"
	"log"

	sendto "github.com/cs-sendto/sendto-sdk-go"
)

func main() {
	client, err := sendto.New("SUA_API_KEY")
	if err != nil {
		log.Fatal(err)
	}

	account, err := client.Accounts.Create(context.Background(), sendto.Account{
		Name:        "Jane Doe",
		Email:       "jane@example.com",
		MobilePhone: "+5511999999999",
		Newsletter:  true,
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Println(account.ID)
}
```

## Configuração

Use `WithBaseURL` para testes, sandbox ou ambientes internos:

```go
client, err := sendto.New(
	"SUA_API_KEY",
	sendto.WithBaseURL("https://api.sendto.com.br/plataform/api/v1/"),
)
```

Use um `http.Client` próprio quando precisar configurar timeout, proxy, tracing ou transporte customizado:

```go
httpClient := &http.Client{Timeout: 10 * time.Second}

client, err := sendto.New(
	"SUA_API_KEY",
	sendto.WithHTTPClient(httpClient),
)
```

## Accounts

Criar conta:

```go
response, err := client.Accounts.Create(ctx, sendto.Account{
	Name:       "Jane Doe",
	Email:      "jane@example.com",
	Mentoring:  "Go",
	MentoringID: "go-101",
	Newsletter: true,
})
```

Atualizar dados de pagamento:

```go
err := client.Accounts.Update(ctx, "account-id", sendto.AccountUpdate{
	PaymentStatus: "paid",
	PaymentLog:    "payment approved",
})
```

Verificar se existe por e-mail:

```go
exists, err := client.Accounts.ExistsByEmail(ctx, "jane@example.com")
```

Buscar por ID:

```go
var account Account
err := client.Accounts.GetByID(ctx, "account-id", &account)
```

## Agents

Enviar uma mensagem para um agente de IA:

```go
response, err := client.Agents.Chat(ctx, sendto.AIAgentRequest{
	Prompt:  "Crie um resumo da conversa",
	Module:  "support",
	Context: "Cliente abriu chamado sobre pagamento",
	History: []sendto.AIAgentChatHistory{
		{Role: "user", Content: "Meu pagamento foi aprovado?"},
	},
})
```

## Tratamento de Erros

Erros HTTP da API são retornados como `*sendto.Error`:

```go
var account Account
if err := client.Accounts.GetByID(ctx, "account-id", &account); err != nil {
	if sendto.IsNotFound(err) {
		// recurso não encontrado
		return
	}

	log.Fatal(err)
}
```

## Compatibilidade

Os construtores existentes continuam disponíveis:

```go
client := sendto.NewClient(nil, "SUA_API_KEY")
accounts := sendto.NewAccountsClient(client)
agents := sendto.NewAgentsClient(client)
```

Novos projetos devem preferir `sendto.New`, que retorna `(*sendto.Client, error)`.

## Exemplos Executáveis

Defina a API key:

```powershell
$env:SENDTO_API_KEY = "sua-api-key"
```

Execute o exemplo de contas:

```bash
go run ./examples/accounts
```

Execute o exemplo de agentes:

```bash
go run ./examples/agents
```

Veja mais detalhes em `examples/README.md`.

## Desenvolvimento

Formatar:

```bash
make fmt
```

Rodar testes:

```bash
make test
```

Executar o mesmo fluxo do CI:

```bash
make ci
```

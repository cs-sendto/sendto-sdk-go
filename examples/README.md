# Exemplos

Defina a chave da API antes de executar:

```bash
export SENDTO_API_KEY="sua-api-key"
```

No PowerShell:

```powershell
$env:SENDTO_API_KEY = "sua-api-key"
```

Opcionalmente, informe uma URL base diferente:

```powershell
$env:SENDTO_BASE_URL = "https://api.sendto.com.br/plataform/api/v1/"
```

## Accounts

Cria uma conta, verifica se ela existe por e-mail e busca a conta pelo ID retornado.

```bash
go run ./examples/accounts
```

## Agents

Envia uma mensagem para o endpoint de agentes de IA.

```bash
go run ./examples/agents
```

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	sendto "github.com/cs-sendto/sendto-sdk-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiKey := os.Getenv("SENDTO_API_KEY")
	if apiKey == "" {
		log.Fatal("defina SENDTO_API_KEY antes de executar o exemplo")
	}

	options := []sendto.Option{}
	if baseURL := os.Getenv("SENDTO_BASE_URL"); baseURL != "" {
		options = append(options, sendto.WithBaseURL(baseURL))
	}

	client, err := sendto.New(apiKey, options...)
	if err != nil {
		log.Fatalf("criar cliente Sendto: %v", err)
	}

	response, err := client.Agents.Chat(ctx, sendto.AIAgentRequest{
		Prompt:  "Resuma em uma frase o que um SDK Go faz.",
		Module:  "examples",
		Context: "Exemplo de uso do sendto-sdk-go.",
		History: []sendto.AIAgentChatHistory{
			{Role: "user", Content: "Estou testando o SDK Go."},
		},
		AutoExecuteTools: false,
	})
	if err != nil {
		log.Fatalf("enviar mensagem para agente: %v", err)
	}

	fmt.Printf("sucesso: %t\n", response.Success)
	fmt.Printf("mensagem: %s\n", response.Message)
	fmt.Printf("conteudo: %s\n", response.Content)
}

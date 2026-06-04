package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	sendto "github.com/cs-sendto/sendto-sdk-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	apiKey := os.Getenv("SENDTO_API_KEY")
	if apiKey == "" {
		log.Fatal("defina SENDTO_API_KEY antes de executar o exemplo")
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	options := []sendto.Option{sendto.WithHTTPClient(httpClient)}

	if baseURL := os.Getenv("SENDTO_BASE_URL"); baseURL != "" {
		options = append(options, sendto.WithBaseURL(baseURL))
	}

	client, err := sendto.New(apiKey, options...)
	if err != nil {
		log.Fatalf("criar cliente Sendto: %v", err)
	}

	email := fmt.Sprintf("sdk-example-%d@example.com", time.Now().Unix())
	account, err := client.Accounts.Create(ctx, sendto.Account{
		Name:       "SDK Example",
		Email:      email,
		Newsletter: true,
	})
	if err != nil {
		log.Fatalf("criar conta: %v", err)
	}

	fmt.Printf("conta criada: %s\n", account.ID)

	exists, err := client.Accounts.ExistsByEmail(ctx, email)
	if err != nil {
		log.Fatalf("verificar conta por e-mail: %v", err)
	}

	fmt.Printf("conta existe para %s: %t\n", email, exists)

	loadedAccount, err := client.Accounts.GetByID(ctx, account.ID)
	if err != nil {
		if sendto.IsNotFound(err) {
			log.Fatalf("conta %s nao encontrada", account.ID)
		}

		var apiErr *sendto.Error
		if errors.As(err, &apiErr) {
			log.Fatalf("erro da API Sendto: status=%d body=%q", apiErr.StatusCode, apiErr.Body)
		}

		log.Fatalf("buscar conta por ID: %v", err)
	}

	fmt.Printf("conta carregada: %s <%s>\n", loadedAccount.Name, loadedAccount.Email)
}

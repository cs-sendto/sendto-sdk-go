package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	sendto "github.com/cs-sendto/sendto-sdk-go"
)

type Account struct {
	Name         string              `json:"name"`
	Email        string              `json:"email"`
	MobilePhone  string              `json:"mobilePhone,omitempty"`
	Bio          string              `json:"bio,omitempty"`
	CustomFields AccountCustomFields `json:"customFields,omitempty"`
}

type AccountCustomFields struct {
	Mentoring     string `json:"cf_mentoring,omitempty"`
	MentoringID   string `json:"cf_mentoring_id,omitempty"`
	PaymentStatus string `json:"cf_payment_status,omitempty"`
	PaymentLog    string `json:"cf_payment_log,omitempty"`
	Newsletter    bool   `json:"cf_newsletter,omitempty"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	apiKey := "kyc_d3c500780d09a74d6cef4fc622c6efab" //os.Getenv("SENDTO_API_KEY")
	if apiKey == "" {
		log.Fatal("defina SENDTO_API_KEY antes de executar o exemplo")
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	options := []sendto.Option{sendto.WithHTTPClient(httpClient)}

	// if baseURL := os.Getenv("SENDTO_BASE_URL"); baseURL != "" {
	// 	options = append(options, sendto.WithBaseURL(baseURL))
	// }

	client, err := sendto.New(apiKey, options...)
	if err != nil {
		log.Fatalf("criar cliente Sendto: %v", err)
	}

	email := fmt.Sprintf("sdk-example-%d@example.com", time.Now().Unix())
	account, err := client.Accounts.Create(ctx, struct {
		Name       string `json:"name"`
		Email      string `json:"email"`
		Newsletter bool   `json:"cf_newsletter"`
	}{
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

	var loadedAccount Account
	if err := client.Accounts.GetByID(ctx, account.ID, &loadedAccount); err != nil {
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

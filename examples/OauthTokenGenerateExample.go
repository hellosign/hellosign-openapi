package main

import (
	"context"
	"log"
	"os"
	"time"

	sign "github.com/hellosign/dropbox-sign-go"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if os.Getenv("CODE") == "" || os.Getenv("CLIENT_ID") == "" || os.Getenv("CLIENT_SECRET") == "" {
		log.Fatal("Set CODE and CLIENT_ID and CLIENT_SECRET")
	}
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.OAuthTokenGenerateRequest{
		State:        os.Getenv("STATE"),
		Code:         os.Getenv("CODE"),
		GrantType:    "authorization_code",
		ClientId:     os.Getenv("CLIENT_ID"),
		ClientSecret: os.Getenv("CLIENT_SECRET"),
	}
	result, _, err := client.OAuthAPI.OauthTokenGenerate(ctx).OAuthTokenGenerateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	// Store the returned tokens securely.
	log.Println("Token lifetime:", result.GetExpiresIn())
}

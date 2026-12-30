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
	if os.Getenv("REFRESH_TOKEN") == "" {
		log.Fatal("Set REFRESH_TOKEN")
	}
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.OAuthTokenRefreshRequest{
		GrantType:    "refresh_token",
		RefreshToken: os.Getenv("REFRESH_TOKEN"),
	}
	result, _, err := client.OAuthAPI.OauthTokenRefresh(ctx).OAuthTokenRefreshRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	// Store the returned tokens securely.
	log.Println("Token lifetime:", result.GetExpiresIn())
}

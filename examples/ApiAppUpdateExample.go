package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	sign "github.com/hellosign/dropbox-sign-go"
)

func main() {
	if os.Getenv("DROPBOX_SIGN_CONFIRM") != "ApiAppUpdate" {
		log.Fatal("This example modifies the connected account or its resources. Set DROPBOX_SIGN_CONFIRM=ApiAppUpdate to proceed.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	key := os.Getenv("DROPBOX_SIGN_API_KEY")
	if key == "" {
		log.Fatal("Set DROPBOX_SIGN_API_KEY")
	}
	ctx = context.WithValue(ctx, sign.ContextBasicAuth, sign.BasicAuth{UserName: key})
	client := sign.NewAPIClient(sign.NewConfiguration())
	file, err := os.Open("logo.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	body := sign.ApiAppUpdateRequest{
		Name:        sign.PtrString("New Name"),
		CallbackUrl: sign.PtrString("https://example.com/dropboxsign"),
		Domains:     []string{"example.com"},
		Oauth: &sign.SubOAuth{
			CallbackUrl: sign.PtrString("https://example.com/oauth"),
			Scopes:      []string{"basic_account_info", "request_signature"},
		},
		WhiteLabelingOptions: &sign.SubWhiteLabelingOptions{
			PrimaryButtonColor:     sign.PtrString("#00b3e6"),
			PrimaryButtonTextColor: sign.PtrString("#ffffff"),
		},
	}
	body.CustomLogoFile = file
	result, _, err := client.ApiAppAPI.ApiAppUpdate(ctx, "YOUR_CLIENT_ID").ApiAppUpdateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

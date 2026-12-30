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
	if os.Getenv("DROPBOX_SIGN_CONFIRM") != "AccountSettingsUpdate" {
		log.Fatal("This example disables tamper protection and unsets the company. Set DROPBOX_SIGN_CONFIRM=AccountSettingsUpdate to proceed.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	key := os.Getenv("DROPBOX_SIGN_API_KEY")
	if key == "" {
		log.Fatal("Set DROPBOX_SIGN_API_KEY")
	}
	ctx = context.WithValue(ctx, sign.ContextBasicAuth, sign.BasicAuth{UserName: key})
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.AccountSettingsUpdateRequest{
		Set:   map[string]any{"should_enable_tamper_proof": false},
		Unset: []string{"company"},
	}
	result, _, err := client.AccountAPI.AccountSettingsUpdate(ctx).AccountSettingsUpdateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	key := os.Getenv("DROPBOX_SIGN_API_KEY")
	if key == "" {
		log.Fatal("Set DROPBOX_SIGN_API_KEY")
	}
	ctx = context.WithValue(ctx, sign.ContextBasicAuth, sign.BasicAuth{UserName: key})
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.UnclaimedDraftCreateRequest{
		FileUrls: []string{"https://www.dropbox.com/s/ad9qnhbrjjn64tu/mutual-NDA-example.pdf?dl=1"},
		Signers: []sign.SubUnclaimedDraftSigner{sign.SubUnclaimedDraftSigner{
			EmailAddress: "jack@example.com",
			Name:         "Jack",
			Order:        *sign.NewNullableInt32(sign.PtrInt32(0)),
		}},
		Type:     "request_signature",
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.UnclaimedDraftAPI.UnclaimedDraftCreate(ctx).UnclaimedDraftCreateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

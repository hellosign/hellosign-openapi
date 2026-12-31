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
	body := sign.SignatureRequestCreateEmbeddedWithTemplateRequest{
		ClientId:    "b6b8e7deaf8f0b95c029dca049356d4a2cf9710a",
		TemplateIds: []string{"c26b8a16784a872da37ea946b9ddec7c1e11dff6"},
		Subject:     sign.PtrString("Purchase Order"),
		Message:     sign.PtrString("Glad we could come to an agreement."),
		Signers: []sign.SubSignatureRequestTemplateSigner{sign.SubSignatureRequestTemplateSigner{
			Role:         "Client",
			Name:         "George",
			EmailAddress: "george@example.com",
		}},
		SigningOptions: &sign.SubSigningOptions{
			Draw:                          sign.PtrBool(true),
			Type:                          sign.PtrBool(true),
			Upload:                        sign.PtrBool(true),
			Phone:                         sign.PtrBool(false),
			DefaultType:                   "draw",
			ForceAdvancedSignatureDetails: sign.PtrBool(false),
		},
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.SignatureRequestAPI.SignatureRequestCreateEmbeddedWithTemplate(ctx).SignatureRequestCreateEmbeddedWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

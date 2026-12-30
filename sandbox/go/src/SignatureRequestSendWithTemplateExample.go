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
	body := sign.SignatureRequestSendWithTemplateRequest{
		TemplateIds: []string{"61a832ff0d8423f91d503e76bfbcc750f7417c78"},
		Subject:     sign.PtrString("Purchase Order"),
		Message:     sign.PtrString("Glad we could come to an agreement."),
		Signers: []sign.SubSignatureRequestTemplateSigner{sign.SubSignatureRequestTemplateSigner{
			Role:         "Client",
			Name:         "George",
			EmailAddress: "george@example.com",
		}},
		Ccs: []sign.SubCC{sign.SubCC{
			Role:         "Accounting",
			EmailAddress: "accounting@example.com",
		}},
		CustomFields: []sign.SubCustomField{sign.SubCustomField{
			Name:     "Cost",
			Value:    sign.PtrString("$20,000"),
			Editor:   sign.PtrString("Client"),
			Required: sign.PtrBool(true),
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
	result, _, err := client.SignatureRequestAPI.SignatureRequestSendWithTemplate(ctx).SignatureRequestSendWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

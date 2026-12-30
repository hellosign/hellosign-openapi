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
	file, err := os.Open("example.pdf")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	body := sign.SignatureRequestSendRequest{
		Title:   sign.PtrString("NDA with Acme Co."),
		Subject: sign.PtrString("The NDA we talked about"),
		Message: sign.PtrString("Please sign this NDA and then we can discuss more. Let me know if you\nhave any questions."),
		Signers: []sign.SubSignatureRequestSigner{sign.SubSignatureRequestSigner{
			EmailAddress: "jack@example.com",
			Name:         "Jack",
			Order:        *sign.NewNullableInt32(sign.PtrInt32(0)),
		}, sign.SubSignatureRequestSigner{
			EmailAddress: "jill@example.com",
			Name:         "Jill",
			Order:        *sign.NewNullableInt32(sign.PtrInt32(1)),
		}},
		CcEmailAddresses: []string{"lawyer1@dropboxsign.com", "lawyer2@dropboxsign.com"},
		Metadata:         map[string]any{"custom_id": 1234, "custom_text": "NDA #9"},
		SigningOptions: &sign.SubSigningOptions{
			Draw:                          sign.PtrBool(true),
			Type:                          sign.PtrBool(true),
			Upload:                        sign.PtrBool(true),
			Phone:                         sign.PtrBool(false),
			DefaultType:                   "draw",
			ForceAdvancedSignatureDetails: sign.PtrBool(false),
		},
		FieldOptions: &sign.SubFieldOptions{
			DateFormat: "DD - MM - YYYY",
		},
		TestMode: sign.PtrBool(true),
	}
	body.Files = []*os.File{file}
	result, _, err := client.SignatureRequestAPI.SignatureRequestSend(ctx).SignatureRequestSendRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

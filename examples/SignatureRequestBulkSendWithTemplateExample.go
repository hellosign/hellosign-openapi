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
	file, err := os.Open("signers.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	body := sign.SignatureRequestBulkSendWithTemplateRequest{
		TemplateIds: []string{"c26b8a16784a872da37ea946b9ddec7c1e11dff6"},
		Subject:     sign.PtrString("Purchase Order"),
		Message:     sign.PtrString("Glad we could come to an agreement."),
		Ccs: []sign.SubCC{sign.SubCC{
			Role:         "Accounting",
			EmailAddress: "accounting@example.com",
		}},
		TestMode: sign.PtrBool(true),
	}
	body.SignerFile = file
	result, _, err := client.SignatureRequestAPI.SignatureRequestBulkSendWithTemplate(ctx).SignatureRequestBulkSendWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

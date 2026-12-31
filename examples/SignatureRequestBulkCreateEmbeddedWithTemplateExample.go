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
	body := sign.SignatureRequestBulkCreateEmbeddedWithTemplateRequest{
		ClientId:    "1a659d9ad95bccd307ecad78d72192f8",
		TemplateIds: []string{"c26b8a16784a872da37ea946b9ddec7c1e11dff6"},
		Subject:     sign.PtrString("Purchase Order"),
		Message:     sign.PtrString("Glad we could come to an agreement."),
		SignerList: []sign.SubBulkSignerList{sign.SubBulkSignerList{
			Signers: []sign.SubSignatureRequestTemplateSigner{sign.SubSignatureRequestTemplateSigner{
				Role:         "Client",
				Name:         "George",
				EmailAddress: "george@example.com",
				Pin:          sign.PtrString("d79a3td"),
			}},
			CustomFields: []sign.SubBulkSignerListCustomField{sign.SubBulkSignerListCustomField{
				Name:  "company",
				Value: "ABC Corp",
			}},
		}, sign.SubBulkSignerList{
			Signers: []sign.SubSignatureRequestTemplateSigner{sign.SubSignatureRequestTemplateSigner{
				Role:         "Client",
				Name:         "Mary",
				EmailAddress: "mary@example.com",
				Pin:          sign.PtrString("gd9as5b"),
			}},
			CustomFields: []sign.SubBulkSignerListCustomField{sign.SubBulkSignerListCustomField{
				Name:  "company",
				Value: "123 LLC",
			}},
		}},
		Ccs: []sign.SubCC{sign.SubCC{
			Role:         "Accounting",
			EmailAddress: "accounting@example.com",
		}},
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.SignatureRequestAPI.SignatureRequestBulkCreateEmbeddedWithTemplate(ctx).SignatureRequestBulkCreateEmbeddedWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

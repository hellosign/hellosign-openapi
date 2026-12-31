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
	if os.Getenv("CLIENT_ID") == "" || os.Getenv("TEMPLATE_ID") == "" {
		log.Fatal("Set CLIENT_ID and TEMPLATE_ID")
	}
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.UnclaimedDraftCreateEmbeddedWithTemplateRequest{
		ClientId:              os.Getenv("CLIENT_ID"),
		TemplateIds:           []string{os.Getenv("TEMPLATE_ID")},
		RequesterEmailAddress: "jack@dropboxsign.com",
		Signers: []sign.SubUnclaimedDraftTemplateSigner{sign.SubUnclaimedDraftTemplateSigner{
			Role:         "Client",
			Name:         "George",
			EmailAddress: "george@example.com",
		}},
		Ccs: []sign.SubCC{sign.SubCC{
			Role:         "Accounting",
			EmailAddress: "accounting@dropboxsign.com",
		}},
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.UnclaimedDraftAPI.UnclaimedDraftCreateEmbeddedWithTemplate(ctx).UnclaimedDraftCreateEmbeddedWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

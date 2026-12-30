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
	body := sign.UnclaimedDraftCreateEmbeddedWithTemplateRequest{
		ClientId:              "b6b8e7deaf8f0b95c029dca049356d4a2cf9710a",
		TemplateIds:           []string{"61a832ff0d8423f91d503e76bfbcc750f7417c78"},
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
		TestMode: sign.PtrBool(false),
	}
	result, _, err := client.UnclaimedDraftAPI.UnclaimedDraftCreateEmbeddedWithTemplate(ctx).UnclaimedDraftCreateEmbeddedWithTemplateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

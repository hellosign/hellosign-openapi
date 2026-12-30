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
	body := sign.TemplateCreateEmbeddedDraftRequest{
		ClientId: "37dee8d8440c66d54cfa05d92c160882",
		FileUrls: []string{"https://www.dropbox.com/s/ad9qnhbrjjn64tu/mutual-NDA-example.pdf?dl=1"},
		Title:    sign.PtrString("Test Template"),
		Subject:  sign.PtrString("Please sign this document"),
		Message:  sign.PtrString("For your approval"),
		SignerRoles: []sign.SubTemplateRole{sign.SubTemplateRole{
			Name:  sign.PtrString("Client"),
			Order: *sign.NewNullableInt32(sign.PtrInt32(0)),
		}, sign.SubTemplateRole{
			Name:  sign.PtrString("Witness"),
			Order: *sign.NewNullableInt32(sign.PtrInt32(1)),
		}},
		CcRoles: []string{"Manager"},
		MergeFields: []sign.SubMergeField{sign.SubMergeField{
			Name: "Full Name",
			Type: "text",
		}, sign.SubMergeField{
			Name: "Is Registered?",
			Type: "checkbox",
		}},
		FieldOptions: &sign.SubFieldOptions{
			DateFormat: "DD - MM - YYYY",
		},
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.TemplateAPI.TemplateCreateEmbeddedDraft(ctx).TemplateCreateEmbeddedDraftRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

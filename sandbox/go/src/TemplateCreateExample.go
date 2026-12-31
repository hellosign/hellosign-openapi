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
	body := sign.TemplateCreateRequest{
		ClientId: sign.PtrString("37dee8d8440c66d54cfa05d92c160882"),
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
		FormFieldsPerDocument: []sign.SubFormFieldsPerDocumentBase{sign.SubFormFieldsPerDocumentText{
			DocumentIndex:  0,
			ApiId:          "uniqueIdHere_1",
			Name:           sign.PtrString(""),
			Placeholder:    sign.PtrString(""),
			Type:           "text",
			X:              112,
			Y:              328,
			Width:          100,
			Height:         16,
			Required:       true,
			Signer:         sign.SignerIndex(1),
			Page:           *sign.NewNullableInt32(sign.PtrInt32(1)),
			ValidationType: sign.PtrString("numbers_only"),
		}.AsBase(), sign.SubFormFieldsPerDocumentSignature{
			DocumentIndex: 0,
			ApiId:         "uniqueIdHere_2",
			Name:          sign.PtrString(""),
			Type:          "signature",
			X:             530,
			Y:             415,
			Width:         120,
			Height:        30,
			Required:      true,
			Signer:        sign.SignerIndex(0),
			Page:          *sign.NewNullableInt32(sign.PtrInt32(1)),
		}.AsBase()},
		TestMode: sign.PtrBool(true),
	}
	result, _, err := client.TemplateAPI.TemplateCreate(ctx).TemplateCreateRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

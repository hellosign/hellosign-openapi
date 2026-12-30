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
	body := sign.FaxSendRequest{
		FileUrls:         []string{"https://www.dropbox.com/s/ad9qnhbrjjn64tu/mutual-NDA-example.pdf?dl=1"},
		TestMode:         sign.PtrBool(true),
		Recipient:        "16690000001",
		Sender:           sign.PtrString("16690000000"),
		CoverPageTo:      sign.PtrString("Jill Fax"),
		CoverPageMessage: sign.PtrString("I'm sending you a fax!"),
		CoverPageFrom:    sign.PtrString("Faxer Faxerson"),
		Title:            sign.PtrString("This is what the fax is about!"),
	}
	result, _, err := client.FaxAPI.FaxSend(ctx).FaxSendRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

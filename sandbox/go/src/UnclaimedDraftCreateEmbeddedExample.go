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
	if os.Getenv("CLIENT_ID") == "" {
		log.Fatal("Set CLIENT_ID")
	}
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.UnclaimedDraftCreateEmbeddedRequest{
		ClientId:              os.Getenv("CLIENT_ID"),
		FileUrls:              []string{"https://www.dropbox.com/s/ad9qnhbrjjn64tu/mutual-NDA-example.pdf?dl=1"},
		RequesterEmailAddress: "jack@dropboxsign.com",
		TestMode:              sign.PtrBool(true),
	}
	result, _, err := client.UnclaimedDraftAPI.UnclaimedDraftCreateEmbedded(ctx).UnclaimedDraftCreateEmbeddedRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

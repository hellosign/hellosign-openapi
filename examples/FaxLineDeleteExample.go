package main

import (
	"context"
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
	body := sign.FaxLineDeleteRequest{
		Number: "[FAX_NUMBER]",
	}
	res, err := client.FaxLineAPI.FaxLineDelete(ctx).FaxLineDeleteRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	log.Println(res.Status)
}

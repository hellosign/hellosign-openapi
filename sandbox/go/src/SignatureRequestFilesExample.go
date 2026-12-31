package main

import (
	"context"
	"io"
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
	result, _, err := client.SignatureRequestAPI.SignatureRequestFiles(ctx, "YOUR_SIGNATURE_REQUEST_ID").FileType("pdf").Execute()
	if err != nil {
		log.Fatal(err)
	}
	defer os.Remove(result.Name())
	defer result.Close()
	if _, err := io.Copy(os.Stdout, result); err != nil {
		log.Print(err)
	}
}

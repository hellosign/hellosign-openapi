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
	if os.Getenv("DROPBOX_SIGN_CONFIRM") != "TemplateUpdateFiles" {
		log.Fatal("This example modifies the connected account or its resources. Set DROPBOX_SIGN_CONFIRM=TemplateUpdateFiles to proceed.")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	key := os.Getenv("DROPBOX_SIGN_API_KEY")
	if key == "" {
		log.Fatal("Set DROPBOX_SIGN_API_KEY")
	}
	ctx = context.WithValue(ctx, sign.ContextBasicAuth, sign.BasicAuth{UserName: key})
	client := sign.NewAPIClient(sign.NewConfiguration())
	body := sign.TemplateUpdateFilesRequest{
		FileUrls: []string{"https://www.dropbox.com/s/ad9qnhbrjjn64tu/mutual-NDA-example.pdf?dl=1"},
	}
	result, _, err := client.TemplateAPI.TemplateUpdateFiles(ctx, "YOUR_TEMPLATE_ID").TemplateUpdateFilesRequest(body).Execute()
	if err != nil {
		log.Fatal(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Print(err)
	}
}

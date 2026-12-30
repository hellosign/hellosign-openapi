package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	sign "github.com/hellosign/dropbox-sign-go"
)

func main() {
	// Read the webhook's decoded "json" form field from stdin.
	var callback sign.EventCallbackRequest
	if err := json.NewDecoder(os.Stdin).Decode(&callback); err != nil {
		log.Fatal("Invalid callback JSON")
	}
	helper := sign.EventCallbackHelper{}
	if !helper.IsValid(os.Getenv("DROPBOX_SIGN_API_KEY"), &callback) {
		log.Fatal("Invalid callback signature or missing API key")
	}
	fmt.Println(helper.GetCallbackType(&callback))
}

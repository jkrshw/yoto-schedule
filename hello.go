package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2/clientcredentials"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()
	conf := &clientcredentials.Config{
		ClientID:       os.Getenv("YOTO_CLIENT_ID"),
		ClientSecret:   os.Getenv("YOTO_CLIENT_SECRET"),
		Scopes:         []string{"family:devices:manage", "offline_access"},
		TokenURL:       "https://login.yotoplay.com/oauth/token",
		EndpointParams: url.Values{"audience": {"https://api.yotoplay.com"}},
	}

	client := conf.Client(ctx)

	resp, err := client.Get("https://api.yotoplay.com/device-v2/devices/mine")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Response status:", resp.Status)
}

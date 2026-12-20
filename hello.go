package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

func callback(ctx context.Context, conf *oauth2.Config, verifier string, w http.ResponseWriter, req *http.Request) {

	code := req.FormValue("code")

	tok, err := conf.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		log.Fatal(err)
	}

	client := newYotoClient(conf.Client(ctx, tok))

	devices, err := client.getDevices()
	if err != nil {
		log.Fatal(err)
	}

	for i, d := range devices.Devices {
		fmt.Printf("Device %d: %s - %s\n", i, d.Name, d.DeviceId)
	}

	patch := map[string]interface{}{"dayTime": "09:00", "nightTime": "23:00"}

	resp, err := client.patchDeviceConfigFields(device{DeviceId: "y2YFSzKyug5u3Zr1nvYdLwZO"}, patch)

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Response: %s\n", resp.Status)

	os.Exit(0)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()
	conf := &oauth2.Config{
		ClientID: os.Getenv("YOTO_CLIENT_ID"),
		// ClientSecret: os.Getenv("YOTO_CLIENT_SECRET"),
		Scopes:      []string{"family:devices:view", "family:devices:manage", "offline_access"},
		RedirectURL: "http://localhost:8090/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://login.yotoplay.com/authorize",
			TokenURL: "https://login.yotoplay.com/oauth/token",
		},
	}

	// use PKCE to protect against CSRF attacks
	// https://www.ietf.org/archive/id/draft-ietf-oauth-security-topics-22.html#name-countermeasures-6
	verifier := oauth2.GenerateVerifier()

	// Redirect user to consent page to ask for permission
	// for the scopes specified above.
	url := conf.AuthCodeURL("state", oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("audience", "https://api.yotoplay.com"))
	fmt.Printf("Visit the URL for the auth dialog: %v\n", url)

	handler := func(w http.ResponseWriter, r *http.Request) {
		callback(ctx, conf, verifier, w, r)
	}

	http.HandleFunc("/callback", handler)

	http.ListenAndServe(":8090", nil)
}

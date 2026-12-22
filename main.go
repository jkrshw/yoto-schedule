package main

import (
	"context"
	"embed"
	"encoding/gob"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/patrickmn/go-cache"
	"golang.org/x/oauth2"
)

var (
	clientID        = os.Getenv("YOTO_CLIENT_ID")
	clientSecret    = os.Getenv("YOTO_CLIENT_SECRET")
	redirectURL     = "http://localhost:8080/callback"
	cookieSecretKey = []byte(os.Getenv("COOKIE_SECRET_KEY"))
)

var (
	// Cache for storing state
	stateCache = cache.New(10*time.Minute, 20*time.Minute)

	oauth2Config = oauth2.Config{
		ClientID: os.Getenv("YOTO_CLIENT_ID"),
		// ClientSecret: os.Getenv("YOTO_CLIENT_SECRET"),
		Scopes:      []string{"family:devices:view", "family:devices:manage", "offline_access"},
		RedirectURL: "http://localhost:8090/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://login.yotoplay.com/authorize",
			TokenURL: "https://login.yotoplay.com/oauth/token",
		},
	}
)

//go:embed templates/*
var templatesFS embed.FS

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	oauth2Config.ClientID = os.Getenv("YOTO_CLIENT_ID")
	cookieSecretKey = []byte(os.Getenv("COOKIE_SECRET_KEY"))

	r := gin.Default()

	store := cookie.NewStore(cookieSecretKey)
	r.Use(sessions.Sessions("mysession", store))

	gob.Register(&oauth2.Token{})

	// Set HTML templates
	r.SetHTMLTemplate(template.Must(template.ParseFS(templatesFS, "templates/*")))

	// Home route
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Yoto Sleepy Time Schedule",
		})
	})

	// Login route - Redirect to GitHub for authentication
	r.GET("/login", func(c *gin.Context) {
		// use PKCE to protect against CSRF attacks
		// https://www.ietf.org/archive/id/draft-ietf-oauth-security-topics-22.html#name-countermeasures-6
		verifier := oauth2.GenerateVerifier()

		// Redirect user to consent page to ask for permission
		// for the scopes specified above.
		authURL := oauth2Config.AuthCodeURL(verifier, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
			oauth2.SetAuthURLParam("audience", "https://api.yotoplay.com"))

		fmt.Printf("Visit the URL for the auth dialog: %v\n", authURL)

		// Store state for later verification
		stateCache.Set(verifier, true, cache.DefaultExpiration)

		// Redirect to Yoto for authentication
		c.Redirect(http.StatusFound, authURL)
	})

	// Callback route - Handle GitHub authentication callback
	r.GET("/callback", func(c *gin.Context) {

		// Retrieve and verify state
		state := c.Query("state")
		if _, exists := stateCache.Get(state); !exists {
			c.String(http.StatusBadRequest, "Invalid state value")
			return
		}
		stateCache.Delete(state)

		// Retrieve code
		code := c.Query("code")
		if code == "" {
			c.String(http.StatusBadRequest, "Authorization code not provided")
			return
		}

		// Exchange code for access token
		token, err := oauth2Config.Exchange(context.Background(), code, oauth2.VerifierOption(state))
		if err != nil {
			c.String(
				http.StatusInternalServerError,
				"Unable to exchange access token: "+err.Error(),
			)
			return
		}

		session := sessions.Default(c)
		session.Set("token", token)
		session.Save()

		// Display user information on success page
		c.HTML(http.StatusOK, "success.html", gin.H{
			"title": "Authentication Successful",
		})
	})

	r.GET("/logout", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Clear()
		session.Save()
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
	})

	r.GET("/user/devices", func(c *gin.Context) {
		session := sessions.Default(c)
		tokenVal := session.Get("token")
		if tokenVal == nil {
			c.HTML(http.StatusUnauthorized, "error.html", gin.H{"title": "Not logged in", "error": "Please login in to access devices"})
			return
		}
		token := tokenVal.(*oauth2.Token)

		client := newYotoClient(oauth2Config.Client(context.Background(), token))

		devices, err := client.getDevices()
		if err != nil {
			log.Fatal(err)
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{"title": "Unexpected error", "error": "Please try again later"})
			return
		}

		c.HTML(http.StatusOK, "devices.html", gin.H{"devices": devices.Devices})
	})

	r.PUT("/user/devices/:deviceId", func(c *gin.Context) {
		session := sessions.Default(c)
		tokenVal := session.Get("token")
		if tokenVal == nil {
			c.HTML(http.StatusUnauthorized, "error.html", gin.H{"title": "Not logged in", "error": "Please login in to access devices"})
			return
		}
		token := tokenVal.(*oauth2.Token)

		client := newYotoClient(oauth2Config.Client(context.Background(), token))

		deviceId := c.Param("deviceId")

		patch := map[string]interface{}{"dayTime": "09:00", "nightTime": "23:00"}

		resp, err := client.patchDeviceConfigFields(device{DeviceId: deviceId}, patch)
		if err != nil {
			log.Fatal(err)
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{"title": "Unexpected error", "error": "Please try again later"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": resp.Status})
	})

	// Start server
	log.Println("Server running at http://localhost:8090")
	if err := r.Run(":8090"); err != nil {
		log.Fatal(err)
	}
}

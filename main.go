package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mile-tree-application/strava-integration-poc/internal/adapter/strava"
	"github.com/mile-tree-application/strava-integration-poc/internal/core"
)

func main() {
	loadDotEnv(".env")

	cfg := strava.Config{
		ClientID:     os.Getenv("STRAVA_CLIENT_ID"),
		ClientSecret: os.Getenv("STRAVA_CLIENT_SECRET"),
		RedirectURI:  envOr("STRAVA_REDIRECT_URI", "http://localhost:8080/callback"),
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		log.Fatal("set STRAVA_CLIENT_ID and STRAVA_CLIENT_SECRET (see .env.example)")
	}

	svc := core.NewService(strava.NewClient(cfg))
	ctx := context.Background()

	// 1. Authenticate: send the user to Strava, capture the code, exchange it.
	authURL := svc.AuthorizationURL([]string{"read", "activity:read_all"})
	code, err := obtainAuthCode(cfg.RedirectURI, authURL)
	if err != nil {
		log.Fatalf("obtain auth code: %v", err)
	}

	token, err := svc.AuthenticateWithStrava(ctx, code)
	if err != nil {
		log.Fatalf("authenticate: %v", err)
	}
	athlete := token.Athlete
	fmt.Printf("\n✅ Authenticated as %s %s (id=%d), token expires %s\n",
		athlete.Firstname, athlete.Lastname, athlete.ID,
		token.ExpiresAtTime().Format(time.RFC3339))

	// 2. Sync running activities (paginated under the hood).
	runs, err := svc.GetUsersRunningActivities(ctx, token.AccessToken, 30)
	if err != nil {
		log.Fatalf("sync activities: %v", err)
	}
	fmt.Printf("\n🏃 Found %d running activities:\n", len(runs))
	for _, a := range runs {
		fmt.Printf("  - [%d] %-30s %6.2f km  %s\n",
			a.ID, a.Name, a.Distance/1000, a.StartDateLocal.Format("2006-01-02"))
	}

	if len(runs) == 0 {
		return
	}

	// 3. Get one activity in detail.
	details, err := svc.GetActivityByID(ctx, token.AccessToken, runs[0].ID)
	if err != nil {
		log.Fatalf("get activity by id: %v", err)
	}
	fmt.Printf("\n📊 Activity %d detail:\n", details.ID)
	fmt.Printf("  name:      %s\n", details.Name)
	fmt.Printf("  sport:     %s\n", details.SportType)
	fmt.Printf("  distance:  %.2f km\n", details.Distance/1000)
	fmt.Printf("  moving:    %s\n", time.Duration(details.MovingTime)*time.Second)
	fmt.Printf("  elevation: %.0f m\n", details.TotalElevationGain)
	fmt.Printf("  calories:  %.0f\n", details.Calories)
	fmt.Printf("  splits:    %d, laps: %d\n", len(details.Splits), len(details.Laps))
}

// obtainAuthCode opens a local server on the redirect URI's port, prints the
// consent URL, and blocks until Strava redirects back with the ?code param.
func obtainAuthCode(redirectURI, authURL string) (string, error) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", fmt.Errorf("bad redirect uri: %w", err)
	}

	fmt.Println("Open this URL in your browser to authorize:")
	fmt.Println("\n  " + authURL + "\n")

	codeCh := make(chan string, 1)
	srv := &http.Server{Addr: ":" + portOf(u)}
	http.HandleFunc(u.Path, func(w http.ResponseWriter, r *http.Request) {
		if errStr := r.URL.Query().Get("error"); errStr != "" {
			http.Error(w, "authorization denied: "+errStr, http.StatusBadRequest)
			codeCh <- ""
			return
		}
		fmt.Fprintln(w, "✅ Authorized. You can close this tab and return to the terminal.")
		codeCh <- r.URL.Query().Get("code")
	})

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("callback server: %v", err)
		}
	}()
	defer srv.Shutdown(context.Background())

	code := <-codeCh
	if code == "" {
		return "", fmt.Errorf("no authorization code received")
	}
	return code, nil
}

func portOf(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	return "80"
}

// loadDotEnv loads simple KEY=VALUE lines from a .env file into the environment.
// Missing file is fine; existing env vars are not overwritten.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

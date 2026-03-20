package seed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"test-client/internal/config"
)

type apiResponse struct {
	Status bool            `json:"status"`
	Result json.RawMessage `json:"result"`
	Error  any             `json:"error"`
}

type authResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type clientResult struct {
	ClientSecret string `json:"client_secret"`
}

func Run(cfg *config.Config) error {
	// 1. Create test user
	log.Println("seed: creating test user...")
	userBody, _ := json.Marshal(map[string]any{
		"Name":     cfg.SeedUserName,
		"Email":    cfg.SeedUserEmail,
		"Password": cfg.SeedUserPassword,
		"Rights": []map[string]any{
			{"Name": "admin", "Value": true},
			{"Name": "org_id", "Value": 42},
		},
	})

	resp, err := http.Post(cfg.OIDCIssuer+"/user/create", "application/json", bytes.NewReader(userBody))
	if err != nil {
		return fmt.Errorf("failed to reach OIDC server: %w (is it running at %s?)", err, cfg.OIDCIssuer)
	}

	if resp.StatusCode == 201 {
		log.Println("seed: test user created")
	} else {
		var response any
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			log.Fatalf("seed: user not created: json invalid\n")
		}
		log.Printf("seed: user not created: %v\n", response)
		// log.Println("seed: test user may already exist, continuing...")
	}

	resp.Body.Close()

	// 2. Login to get bearer token
	log.Println("seed: authenticating...")
	authBody, _ := json.Marshal(map[string]string{
		"email":    cfg.SeedUserEmail,
		"password": cfg.SeedUserPassword,
	})

	resp, err = http.Post(cfg.OIDCIssuer+"/auth/", "application/json", bytes.NewReader(authBody))
	if err != nil {
		return fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var authResp apiResponse
	if err := json.Unmarshal(body, &authResp); err != nil {
		return fmt.Errorf("failed to parse auth response: %w", err)
	}
	if !authResp.Status {
		return fmt.Errorf("auth failed: %s", string(body))
	}

	var auth authResult
	if err := json.Unmarshal(authResp.Result, &auth); err != nil {
		return fmt.Errorf("failed to parse auth result: %w", err)
	}

	// 3. Register OIDC client
	log.Println("seed: registering OIDC client...")
	fmt.Println([]string{cfg.RedirectURI})
	clientBody, _ := json.Marshal(map[string]any{
		"name":          "Test Client",
		"client_id":     cfg.ClientId,
		"redirect_urls": []string{cfg.RedirectURI},
		"scopes":        []string{"openid", "email", "profile"},
	})

	req, _ := http.NewRequest("POST", cfg.OIDCIssuer+"/client/create", bytes.NewReader(clientBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+auth.AccessToken)

	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("client create request failed: %w", err)
	}
	defer resp2.Body.Close()

	body, _ = io.ReadAll(resp2.Body)
	var clientResp apiResponse
	if err := json.Unmarshal(body, &clientResp); err != nil {
		return fmt.Errorf("failed to parse client response: %w", err)
	}

	if !clientResp.Status {
		return fmt.Errorf(
			"failed to register client (it may already exist). Delete oidc.sqlite and restart the OIDC server, then try again. Response: %s",
			string(body),
		)
	}

	var client clientResult
	if err := json.Unmarshal(clientResp.Result, &client); err != nil {
		return fmt.Errorf("failed to parse client result: %w", err)
	}

	if client.ClientSecret == "" {
		return fmt.Errorf("client_secret is empty in response. Delete oidc.sqlite and restart the OIDC server")
	}

	cfg.ClientSecret = client.ClientSecret
	log.Printf("seed: client registered (secret: %s...)", cfg.ClientSecret[:4])
	return nil
}

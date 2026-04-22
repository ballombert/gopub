package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const defaultBaseURL = "https://beatrice.allombert.fr"

type Client struct {
	baseURL  string
	alias    string
	password string
	token    string
	http     *http.Client
}

type LoginRequest struct {
	Alias string `json:"alias"`
	Pass  string `json:"pass"`
}

type LoginResponse struct {
	Data struct {
		AccessToken string `json:"access_token"`
	} `json:"data"`
}

type CollectionUpdateRequest struct {
	CustomCSS string `json:"customCSS"`
}

type CollectionResponse struct {
	Data struct {
		ID        string `json:"id"`
		CustomCSS string `json:"customCSS"`
	} `json:"data"`
}

func NewClient(baseURL, alias, password string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		alias:    alias,
		password: password,
		http:     &http.Client{},
	}
}

func (c *Client) authenticate() error {
	loginReq := LoginRequest{
		Alias: c.alias,
		Pass:  c.password,
	}

	body, err := json.Marshal(loginReq)
	if err != nil {
		return fmt.Errorf("failed to marshal login request: %w", err)
	}

	resp, err := c.http.Post(
		c.baseURL+"/api/auth/login",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("authentication request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("authentication failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("failed to decode login response: %w", err)
	}

	c.token = loginResp.Data.AccessToken
	if c.token == "" {
		return fmt.Errorf("no access token in response")
	}

	return nil
}

func (c *Client) UpdateCollectionCSS(customCSS string) error {
	if c.token == "" {
		if err := c.authenticate(); err != nil {
			return err
		}
	}

	updateReq := CollectionUpdateRequest{
		CustomCSS: customCSS,
	}

	reqBody, err := json.Marshal(updateReq)
	if err != nil {
		return fmt.Errorf("failed to marshal update request: %w", err)
	}

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf("%s/api/collections/%s", c.baseURL, c.alias),
		bytes.NewReader(reqBody),
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Token %s", c.token))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("update request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var collResp CollectionResponse
	if err := json.Unmarshal(respBody, &collResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	return nil
}

func readFileContent(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", filePath, err)
	}
	return string(content), nil
}

func main() {
	// Define flags
	alias := flag.String("alias", "", "WriteFreely alias (required)")
	password := flag.String("pass", "", "WriteFreely password (required)")
	baseURL := flag.String("url", defaultBaseURL, "Base URL of WriteFreely instance")
	cssFile := flag.String("file", "", "Path to CSS file to upload (required)")

	flag.Parse()

	// Validate required flags
	if *alias == "" {
		fmt.Fprintf(os.Stderr, "Error: -alias is required\n")
		os.Exit(1)
	}
	if *password == "" {
		fmt.Fprintf(os.Stderr, "Error: -pass is required\n")
		os.Exit(1)
	}
	if *cssFile == "" {
		fmt.Fprintf(os.Stderr, "Error: -file is required\n")
		os.Exit(1)
	}

	// Read CSS file
	cssContent, err := readFileContent(*cssFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Create client and update
	client := NewClient(*baseURL, *alias, *password)

	fmt.Fprintf(os.Stderr, "Authenticating as %s...\n", *alias)
	if err := client.authenticate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Updating CSS for collection %s...\n", *alias)
	if err := client.UpdateCollectionCSS(cssContent); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Custom CSS updated successfully!\n")
	fmt.Printf("  Collection: %s\n", *alias)
	fmt.Printf("  CSS file: %s\n", *cssFile)
	fmt.Printf("  URL: %s\n", *baseURL)
}

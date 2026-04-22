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
	baseURL string
	alias   string
	password string
	token   string
	http    *http.Client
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

type PostRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type PostResponse struct {
	Data struct {
		ID string `json:"id"`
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

func (c *Client) PublishPost(title, body string) (string, error) {
	if c.token == "" {
		if err := c.authenticate(); err != nil {
			return "", err
		}
	}

	postReq := PostRequest{
		Title: title,
		Body:  body,
	}

	reqBody, err := json.Marshal(postReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal post request: %w", err)
	}

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf("%s/api/collections/%s/posts", c.baseURL, c.alias),
		bytes.NewReader(reqBody),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Token %s", c.token))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("publish request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("publish failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	var postResp PostResponse
	if err := json.Unmarshal(respBody, &postResp); err != nil {
		return "", fmt.Errorf("failed to decode post response: %w", err)
	}

	return postResp.Data.ID, nil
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
	title := flag.String("title", "", "Post title (required)")
	body := flag.String("body", "", "Post body content")
	file := flag.String("file", "", "Path to markdown file to publish")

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
	if *title == "" {
		fmt.Fprintf(os.Stderr, "Error: -title is required\n")
		os.Exit(1)
	}

	// Get post body from either -body or -file
	var postBody string
	var err error

	if *file != "" && *body != "" {
		fmt.Fprintf(os.Stderr, "Error: cannot use both -body and -file\n")
		os.Exit(1)
	}

	if *file != "" {
		postBody, err = readFileContent(*file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else if *body != "" {
		postBody = *body
	} else {
		// Read from stdin if no body or file provided
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
			os.Exit(1)
		}
		postBody = string(content)
	}

	if postBody == "" {
		fmt.Fprintf(os.Stderr, "Error: post body cannot be empty\n")
		os.Exit(1)
	}

	// Create client and publish
	client := NewClient(*baseURL, *alias, *password)

	fmt.Fprintf(os.Stderr, "Publishing to %s...\n", *baseURL)
	postID, err := client.PublishPost(*title, postBody)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Post published successfully!\n")
	fmt.Printf("  Post ID: %s\n", postID)
	fmt.Printf("  Title: %s\n", *title)
	fmt.Printf("  URL: %s/blog/%s\n", *baseURL, postID)
}

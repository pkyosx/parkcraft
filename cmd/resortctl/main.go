package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var localURL = regexp.MustCompile(`^http://127\.0\.0\.1:\d{1,5}/mcp$`)

type authTransport struct {
	token string
}

func (t authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	request := req.Clone(req.Context())
	request.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(request)
}

func run(credential, tool string, input map[string]any) error {
	raw, err := os.ReadFile(credential)
	if err != nil {
		return err
	}
	var config struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &config); err != nil {
		return errors.New("invalid credential file")
	}
	if !localURL.MatchString(config.URL) || config.Token == "" {
		return errors.New("expected a local AI Resort credential")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "resortctl", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   config.URL,
		HTTPClient: &http.Client{Transport: authTransport{token: config.Token}, Timeout: 10 * time.Second},
	}, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	output := json.NewEncoder(os.Stdout)
	output.SetIndent("", "  ")
	if tool == "tools" {
		result, err := session.ListTools(ctx, nil)
		if err != nil {
			return err
		}
		return output.Encode(result)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: input})
	if err != nil {
		return err
	}
	if result.IsError {
		if err := output.Encode(result.Content); err != nil {
			return err
		}
		return errors.New("game tool rejected the request")
	}
	return output.Encode(result.StructuredContent)
}

func main() {
	if len(os.Args) != 3 && len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: resortctl credential-file tool-name [input-json-file]")
		os.Exit(2)
	}
	input := make(map[string]any)
	if len(os.Args) == 4 {
		data, err := os.ReadFile(os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		if err := json.Unmarshal(data, &input); err != nil {
			log.Fatal(err)
		}
	}
	if err := run(os.Args[1], os.Args[2], input); err != nil {
		log.Fatal(err)
	}
}

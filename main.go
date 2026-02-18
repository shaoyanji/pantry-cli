package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Client struct {
	PantryID string
	Client   *http.Client
}

func NewClient(pantryID string) *Client {
	return &Client{
		PantryID: pantryID,
		Client:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	var buf io.Reader
	if body != nil {
		js, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		buf = bytes.NewReader(js)
	}
	url := "https://getpantry.cloud/apiv1/pantry/" + c.PantryID + path
	req, err := http.NewRequest(method, url, buf)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func loadConfig() string {
	if id := os.Getenv("PANTRY_API_KEY"); id != "" {
		return id
	}
	return ""
}

func main() {
	root := &cobra.Command{
		Use:   "pantry",
		Short: "GetPantry Cloud JSON Storage CLI",
		Long:  "CRUD for Pantry baskets. Auth via PANTRY_API_KEY (pantry ID).",
	}

	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Show pantry info and basket list",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			pid := loadConfig()
			if pid == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(pid)
			out, err := client.do("GET", "/", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	basketGetCmd := &cobra.Command{
		Use:   "basket-get <basketName>",
		Short: "Get basket contents",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pid := loadConfig()
			if pid == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(pid)
			out, err := client.do("GET", "/basket/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	basketSetCmd := &cobra.Command{
		Use:   "basket-set <basketName> [--json <json>]",
		Short: "Create or overwrite basket contents",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pid := loadConfig()
			if pid == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				data, err := io.ReadAll(os.Stdin)
				if err != nil {
					return fmt.Errorf("no JSON provided via --json or stdin")
				}
				jsonStr = string(data)
			}
			var payload interface{}
			if err := json.Unmarshal([]byte(jsonStr), &payload); err != nil {
				return fmt.Errorf("invalid JSON: %w", err)
			}
			client := NewClient(pid)
			out, err := client.do("POST", "/basket/"+args[0], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	basketSetCmd.Flags().String("json", "", "JSON payload for basket contents (object). Reads stdin if omitted.")

	basketDeleteCmd := &cobra.Command{
		Use:   "basket-delete <basketName>",
		Short: "Delete a basket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pid := loadConfig()
			if pid == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(pid)
			out, err := client.do("DELETE", "/basket/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	root.AddCommand(infoCmd)
	root.AddCommand(basketGetCmd)
	root.AddCommand(basketSetCmd)
	root.AddCommand(basketDeleteCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
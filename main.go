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
	Base    string
	APIKey  string
	Client  *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		Base:   "https://getpantry.cloud/apiv1",
		APIKey: apiKey,
		Client: &http.Client{Timeout: 30 * time.Second},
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
	req, err := http.NewRequest(method, c.Base+path, buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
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
	if key := os.Getenv("PANTRY_API_KEY"); key != "" {
		return key
	}
	return ""
}

func main() {
	root := &cobra.Command{
		Use:   "pantry",
		Short: "GetPantry Cloud JSON Storage CLI",
		Long:  "CRUD for Pantry baskets and items. Auth via PANTRY_API_KEY.",
	}

	// Basket commands
	basketCreateCmd := &cobra.Command{
		Use:   "basket-create <basketId> [--description <text>]",
		Short: "Create a new basket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			desc, _ := cmd.Flags().GetString("description")
			payload := map[string]string{
				"name":        args[0],
				"description": desc,
			}
			client := NewClient(key)
			out, err := client.do("POST", "/baskets", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	basketCreateCmd.Flags().String("description", "", "Basket description")

	basketListCmd := &cobra.Command{
		Use:   "basket-list",
		Short: "List baskets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/baskets", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	basketGetCmd := &cobra.Command{
		Use:   "basket-get <basketId>",
		Short: "Get basket details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/baskets/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	basketUpdateCmd := &cobra.Command{
		Use:   "basket-update <basketId> [--name <newName>] [--description <newDesc>]",
		Short: "Update basket metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			payload := make(map[string]string)
			if name, _ := cmd.Flags().GetString("name"); name != "" {
				payload["name"] = name
			}
			if desc, _ := cmd.Flags().GetString("description"); desc != "" {
				payload["description"] = desc
			}
			if len(payload) == 0 {
				return fmt.Errorf("no update fields provided")
			}
			client := NewClient(key)
			out, err := client.do("PUT", "/baskets/"+args[0], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	basketUpdateCmd.Flags().String("name", "", "New basket name")
	basketUpdateCmd.Flags().String("description", "", "New basket description")

	basketDeleteCmd := &cobra.Command{
		Use:   "basket-delete <basketId>",
		Short: "Delete a basket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/baskets/"+args[0], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	// Item commands
	itemAddCmd := &cobra.Command{
		Use:   "item-add <basketId> [--json <json>]",
		Short: "Add item(s) to basket (bulk)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			jsonStr, _ := cmd.Flags().GetString("json")
			if jsonStr == "" {
				// Try reading stdin if no flag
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
			client := NewClient(key)
			out, err := client.do("POST", "/baskets/"+args[0]+"/items", payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	itemAddCmd.Flags().String("json", "", "JSON payload (array or object). Reads stdin if omitted.")

	itemListCmd := &cobra.Command{
		Use:   "item-list <basketId>",
		Short: "List items in basket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("GET", "/baskets/"+args[0]+"/items", nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	itemUpdateCmd := &cobra.Command{
		Use:   "item-update <basketId> <itemId> --json <json>",
		Short: "Update an item",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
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
			client := NewClient(key)
			out, err := client.do("PUT", "/baskets/"+args[0]+"/items/"+args[1], payload)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}
	itemUpdateCmd.Flags().String("json", "", "JSON object with updated fields")

	itemDeleteCmd := &cobra.Command{
		Use:   "item-delete <basketId> <itemId>",
		Short: "Delete an item from basket",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := loadConfig()
			if key == "" {
				return fmt.Errorf("PANTRY_API_KEY not set")
			}
			client := NewClient(key)
			out, err := client.do("DELETE", "/baskets/"+args[0]+"/items/"+args[1], nil)
			if err != nil {
				return err
			}
			fmt.Println(string(out))
			return nil
		},
	}

	// Root add
	root.AddCommand(basketCreateCmd)
	root.AddCommand(basketListCmd)
	root.AddCommand(basketGetCmd)
	root.AddCommand(basketUpdateCmd)
	root.AddCommand(basketDeleteCmd)
	root.AddCommand(itemAddCmd)
	root.AddCommand(itemListCmd)
	root.AddCommand(itemUpdateCmd)
	root.AddCommand(itemDeleteCmd)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
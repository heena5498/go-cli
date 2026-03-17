package cmd

import (
    "encoding/json"
    "fmt"
    "github.com/spf13/cobra"
)

var postCmd = &cobra.Command{
    Use:   "post [path] [json-body]",
    Short: "Send a POST request",
    Args:  cobra.ExactArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        var payload map[string]any
        if err := json.Unmarshal([]byte(args[1]), &payload); err != nil {
            return fmt.Errorf("invalid JSON: %w", err)
        }
        data, err := client.Post(args[0], payload)
        if err != nil {
            return err
        }
        fmt.Println(string(data))
        return nil
    },
}

package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
    Use:   "delete [path]",
    Short: "Send a DELETE request",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        if err := client.Delete(args[0]); err != nil {
            return err
        }
        fmt.Println("Deleted successfully")
        return nil
    },
}

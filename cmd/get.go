package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
    Use:   "get [path]",
    Short: "Send a GET request",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        data, err := client.Get(args[0])
        if err != nil {
            return err
        }
        fmt.Println(string(data))
        return nil
    },
}

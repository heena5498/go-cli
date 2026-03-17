package cmd

import (
    "gocli/api"
    "os"

    "github.com/spf13/cobra"
)

var (
    baseURL string
    client  *api.Client
)

var rootCmd = &cobra.Command{
    Use:   "gocli",
    Short: "A CLI tool for interacting with REST APIs",
    PersistentPreRun: func(cmd *cobra.Command, args []string) {
        client = api.NewClient(baseURL)
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

func init() {
    rootCmd.PersistentFlags().StringVar(&baseURL, "url", "https://jsonplaceholder.typicode.com", "Base API URL")
    rootCmd.AddCommand(getCmd, postCmd, deleteCmd)
}

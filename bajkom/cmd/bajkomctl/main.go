package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bajkomctl",
	Short: "Manage bajkom via CLI.",
}

func main() {
	r := rootCmd

	if err := r.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

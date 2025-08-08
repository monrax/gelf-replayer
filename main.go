package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "gelf-replay",
		Short: "A GELF log receiver and replay tool",
		Long: `A Go application that listens for GELF logs on port 12201,
stores them for later replay to another location.`,
	}

	var serverCmd = &cobra.Command{
		Use:   "server",
		Short: "Start the GELF server",
		Long:  "Start listening for GELF logs on the configured port",
		Run: func(cmd *cobra.Command, args []string) {
			tcp, _ := cmd.Flags().GetBool("tcp")
			udp, _ := cmd.Flags().GetBool("udp")

			server := NewServer()
			if err := server.Start(tcp, udp); err != nil {
				fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
				os.Exit(1)
			}
		},
	}

	serverCmd.Flags().Bool("tcp", false, "Enable TCP listener")
	serverCmd.Flags().Bool("udp", false, "Enable UDP listener")

	var replayCmd = &cobra.Command{
		Use:   "replay [target-host:port]",
		Short: "Replay stored logs to a target",
		Long:  "Replay stored GELF logs to the specified target host:port. Can replay all logs, logs from a specific day, or a specific file.",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			target := args[0]
			day, _ := cmd.Flags().GetString("day")
			file, _ := cmd.Flags().GetString("file")

			replayer := NewReplayer()
			if err := replayer.Replay(target, day, file); err != nil {
				fmt.Fprintf(os.Stderr, "Error replaying logs: %v\n", err)
				os.Exit(1)
			}
		},
	}

	replayCmd.Flags().String("day", "", "Replay logs from a specific day (YYYY-MM-DD format)")
	replayCmd.Flags().String("file", "", "Replay logs from a specific file path")

	var listCmd = &cobra.Command{
		Use:   "list",
		Short: "List stored logs",
		Long:  "Show information about stored GELF logs",
		Run: func(cmd *cobra.Command, args []string) {
			storage := NewStorage()
			if err := storage.List(); err != nil {
				fmt.Fprintf(os.Stderr, "Error listing logs: %v\n", err)
				os.Exit(1)
			}
		},
	}

	var clearCmd = &cobra.Command{
		Use:   "clear",
		Short: "Clear stored logs",
		Long:  "Remove all stored GELF logs",
		Run: func(cmd *cobra.Command, args []string) {
			storage := NewStorage()
			if err := storage.Clear(); err != nil {
				fmt.Fprintf(os.Stderr, "Error clearing logs: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("All stored logs cleared")
		},
	}

	rootCmd.AddCommand(serverCmd, replayCmd, listCmd, clearCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

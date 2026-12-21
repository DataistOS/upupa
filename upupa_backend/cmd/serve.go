// upupa_backend/cmd/serve.go

package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var preServeHook func() error

type serveConfig struct {
	HTTP struct {
		Address string `yaml:"address"`
	} `yaml:"http"`
}

func NewServeCommand(handler http.Handler, version string) *cobra.Command {
	var httpAddr string
	var configPath string
	var showVersion bool
	var showInfo bool

	command := &cobra.Command{
		Use:          "serve",
		Short:        "Starts the Upupa web server",
		SilenceUsage: true,
		RunE: func(command *cobra.Command, args []string) error {
			if showInfo {
				printAppInfo()
				return nil
			}
			if showVersion {
				fmt.Printf("Upupa Backend Version: %s\n", version)
				return nil
			}

			httpFlagChanged := command.Flags().Changed("http")

			if configPath != "" {
				data, err := os.ReadFile(configPath)
				if err != nil {
					return fmt.Errorf("read config file %q: %w", configPath, err)
				}

				var config serveConfig
				decoder := yaml.NewDecoder(bytes.NewReader(data))
				decoder.KnownFields(true)
				if err := decoder.Decode(&config); err != nil {
					return fmt.Errorf("parse config file %q: %w", configPath, err)
				}

				if !httpFlagChanged && config.HTTP.Address != "" {
					httpAddr = config.HTTP.Address
				}
			}

			if httpAddr == "" {
				httpAddr = "127.0.0.1:8090"
			}

			if preServeHook != nil {
				if err := preServeHook(); err != nil {
					return err
				}
			}

			fmt.Printf("Server starting on http://%s...\n", httpAddr)

			err := http.ListenAndServe(httpAddr, handler)
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}

			return err
		},
	}

	command.PersistentFlags().StringVar(
		&httpAddr,
		"http",
		"127.0.0.1:8090",
		"TCP address to listen for the HTTP server (e.g. 127.0.0.1:8090)",
	)

	command.Flags().BoolVarP(
		&showInfo,
		"info",
		"i",
		false,
		"Print tool and system information",
	)

	command.PersistentFlags().StringVar(
		&configPath,
		"config",
		"",
		"Path to the YAML configuration file",
	)

	command.PersistentFlags().BoolVarP(
		&showVersion,
		"version",
		"v",
		false,
		"Print the version of Upupa backend",
	)

	return command

}

func printAppInfo() {
	fmt.Println("Upupa Backend Info")
	fmt.Printf("Version:  %s\n", Version)
	fmt.Printf("Go:       %s\n", runtime.Version())
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("CPUs:     %d\n", runtime.NumCPU())
	if hostname, err := os.Hostname(); err == nil {
		fmt.Printf("Hostname: %s\n", hostname)
	}
}

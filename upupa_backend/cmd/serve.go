// upupa_backend/cmd/serve.go

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"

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
	var port string
	var configPath string
	var showVersion bool
	var showInfo bool
	var jsonOutput bool
	var checkConfig bool

	command := &cobra.Command{
		Use:          "serve",
		Short:        "Starts the Upupa web server",
		SilenceUsage: true,
		RunE: func(command *cobra.Command, args []string) error {
			if showInfo {
				printAppInfo(jsonOutput)
				return nil
			}
			if showVersion {
				fmt.Printf("Upupa Backend Version: %s\n", version)
				return nil
			}
			if checkConfig {
				if configPath == "" {
					return fmt.Errorf("--check-config requires --config")
				}
				return checkConfigFile(configPath)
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

			if command.Flags().Changed("port") {
				p := strings.TrimPrefix(strings.TrimSpace(port), ":")
				n, err := strconv.Atoi(p)
				if err != nil || p == "" || n < 1 || n > 65535 {
					return fmt.Errorf("invalid --port value %q", port)
				}
				host := "127.0.0.1"
				if h, _, err := net.SplitHostPort(httpAddr); err == nil {
					host = h
				}
				httpAddr = net.JoinHostPort(host, p)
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

	command.PersistentFlags().StringVar(
		&port,
		"port",
		"",
		"TCP port to listen on (e.g. 8090); overrides port from --http/config",
	)

	command.Flags().BoolVarP(
		&showInfo,
		"info",
		"i",
		false,
		"Print tool and system information",
	)

	command.Flags().BoolVarP(
		&jsonOutput,
		"json",
		"j",
		false,
		"Output info as JSON (used with --info)",
	)

	command.Flags().BoolVar(
		&checkConfig,
		"check-config",
		false,
		"Validate the YAML configuration file and exit (used with --config)",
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

func checkConfigFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file %q: %w", path, err)
	}

	var config serveConfig
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil {
		return fmt.Errorf("parse config file %q: %w", path, err)
	}

	fmt.Printf("Config file %q is valid\n", path)
	return nil
}

func printAppInfo(jsonOutput bool) {
	hostname, _ := os.Hostname()
	totalRAM, availableRAM, ramOK := readRAMBytes()
	diskFree, diskTotal, diskOK := readDiskBytes(".")

	if jsonOutput {
		type ramJSON struct {
			TotalBytes     uint64 `json:"total_bytes"`
			AvailableBytes uint64 `json:"available_bytes"`
		}
		type diskJSON struct {
			FreeBytes  uint64 `json:"free_bytes"`
			TotalBytes uint64 `json:"total_bytes"`
		}
		info := struct {
			Version  string    `json:"version"`
			Go       string    `json:"go"`
			Platform string    `json:"platform"`
			CPUs     int       `json:"cpus"`
			Hostname string    `json:"hostname,omitempty"`
			RAM      *ramJSON  `json:"ram,omitempty"`
			Disk     *diskJSON `json:"disk,omitempty"`
		}{
			Version:  Version,
			Go:       runtime.Version(),
			Platform: runtime.GOOS + "/" + runtime.GOARCH,
			CPUs:     runtime.NumCPU(),
			Hostname: hostname,
		}
		if ramOK {
			info.RAM = &ramJSON{TotalBytes: totalRAM, AvailableBytes: availableRAM}
		}
		if diskOK {
			info.Disk = &diskJSON{FreeBytes: diskFree, TotalBytes: diskTotal}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(info)
		return
	}

	fmt.Println("Upupa Backend Info")
	fmt.Printf("Version:  %s\n", Version)
	fmt.Printf("Go:       %s\n", runtime.Version())
	fmt.Printf("Platform: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("CPUs:     %d\n", runtime.NumCPU())
	if hostname != "" {
		fmt.Printf("Hostname: %s\n", hostname)
	}
	if ramOK {
		fmt.Printf("RAM:      %s total, %s available\n", formatBytes(totalRAM), formatBytes(availableRAM))
	} else {
		fmt.Println("RAM:      unavailable")
	}
	if diskOK {
		fmt.Printf("Disk:     %s free of %s (current dir)\n", formatBytes(diskFree), formatBytes(diskTotal))
	} else {
		fmt.Println("Disk:     unavailable")
	}
}

func readRAMBytes() (total, available uint64, ok bool) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}

	var totalKB, availableKB uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB, _ = strconv.ParseUint(fields[1], 10, 64)
		case "MemAvailable:":
			availableKB, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}
	if totalKB == 0 {
		return 0, 0, false
	}
	return totalKB * 1024, availableKB * 1024, true
}

func readDiskBytes(path string) (free, total uint64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, false
	}
	return st.Bavail * uint64(st.Bsize), st.Blocks * uint64(st.Bsize), true
}

func formatBytes(b uint64) string {
	value := float64(b)
	for _, unit := range []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"} {
		if value < 1024 || unit == "PiB" {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
		value /= 1024
	}
	return ""
}

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type PiStatus struct {
	CPUTemp     string `json:"cpu_temp"`
	LoadAvg     string `json:"load_avg"`
	MemoryUsage string `json:"memory_usage"`
	DiskUsage   string `json:"disk_usage"`
}

func main() {
	var hostFlag string
	flag.StringVar(&hostFlag, "host", "", "override the saved host to call from")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage:")
		fmt.Println("  pipulse set host <ip:port>  - Save a default host")
		fmt.Println("  pipulse status              - Check status of saved host")
		os.Exit(1)
	}

	command := args[0]

	if command == "set" {
		if len(args) < 3 || args[1] != "host" {
			fmt.Println("Usage: pipulse set host <ip:port>")
			os.Exit(1)
		}
		targetHost := args[2]
		if err := saveHost(targetHost); err != nil {
			fmt.Printf("Failed to save host: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Default host successfully set to: %s\n", targetHost)
		return
	}

	var host string
	if hostFlag != "" {
		host = hostFlag
	} else {
		savedHost, err := loadHost()
		if err != nil {
			fmt.Printf("Error reading config: %v\n", err)
		}
		host = savedHost
	}

	if host == "" {
		fmt.Println("Error: No host specified. Set one using 'pipulse set host <ip>' or use the -host flag.")
		os.Exit(1)
	}

	switch command {
	case "status":
		url := fmt.Sprintf("http://%s/status", host)
		getStatus(url)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func getStatus(url string) {
	client := http.Client{
		Timeout: time.Second * 2,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("failed to create get request: %v\n", err)
		return
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("failed to execute get request: %v\n", err)
		return
	}

	if res.Body != nil {
		defer func() { _ = res.Body.Close() }()
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("failed to read the body from the response: %v\n", err)
	}

	var status PiStatus
	err = json.Unmarshal(body, &status)
	if err != nil {
		fmt.Println(string(body))
		return
	}

	fmt.Println("PiPulse Status Report")
	fmt.Println("--------------------------")
	fmt.Printf("CPU Temp:     %s\n", status.CPUTemp)
	fmt.Printf("Load Average: %s\n", status.LoadAvg)
	fmt.Printf("Memory:       %s\n", status.MemoryUsage)
	fmt.Printf("Disk Usage:   %s\n", status.DiskUsage)
}

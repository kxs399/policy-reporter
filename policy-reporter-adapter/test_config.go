package main

import (
	"fmt"

	"github.com/sherwin-williams-co/policy-reporter-adapter/internal/config"
)

func main() {
	fmt.Println("Testing config package...")

	cfg := config.Load()

	fmt.Printf("Port: %d\n", cfg.Port)
	fmt.Printf("Reports Server URL: %s\n", cfg.ReportsServerURL)
	fmt.Printf("Log Level: %s\n", cfg.LogLevel)
	fmt.Printf("Reports Server Skip TLS: %t\n", cfg.ReportsServerSkipTLS)

	fmt.Println("Config loaded successfully!")
}

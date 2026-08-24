package main

import (
	"crypto/sha256"
	"fmt"
	"os"
)

type Config struct {
	Key   string
	Value string
}

func main() {
	configs := map[string][]Config{
		"production": {
			{"db_host", "db.prod.internal"},
			{"db_port", "5432"},
			{"cache_ttl", "300"},
			{"debug", "false"},
		},
		"staging": {
			{"db_host", "db.staging.internal"},
			{"db_port", "5432"},
			{"cache_ttl", "60"},
			{"debug", "true"},
		},
	}
	env := "production"
	if len(os.Args) > 1 {
		env = os.Args[1]
	}
	fmt.Printf("Config Synchronizer\n")
	fmt.Printf("Target: %s\n\n", env)
	cfgs, ok := configs[env]
	if !ok {
		fmt.Printf("Unknown environment: %s\n", env)
		return
	}
	for _, c := range cfgs {
		h := sha256.Sum256([]byte(c.Value))
		fmt.Printf("  %-15s = %-20s [sha256:%s...]\n", c.Key, c.Value, fmt.Sprintf("%x", h[:4]))
	}
	fmt.Printf("\nSynced %d configuration keys.\n", len(cfgs))
}
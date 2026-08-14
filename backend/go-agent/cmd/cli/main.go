package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/config"
	"github.com/vcamp314/secure-agents/backend/go-agent/internal/features/chat"
)

func main() {
	configPath := flag.String("config", "", "path to roles.toml (default: ../../config/roles.toml from cwd heuristics)")
	flag.Parse()

	path := *configPath
	if path == "" {
		path = defaultConfigPath()
	}

	msg, err := readMessage(flag.Args())
	if err != nil {
		fail(err)
	}
	if strings.TrimSpace(msg) == "" {
		fail(fmt.Errorf("message required (pass as args or via stdin)"))
	}

	cfg, err := config.Load(path)
	if err != nil {
		fail(err)
	}

	resp, err := chat.Handle(cfg, msg)
	if err != nil {
		fail(err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(resp); err != nil {
		fail(err)
	}
}

func readMessage(args []string) (string, error) {
	if len(args) == 0 {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	if len(args) == 1 && args[0] == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	return strings.Join(args, " "), nil
}

func defaultConfigPath() string {
	candidates := []string{
		"config/roles.toml",
		"../../config/roles.toml",
		"../../../config/roles.toml",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return "config/roles.toml"
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	os.Exit(1)
}

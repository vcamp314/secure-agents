package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vcamp314/secure-agents/backend/go-agent/internal/entrypoint"
)

func main() {
	configPath := flag.String("config", "", "path to roles.toml (default: ../../config/roles.toml from cwd heuristics)")
	workspace := flag.String("workspace", "", "privileged worker workspace directory (default: ./workspace)")
	auditPath := flag.String("audit-log", "", "optional path for JSONL audit log")
	yes := flag.Bool("yes", false, "auto-approve privileged confirmations (non-interactive)")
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

	var confirm entrypoint.LocalOptions
	confirm.ConfigPath = path
	confirm.Workspace = *workspace
	confirm.AuditPath = *auditPath
	if *yes {
		confirm.Confirm = func(string) bool { return true }
	} else {
		confirm.Confirm = promptConfirm
	}

	app, err := entrypoint.NewLocal(confirm)
	if err != nil {
		fail(err)
	}

	resp, err := app.Handle(context.Background(), msg)
	if err != nil {
		fail(err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(resp); err != nil {
		fail(err)
	}
}

func promptConfirm(desc string) bool {
	fmt.Fprintf(os.Stderr, "\nCONFIRMATION REQUIRED\n%s\nApprove? [y/N]: ", desc)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	answer := strings.TrimSpace(strings.ToLower(line))
	return answer == "y" || answer == "yes"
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

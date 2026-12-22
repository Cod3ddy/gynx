package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cod3ddy/gynx/internal/config"
	"github.com/cod3ddy/gynx/internal/diffpreview"
	"github.com/cod3ddy/gynx/internal/executor"
	"github.com/cod3ddy/gynx/internal/matcher"
	"github.com/cod3ddy/gynx/internal/prompter"
	"github.com/cod3ddy/gynx/internal/visibletext"
	"github.com/cod3ddy/gynx/internal/watchlist"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var rootCmd = &cobra.Command{
	Use:   "gynx",
	Short: "Guard dangerous shell commands with a confirmation prompt",
	Long: `Gynx is a lightweight CLI that proxies selected shell commands
and asks for confirmation before potentially destructive operations.`,
}

var configFile string
var watchlistFile string

var (
	loadConfigFn     = config.Load
	loadWatchlistFn  = watchlist.Load
	matchRuleFn      = matcher.MatchRule
	diffPreviewFn    = diffpreview.Build
	confirmPromptFn  = prompter.Confirm
	commandFactoryFn = executor.Command
	isInteractiveFn  = isInteractiveSession
)

// SetVersion wires the build-time version string into the root command.
func SetVersion(v string) {
	rootCmd.Version = v
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	configPath, watchlistPath, passthroughArgs, parseErr := parseGlobalFlags(os.Args[1:])
	if parseErr == nil && len(passthroughArgs) > 0 && !isManagementCommand(passthroughArgs[0]) {
		if err := executeProxy(configPath, watchlistPath, passthroughArgs); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&configFile, "config", config.DefaultConfigPath, "Path to YAML config file")
	rootCmd.PersistentFlags().StringVar(&watchlistFile, "watchlist", config.DefaultWatchlistPath, "Path to YAML watchlist file")
}

func executeProxy(configPath, watchlistPath string, args []string) error {
	command := args[0]
	commandArgs := args[1:]

	cfg, err := loadConfigFn(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	rules, err := loadWatchlistFn(watchlistPath)
	if err != nil {
		return fmt.Errorf("load watchlist: %w", err)
	}

	if rule, matched := matchRuleFn(command, commandArgs, rules); matched {
		warning := strings.TrimSpace(rule.Warning)
		if warning == "" {
			warning = "Watched command requires confirmation"
		}

		if isInteractiveFn() {
			fullCommand := command

			if len(commandArgs) > 0 {
				fullCommand = fmt.Sprintf("%s %s", command, strings.Join(commandArgs, " "))
			}

			message := fmt.Sprintf("gynx: %s\nwarning: %s", visibletext.EscapeLine(fullCommand), warning)
			if preview := diffPreviewFn(command, commandArgs); preview.Applicable {
				message = fmt.Sprintf("%s\n\n%s\n\nProceed?", message, preview.Text)
			} else {
				message = fmt.Sprintf("%s\nProceed?", message)
			}

			if !confirmPromptFn(strings.TrimSpace(message)) {
				return fmt.Errorf("aborted: command not executed")
			}

		} else if !cfg.NonInteractive.Passthrough {
			return fmt.Errorf("blocked in non-interactive mode: %s", command)
		}
	}

	var ctx context.Context
	var cancel context.CancelFunc
	if cfg.TimeoutSeconds > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutSeconds)*time.Second)
	} else {
		ctx, cancel = context.WithCancel(context.Background())
	}
	defer cancel()

	cmd := commandFactoryFn(ctx, command, commandArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("execute command: %w", err)
	}

	return nil
}

func parseGlobalFlags(args []string) (configPath, watchPath string, passthrough []string, err error) {
	configPath = config.DefaultConfigPath
	watchPath = config.DefaultWatchlistPath

	for i := 0; i < len(args); i++ {
		token := args[i]

		if token == "--" {
			return configPath, watchPath, args[i+1:], nil
		}

		if token == "--config" {
			if i+1 >= len(args) {
				return "", "", nil, fmt.Errorf("missing value for --config")
			}
			configPath = args[i+1]
			i++
			continue
		}

		if v, ok := strings.CutPrefix(token, "--config="); ok {
			configPath = v
			continue
		}

		if token == "--watchlist" {
			if i+1 >= len(args) {
				return "", "", nil, fmt.Errorf("missing value for --watchlist")
			}
			watchPath = args[i+1]
			i++
			continue
		}

		if v, ok := strings.CutPrefix(token, "--watchlist="); ok {
			watchPath = v
			continue
		}

		if strings.HasPrefix(token, "-") {
			return "", "", nil, fmt.Errorf("unknown flag %q", token)
		}

		return configPath, watchPath, args[i:], nil
	}

	return configPath, watchPath, nil, nil
}

func isManagementCommand(name string) bool {
	switch name {
	case "add", "remove", "list", "install", "uninstall", "config", "completion", "help":
		return true
	default:
		return false
	}
}

func isInteractiveSession() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

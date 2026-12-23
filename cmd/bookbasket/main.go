package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ericthebanana0612/bookbasket/cli"
	"github.com/spf13/cobra"
)

const version = "1.0.0"
const ircVersion = "4.3.0"

var debug bool
var globalFlags struct {
	UserName, Server, SearchBot, UserAgent string
	Log, EnableTLS                         bool
}

var rootCmd = &cobra.Command{
	Use: "bookbasket", Short: "Discover. Collect. Organise.", Version: version,
	Args: cobra.NoArgs,
	Run:  func(cmd *cobra.Command, args []string) { cli.StartInteractive(cliConfig) },
}

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	dir := filepath.Join(home, "Downloads", "BookBasket")
	f := rootCmd.PersistentFlags()
	f.StringVarP(&globalFlags.UserName, "name", "n", fmt.Sprintf("bb%d", time.Now().UnixNano()%1000000000), "IRC nickname")
	f.StringVarP(&globalFlags.Server, "server", "s", "irc.irchighway.net:6697", "IRC server")
	f.BoolVar(&globalFlags.EnableTLS, "tls", true, "Use TLS")
	f.BoolVarP(&globalFlags.Log, "log", "l", false, "Save raw IRC logs")
	f.StringVar(&globalFlags.SearchBot, "searchbot", "search", "Search bot")
	f.StringVarP(&globalFlags.UserAgent, "useragent", "u", "OpenBooks "+ircVersion, "IRC compatibility user agent")
	_ = f.MarkHidden("useragent")
	f.StringVarP(&cliConfig.Dir, "dir", "d", dir, "Ebook directory")
	f.BoolVar(&debug, "debug", false, "Debug configuration")
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if strings.TrimSpace(globalFlags.UserName) == "" {
			return fmt.Errorf("IRC nickname cannot be empty")
		}
		if err := os.MkdirAll(cliConfig.Dir, 0700); err != nil {
			return err
		}
		configureCLI(cmd, args)
		return nil
	}
}
func main() {
	cobra.MousetrapHelpText = ""
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

package main

import (
	"fmt"
	"os"

	"strings"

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
	f := rootCmd.PersistentFlags()
	f.StringVarP(&globalFlags.UserName, "name", "n", "", "IRC nickname")
	f.StringVarP(&globalFlags.Server, "server", "s", "irc.irchighway.net:6697", "IRC server")
	f.BoolVar(&globalFlags.EnableTLS, "tls", true, "Use TLS")
	f.BoolVarP(&globalFlags.Log, "log", "l", false, "Save raw IRC logs")
	f.StringVar(&globalFlags.SearchBot, "searchbot", "search", "Search bot")
	f.StringVarP(&globalFlags.UserAgent, "useragent", "u", "OpenBooks "+ircVersion, "IRC compatibility user agent")
	_ = f.MarkHidden("useragent")
	f.StringVarP(&cliConfig.Dir, "dir", "d", "", "Ebook directory")
	f.BoolVar(&debug, "debug", false, "Debug configuration")
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {

		if err := cli.MigrateLegacyData(); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}

		interactive := cmd == rootCmd || cmd == cliCmd

		if interactive &&
			!cmd.Flags().Changed("name") &&
			!cmd.Flags().Changed("dir") {

			info, statErr := os.Stdin.Stat()

			if statErr == nil && info.Mode()&os.ModeCharDevice != 0 {
				needed, err := cli.NeedsSetup()
				if err != nil {
					return err
				}

				if needed {
					completed, err := cli.RunSetup(os.Stdin, os.Stdout)
					if err != nil {
						return err
					}

					if !completed {
						os.Exit(0)
					}
				}
			}
		}

		settings, err := cli.LoadSettings()

		if err != nil {
			return fmt.Errorf("could not load settings: %w", err)
		}

		if !cmd.Flags().Changed("name") {
			globalFlags.UserName = settings.Nickname
		}

		if !cmd.Flags().Changed("dir") {
			cliConfig.Dir = settings.DownloadDirectory
		}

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

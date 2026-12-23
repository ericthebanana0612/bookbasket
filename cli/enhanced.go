package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ericthebanana0612/bookbasket/core"
)

func startEnhanced(config Config) {
	fmt.Println("================================")
	fmt.Println("       BOOKBASKET v1.0.0")
	fmt.Println("   Discover. Collect. Organise.")
	fmt.Println("================================")

	connected := false
	for attempt := 1; attempt <= 5; attempt++ {
		fmt.Printf("Connecting (attempt %d/5)...\n", attempt)
		config.client = core.NewIrcClient(
			config.UserName, config.Version, config.Dir)
		err := config.client.Connect(
			config.Server, config.EnableTLS)
		if err == nil {
			connected = true
			break
		}
		fmt.Println("Connection failed:", err)
		config.client.Disconnect()
		if attempt < 5 {
			time.Sleep(time.Duration(attempt*5) * time.Second)
		}
	}
	if !connected {
		fmt.Println("Unable to connect. Try again later.")
		return
	}
	fmt.Println("Connected to", config.Server)
	defer config.client.Disconnect()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	registerShutdown(config.client, cancel)

	type response struct {
		books   []core.BookDetail
		message string
	}

	responses := make(chan response, 1)

	deliver := func(r response) {
		select {
		case responses <- r:
		default:
		}
	}

	handlers, closer := config.baseHandlers()
	if closer != nil {
		defer closer.Close()
	}

	handlers.SearchResults = func(
		books []core.BookDetail,
		errs []core.ParseError,
		path string,
	) {
		if len(errs) > 0 {
			counts := make(map[string]int)

			providerErrors := make(map[string]int)

			for _, item := range errs {
				fields := strings.Fields(item.Line)

				if len(fields) > 0 {
					provider := strings.TrimPrefix(
						fields[0], "!")
					providerErrors[provider]++
				}
			}

			var errorProviders []string

			for provider := range providerErrors {
				errorProviders = append(
					errorProviders, provider)
			}

			sort.Slice(errorProviders, func(i, j int) bool {
				return providerErrors[errorProviders[i]] >
					providerErrors[errorProviders[j]]
			})

			fmt.Println("\nERRORS BY PROVIDER")
			fmt.Println("--------------------------------")

			for _, provider := range errorProviders {
				fmt.Printf("%-20s %d\n",
					provider, providerErrors[provider])
			}

			logPath := filepath.Join(SettingsDir(), "parser-errors.log")

			var report strings.Builder

			for _, item := range errs {
				fmt.Fprintf(&report, "%s\n%s\n\n",
					item.Error.Error(), item.Line)
			}

			if err := os.WriteFile(
				logPath, []byte(report.String()), 0600,
			); err == nil {
				fmt.Println("Parser log:", logPath)
			}

			for _, item := range errs {
				counts[item.Error.Error()]++
			}

			fmt.Println("\nPARSER DIAGNOSTICS")
			fmt.Println("--------------------------------")

			var reasons []string

			for reason := range counts {
				reasons = append(reasons, reason)
			}

			sort.Strings(reasons)

			for _, reason := range reasons {
				fmt.Printf("%d | %s\n",
					counts[reason], reason)
			}

			fmt.Println("--------------------------------")
		}

		if strings.HasPrefix(filepath.Base(path), "SearchBot_results_for_") {
			if err := os.Remove(path); err != nil {
				fmt.Println("Search cleanup:", err)
			}
		}
		deliver(response{
			books: books,
			message: fmt.Sprintf(
				"%d results, %d parsing errors",
				len(books), len(errs)),
		})
	}

	handlers.NoResults = func() {
		deliver(response{message: "No results found"})
	}

	handlers.SearchAccepted = func() {
		fmt.Println("Search accepted. Please wait...")
	}

	handlers.Disconnected = func() {
		if ctx.Err() == nil {
			fmt.Println("\nConnection lost. Reconnecting...")
		}
	}

	handlers.Reconnected = func() {
		fmt.Println("\nIRC reconnected")
	}

	var providerMu sync.RWMutex
	var providers []string

	handlers.ServerList = func(list core.IrcServers) {
		providerMu.Lock()
		defer providerMu.Unlock()

		providers = nil
		seen := make(map[string]bool)

		for _, name := range list.ElevatedUsers {
			key := strings.ToLower(name)
			if key == "search" || key == "searchook" || seen[key] {
				continue
			}
			seen[key] = true
			providers = append(providers, name)
		}

		sort.Slice(providers, func(i, j int) bool {
			return strings.ToLower(providers[i]) <
				strings.ToLower(providers[j])
		})
	}

	config.client.StartReader(ctx, handlers)

	reader := bufio.NewReader(os.Stdin)
	epubOnly := true
	var results []core.BookDetail

	settingsDir := SettingsDir()
	settingsFile := filepath.Join(settingsDir, "terminal.json")

	type preferences struct {
		PageSize  int      `json:"page_size"`
		EPUBOnly  bool     `json:"epub_only"`
		Providers []string `json:"providers"`
	}

	prefs := preferences{EPUBOnly: true}

	if data, err := os.ReadFile(settingsFile); err == nil {
		var saved preferences
		if json.Unmarshal(data, &saved) == nil {
			prefs = saved
		}
	}

	epubOnly = prefs.EPUBOnly
	if prefs.PageSize < 5 || prefs.PageSize > 100 {
		prefs.PageSize = 20
	}
	var basket []core.BookDetail
	basketPath := filepath.Join(settingsDir, "basket.json")
	if data, err := os.ReadFile(basketPath); err == nil {
		if err := json.Unmarshal(data, &basket); err != nil {
			fmt.Println("Basket could not be read:", err)
			return
		}
	}
	saveBasket := func(next []core.BookDetail) bool {
		if err := saveTerminalJSON(basketPath, next); err != nil {
			fmt.Println("Basket save failed:", err)
			return false
		}
		basket = next
		return true
	}

	savePrefs := func() {
		prefs.EPUBOnly = epubOnly
		if err := os.MkdirAll(settingsDir, 0700); err != nil {
			fmt.Println("Settings error:", err)
			return
		}
		err := saveTerminalJSON(settingsFile, prefs)
		if err != nil {
			fmt.Println("Settings error:", err)
		}
	}

	providerAllowed := func(name string) bool {
		if len(prefs.Providers) == 0 {
			return true
		}
		for _, selected := range prefs.Providers {
			if strings.EqualFold(selected, name) {
				return true
			}
		}
		return false
	}

	read := func() string {
		line, err := reader.ReadString('\n')
		if err != nil {
			os.Exit(0)
		}
		return strings.TrimSpace(line)
	}

	showResults := func() {
		page := 0
		pageSize := prefs.PageSize
		refinement := ""
		sortMode := "provider"
		hideDuplicates := true

		retail := regexp.MustCompile(
			`(?i)\s*[\(\[]retail[\)\]]`)

		for {
			var filtered []core.BookDetail
			seen := make(map[string]bool)

			for _, b := range results {
				if !providerAllowed(b.Server) {
					continue
				}

				if epubOnly && !strings.EqualFold(b.Format, "epub") {
					continue
				}

				searchable := strings.ToLower(
					b.Author + " " + b.Title)

				if !strings.Contains(searchable,
					strings.ToLower(refinement)) {
					continue
				}

				key := strings.ToLower(
					strings.TrimSpace(b.Full))

				if hideDuplicates && seen[key] {
					continue
				}

				seen[key] = true
				filtered = append(filtered, b)
			}

			sort.SliceStable(filtered, func(i, j int) bool {
				a, b := filtered[i], filtered[j]

				switch sortMode {
				case "author":
					return strings.ToLower(a.Author+" "+a.Title) <
						strings.ToLower(b.Author+" "+b.Title)
				case "title":
					return strings.ToLower(a.Title+" "+a.Author) <
						strings.ToLower(b.Title+" "+b.Author)
				default:
					return strings.ToLower(a.Server) <
						strings.ToLower(b.Server)
				}
			})

			if page*pageSize >= len(filtered) {
				page = 0
			}

			start := page * pageSize
			end := min(start+pageSize, len(filtered))

			fmt.Println("\n================================")
			fmt.Println("         SEARCH RESULTS")
			fmt.Println("================================")
			fmt.Println("Sort:", sortMode)
			fmt.Println("Hide duplicates:", hideDuplicates)

			if refinement != "" {
				fmt.Println("Refinement:", refinement)
			}

			if len(filtered) == 0 {
				fmt.Println("No matching results.")
			} else {
				fmt.Printf("Results %d-%d of %d\n",
					start+1, end, len(filtered))
			}

			fmt.Println("--------------------------------")

			for i := start; i < end; i++ {
				b := filtered[i]
				displayName := retail.ReplaceAllString(terminalBookName(b), "")

				fmt.Printf("%d. %s\n",
					i+1, displayName)

				fmt.Printf("   %s | %s | %s\n",
					strings.ToUpper(b.Format),
					b.Size, b.Server)
			}

			fmt.Println("\n[N] Next  [P] Previous")
			fmt.Println("[F] Refine results")
			fmt.Println("[C] Clear refinement")
			fmt.Println("[S] Change sorting")
			fmt.Println("[D] Toggle duplicates")
			fmt.Println("[J] Jump to page  [A] Add selections to basket")
			fmt.Println("[B] Back")
			fmt.Print("> ")

			switch strings.ToLower(read()) {
			case "j":
				fmt.Print("Page number: ")
				n, err := strconv.Atoi(read())
				if err == nil && n > 0 && n <= (len(filtered)+pageSize-1)/pageSize {
					page = n - 1
				} else {
					fmt.Println("Invalid page")
				}
			case "a":
				fmt.Print("Result numbers or ranges (e.g. 1,3-5): ")
				indices, err := terminalSelection(read(), len(filtered))
				if err != nil {
					fmt.Println(err)
					continue
				}
				next := append([]core.BookDetail(nil), basket...)
				for _, n := range indices {
					b := filtered[n]
					exists := false
					for _, old := range next {
						if old.Full == b.Full {
							exists = true
							break
						}
					}
					if !exists {
						next = append(next, b)
					}
				}
				if saveBasket(next) {
					fmt.Printf("BookBasket: %d entries\n", len(basket))
				}
			case "n":
				if end < len(filtered) {
					page++
				}
			case "p":
				if page > 0 {
					page--
				}
			case "f":
				fmt.Print("Filter by author or title: ")
				refinement = read()
				page = 0
			case "c":
				refinement = ""
				page = 0
			case "s":
				switch sortMode {
				case "provider":
					sortMode = "author"
				case "author":
					sortMode = "title"
				default:
					sortMode = "provider"
				}
				page = 0
			case "d":
				hideDuplicates = !hideDuplicates
				page = 0
			case "b":
				return
			default:
				fmt.Println("Invalid selection.")
			}
		}
	}

	for {
		filter := "All formats"
		if epubOnly {
			filter = "EPUB only"
		}

		fmt.Println("\n================================")
		fmt.Println("       BOOKBASKET v1.0.0")
		fmt.Println("   Discover. Collect. Organise.")
		fmt.Println("================================")
		fmt.Println("Filter:", filter)
		if len(prefs.Providers) == 0 {
			fmt.Println("Providers: All")
		} else {
			fmt.Println("Providers:", strings.Join(prefs.Providers, ", "))
		}
		fmt.Println()
		fmt.Println("[1] Search books")
		fmt.Println("[2] View last search")
		fmt.Println("[3] Toggle EPUB filter")
		fmt.Println("[4] Manage providers")
		fmt.Printf("[5] BookBasket (%d)\n", len(basket))
		fmt.Println("[6] Settings")
		fmt.Println("[7] Diagnostics")
		fmt.Println("[8] Local ebook inventory")
		fmt.Println("[10] Preview and clean local filenames")
		fmt.Println("[11] Save library history snapshot")
		fmt.Println("[9] Audit ebook integrity and duplicates")
		fmt.Println("[0] Exit")
		fmt.Print("\nSelect: ")

		switch read() {
		case "1":
			fmt.Print("Search: ")
			query := read()

			if query == "" {
				continue
			}

			wait := time.Until(
				getLastSearchTime().Add(15 * time.Second))

			if wait > 0 {
				fmt.Printf("Waiting %d seconds...\n",
					int(wait.Seconds())+1)
				time.Sleep(wait)
			}

			config.client.Search(config.SearchBot, query)
			setLastSearchTime()

			fmt.Println("Searching...")

			select {
			case r := <-responses:
				results = r.books
				fmt.Println(r.message)
				showResults()
			case <-time.After(180 * time.Second):
				fmt.Println("Search timed out. Restart before searching again.")
				return
			case <-ctx.Done():
				return
			}

		case "2":
			showResults()

		case "3":
			epubOnly = !epubOnly
			savePrefs()

		case "4":
			for {
				providerMu.RLock()
				names := append([]string(nil), providers...)
				providerMu.RUnlock()

				seen := make(map[string]bool)
				for _, name := range names {
					seen[strings.ToLower(name)] = true
				}

				counts := make(map[string]int)

				for _, book := range results {
					key := strings.ToLower(book.Server)

					if !seen[key] {
						names = append(names, book.Server)
						seen[key] = true
					}

					if !epubOnly || strings.EqualFold(book.Format, "epub") {
						counts[key]++
					}
				}

				for _, name := range prefs.Providers {
					key := strings.ToLower(name)
					if !seen[key] {
						names = append(names, name)
						seen[key] = true
					}
				}

				sort.Slice(names, func(i, j int) bool {
					return strings.ToLower(names[i]) <
						strings.ToLower(names[j])
				})

				fmt.Println("\n================================")
				fmt.Println("       MANAGE PROVIDERS")
				fmt.Println("================================")

				for i, name := range names {
					mark := " "
					if providerAllowed(name) {
						mark = "x"
					}

					count := ""
					if len(results) > 0 {
						count = fmt.Sprintf(" (%d matches)",
							counts[strings.ToLower(name)])
					}

					fmt.Printf("[%s] %2d. %s%s\n",
						mark, i+1, name, count)
				}

				if len(names) == 0 {
					fmt.Println("Waiting for IRC provider list...")
				}

				fmt.Println("\n[A] All providers")
				fmt.Println("[R] Refresh list")
				fmt.Println("[B] Back")
				fmt.Println("Enter numbers separated by commas")
				fmt.Print("> ")

				choice := strings.ToLower(read())

				if choice == "b" {
					break
				}

				if choice == "r" {
					continue
				}

				if choice == "a" {
					prefs.Providers = nil
					savePrefs()
					fmt.Println("All providers selected.")
					continue
				}

				var selected []string
				chosen := make(map[int]bool)
				valid := true

				for _, part := range strings.Split(choice, ",") {
					n, err := strconv.Atoi(strings.TrimSpace(part))
					if err != nil || n < 1 || n > len(names) {
						valid = false
						break
					}

					if !chosen[n] {
						selected = append(selected, names[n-1])
						chosen[n] = true
					}
				}

				if !valid || len(selected) == 0 {
					fmt.Println("Invalid selection.")
					continue
				}

				prefs.Providers = selected
				savePrefs()
				fmt.Println("Saved:", strings.Join(selected, ", "))
			}

		case "5":
			for {
				fmt.Println("\nBOOKBASKET")
				for i, b := range basket {
					fmt.Printf("%d. %s\n   %s | %s | %s\n", i+1, terminalBookName(b), strings.ToUpper(b.Format), b.Size, b.Server)
				}
				fmt.Println("[D] Download permitted EPUBs  [R] Remove selections  [C] Clear  [E] Export  [B] Back")
				choice := strings.ToLower(read())
				if choice == "d" {
					fmt.Print("Numbers or ranges (or ALL): ")
					selection := read()
					var indices []int
					var err error
					if strings.EqualFold(selection, "all") {
						for i := range basket {
							indices = append(indices, i)
						}
					} else {
						indices, err = terminalSelection(selection, len(basket))
					}
					if err != nil {
						fmt.Println(err)
						continue
					}
					fmt.Print("Confirm you have permission to obtain these EPUBs (YES): ")
					if read() != "YES" {
						continue
					}
					completed := map[int]bool{}
					for j, i := range indices {
						b := basket[i]
						fmt.Printf("\nTransfer %d/%d: %s\n", j+1, len(indices), terminalBookName(b))
						var name string
						var err error
						if !strings.EqualFold(b.Format, "epub") {
							err = fmt.Errorf("only EPUB supported")
						} else {
							name, err = runPermittedTransfer(ctx, config, b.Full)
						}
						status := "success"
						if err != nil {
							status = "failed: " + err.Error()
							fmt.Println(status)
						} else {
							fmt.Println("Saved or already present:", name)
						}
						if e := transferHistory(filepath.Join(settingsDir, "download-history.json"), transferRecord{time.Now(), b.Full, name, status}); e != nil {
							fmt.Println("History save failed:", e)
							break
						}
						if err == nil {
							completed[i] = true
						}
						if ctx.Err() != nil {
							break
						}
					}
					next := []core.BookDetail{}
					for i, b := range basket {
						if !completed[i] {
							next = append(next, b)
						}
					}
					saveBasket(next)
					continue
				}
				if choice == "c" {
					fmt.Print("Type CLEAR to confirm: ")
					if read() == "CLEAR" {
						saveBasket([]core.BookDetail{})
					}
					continue
				}
				if choice == "e" {
					path := filepath.Join(config.Dir, "bookbasket-reading-list.txt")
					var report strings.Builder
					for _, b := range basket {
						fmt.Fprintf(&report, "%s\n", terminalBookName(b))
					}
					if err := os.WriteFile(path, []byte(report.String()), 0600); err != nil {
						fmt.Println(err)
					} else {
						fmt.Println("Exported:", path)
					}
					continue
				}
				if choice == "r" {
					fmt.Print("Numbers or ranges: ")
					indices, err := terminalSelection(read(), len(basket))
					if err != nil {
						fmt.Println(err)
						continue
					}
					removed := map[int]bool{}
					for _, n := range indices {
						removed[n] = true
					}
					next := []core.BookDetail{}
					for i, b := range basket {
						if !removed[i] {
							next = append(next, b)
						}
					}
					saveBasket(next)
				} else {
					break
				}
			}

		case "6":
			settings, err := LoadSettings()
			if err != nil {
				fmt.Println("Settings error:", err)
				continue
			}

		settingsMenu:
			for {
				fmt.Println("\n===== BOOKBASKET SETTINGS =====")
				fmt.Println("Nickname:", settings.Nickname)
				fmt.Println("Download directory:", settings.DownloadDirectory)
				fmt.Println("Page size:", prefs.PageSize)
				fmt.Println("Active nickname:", config.UserName)
				fmt.Println("Active directory:", config.Dir)
				fmt.Println()
				fmt.Println("[1] Change nickname")
				fmt.Println("[2] Change download directory")
				fmt.Println("[3] Change page size")
				fmt.Println("[4] Reset connection and directory settings")
				fmt.Println("[0] Return to main menu")
				fmt.Print("Select: ")

				switch read() {
				case "1":
					fmt.Print("New nickname (blank to cancel): ")
					v := read()
					if v == "" {
						continue
					}
					next := settings
					next.Nickname = v

					if err := SaveSettings(next); err != nil {
						fmt.Println("Settings error:", err)
					} else {
						settings = next
						fmt.Println("Saved. Restart BookBasket to apply.")
					}

				case "2":
					fmt.Print("New download directory (blank to cancel): ")
					v := read()
					if v == "" {
						continue
					}
					v = strings.Trim(v, "\"")
					dir, err := filepath.Abs(v)
					if err != nil {
						fmt.Println(err)
						continue
					}
					if err := os.MkdirAll(dir, 0700); err != nil {
						fmt.Println(err)
						continue
					}

					next := settings
					next.DownloadDirectory = dir

					if err := SaveSettings(next); err != nil {
						fmt.Println("Settings error:", err)
					} else {
						settings = next
						fmt.Println("Saved. Restart BookBasket to apply.")
					}

				case "3":
					fmt.Print("Page size (5-100): ")
					n, err := strconv.Atoi(read())
					if err == nil && n >= 5 && n <= 100 {
						prefs.PageSize = n
						savePrefs()
					} else {
						fmt.Println("Invalid page size.")
					}

				case "4":
					fmt.Print("Reset nickname and directory? (y/N): ")
					if strings.EqualFold(read(), "y") {
						next := DefaultSettings()
						if err := SaveSettings(next); err != nil {
							fmt.Println("Settings error:", err)
						} else {
							settings = next
							fmt.Println("Defaults restored. Restart to apply.")
						}
					}

				case "0":
					break settingsMenu

				default:
					fmt.Println("Invalid selection.")
				}
			}
		case "10":
			records, err := scanLibrary(config.Dir)
			if err != nil {
				fmt.Println(err)
				continue
			}
			plan := localRenamePlan(records)
			if len(plan) == 0 {
				fmt.Println("No filename changes needed")
				continue
			}
			for _, c := range plan {
				fmt.Printf("%s -> %s\n", c.From, c.To)
			}
			fmt.Print("Apply these changes? Type YES: ")
			if read() != "YES" {
				continue
			}
			for _, c := range plan {
				if err := applyLocalRename(config.Dir, c); err != nil {
					fmt.Println("Skipped:", c.From, err)
				} else {
					fmt.Println("Renamed:", c.To)
				}
			}
		case "11":
			records, err := scanLibrary(config.Dir)
			if err != nil {
				fmt.Println(err)
				continue
			}
			path := filepath.Join(settingsDir, "library-history.json")
			if err := recordLocalSnapshot(path, records); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Snapshot saved:", path)
			}
		case "9":
			records, err := scanLibrary(config.Dir)
			if err != nil {
				fmt.Println(err)
				continue
			}
			for _, r := range records {
				fmt.Printf("%s | %s\n", r.Name, r.Status)
			}
			path := filepath.Join(settingsDir, "library-audit.json")
			if err := saveTerminalJSON(path, records); err != nil {
				fmt.Println(err)
			} else {
				fmt.Printf("Audited %d files; report: %s\n", len(records), path)
			}
		case "8":
			entries, err := os.ReadDir(config.Dir)
			if err != nil {
				fmt.Println(err)
				continue
			}
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				switch strings.ToLower(filepath.Ext(entry.Name())) {
				case ".epub", ".mobi", ".azw", ".azw3", ".pdf", ".fb2":
					info, err := entry.Info()
					if err == nil {
						fmt.Printf("%s | %d bytes\n", entry.Name(), info.Size())
					}
				}
			}
		case "7":
			fmt.Printf("Last search: %d parsed records\nBookBasket: %d entries\nSettings: %s\n", len(results), len(basket), settingsFile)
		case "0":
			fmt.Println("Disconnecting...")
			return

		default:
			fmt.Println("Invalid selection")
		}
	}
}

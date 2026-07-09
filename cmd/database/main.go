// Package main provides a CLI demo to browse the file-based databases.
// Usage: go run cmd/database/main.go [brand|products|persona|pain|evidence|content|assets|tasks|all]
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"projectName/pkg/filestore"
)

func main() {
	store := filestore.NewStore(dataDir())

	table := "all"
	if len(os.Args) > 1 {
		table = os.Args[1]
	}

	switch table {
	case "brand":
		printBrands(store)
	case "products":
		printProducts(store)
	case "persona":
		printPersonas(store)
	case "pain":
		printPains(store)
	case "evidence":
		printEvidences(store)
	case "content":
		printContents(store)
	case "assets":
		printAssets(store)
	case "tasks":
		printTasks(store)
	case "all":
		printSummary(store)
		printBrands(store)
		printProducts(store)
		printPersonas(store)
		printPains(store)
		printEvidences(store)
		printContents(store)
		printAssets(store)
		printTasks(store)
	default:
		fmt.Printf("Unknown table: %s\n", table)
		fmt.Println("Usage: go run cmd/database/main.go [brand|products|persona|pain|evidence|content|assets|tasks|all]")
	}
}

func dataDir() string {
	// Find the data directory relative to the project root
	dir, _ := os.Getwd()
	for {
		candidate := filepath.Join(dir, "data")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "data"
}

func printSummary(store *filestore.Store) {
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("  📊 Corner Clean — Database Summary")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()

	type summary struct {
		Name  string
		Count int
		Emoji string
	}

	tables := []summary{}
	add := func(name, emoji string, count int) {
		tables = append(tables, summary{Name: name, Count: count, Emoji: emoji})
	}

	if records, err := store.GetBrands(); err == nil {
		add("Brand", "🏷️", len(records))
	}
	if records, err := store.GetProducts(); err == nil {
		add("Products", "🪥", len(records))
	}
	if records, err := store.GetPersonas(); err == nil {
		add("Persona", "👤", len(records))
	}
	if records, err := store.GetPains(); err == nil {
		add("Pain", "💢", len(records))
	}
	if records, err := store.GetEvidences(); err == nil {
		add("Evidence", "📚", len(records))
	}
	if records, err := store.GetContents(); err == nil {
		add("Content", "📝", len(records))
	}
	if records, err := store.GetAssets(); err == nil {
		add("Assets", "🎬", len(records))
	}
	if records, err := store.GetTasks(); err == nil {
		add("Tasks", "📋", len(records))
	}

	for _, t := range tables {
		fmt.Printf("  %s %-12s  %d records\n", t.Emoji, t.Name, t.Count)
	}
	fmt.Println()
}

func printBrands(store *filestore.Store) {
	records, err := store.GetBrands()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  🏷️  Database 1: Brand")
	fmt.Println(strings.Repeat("─", 60))
	for _, b := range records {
		printJSON(b)
		fmt.Printf("     Mission: %s\n", b.Mission)
		fmt.Printf("     Slogan: %s\n", b.Slogan)
		fmt.Printf("     Tone: %s\n", b.Tone)
		fmt.Printf("     Keywords: %v\n", b.Keywords)
		fmt.Printf("     Forbidden: %v\n", b.ForbiddenPhrases)
		fmt.Println()
	}
}

func printProducts(store *filestore.Store) {
	records, err := store.GetProducts()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  🪥  Database 2: Products")
	fmt.Println(strings.Repeat("─", 60))
	for _, p := range records {
		fmt.Printf("  [%s] %s\n", p.Status, p.Name)
		fmt.Printf("     Usage: %s\n", p.Usage)
		fmt.Printf("     Target: %v\n", p.TargetUsers)
		fmt.Printf("     Cost: ¥%.2f  |  Supplier: %s\n", p.Cost, p.Supplier)
		fmt.Println()
	}
}

func printPersonas(store *filestore.Store) {
	records, err := store.GetPersonas()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  👤  Database 3: Persona")
	fmt.Println(strings.Repeat("─", 60))
	for _, p := range records {
		fmt.Printf("  %s, %d岁\n", p.Name, p.Age)
		fmt.Printf("     Traits: %v\n", p.Traits)
		fmt.Printf("     Problems: %v\n", p.Problems)
		fmt.Println()
	}
}

func printPains(store *filestore.Store) {
	records, err := store.GetPains()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  💢  Database 4: Pain")
	fmt.Println(strings.Repeat("─", 60))
	for _, p := range records {
		fmt.Printf("  %s\n", p.Description)
		fmt.Printf("     Why: %s\n", truncate(p.Why, 80))
		fmt.Printf("     → Product: %s  |  Video: %s  |  Experiment: %s\n", p.ProductName, p.VideoID, p.ExperimentID)
		fmt.Println()
	}
}

func printEvidences(store *filestore.Store) {
	records, err := store.GetEvidences()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  📚  Database 5: Evidence")
	fmt.Println(strings.Repeat("─", 60))
	for _, e := range records {
		fmt.Printf("  [%s] %s\n", e.SourceType, e.Topic)
		fmt.Printf("     Key Finding: %s\n", e.KeyFinding)
		fmt.Printf("     Source: %s\n", truncate(e.Source, 80))
		fmt.Println()
	}
}

func printContents(store *filestore.Store) {
	records, err := store.GetContents()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  📝  Database 6: Content")
	fmt.Println(strings.Repeat("─", 60))
	for _, c := range records {
		fmt.Printf("  [%s] [%s] %s\n", c.Status, c.Type, c.Topic)
		fmt.Printf("     Formats: %v\n", c.Formats)
		fmt.Printf("     → Pain: %s  |  Evidence: %s  |  Product: %s\n", c.PainID, c.EvidenceID, c.ProductID)
		fmt.Println()
	}
}

func printAssets(store *filestore.Store) {
	records, err := store.GetAssets()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  🎬  Database 7: Assets")
	fmt.Println(strings.Repeat("─", 60))
	for _, a := range records {
		fmt.Printf("  [%s] %s (%s)\n", a.Type, a.Name, a.Format)
		fmt.Printf("     Path: %s\n", a.FilePath)
		fmt.Printf("     Tags: %v\n", a.Tags)
		fmt.Println()
	}
}

func printTasks(store *filestore.Store) {
	records, err := store.GetTasks()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println("  📋  Database 8: Tasks")
	fmt.Println(strings.Repeat("─", 60))
	for _, t := range records {
		flag := "  "
		if t.Status == filestore.TaskDoing {
			flag = "▶ "
		} else if t.Status == filestore.TaskDone {
			flag = "✓ "
		} else if t.Status == filestore.TaskBlocked {
			flag = "✗ "
		}
		fmt.Printf("  %s[%s] %s\n", flag, t.Status, t.Name)
		fmt.Printf("     Assignee: %s  |  Deadline: %s\n", t.Assignee, t.Deadline)
		if t.Notes != "" {
			fmt.Printf("     Notes: %s\n", t.Notes)
		}
		fmt.Println()
	}
}

func printJSON(v interface{}) {
	b, _ := json.MarshalIndent(v, "  ", "  ")
	fmt.Println(string(b))
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) > n {
		return string(runes[:n]) + "..."
	}
	return s
}
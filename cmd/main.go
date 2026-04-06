package main

import (
	"ai-visibility-processor/internal/config"
	"ai-visibility-processor/internal/db"
	"ai-visibility-processor/internal/processor"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	logger := log.New(os.Stdout, "[ai-vis]", log.LstdFlags)

	cfg := config.Default()

	conn, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	defer conn.Close()

	p := processor.New(conn, cfg, logger)
	summaries := p.Run()

	// Print summary table
	sep := strings.Repeat("=", 100)
	fmt.Println("\n" + sep)
	fmt.Println("SUMMARY")
	fmt.Println(sep)
	fmt.Printf("%-30s %-15s %6s  %-40s  %s\n", "Project", "ID", "Rows", "Table", "Status")
	fmt.Println(strings.Repeat("-", 100))
	for _, s := range summaries {
		fmt.Printf("%-30s %-15s %6d  %-40s  %s\n",
			trunc(s.ProjectName, 30), trunc(s.ProjectID, 15),
			s.Rows, s.TableName, s.Status)
	}
	fmt.Println()
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

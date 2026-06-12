package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {

	//Database
	DSN string

	//processing
	ProcessAllProjects bool
	SpecificProjectIDs []string
	// FilterByDate       bool
	// DateFrom           string
	// DateTo             string
	MaxCompetitors int

	//output
	OutputSchema       string
	TablePrefix        string
	IncludeEmptyResult bool

	// Matching
	RemoveWWW          bool
	CaseSensitiveMatch bool
}

func Default() Config {
	if envFile := os.Getenv("ENV_FILE"); envFile != "" {
		if err := godotenv.Overload(envFile); err != nil {
			fmt.Printf("failed to load env file %q: %v\n", envFile, err)
		}
	} else {
		if err := godotenv.Overload(); err != nil {
			fmt.Println("No env file to load config from")
		}
	}

	maxCompStr := os.Getenv("MAX_COMPETITORS")
	processAllProjectsStr := os.Getenv("PROCESS_ALL_PROJECTS")

	maxComp, err := strconv.Atoi(maxCompStr)
	if err != nil {
		fmt.Println("No Max competitors configured in env file")
		maxComp = 10
	}

	processAllProjects, err := strconv.ParseBool(processAllProjectsStr)
	if err != nil {
		fmt.Println("Process all projects property on configured in env file. defaulting to true.")
		processAllProjects = true
	}

	return Config{
		DSN:                os.Getenv("MYSQL_DSN"),
		ProcessAllProjects: processAllProjects,
		MaxCompetitors:     maxComp,
		OutputSchema:       "app_ranking",
		TablePrefix:        "ai_visi_",
		RemoveWWW:          false,
	}
}

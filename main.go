package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type run struct {
	DatabaseID   int    `json:"databaseId"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	WorkflowName string `json:"workflowName"`
	CreatedAt    string `json:"createdAt"`
	URL          string `json:"url"`
}

func parseRuns(data []byte) ([]run, error) {
	var runs []run
	if err := json.Unmarshal(data, &runs); err != nil {
		return nil, fmt.Errorf("parse workflow output: %w", err)
	}
	return runs, nil
}

func listRuns(repository, workflow string, limit int) ([]run, error) {
	args := []string{"run", "list", "--repo", repository, "--limit", fmt.Sprint(limit), "--json", "databaseId,status,conclusion,workflowName,createdAt,url"}
	if workflow != "" {
		args = append(args, "--workflow", workflow)
	}
	output, err := exec.Command("gh", args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("gh run list: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return parseRuns(output)
}

func printRuns(runs []run) {
	if len(runs) == 0 {
		fmt.Println("No workflow runs found.")
		return
	}
	for _, item := range runs {
		conclusion := item.Conclusion
		if conclusion == "" {
			conclusion = item.Status
		}
		fmt.Printf("%s | %s | %s | %s\n", item.WorkflowName, conclusion, item.CreatedAt, item.URL)
	}
}

func outputRuns(runs []run, asJSON bool) error {
	if asJSON {
		encoded, err := json.MarshalIndent(runs, "", "  ")
		if err != nil {
			return fmt.Errorf("encode workflow output: %w", err)
		}
		fmt.Println(string(encoded))
		return nil
	}
	printRuns(runs)
	return nil
}

func main() {
	repository := flag.String("repo", "", "GitHub repository, for example owner/name")
	workflow := flag.String("workflow", "", "workflow name or file")
	limit := flag.Int("limit", 10, "maximum number of runs")
	asJSON := flag.Bool("json", false, "print machine-readable JSON")
	flag.Parse()
	if *repository == "" {
		fmt.Fprintln(os.Stderr, "--repo is required")
		os.Exit(2)
	}
	if *limit < 1 {
		fmt.Fprintln(os.Stderr, "--limit must be greater than zero")
		os.Exit(2)
	}
	runs, err := listRuns(*repository, *workflow, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := outputRuns(runs, *asJSON); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

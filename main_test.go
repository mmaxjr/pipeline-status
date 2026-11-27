package main

import (
	"encoding/json"
	"testing"
)

func TestParseRuns(t *testing.T) {
	runs, err := parseRuns([]byte(`[{"databaseId":7,"status":"completed","conclusion":"success","workflowName":"CI","createdAt":"2026-11-26T10:00:00Z","url":"https://github.com/example"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].WorkflowName != "CI" || runs[0].Conclusion != "success" {
		t.Fatalf("unexpected runs: %+v", runs)
	}
}

func TestParseRunsRejectsInvalidJSON(t *testing.T) {
	if _, err := parseRuns([]byte("not-json")); err == nil {
		t.Fatal("expected invalid JSON to fail")
	}
}

func TestRunsCanBeEncodedAsJSON(t *testing.T) {
	runs := []run{{DatabaseID: 3, WorkflowName: "CI", Conclusion: "success"}}
	data, err := json.Marshal(runs)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseRuns(data)
	if err != nil || len(parsed) != 1 || parsed[0].DatabaseID != 3 {
		t.Fatalf("unexpected JSON round trip: %+v, %v", parsed, err)
	}
}

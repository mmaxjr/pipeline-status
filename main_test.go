package main

import "testing"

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

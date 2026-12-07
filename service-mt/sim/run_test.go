package sim

import (
	"encoding/json"
	"testing"
)

// full gRPC call path
func TestRun(t *testing.T) {
	config, err := json.Marshal(appendOneMachine())
	if err != nil {
		t.Fatal(err)
	}
	testCases := `[{"input":"11","output":"111"},{"input":"","output":"11"}]`

	out, err := Run(string(config) + "|" + testCases)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	var response ValidationResponse
	if err := json.Unmarshal([]byte(out), &response); err != nil {
		t.Fatalf("response is not valid JSON: %v\n%s", err, out)
	}

	if response.TotalTests != 2 || response.PassedTests != 1 || response.FailedTests != 1 {
		t.Errorf("totals = %d/%d/%d (total / passed / failed), expected 2/1/1",
			response.TotalTests, response.PassedTests, response.FailedTests)
	}

	if !response.Results[0].Passed {
		t.Errorf("test 1 should pass: %s", response.Results[0].Message)
	}

	if r := response.Results[1]; r.Passed || r.ActualOutput != "1" {
		t.Errorf("test 2 should fail with output \"1\", got passed=%v output=%q", r.Passed, r.ActualOutput)
	}
}

func TestRun_RejectsBadInput(t *testing.T) {
	tests := map[string]string{
		"no separator":            "random text",
		"invalid config":          `{not json}|[]`,
		"invalid tests":           `{"allowedSymbols":"1","numStates":1,"transitionTable":{"1":{"q0":{"type":"HLT"}},"#":{"q0":{"type":"HLT"}}}}|something`,
		"config fails validation": `{"allowedSymbols":"","numStates":1,"transitionTable":{}}|[]`,
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Run(input); err == nil {
				t.Error("expected an error, got nil")
			}
		})
	}
}

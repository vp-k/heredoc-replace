package result

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"myedit/internal/diagnostic"
	"myedit/internal/engine"
)

func TestCandidateOutputIsBoundedAndEscaped(t *testing.T) {
	r := Result{Code: "anchor-not-found"}
	for i := 0; i < 5; i++ {
		r.Candidates = append(r.Candidates, diagnostic.Candidate{Line: i + 1, AnchorLine: 1, Reason: "indentation", Expected: strings.Repeat("한", 100), Actual: "\t\"value\"\\\n"})
	}
	output := r.FormatAgent()
	var got struct {
		Candidates []diagnostic.Candidate `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Candidates) != 3 || len(r.Candidates) != 5 || len([]rune(got.Candidates[0].Expected)) != 80 || got.Candidates[0].Actual != "\t\"value\"\\\n" {
		t.Fatalf("bad candidate serialization: %s", output)
	}
	_, value, ok := strings.Cut(r.Format(false), " candidates=")
	if !ok || !strings.HasPrefix(value, "\"[") {
		t.Fatalf("text candidates must use one quoted value: %q", value)
	}
	quoted, err := strconv.QuotedPrefix(value)
	if err != nil {
		t.Fatal(err)
	}
	array, err := strconv.Unquote(quoted)
	if err != nil {
		t.Fatal(err)
	}
	var textCandidates []diagnostic.Candidate
	if err = json.Unmarshal([]byte(array), &textCandidates); err != nil || !reflect.DeepEqual(textCandidates, got.Candidates) {
		t.Fatalf("text candidate round trip failed: %v / %q", err, array)
	}
	for _, format := range []string{output, r.Format(false)} {
		if strings.Count(format, "\n") != 1 {
			t.Fatalf("multiline diagnostic: %q", format)
		}
		for _, b := range []byte(strings.TrimSuffix(format, "\n")) {
			if b < 0x20 || b > 0x7e {
				t.Fatalf("non-ASCII diagnostic: %q", format)
			}
		}
	}
}

func TestCandidateDifferenceSurvivesEngineAndOutput(t *testing.T) {
	for _, prefix := range []string{strings.Repeat("a", 100), strings.Repeat("한😀", 60)} {
		_, problem := engine.Replace([]byte(prefix+"\t\n"), []engine.Block{{Anchor: []string{prefix}, Repl: []string{"changed"}}})
		if problem == nil || len(problem.Candidates) != 1 || problem.Candidates[0].Expected == problem.Candidates[0].Actual {
			t.Fatalf("engine hid the difference: %+v", problem)
		}
		r := Result{Code: problem.Code, Candidates: problem.Candidates}
		for _, output := range []string{r.Format(true), r.FormatAgent(), r.Format(false)} {
			var candidates []diagnostic.Candidate
			if strings.HasPrefix(output, "{") {
				var got struct{ Candidates []diagnostic.Candidate }
				if err := json.Unmarshal([]byte(output), &got); err != nil {
					t.Fatal(err)
				}
				candidates = got.Candidates
			} else {
				_, value, _ := strings.Cut(output, " candidates=")
				quoted, err := strconv.QuotedPrefix(value)
				if err != nil {
					t.Fatal(err)
				}
				array, err := strconv.Unquote(quoted)
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal([]byte(array), &candidates); err != nil {
					t.Fatal(err)
				}
			}
			if !reflect.DeepEqual(candidates, problem.Candidates) || !strings.HasSuffix(candidates[0].Actual, "\t") || len([]rune(candidates[0].Actual)) > 80 {
				t.Fatalf("output lost or recropped the difference: %s", output)
			}
		}
	}
}

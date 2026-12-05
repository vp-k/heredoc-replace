package result

import (
	"slices"
	"strings"

	"myedit/internal/codes"
	"myedit/internal/diagnostic"
)

type Result struct {
	Command, Path    string
	Change           string
	Removed, Added   int
	Check, CheckTool string
	CheckLine        int
	CheckMsg         string
	Code             codes.Code
	Block, Count     int
	Line             int
	Lines            []int
	ReqLine          int
	Arg              *string
	Root, RootFrom   string
	Cleanup          bool
	Detail           string
	UpperBound       bool
	Candidates       []diagnostic.Candidate
}

type field struct {
	key   string
	value any
}

func (r Result) Exit() int {
	if r.Code != "" {
		return r.Code.Definition().Exit
	}
	switch r.Check {
	case "syntax-error":
		return 10
	case "tool-error", "timeout":
		return 11
	default:
		return 0
	}
}

func (r Result) Format(json bool) string {
	fields := r.fields()
	if json {
		return formatJSON(fields)
	}
	return formatText(fields)
}

func (r Result) fields() []field {
	status, written := "ok", "no"
	def := codes.Definition{}
	if r.Code != "" {
		status = "fail"
		def = r.Code.Definition()
		written = def.Written
	} else if r.Change != "" {
		written = "yes"
	}
	check := r.Check
	if check == "" {
		check = "skipped"
	}
	fields := []field{
		{"status", status}, {"command", nullable(r.Command)}, {"path", nullable(r.Path)},
		{"written", written},
	}
	if written == "yes" {
		fields = append(fields, field{"change", r.Change}, field{"removed", r.Removed}, field{"added", r.Added})
	}
	fields = append(fields, field{"check", check})
	if check != "pass" && r.CheckTool != "" {
		fields = append(fields, field{"check_tool", r.CheckTool})
	}
	if check == "syntax-error" && r.CheckLine > 0 {
		fields = append(fields, field{"check_line", r.CheckLine})
	}
	if r.CheckMsg != "" {
		fields = append(fields, field{"check_msg", shorten(r.CheckMsg)})
	}
	if r.Code != "" {
		fields = append(fields, field{"code", string(r.Code)})
	}
	if r.Block > 0 {
		fields = append(fields, field{"block", r.Block})
	}
	if r.Count > 0 {
		fields = append(fields, field{"count", r.Count})
	}
	if r.Line > 0 {
		fields = append(fields, field{"line", r.Line})
	}
	if len(r.Lines) > 0 {
		lines := slices.Clone(r.Lines)
		slices.Sort(lines)
		fields = append(fields, field{"lines", lines[:min(len(lines), 5)]})
	}
	if len(r.Candidates) > 0 {
		fields = append(fields, field{"candidates", r.Candidates[:min(len(r.Candidates), 3)]})
	}
	if r.ReqLine > 0 {
		fields = append(fields, field{"req_line", r.ReqLine})
	}
	if r.Arg != nil {
		fields = append(fields, field{"arg", *r.Arg})
	}
	if r.Root != "" {
		fields = append(fields, field{"root", r.Root})
	}
	if r.RootFrom != "" {
		fields = append(fields, field{"root_from", r.RootFrom})
	}
	if r.Cleanup && r.Code != "" {
		fields = append(fields, field{"cleanup", "failed"})
	}
	if r.Detail != "" {
		fields = append(fields, field{"detail", shorten(r.Detail)})
	}
	if r.UpperBound && written == "yes" {
		fields = append(fields, field{"counts", "upper-bound"})
	}
	if r.Code != "" {
		fields = append(fields, field{"hint", def.Hint})
	}
	return fields
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func shorten(s string) string {
	s = strings.ToValidUTF8(s, "\ufffd")
	count, cut := 0, 0
	for i := range s {
		switch count {
		case 197:
			cut = i
		case 200:
			return s[:cut] + "..."
		}
		count++
	}
	return s
}

package op

import (
	"fmt"
	"os"
	"time"

	"myedit/internal/codes"
	"myedit/internal/engine"
	"myedit/internal/fault"
	"myedit/internal/request"
	"myedit/internal/result"
	"myedit/internal/safety"
)

type Options struct {
	ExpectedSHA256 string
	InputTimeout   time.Duration
}

func Run(command, path, rootOption, input string, overwrite bool, stdin *os.File, options Options) (out result.Result) {
	out.Command, out.Path = command, path
	injector, err := fault.Open()
	if err != nil {
		out.Code, out.Detail = codes.InternalError, err.Error()
		return out
	}
	defer injector.Close()
	stage := 1
	defer func() {
		if value := recover(); value != nil {
			if out.Code == "" {
				out.Code = codes.InternalError
			} else {
				out.Cleanup = true
			}
			if out.Detail == "" {
				out.Detail = fmt.Sprint(value)
			}
		}
		if out.Code != "" && stage != 0 {
			injector.Failure(stage, string(out.Code))
		}
	}()
	begin := func(n int) bool {
		stage = n
		if err := injector.Hit(fmt.Sprintf("s%d.begin", n), "before"); err != nil {
			out.Code, out.Detail = codes.InternalError, err.Error()
			return false
		}
		return true
	}
	setError := func(failure *safety.Error) {
		out.Code, out.Detail = failure.Code, failure.Detail
	}

	if !begin(1) || !begin(2) {
		return out
	}
	rootEnv := ""
	if rootOption == "" {
		rootEnv = os.Getenv("MYEDIT_ROOT")
	}
	root, failure := safety.OpenRoot(rootOption, rootEnv)
	if failure != nil {
		setError(failure)
		out.Root, out.RootFrom = root.Path, root.From
		return out
	}
	defer root.Close()

	if !begin(3) {
		return out
	}
	target, failure := root.OpenTarget(path)
	if failure != nil {
		setError(failure)
		if failure.Code == codes.PathOutsideRoot {
			out.Root, out.RootFrom = root.Path, root.From
		}
		return out
	}
	defer target.Close()

	var parsed request.Request
	if command != "undo" {
		if !begin(4) {
			return out
		}
		data, failure := target.ReadRequest(input, stdin, injector, options.InputTimeout)
		if failure != nil {
			setError(failure)
			return out
		}
		var parseError *request.Error
		parsed, parseError = request.Parse(command, data)
		if parseError != nil {
			out.Code, out.Detail = parseError.Code, parseError.Detail
			out.Block, out.ReqLine = parseError.Block, parseError.ReqLine
			return out
		}
	}

	if !begin(5) {
		return out
	}
	state, failure := target.Lock(injector)
	if failure != nil {
		setError(failure)
		return out
	}
	defer state.Close()
	if failure := state.LoadRecords(injector); failure != nil {
		setError(failure)
		return out
	}

	if !begin(6) {
		return out
	}
	current, restore, failure := state.ReadTarget(command, overwrite)
	if failure != nil {
		setError(failure)
		return out
	}
	if options.ExpectedSHA256 != "" && (!current.Exists || current.SHA256() != options.ExpectedSHA256) {
		out.Code = codes.Conflict
		out.Detail = fmt.Sprintf("expected_sha256=%s; actual_sha256=%s", options.ExpectedSHA256, current.SHA256())
		return out
	}
	var edited []byte
	var counts engine.Counts
	change := "modified"
	if command == "undo" {
		edited = restore.Data
		if !restore.Exists {
			change = "deleted"
		}
		counts = engine.Count(current.Data, edited)
	} else {
		if current.Exists {
			if failure := engine.Validate(current.Data); failure != nil {
				out.Code = failure.Code
				return out
			}
		}
		if !begin(7) {
			return out
		}
		var edit engine.Edit
		var failure *engine.Error
		if command == "write" {
			edit, failure = engine.Write(current.Data, parsed.Write.Lines, parsed.Write.NoEOL, overwrite)
		} else {
			blocks := make([]engine.Block, len(parsed.Blocks))
			for i, b := range parsed.Blocks {
				blocks[i] = engine.Block{Anchor: b.Old, Repl: b.New, Line: b.Line}
			}
			edit, failure = engine.Replace(current.Data, blocks)
		}
		if failure != nil {
			out.Code = failure.Code
			out.Block, out.Count, out.Line, out.Lines = failure.Block, failure.Count, failure.Line, failure.Lines
			out.Detail, out.Candidates = failure.Detail, failure.Candidates
			return out
		}
		if edit.Same {
			return out
		}
		edited, counts = edit.Bytes, edit.Counts
		if !current.Exists {
			change = "created"
		}
	}

	stage = 0
	tx := state.Transaction(command, current, restore, edited, injector)
	return complete(out, state, target, tx, counts, edited, change, injector)
}

package op

import (
	"fmt"

	"myedit/internal/codes"
	"myedit/internal/engine"
	"myedit/internal/fault"
	"myedit/internal/result"
	"myedit/internal/safety"
)

func complete(out result.Result, state *safety.State, target *safety.Target, tx *safety.Transaction, counts engine.Counts, output []byte, change string, injector *fault.Injector) result.Result {
	stage := 8
	panicked := false
	handlePanic := func() {
		if value := recover(); value != nil {
			panicked = true
			if out.Code == "" {
				out.Code = tx.PanicCode()
				injector.Failure(stage, string(out.Code))
			}
			if out.Detail == "" {
				out.Detail = fmt.Sprint(value)
			}
		}
	}
	remember := func(p *safety.Error) {
		if p == nil || out.Code != "" {
			return
		}
		out.Code, out.Detail = p.Code, p.Detail
		injector.Failure(stage, string(out.Code))
	}
	work := func() {
		defer handlePanic()
		if failure := tx.Prepare(); failure != nil {
			remember(failure)
			return
		}
		stage = 9
		remember(tx.Apply())
	}
	work()
	if tx.Applied() {
		out.Change = change
		out.Removed, out.Added, out.UpperBound = counts.Removed, counts.Added, counts.UpperBound
		if !panicked {
			stage = 10
			func() {
				defer handlePanic()
				if err := injector.Hit("s10.begin", "before"); err != nil {
					remember(&safety.Error{Code: codes.PostWriteFailed, Detail: err.Error()})
					return
				}
				remember(tx.Commit())
			}()
		}
	}

	func() {
		defer func() {
			if value := recover(); value != nil {
				if out.Code == "" {
					out.Code = tx.PanicCode()
					out.Detail = fmt.Sprint(value)
				}
				out.Cleanup = true
				panicked = true
			}
		}()
		if err := tx.Cleanup(out.Code); err != nil && out.Code != "" {
			out.Cleanup = true
		}
	}()
	func() {
		defer handlePanic()
		if err := injector.Hit("s10.unlock", "before"); err == nil {
			state.Unlock()
			state.Collect()
		}
	}()
	if tx.Applied() && change != "deleted" && !panicked {
		func() {
			defer handlePanic()
			runCheck(&out, target, output, injector)
		}()
	}
	return out
}

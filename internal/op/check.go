package op

import (
	"crypto/sha256"
	"fmt"

	"myedit/internal/check"
	"myedit/internal/fault"
	"myedit/internal/result"
	"myedit/internal/safety"
)

func runCheck(out *result.Result, target *safety.Target, data []byte, injector *fault.Injector) {
	injector.Hit(fmt.Sprintf("check.bytes:%x", sha256.Sum256(data)), "after")
	got := check.Run(target.Root.Path, target.Logical, target.Path, data, injector)
	out.Check, out.CheckTool, out.CheckLine, out.CheckMsg = got.Status, got.Tool, got.Line, got.Message
	if got.CleanupFailed && (out.Code != "" || got.Panic != nil) {
		out.Cleanup = true
	}
	if got.Panic != nil {
		panic(got.Panic)
	}
}

package result

import "myedit/internal/codes"

// FormatAgent preserves the normal JSON result and adds a conservative next
// action. It never performs another write or undo on the caller's behalf.
func (r Result) FormatAgent() string {
	fields := append(r.fields(), field{"exit_code", r.Exit()}, field{"next_action", r.NextAction()})
	return formatJSON(fields)
}

func (r Result) NextAction() string {
	if r.Code != "" {
		switch r.Code {
		case codes.ApplyUnknown, codes.PostWriteFailed, codes.Conflict, codes.UndoChanged,
			codes.TargetExists, codes.AnchorNotFound, codes.LineMismatch:
			return "inspect-file"
		case codes.InternalError:
			return "report-error"
		case codes.TargetEncoding, codes.TargetTooLarge, codes.TargetHardlink, codes.AttrUnpreservable:
			return "use-other-tool"
		case codes.RequestTruncated, codes.InputTimeout:
			return "resend-file"
		case codes.ApplyFailed:
			return "retry"
		case codes.IOError, codes.SnapshotFailed, codes.Locked:
			return "fix-environment"
		case codes.BadCommand, codes.UnknownOption, codes.OptionNotAllowed, codes.OptionRepeated,
			codes.MissingValue, codes.UnexpectedValue, codes.InvalidValue, codes.BadArguments:
			return "fix-command"
		case codes.RequestMissing, codes.InputReadFailed, codes.InputIsTarget, codes.RequestTooLarge,
			codes.RequestEncoding, codes.RequestTrailingData, codes.RequestSyntax, codes.RootInvalid,
			codes.PathOutsideRoot, codes.PathNotAllowed, codes.TargetNotFile, codes.TargetNotFound,
			codes.AnchorEmpty, codes.AnchorAmbiguous, codes.BlocksOverlap, codes.ChangeTooLarge,
			codes.ContentUnrepresentable, codes.UndoNoRecord:
			return "fix-request"
		default:
			return "inspect-file"
		}
	}
	switch r.Check {
	case "syntax-error":
		return "fix-syntax"
	case "tool-error", "timeout":
		return "verify-syntax"
	case "skipped":
		if r.CheckTool != "" {
			return "verify-syntax"
		}
		return "done"
	case "", "pass":
		return "done"
	default:
		return "inspect-file"
	}
}

package codes

type Code string

const (
	BadCommand             Code = "bad-command"
	UnknownOption          Code = "unknown-option"
	OptionNotAllowed       Code = "option-not-allowed"
	OptionRepeated         Code = "option-repeated"
	MissingValue           Code = "missing-value"
	UnexpectedValue        Code = "unexpected-value"
	InvalidValue           Code = "invalid-value"
	BadArguments           Code = "bad-arguments"
	RequestMissing         Code = "request-missing"
	InputReadFailed        Code = "input-read-failed"
	InputIsTarget          Code = "input-is-target"
	InputTimeout           Code = "input-timeout"
	RequestTooLarge        Code = "request-too-large"
	RequestTruncated       Code = "request-truncated"
	RequestEncoding        Code = "request-encoding"
	RequestTrailingData    Code = "request-trailing-data"
	RequestSyntax          Code = "request-syntax"
	RootInvalid            Code = "root-invalid"
	PathOutsideRoot        Code = "path-outside-root"
	PathNotAllowed         Code = "path-not-allowed"
	TargetNotFile          Code = "target-not-file"
	TargetHardlink         Code = "target-hardlink"
	TargetNotFound         Code = "target-not-found"
	TargetExists           Code = "target-exists"
	TargetEncoding         Code = "target-encoding"
	TargetTooLarge         Code = "target-too-large"
	AttrUnpreservable      Code = "attr-unpreservable"
	AnchorEmpty            Code = "anchor-empty"
	AnchorNotFound         Code = "anchor-not-found"
	AnchorAmbiguous        Code = "anchor-ambiguous"
	LineMismatch           Code = "line-mismatch"
	BlocksOverlap          Code = "blocks-overlap"
	ChangeTooLarge         Code = "change-too-large"
	ContentUnrepresentable Code = "content-unrepresentable"
	Conflict               Code = "conflict"
	UndoNoRecord           Code = "undo-no-record"
	UndoChanged            Code = "undo-changed"
	IOError                Code = "io-error"
	SnapshotFailed         Code = "snapshot-failed"
	Locked                 Code = "locked"
	InternalError          Code = "internal-error"
	ApplyFailed            Code = "apply-failed"
	ApplyUnknown           Code = "apply-unknown"
	PostWriteFailed        Code = "post-write-failed"
)

type Definition struct {
	Exit    int
	Written string
	Hint    string
}

var definitions = map[Code]Definition{
	BadCommand:             {20, "no", "use write, patch, or undo; run heredoc-replace --help for request examples"},
	UnknownOption:          {20, "no", "valid options are --input, --overwrite, --root, --json, --agent, --expect-sha256, --input-timeout; run heredoc-replace --help for examples"},
	OptionNotAllowed:       {20, "no", "remove the option; it does not apply to this command"},
	OptionRepeated:         {20, "no", "give each option only once"},
	MissingValue:           {20, "no", "put a value after the option, as --name value or --name=value"},
	UnexpectedValue:        {20, "no", "this option takes no value; remove the =value part"},
	InvalidValue:           {20, "no", "fix the option value shown in detail; see heredoc-replace --help"},
	BadArguments:           {20, "no", "give exactly one target path after the command"},
	RequestMissing:         {21, "no", "send the request on stdin or with --input <file>"},
	InputReadFailed:        {21, "no", "check the --input path or the stdin source, then retry"},
	InputIsTarget:          {21, "no", "write the request to a separate file and pass that with --input"},
	InputTimeout:           {21, "no", "close stdin after the complete request, increase --input-timeout, or use --input <file>"},
	RequestTooLarge:        {21, "no", "the request is too large; split the edit into several smaller calls"},
	RequestTruncated:       {21, "no", "the request was cut off; resend all of it with the end marker"},
	RequestEncoding:        {21, "no", "use UTF-8 and the exact U+2713 confirmation; see detail or heredoc-replace --help"},
	RequestTrailingData:    {21, "no", "remove everything after the end marker"},
	RequestSyntax:          {21, "no", "check the block markers against the request format and resend"},
	RootInvalid:            {21, "no", "the project root must be an existing directory; fix --root or MYEDIT_ROOT, or run from another directory"},
	PathOutsideRoot:        {21, "no", "use a path inside the project root; to change the root, pass --root or set MYEDIT_ROOT"},
	PathNotAllowed:         {21, "no", "use a plain file path inside root without .. after a name"},
	TargetNotFile:          {21, "no", "the target must be a regular file"},
	TargetHardlink:         {21, "no", "hard-linked files are not supported; edit it with another tool"},
	TargetNotFound:         {21, "no", "check the path; to create a file use write without --overwrite"},
	TargetExists:           {21, "no", "use patch to edit, or add --overwrite to replace the whole file"},
	TargetEncoding:         {21, "no", "only UTF-8 text without NUL bytes is supported; edit it with another tool"},
	TargetTooLarge:         {21, "no", "the file is too large for heredoc-replace; edit it with another tool"},
	AttrUnpreservable:      {21, "no", "file attributes cannot be kept; edit it with another tool"},
	AnchorEmpty:            {21, "no", "anchor on an existing neighboring line and repeat it in the replacement"},
	AnchorNotFound:         {21, "no", "re-read the file and copy the anchor text exactly"},
	AnchorAmbiguous:        {21, "no", "add context lines or a line number to pick one"},
	LineMismatch:           {21, "no", "re-read the file and fix the line number"},
	BlocksOverlap:          {21, "no", "merge the overlapping blocks into one block"},
	ChangeTooLarge:         {21, "no", "send a separate patch block for each changed region"},
	ContentUnrepresentable: {21, "no", "check for U+FEFF at the start and CR at line ends"},
	Conflict:               {21, "no", "the file changed during this call; re-read it and resend"},
	UndoNoRecord:           {21, "no", "no recorded write for this file; if it was written with --root, pass the same --root"},
	UndoChanged:            {21, "no", "the file changed after the last write; undo refused"},
	IOError:                {22, "no", "read detail, fix the cause, and retry"},
	SnapshotFailed:         {22, "no", "the snapshot could not be saved; read detail and retry"},
	Locked:                 {22, "no", "another heredoc-replace call holds the lock; retry shortly"},
	InternalError:          {22, "no", "this call left the file unchanged; report detail as a heredoc-replace bug"},
	ApplyFailed:            {23, "no", "this call left the file unchanged; read detail and retry"},
	ApplyUnknown:           {30, "unknown", "re-read the file before anything else; do not assume its content"},
	PostWriteFailed:        {12, "yes", "the file was written but a later step failed; re-read it; do not resend this call or undo this file"},
}

func (c Code) Definition() Definition { return definitions[c] }

package preflight

import "fmt"

type Code string

const (
	CodeEmptyPath          Code = "empty_path"
	CodeResolvePath        Code = "resolve_path"
	CodeFilenameEmpty      Code = "filename_empty"
	CodeFilenameWhitespace Code = "filename_whitespace"
	CodeFilenameTrailing   Code = "filename_trailing"
	CodeFilenameCharacter  Code = "filename_character"
	CodeFilenameControl    Code = "filename_control"
	CodeFilenameReserved   Code = "filename_reserved"
	CodeFilenameTooLong    Code = "filename_too_long"
	CodeInspectPath        Code = "inspect_path"
	CodeNotRegular         Code = "not_regular"
	CodeAlreadyExists      Code = "already_exists"
	CodeScanDirectory      Code = "scan_directory"
	CodeArtifactConflict   Code = "artifact_conflict"
	CodeNotDirectory       Code = "not_directory"
	CodeNotWritable        Code = "not_writable"
	CodeWriteProbe         Code = "write_probe"
	CodeNegativeSize       Code = "negative_size"
	CodeSizeTooLarge       Code = "size_too_large"
	CodeFreeSpaceCheck     Code = "free_space_check"
	CodeInsufficientSpace  Code = "insufficient_space"
)

type Subject string

const (
	SubjectSource          Subject = "source"
	SubjectFirstPart       Subject = "first_part"
	SubjectOutput          Subject = "output"
	SubjectTemporaryOutput Subject = "temporary_output"
	SubjectDestination     Subject = "destination"
)

// Error carries machine-readable preflight details. UI layers can translate
// it without parsing or exposing implementation-oriented error strings.
type Error struct {
	Code      Code
	Subject   Subject
	Path      string
	Name      string
	Required  int64
	Available int64
	Err       error
}

func (e *Error) Error() string {
	message := fmt.Sprintf("preflight: %s", e.Code)
	if e.Subject != "" {
		message += fmt.Sprintf(" (%s)", e.Subject)
	}
	if e.Path != "" {
		message += fmt.Sprintf(" %q", e.Path)
	}
	if e.Name != "" {
		message += fmt.Sprintf(" %q", e.Name)
	}
	if e.Required > 0 || e.Available > 0 {
		message += fmt.Sprintf(" (required %s, available %s)", ByteCount(e.Required), ByteCount(e.Available))
	}
	if e.Err != nil {
		message += ": " + e.Err.Error()
	}
	return message
}

func (e *Error) Unwrap() error { return e.Err }

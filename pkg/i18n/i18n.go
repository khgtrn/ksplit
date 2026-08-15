package i18n

import (
	"errors"
	"fmt"

	"ksplit/pkg/preflight"
)

type Language string

const (
	Vietnamese Language = "vi"
	English    Language = "en"
)

type Key string

const (
	WindowTitle             Key = "window_title"
	TabSplit                Key = "tab_split"
	TabMerge                Key = "tab_merge"
	SplitTitle              Key = "split_title"
	SourceFile              Key = "source_file"
	SplitPlaceholder        Key = "split_placeholder"
	ChooseFile              Key = "choose_file"
	ChunkSize               Key = "chunk_size"
	SplitReady              Key = "split_ready"
	StartSplit              Key = "start_split"
	MergeTitle              Key = "merge_title"
	FirstPart               Key = "first_part"
	MergePlaceholder        Key = "merge_placeholder"
	PartsAutoDiscovery      Key = "parts_auto_discovery"
	MergeReady              Key = "merge_ready"
	StartMerge              Key = "start_merge"
	InvalidPositiveSize     Key = "invalid_positive_size"
	SelectSource            Key = "select_source"
	SelectFirstPart         Key = "select_first_part"
	Splitting               Key = "splitting"
	Merging                 Key = "merging"
	SplitCompleteTitle      Key = "split_complete_title"
	SplitCompleteMessage    Key = "split_complete_message"
	MergeCompleteTitle      Key = "merge_complete_title"
	MergeCompleteMessage    Key = "merge_complete_message"
	CloseSelectedFileFailed Key = "close_selected_file_failed"
	ChunkSizeTooLarge       Key = "chunk_size_too_large"
	ChunkSizeTooSmall       Key = "chunk_size_too_small"
	OperationFailed         Key = "operation_failed"
	OperationComplete       Key = "operation_complete"
	PreflightEmptyPath      Key = "preflight_empty_path"
	PreflightResolvePath    Key = "preflight_resolve_path"
	PreflightFilenameEmpty  Key = "preflight_filename_empty"
	PreflightFilenameSpace  Key = "preflight_filename_space"
	PreflightFilenameTrail  Key = "preflight_filename_trail"
	PreflightFilenameChar   Key = "preflight_filename_char"
	PreflightFilenameCtrl   Key = "preflight_filename_ctrl"
	PreflightFilenameRes    Key = "preflight_filename_reserved"
	PreflightFilenameLong   Key = "preflight_filename_long"
	PreflightInspect        Key = "preflight_inspect"
	PreflightNotRegular     Key = "preflight_not_regular"
	PreflightExists         Key = "preflight_exists"
	PreflightScan           Key = "preflight_scan"
	PreflightConflict       Key = "preflight_conflict"
	PreflightNotDirectory   Key = "preflight_not_directory"
	PreflightNotWritable    Key = "preflight_not_writable"
	PreflightWriteProbe     Key = "preflight_write_probe"
	PreflightInvalidSize    Key = "preflight_invalid_size"
	PreflightFreeSpace      Key = "preflight_free_space"
	PreflightNoSpace        Key = "preflight_no_space"
)

var messages = map[Language]map[Key]string{
	Vietnamese: {
		WindowTitle:             "KSplit — Trình cắt và ghép tệp nhị phân",
		TabSplit:                "Cắt tệp",
		TabMerge:                "Ghép tệp",
		SplitTitle:              "Cắt tệp nhị phân",
		SourceFile:              "Tệp gốc",
		SplitPlaceholder:        "Kéo thả tệp vào đây hoặc nhấn Chọn tệp…",
		ChooseFile:              "Chọn tệp",
		ChunkSize:               "Dung lượng mỗi phần",
		SplitReady:              "Sẵn sàng cắt tệp",
		StartSplit:              "Bắt đầu cắt",
		MergeTitle:              "Ghép và xác thực tệp nhị phân",
		FirstPart:               "Phần đầu tiên (.ksplit_001)",
		MergePlaceholder:        "Kéo thả tệp .ksplit_001 vào đây hoặc nhấn Chọn tệp…",
		PartsAutoDiscovery:      "Các phần tiếp theo và tệp mã kiểm tra sẽ được tìm tự động theo thứ tự.",
		MergeReady:              "Sẵn sàng ghép tệp",
		StartMerge:              "Bắt đầu ghép",
		InvalidPositiveSize:     "dung lượng phải là một số lớn hơn 0",
		SelectSource:            "vui lòng chọn tệp gốc",
		SelectFirstPart:         "vui lòng chọn tệp .ksplit_001",
		Splitting:               "Đang cắt tệp…",
		Merging:                 "Đang kiểm tra mã kiểm tra và ghép tệp…",
		SplitCompleteTitle:      "Cắt tệp hoàn tất",
		SplitCompleteMessage:    "Đã tạo các phần và mã kiểm tra SHA-256 tương ứng. Bạn có thể đóng thông báo hoặc chọn tệp khác.",
		MergeCompleteTitle:      "Ghép tệp hoàn tất",
		MergeCompleteMessage:    "Mã kiểm tra hợp lệ và tệp gốc đã được khôi phục. Bạn có thể đóng thông báo hoặc chọn bộ tệp khác.",
		CloseSelectedFileFailed: "không thể đóng tệp đã chọn: %v",
		ChunkSizeTooLarge:       "dung lượng mỗi phần quá lớn",
		ChunkSizeTooSmall:       "dung lượng mỗi phần quá nhỏ",
		OperationFailed:         "Có lỗi xảy ra",
		OperationComplete:       "Hoàn tất — 100%",
		PreflightEmptyPath:      "Chưa có đường dẫn cho %s.",
		PreflightResolvePath:    "Không thể xác định đường dẫn của %s:\n%s",
		PreflightFilenameEmpty:  "Tên tệp không được để trống hoặc dùng tên dành riêng.",
		PreflightFilenameSpace:  "Tên tệp không được chỉ chứa khoảng trắng.",
		PreflightFilenameTrail:  "Tên tệp không được kết thúc bằng dấu chấm hoặc khoảng trắng:\n%s",
		PreflightFilenameChar:   "Tên tệp chứa ký tự không được hỗ trợ:\n%s",
		PreflightFilenameCtrl:   "Tên tệp chứa ký tự điều khiển không hợp lệ:\n%s",
		PreflightFilenameRes:    "Tên tệp này được hệ điều hành dành riêng và không thể sử dụng:\n%s",
		PreflightFilenameLong:   "Tên tệp quá dài; độ dài tối đa là 255 byte:\n%s",
		PreflightInspect:        "Không thể truy cập %s tại đường dẫn:\n%s",
		PreflightNotRegular:     "%s không phải là một tệp thông thường:\n%s",
		PreflightExists:         "%s đã tồn tại:\n%s\n\nHãy di chuyển, đổi tên hoặc xóa tệp này trước khi tiếp tục.",
		PreflightScan:           "Không thể đọc thư mục đích:\n%s",
		PreflightConflict:       "Đã có tệp kết quả từ lần cắt trước:\n%s\n\nHãy di chuyển hoặc xóa bộ tệp cũ trước khi cắt lại.",
		PreflightNotDirectory:   "Đường dẫn đích không phải là thư mục:\n%s",
		PreflightNotWritable:    "Không thể ghi vào thư mục đích:\n%s\n\nHãy kiểm tra quyền truy cập hoặc chọn vị trí khác.",
		PreflightWriteProbe:     "Không thể hoàn tất việc kiểm tra quyền ghi tại:\n%s",
		PreflightInvalidSize:    "Dung lượng cần xử lý không hợp lệ hoặc vượt quá giới hạn hỗ trợ.",
		PreflightFreeSpace:      "Không thể kiểm tra dung lượng trống tại:\n%s",
		PreflightNoSpace:        "Không đủ dung lượng trống tại:\n%s\n\nCần: %s (đã gồm phần dự phòng)\nCòn trống: %s",
	},
	English: {
		WindowTitle:             "KSplit — Binary File Splitter & Joiner",
		TabSplit:                "Split",
		TabMerge:                "Join / Merge",
		SplitTitle:              "Split binary file",
		SourceFile:              "Source file",
		SplitPlaceholder:        "Drop a file here or click Choose file…",
		ChooseFile:              "Choose file",
		ChunkSize:               "Size of each part",
		SplitReady:              "Ready to split file",
		StartSplit:              "Start splitting",
		MergeTitle:              "Join and verify binary file",
		FirstPart:               "First part (.ksplit_001)",
		MergePlaceholder:        "Drop the .ksplit_001 file here or click Choose file…",
		PartsAutoDiscovery:      "Subsequent parts and checksum files are discovered automatically in sequence.",
		MergeReady:              "Ready to join file",
		StartMerge:              "Start joining",
		InvalidPositiveSize:     "size must be a number greater than 0",
		SelectSource:            "please select the source file",
		SelectFirstPart:         "please select the .ksplit_001 file",
		Splitting:               "Splitting file…",
		Merging:                 "Verifying checksums and joining file…",
		SplitCompleteTitle:      "Split complete",
		SplitCompleteMessage:    "The parts and their SHA-256 checksums were created. You can close this message or choose another file.",
		MergeCompleteTitle:      "Join complete",
		MergeCompleteMessage:    "Checksums are valid and the source file was restored. You can close this message or choose another part set.",
		CloseSelectedFileFailed: "could not close the selected file: %v",
		ChunkSizeTooLarge:       "part size is too large",
		ChunkSizeTooSmall:       "part size is too small",
		OperationFailed:         "An error occurred",
		OperationComplete:       "Complete — 100%",
		PreflightEmptyPath:      "No path was provided for the %s.",
		PreflightResolvePath:    "Could not resolve the path of the %s:\n%s",
		PreflightFilenameEmpty:  "The filename cannot be empty or reserved.",
		PreflightFilenameSpace:  "The filename cannot contain only whitespace.",
		PreflightFilenameTrail:  "The filename cannot end with a dot or space:\n%s",
		PreflightFilenameChar:   "The filename contains an unsupported character:\n%s",
		PreflightFilenameCtrl:   "The filename contains an invalid control character:\n%s",
		PreflightFilenameRes:    "This filename is reserved by the operating system and cannot be used:\n%s",
		PreflightFilenameLong:   "The filename is too long; the maximum length is 255 bytes:\n%s",
		PreflightInspect:        "Could not access the %s at:\n%s",
		PreflightNotRegular:     "The %s is not a regular file:\n%s",
		PreflightExists:         "The %s already exists:\n%s\n\nMove, rename, or delete it before continuing.",
		PreflightScan:           "Could not read the destination directory:\n%s",
		PreflightConflict:       "An output file from a previous split already exists:\n%s\n\nMove or delete the old part set before splitting again.",
		PreflightNotDirectory:   "The destination path is not a directory:\n%s",
		PreflightNotWritable:    "The destination directory is not writable:\n%s\n\nCheck its permissions or choose another location.",
		PreflightWriteProbe:     "Could not complete the write-access check at:\n%s",
		PreflightInvalidSize:    "The required size is invalid or exceeds the supported limit.",
		PreflightFreeSpace:      "Could not check free disk space at:\n%s",
		PreflightNoSpace:        "There is not enough free space at:\n%s\n\nRequired: %s (including reserve)\nAvailable: %s",
	},
}

type Translator struct {
	language Language
}

func New(language Language) *Translator {
	if _, ok := messages[language]; !ok {
		language = Vietnamese
	}
	return &Translator{language: language}
}

func (t *Translator) Language() Language { return t.language }

func (t *Translator) SetLanguage(language Language) {
	if _, ok := messages[language]; ok {
		t.language = language
	}
}

func (t *Translator) Toggle() Language {
	if t.language == Vietnamese {
		t.language = English
	} else {
		t.language = Vietnamese
	}
	return t.language
}

func (t *Translator) T(key Key, args ...any) string {
	message, ok := messages[t.language][key]
	if !ok {
		message = messages[Vietnamese][key]
	}
	if message == "" {
		return string(key)
	}
	if len(args) == 0 {
		return message
	}
	return fmt.Sprintf(message, args...)
}

// ErrorMessage turns structured core errors into concise, localized UI text.
// Unknown errors are preserved so actionable details are not lost.
func (t *Translator) ErrorMessage(err error) string {
	var preflightErr *preflight.Error
	if !errors.As(err, &preflightErr) {
		return err.Error()
	}
	subject := t.subject(preflightErr.Subject)
	switch preflightErr.Code {
	case preflight.CodeEmptyPath:
		return t.T(PreflightEmptyPath, subject)
	case preflight.CodeResolvePath:
		return t.T(PreflightResolvePath, subject, preflightErr.Path)
	case preflight.CodeFilenameEmpty:
		return t.T(PreflightFilenameEmpty)
	case preflight.CodeFilenameWhitespace:
		return t.T(PreflightFilenameSpace)
	case preflight.CodeFilenameTrailing:
		return t.T(PreflightFilenameTrail, preflightErr.Name)
	case preflight.CodeFilenameCharacter:
		return t.T(PreflightFilenameChar, preflightErr.Name)
	case preflight.CodeFilenameControl:
		return t.T(PreflightFilenameCtrl, preflightErr.Name)
	case preflight.CodeFilenameReserved:
		return t.T(PreflightFilenameRes, preflightErr.Name)
	case preflight.CodeFilenameTooLong:
		return t.T(PreflightFilenameLong, preflightErr.Name)
	case preflight.CodeInspectPath:
		return t.T(PreflightInspect, subject, preflightErr.Path)
	case preflight.CodeNotRegular:
		return t.T(PreflightNotRegular, subject, preflightErr.Path)
	case preflight.CodeAlreadyExists:
		return t.T(PreflightExists, subject, preflightErr.Path)
	case preflight.CodeScanDirectory:
		return t.T(PreflightScan, preflightErr.Path)
	case preflight.CodeArtifactConflict:
		return t.T(PreflightConflict, preflightErr.Path)
	case preflight.CodeNotDirectory:
		return t.T(PreflightNotDirectory, preflightErr.Path)
	case preflight.CodeNotWritable:
		return t.T(PreflightNotWritable, preflightErr.Path)
	case preflight.CodeWriteProbe:
		return t.T(PreflightWriteProbe, preflightErr.Path)
	case preflight.CodeNegativeSize, preflight.CodeSizeTooLarge:
		return t.T(PreflightInvalidSize)
	case preflight.CodeFreeSpaceCheck:
		return t.T(PreflightFreeSpace, preflightErr.Path)
	case preflight.CodeInsufficientSpace:
		return t.T(PreflightNoSpace, preflightErr.Path, preflight.ByteCount(preflightErr.Required), preflight.ByteCount(preflightErr.Available))
	default:
		return err.Error()
	}
}

func (t *Translator) subject(subject preflight.Subject) string {
	if t.language == English {
		switch subject {
		case preflight.SubjectSource:
			return "source file"
		case preflight.SubjectFirstPart:
			return "first part"
		case preflight.SubjectOutput:
			return "output file"
		case preflight.SubjectTemporaryOutput:
			return "temporary output file"
		default:
			return "destination"
		}
	}
	switch subject {
	case preflight.SubjectSource:
		return "tệp gốc"
	case preflight.SubjectFirstPart:
		return "phần đầu tiên"
	case preflight.SubjectOutput:
		return "tệp kết quả"
	case preflight.SubjectTemporaryOutput:
		return "tệp kết quả tạm thời"
	default:
		return "vị trí đích"
	}
}

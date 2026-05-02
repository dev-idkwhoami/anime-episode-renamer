package backend

// InteractivePartType defines the type of interactive input
type InteractivePartType string

const (
	InteractivePartUser     InteractivePartType = "user"      // manual per-file text input
	InteractivePartAutoInt InteractivePartType = "auto-int"  // auto-incrementing integer
	InteractivePartAutoDate InteractivePartType = "auto-date" // auto date
	InteractivePartVariable InteractivePartType = "variable"  // auto-filled from original filename
)

// AutoIntegerConfig holds configuration for auto-integer parts
type AutoIntegerConfig struct {
	Start   int    `json:"start"`   // starting number (default: 1)
	Padding int    `json:"padding"` // number of digits: 1=1, 2=01, 3=001, 4=0001 (default: 2)
}

// FormatPart represents a single part of a filename format
type FormatPart struct {
	Type       string                `json:"type"`        // "static", "delimiter", "interactive"
	Value      string                `json:"value"`       // actual string or label for interactive
	InputType  InteractivePartType   `json:"inputType"`   // "user", "auto-int", "auto-date" (only for interactive)
	AutoConfig *AutoIntegerConfig    `json:"autoConfig"`  // config for auto-int type (nil otherwise)
}

// Format represents a complete filename format pattern
type Format struct {
	Parts []FormatPart `json:"parts"`
}

// Segment represents a selectable segment in the filename
type Segment struct {
	Index     int    `json:"index"`     // start position in original string
	End       int    `json:"end"`       // end position in original string
	Value     string `json:"value"`     // the actual string value
	SegType   string `json:"segType"`   // "static" or "variable" (user selected)
	IsLocked  bool   `json:"isLocked"` // true for file extension
}

// ParseResult contains the result of parsing filenames
type ParseResult struct {
	Delimiter     string  `json:"delimiter"`
	Format        Format  `json:"format"` // the selected/common format
	FormatCounts  map[int]int `json:"formatCounts"` // format index → count of files using it
	AllFormats    []Format `json:"allFormats"` // all unique formats found
	Filenames     []string `json:"filenames"` // original filenames
}

// InteractivePart describes an interactive (user input) part
type InteractivePart struct {
	Index int                   `json:"index"` // index in the format parts
	Label string                `json:"label"` // display label for the input field
	Type  InteractivePartType   `json:"type"`  // "user", "auto-int", "auto-date"
	Config *AutoIntegerConfig   `json:"config,omitempty"` // for auto-int type
}

// RenameOp describes a single rename operation
type RenameOp struct {
	OldPath string `json:"oldPath"`
	NewPath string `json:"newPath"`
}

// RenameError describes an error for a specific rename operation
type RenameError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// RenameResult contains the result of executing rename operations
type RenameResult struct {
	SuccessCount int           `json:"successCount"`
	Errors       []RenameError `json:"errors"`
	TotalCount   int           `json:"totalCount"`
}

// PreviewResult contains a preview of the new filename
type PreviewResult struct {
	NewName string `json:"newName"`
	HasEmptyInteractive bool `json:"hasEmptyInteractive"`
}

// GenerateRegexResult contains the result of regex generation
type GenerateRegexResult struct {
	Pattern   string    `json:"pattern"`   // the generated regex pattern
	Format    Format    `json:"format"`    // the format with parts marked
	MatchCount int      `json:"matchCount"` // how many files matched
}

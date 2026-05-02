package backend

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// ScanFolder returns all filenames in the given folder (just the filename, not full path)
func ScanFolder(folderPath string) ([]string, error) {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, err
	}

	var filenames []string
	for _, entry := range entries {
		if !entry.IsDir() {
			filenames = append(filenames, entry.Name())
		}
	}
	return filenames, nil
}

// detectDelimiter tries to detect the most common delimiter in the filenames
func detectDelimiter(filenames []string) string {
	delimiters := []string{".", " ", "-", "_", "]"}
	bestDelimiter := "."
	bestCount := 0

	for _, delim := range delimiters {
		count := 0
		for _, name := range filenames {
			if strings.Contains(name, delim) {
				count++
			}
		}
		if count > bestCount {
			bestCount = count
			bestDelimiter = delim
		}
	}

	return bestDelimiter
}

// splitByDelimiter splits a filename into parts using the given delimiter
func splitByDelimiter(filename, delimiter string) []FormatPart {
	parts := strings.Split(filename, delimiter)
	var formatParts []FormatPart

	for _, part := range parts {
		if part != "" {
			formatParts = append(formatParts, FormatPart{
				Type:  "static",
				Value: part,
			})
		}
		if delimiter != "" {
			formatParts = append(formatParts, FormatPart{
				Type:  "delimiter",
				Value: delimiter,
			})
		}
	}

	// Remove the last delimiter added (after the last actual part)
	if len(formatParts) > 0 && formatParts[len(formatParts)-1].Type == "delimiter" {
		formatParts = formatParts[:len(formatParts)-1]
	}

	return formatParts
}

// formatKey creates a string key for comparing format equality (uses only type, not value)
func formatKey(parts []FormatPart) string {
	var partsStr []string
	for _, p := range parts {
		partsStr = append(partsStr, p.Type)
	}
	return strings.Join(partsStr, "|")
}

// GenerateInitialSegments splits first filename into selectable segments
// Extension is always locked as the last segment
func GenerateInitialSegments(filename string) []Segment {
	var segments []Segment

	// Find extension (last . followed by alphanumeric)
	extStart := -1
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			extStart = i
			break
		}
	}

	// If no extension found, treat whole filename as one segment
	if extStart == -1 {
		return []Segment{{Index: 0, End: len(filename), Value: filename, SegType: "static", IsLocked: false}}
	}

	// Add main part (before extension) as a segment
	mainPart := filename[:extStart]
	extPart := filename[extStart:]

	// Split main part by common delimiters (space, -, _, [, ])
	// We'll create word-like segments
	var current strings.Builder
	currentStart := 0

	for i, ch := range mainPart {
		if unicode.IsSpace(ch) || ch == '-' || ch == '_' || ch == '[' || ch == ']' || ch == '(' || ch == ')' {
			if current.Len() > 0 {
				segments = append(segments, Segment{
					Index:    currentStart,
					End:      i,
					Value:    current.String(),
					SegType:  "static",
					IsLocked: false,
				})
				current.Reset()
			}
			// Add delimiter as its own segment
			segments = append(segments, Segment{
				Index:    i,
				End:      i + 1,
				Value:    string(ch),
				SegType:  "static",
				IsLocked: false,
			})
			currentStart = i + 1
		} else {
			if current.Len() == 0 {
				currentStart = i
			}
			current.WriteRune(ch)
		}
	}

	// Add remaining part
	if current.Len() > 0 {
		segments = append(segments, Segment{
			Index:    currentStart,
			End:      len(mainPart),
			Value:    current.String(),
			SegType:  "static",
			IsLocked: false,
		})
	}

	// Add extension as locked segment
	segments = append(segments, Segment{
		Index:   extStart,
		End:     len(filename),
		Value:   extPart,
		SegType: "static",
		IsLocked: true,
	})

	return segments
}

// GenerateRegexFromSegments creates a regex pattern from user-selected segments
func GenerateRegexFromSegments(segments []Segment) string {
	var pattern strings.Builder

	pattern.WriteString("^")

	for _, seg := range segments {
		if seg.IsLocked {
			// Escape the extension value for regex
			escaped := regexp.QuoteMeta(seg.Value)
			pattern.WriteString(escaped)
		} else if seg.SegType == "variable" {
			pattern.WriteString("(.+?)")
		} else {
			// Static segment - escape it
			escaped := regexp.QuoteMeta(seg.Value)
			pattern.WriteString(escaped)
		}
	}

	pattern.WriteString("$")

	return pattern.String()
}

// ParseFilenamesWithRegex applies regex to all filenames and returns matched groups
func ParseFilenamesWithRegex(pattern string, filenames []string) (matched []map[string]string, unmatched []string) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return matched, filenames
	}

	var matchedMaps []map[string]string
	var unmatchedFiles []string

	for _, fn := range filenames {
		parts := re.FindStringSubmatch(fn)
		if parts == nil || len(parts) < 2 {
			unmatchedFiles = append(unmatchedFiles, fn)
			continue
		}

		// Build a map of group names to values
		names := re.SubexpNames()
		matchMap := make(map[string]string)
		for i, name := range names {
			if i > 0 && name != "" {
				matchMap[name] = parts[i]
			}
		}
		if len(matchMap) == 0 {
			// If no named groups, use numbered indices
			for i := 1; i < len(parts); i++ {
				matchMap[fmt.Sprintf("v%d", i)] = parts[i]
			}
		}
		matchedMaps = append(matchedMaps, matchMap)
	}

	return matchedMaps, unmatchedFiles
}

// GenerateFormatFromSegments creates a Format from user-selected segments
func GenerateFormatFromSegments(segments []Segment) Format {
	var parts []FormatPart

	for _, seg := range segments {
		partType := "static"
		if seg.SegType == "variable" {
			partType = "interactive"
		}

		parts = append(parts, FormatPart{
			Type:      partType,
			Value:     seg.Value,
			InputType: InteractivePartUser,
		})
	}

	return Format{Parts: parts}
}

// BuildNewFilename constructs the new filename from format and values
func BuildNewFilename(format Format, values map[string]string) string {
	var result strings.Builder

	for i, part := range format.Parts {
		if part.Type == "static" {
			result.WriteString(part.Value)
		} else if part.Type == "interactive" {
			// Use the part index as key
			key := fmt.Sprintf("v%d", i)
			if val, ok := values[key]; ok {
				result.WriteString(val)
			}
		}
	}

	return result.String()
}

// ParseFilenames parses all filenames and returns format information
func ParseFilenames(filenames []string) ParseResult {
	if len(filenames) == 0 {
		return ParseResult{
			Delimiter:    ".",
			Format:       Format{},
			FormatCounts: make(map[int]int),
			AllFormats:   []Format{},
			Filenames:    filenames,
		}
	}

	delimiter := detectDelimiter(filenames)

	// Parse all filenames into formats
	formatMap := make(map[string]int) // format key -> first index
	var allFormats []Format

	for _, filename := range filenames {
		parts := splitByDelimiter(filename, delimiter)
		key := formatKey(parts)

		if _, exists := formatMap[key]; !exists {
			formatMap[key] = len(allFormats)
			allFormats = append(allFormats, Format{Parts: parts})
		}
	}

	// Count how many files use each format
	formatCounts := make(map[int]int)
	for _, filename := range filenames {
		parts := splitByDelimiter(filename, delimiter)
		key := formatKey(parts)
		if idx, exists := formatMap[key]; exists {
			formatCounts[idx]++
		}
	}

	// Find the most common format
	bestIdx := 0
	bestCount := 0
	for idx, count := range formatCounts {
		if count > bestCount {
			bestCount = count
			bestIdx = idx
		}
	}

	return ParseResult{
		Delimiter:    delimiter,
		Format:       allFormats[bestIdx],
		FormatCounts: formatCounts,
		AllFormats:   allFormats,
		Filenames:    filenames,
	}
}

// BuildPreview builds a preview of the new filename given the format and values
func BuildPreview(format Format, values map[int]string) PreviewResult {
	var newName strings.Builder

	for i, part := range format.Parts {
		if part.Type == "delimiter" {
			newName.WriteString(part.Value)
		} else if part.Type == "static" {
			newName.WriteString(part.Value)
		} else if part.Type == "interactive" {
			if val, ok := values[i]; ok && val != "" {
				newName.WriteString(val)
			}
		}
	}

	pr := PreviewResult{NewName: newName.String()}
	for i := range format.Parts {
		if _, ok := values[i]; !ok {
			pr.HasEmptyInteractive = true
			break
		}
	}
	return pr
}

// ExecuteRename executes all rename operations and returns the result
func ExecuteRename(operations []RenameOp) RenameResult {
	result := RenameResult{
		TotalCount: len(operations),
		Errors:     make([]RenameError, 0),
	}

	// First check for filename conflicts (new name already exists)
	existingNames := make(map[string]string) // newPath -> oldPath
	for _, op := range operations {
		if _, exists := existingNames[op.NewPath]; exists {
			result.Errors = append(result.Errors, RenameError{
				Path:    op.NewPath,
				Message: "Conflict: filename already exists from another rename in this batch",
			})
		} else {
			existingNames[op.NewPath] = op.OldPath
		}
	}

	// Check if source and destination are the same
	for _, op := range operations {
		absOld, _ := filepath.Abs(op.OldPath)
		absNew, _ := filepath.Abs(op.NewPath)
		if absOld == absNew {
			result.Errors = append(result.Errors, RenameError{
				Path:    op.OldPath,
				Message: "Source and destination are the same",
			})
		}
	}

	// If any errors, stop
	if len(result.Errors) > 0 {
		return result
	}

	// Execute renames
	for _, op := range operations {
		err := os.Rename(op.OldPath, op.NewPath)
		if err != nil {
			result.Errors = append(result.Errors, RenameError{
				Path:    op.OldPath,
				Message: err.Error(),
			})
			break // halt on first error
		}
		result.SuccessCount++
	}

	return result
}

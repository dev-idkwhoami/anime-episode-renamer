package backend

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return "Hello " + name + ", It's show time!"
}

// FileBrowser opens a native folder browser dialog and returns the selected path
func (a *App) FileBrowser() (string, error) {
	result, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Folder",
	})
	if err != nil {
		return "", err
	}
	if result == "" {
		return "", nil // cancelled
	}
	return result, nil
}

// ScanFolder returns all filenames in the given folder
func (a *App) ScanFolder(folderPath string) ([]string, error) {
	return ScanFolder(folderPath)
}

// ParseFilenames parses all filenames and returns format information
func (a *App) ParseFilenames(filenames []string) ParseResult {
	return ParseFilenames(filenames)
}

// BuildPreview builds a preview of the new filename
func (a *App) BuildPreview(format Format, values map[int]string) PreviewResult {
	return BuildPreview(format, values)
}

// ExecuteRename executes all rename operations
func (a *App) ExecuteRename(operations []RenameOp) RenameResult {
	return ExecuteRename(operations)
}

// GenerateInitialSegments splits first filename into selectable segments
func (a *App) GenerateInitialSegments(filename string) []Segment {
	return GenerateInitialSegments(filename)
}

// GenerateRegexFromSegments creates a regex pattern from user-selected segments
func (a *App) GenerateRegexFromSegments(segments []Segment) string {
	return GenerateRegexFromSegments(segments)
}

// ParseFilenamesWithRegex applies regex to all filenames and returns matched groups
func (a *App) ParseFilenamesWithRegex(pattern string, filenames []string) (map[string]string, []string) {
	matched, unmatched := ParseFilenamesWithRegex(pattern, filenames)
	if len(matched) > 0 {
		return matched[0], unmatched
	}
	return make(map[string]string), filenames
}

// GenerateFormatFromSegments creates a Format from user-selected segments
func (a *App) GenerateFormatFromSegments(segments []Segment) Format {
	return GenerateFormatFromSegments(segments)
}

// GenerateAutoIntValue generates an auto-integer value
func (a *App) GenerateAutoIntValue(start, padding, index int) string {
	num := start + index
	return fmt.Sprintf("%0*d", padding, num)
}

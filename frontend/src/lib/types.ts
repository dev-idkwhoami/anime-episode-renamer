// InteractivePartType defines the type of interactive input
export type InteractivePartType = 'user' | 'auto-int' | 'auto-date' | 'variable'

// AutoIntegerConfig holds configuration for auto-integer parts
export interface AutoIntegerConfig {
	start: number
	padding: number
}

// FormatPart represents a single part of a filename format
export interface FormatPart {
	type: 'static' | 'delimiter' | 'interactive'
	value: string
	inputType?: InteractivePartType
	autoConfig?: AutoIntegerConfig
	isLocked?: boolean
}

// Format represents a complete filename format pattern
export interface Format {
	parts: FormatPart[]
}

// Segment represents a selectable segment in the filename
export interface Segment {
	index: number
	end: number
	value: string
	segType: 'static' | 'variable'
	isLocked: boolean
}

// ParseResult contains the result of parsing filenames
export interface ParseResult {
	delimiter: string
	format: Format
	formatCounts: Record<number, number>
	allFormats: Format[]
	filenames: string[]
}

// InteractivePart describes an interactive (user input) part
export interface InteractivePart {
	index: number
	label: string
	type: InteractivePartType
	config?: AutoIntegerConfig
}

// RenameOp describes a single rename operation
export interface RenameOp {
	oldPath: string
	newPath: string
}

// RenameError describes an error for a specific rename operation
export interface RenameError {
	path: string
	message: string
}

// RenameResult contains the result of executing rename operations
export interface RenameResult {
	successCount: number
	errors: RenameError[]
	totalCount: number
}

// PreviewResult contains a preview of the new filename
export interface PreviewResult {
	newName: string
	hasEmptyInteractive: boolean
}

// GenerateRegexResult contains the result of regex generation
export interface GenerateRegexResult {
	pattern: string
	format: Format
	matchCount: number
}

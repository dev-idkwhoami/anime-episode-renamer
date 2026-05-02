# Anime Episode Renamer

A desktop application for batch renaming anime episode files using a 6-step wizard workflow.

## Tech Stack

- **Wails** - Desktop app framework (Go + WebView2)
- **Svelte 5** - Frontend with runes (`$state`, `$derived`, `$effect`)
- **Tailwind CSS v4** - Styling
- **shadcn-svelte** - UI components

## Getting Started

### Prerequisites

- [Go](https://go.dev/) ≥ 1.21
- [Wails](https://wails.io/) CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- [bun](https://bun.sh/) runtime

### Setup

```bash
cd frontend && bun install && cd ..
```

### Development

```bash
wails dev
```

### Build

```bash
wails build
```

Output lands in `build/bin/`.

## Workflow

1. **Folder Selection** - Select folder containing anime files
2. **Format Definition** - Click segments to mark variables
3. **Format Editor** - Reorder, add static text or interactive parts
4. **Per-File Input** - Enter values for user-input parts
5. **Overview** - Confirm all rename operations
6. **Execute** - Rename files on disk

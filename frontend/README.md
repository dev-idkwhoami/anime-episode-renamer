# Frontend

Wails + Svelte 5 + Tailwind CSS 4 + shadcn-svelte template.

## Setup

```bash
npm install
```

## Development

```bash
npm run dev
```

## Build

```bash
npm run build
```

## Preview

```bash
npm run preview
```

## Linting

```bash
npm run lint        # lint all files
npm run lint:fix    # fix auto-fixable issues
```

## shadcn-svelte

Add components:

```bash
npx shadcn-svelte@latest add <component>
```

Example:

```bash
npx shadcn-svelte@latest add button
```

## Notes

- Uses Svelte 5 runes (`$state`, `$derived`, `$effect`, `$props`)
- Tailwind CSS v4 (import via `@import "tailwindcss"`)
- `$lib` alias configured → `src/lib`
- shadcn components live in `src/lib/components/ui`

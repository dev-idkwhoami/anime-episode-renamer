<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import type { Format, RenameOp, InteractivePart, Segment } from '$lib/types.ts'

	interface Props {
		folderPath: string
		filenames: string[]
		format: Format
		fileValues: Record<string, Record<number, string>>
		pattern: string
		segments: Segment[]
		onNext: (operations: RenameOp[]) => void
		onBack: () => void
	}

	let { folderPath, filenames, format, fileValues, pattern, segments, onNext, onBack }: Props = $props()

	let interactiveParts = $derived(
		format.parts
			.map((p, idx) => p.type === 'interactive' ? {
				index: idx,
				label: p.value,
				type: p.inputType || 'user',
				config: p.autoConfig
			} : null)
			.filter((p): p is InteractivePart => p !== null)
	)

	function escapeRegex(str: string): string {
		return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
	}

	function generatePatternFromSegments(): string {
		let p = '^'
		for (const seg of segments) {
			if (seg.isLocked) {
				p += escapeRegex(seg.value)
			} else if (seg.segType === 'variable') {
				p += '(.+?)'
			} else {
				p += escapeRegex(seg.value)
			}
		}
		p += '$'
		return p
	}

	function extractVariableValues(filename: string): Record<string, string> {
		const values: Record<string, string> = {}

		// Get ordered list of variable segment values
		const variableSegmentValues: string[] = []
		for (const seg of segments) {
			if (seg.segType === 'variable' && !seg.isLocked) {
				variableSegmentValues.push(seg.value)
			}
		}

		// Build regex to extract variable values from filename
		const regexPattern = generatePatternFromSegments()
		try {
			const re = new RegExp(regexPattern)
			const match = re.exec(filename)
			if (match && match.length > 1) {
				// match[1..n] correspond to variable segments in order
				for (let i = 0; i < variableSegmentValues.length; i++) {
					// Key is v0, v1, v2, etc. based on position of variable segment
					values[`v${i}`] = match[i + 1] || ''
				}
			}
		} catch (e) {
			console.error('Regex error:', e)
		}

		return values
	}

	function generateAutoValue(ip: InteractivePart, fileIndex: number): string {
		if (ip.type !== 'auto-int' || !ip.config) return ''
		const num = ip.config.start + fileIndex
		return String(num).padStart(ip.config.padding, '0')
	}

	function buildNewNameForFile(originalFilename: string, fileIndex: number): string {
		// Extract variable values from original filename
		const varValues = extractVariableValues(originalFilename)
		const userValues = fileValues[originalFilename] || {}

		// Build map of interactive part index -> variable key (v0, v1, v2...)
		let varKeyIndex = 0
		const varKeyMap: Record<number, string> = {}
		for (let i = 0; i < format.parts.length; i++) {
			if (format.parts[i].type === 'interactive') {
				const ip = interactiveParts.find(ip => ip.index === i)
				if (ip && ip.type === 'variable') {
					varKeyMap[i] = `v${varKeyIndex++}`
				}
			}
		}

		return format.parts.map((p, idx) => {
			if (p.type !== 'interactive') return p.value

			const ip = interactiveParts.find(ip => ip.index === idx)
			if (!ip) return ''

			if (ip.type === 'variable') {
				const key = varKeyMap[idx]
				return key ? varValues[key] || '' : ''
			} else if (ip.type === 'auto-int') {
				return generateAutoValue(ip, fileIndex)
			} else if (ip.type === 'user') {
				return userValues[idx] || ''
			}
			return ''
		}).join('')
	}

	function handleConfirm() {
		const ops = filenames.map((fn, idx) => ({
			oldPath: `${folderPath}/${fn}`,
			newPath: `${folderPath}/${buildNewNameForFile(fn, idx)}`
		}))
		onNext(ops)
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Confirm Rename</h2>
		<p class="text-sm text-slate-400">Review all filename changes before proceeding</p>
	</div>

	<div class="space-y-3 max-h-64 overflow-y-auto">
		{#each filenames as fn, idx}
			{@const newName = buildNewNameForFile(fn, idx)}
			<div class="flex items-center gap-4 p-3 rounded-lg bg-slate-800/50">
				<div class="flex-1 min-w-0">
					<p class="text-xs text-slate-400 truncate">From: {fn}</p>
					<p class="text-sm font-mono truncate">To: {newName}</p>
				</div>
				{#if fn !== newName}
					<span class="text-xs text-green-400">Rename</span>
				{:else}
					<span class="text-xs text-slate-500">Same</span>
				{/if}
			</div>
		{/each}
	</div>

	<div class="flex justify-between">
		<Button variant="ghost" onclick={onBack}>Back</Button>
		<Button onclick={handleConfirm}>Confirm Rename</Button>
	</div>
</div>

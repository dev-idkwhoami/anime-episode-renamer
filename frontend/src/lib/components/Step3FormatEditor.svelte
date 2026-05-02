<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import { Input } from '$lib/components/ui/input/index.js'
	import type { Format, FormatPart, InteractivePart, InteractivePartType, AutoIntegerConfig } from '$lib/types.ts'

	interface Props {
		format: Format
		filenames: string[]
		onNext: (format: Format, interactiveParts: InteractivePart[]) => void
		onBack: () => void
	}

	let { format, filenames, onNext, onBack }: Props = $props()

	let parts = $state<FormatPart[]>([])
	let staticText = $state('')
	let interactiveLabel = $state('')
	let interactiveType = $state<InteractivePartType>('user')
	let autoConfig = $state<AutoIntegerConfig>({ start: 1, padding: 2 })
	let error = $state('')
	let showAddDialog = $state(false)

	$effect(() => {
		parts = format.parts.map(p => ({ ...p, isLocked: p.isLocked ?? false }))
	})

	function movePart(idx: number, direction: -1 | 1) {
		const newIdx = idx + direction
		if (newIdx < 0 || newIdx >= parts.length) return
		const newParts = [...parts]
		const [item] = newParts.splice(idx, 1)
		newParts.splice(newIdx, 0, item)
		parts = newParts
	}

	function removePart(idx: number) {
		// Locked parts (like extension) cannot be removed
		if (parts[idx].isLocked) return
		// Can only remove non-variable parts (ones added in this step)
		if (parts[idx].inputType === 'variable') return
		parts = parts.filter((_, i) => i !== idx)
	}

	function addStatic() {
		if (!staticText.trim()) return
		if (!isValidFilenamePart(staticText.trim())) {
			error = 'Invalid: contains illegal characters or is a reserved name'
			return
		}
		parts = [...parts, { type: 'static', value: staticText.trim() }]
		staticText = ''
		error = ''
	}

	function addInteractive() {
		const label = interactiveLabel.trim() || 'Value'
		if (!isValidFilenamePart(label)) {
			error = 'Invalid: contains illegal characters or is a reserved name'
			return
		}
		const newPart: FormatPart = {
			type: 'interactive',
			value: label,
			inputType: interactiveType,
			autoConfig: interactiveType === 'auto-int' ? { ...autoConfig } : undefined
		}

		parts = [...parts, newPart]
		closeDialog()
	}

	function openAddInteractive() {
		interactiveLabel = ''
		interactiveType = 'user'
		autoConfig = { start: 1, padding: 2 }
		showAddDialog = true
	}

	function closeDialog() {
		showAddDialog = false
		staticText = ''
		interactiveLabel = ''
	}

	// Windows invalid filename characters: < > : " / \ | ? *
	const INVALID_FILENAME_CHARS = /[<>:"/\\|?*]/g
	const RESERVED_NAMES = /^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)/i

	function isValidFilenamePart(str: string): boolean {
		if (!str || str.trim() === '') return false
		if (INVALID_FILENAME_CHARS.test(str)) return false
		if (RESERVED_NAMES.test(str)) return false
		return true
	}

	function buildPreview(): string {
		return parts.map(p => p.value).join('')
	}

	function handleNext() {
		// Collect interactive parts for Step 4
		const interactiveList: InteractivePart[] = parts
			.map((p, idx) => p.type === 'interactive' ? {
				index: idx,
				label: p.value,
				type: p.inputType || 'user',
				config: p.autoConfig
			} : null)
			.filter((p): p is InteractivePart => p !== null)

		onNext({ parts }, interactiveList)
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Sort & Edit Format</h2>
		<p class="text-sm text-slate-400">Reorder parts and add new interactive elements</p>
	</div>

	<div class="space-y-2">
		<label class="text-sm font-medium">Current Parts ({parts.length})</label>
		<div class="space-y-2 max-h-48 overflow-y-auto">
			{#each parts as part, idx}
				<div class="flex items-center gap-2 p-2 rounded-lg bg-slate-800/50">
					<span class="text-xs text-slate-400 w-6">{idx}</span>
					<span class="px-2 py-0.5 rounded text-xs {
						part.inputType === 'variable'
							? 'bg-green-900 text-green-300'
							: part.inputType === 'auto-int'
								? 'bg-purple-900 text-purple-300'
								: part.inputType === 'user'
									? 'bg-blue-900 text-blue-300'
									: 'bg-slate-700 text-slate-300'
					}">
						{part.inputType || part.type}
					</span>
					<span class="flex-1 text-sm font-mono truncate">{part.value}</span>
					{#if part.isLocked || part.inputType === 'variable'}
						<span class="text-xs text-slate-500">🔒</span>
					{/if}
					<div class="flex gap-1">
						<Button variant="ghost" size="sm" onclick={() => movePart(idx, -1)} disabled={idx === 0 || part.isLocked}>↑</Button>
						<Button variant="ghost" size="sm" onclick={() => movePart(idx, 1)} disabled={idx === parts.length - 1 || part.isLocked}>↓</Button>
						{#if !part.isLocked && part.inputType !== 'variable'}
							<Button variant="ghost" size="sm" onclick={() => removePart(idx)} class="text-red-400">×</Button>
						{/if}
					</div>
				</div>
			{/each}
			{#if parts.length === 0}
				<p class="text-sm text-slate-500">No parts yet. Add some below.</p>
			{/if}
		</div>
	</div>

	<div class="grid grid-cols-2 gap-4">
		<div class="space-y-2">
			<label class="text-sm font-medium">Add Static Text</label>
			<div class="flex gap-2">
				<Input type="text" bind:value={staticText} placeholder="Static text..." class="flex-1" />
				<Button variant="outline" onclick={addStatic}>Add</Button>
			</div>
		</div>

		<div class="space-y-2">
			<label class="text-sm font-medium">Add Interactive Part</label>
			<div class="flex gap-2">
				<Button variant="outline" onclick={openAddInteractive} class="flex-1">+ Interactive</Button>
			</div>
		</div>
	</div>

	{#if showAddDialog}
		<div class="p-4 rounded-lg bg-slate-800/70 border border-slate-600 space-y-4">
			<h3 class="text-sm font-semibold">Add Interactive Part</h3>

			<div class="space-y-2">
				<label class="text-sm font-medium">Type</label>
				<div class="flex gap-2">
					<Button
						variant={interactiveType === 'user' ? 'default' : 'outline'}
						size="sm"
						onclick={() => interactiveType = 'user'}
					>User Input</Button>
					<Button
						variant={interactiveType === 'auto-int' ? 'default' : 'outline'}
						size="sm"
						onclick={() => interactiveType = 'auto-int'}
					>Auto Integer</Button>
				</div>
			</div>

			{#if interactiveType === 'user'}
				<div class="space-y-2">
					<label class="text-sm font-medium">Label</label>
					<Input type="text" bind:value={interactiveLabel} placeholder="Episode Name" class="flex-1" />
				</div>
			{:else if interactiveType === 'auto-int'}
				<div class="grid grid-cols-2 gap-3">
					<div class="space-y-1">
						<label class="text-xs text-slate-400">Start</label>
						<Input type="number" bind:value={autoConfig.start} class="w-full" />
					</div>
					<div class="space-y-1">
						<label class="text-xs text-slate-400">Padding</label>
						<select bind:value={autoConfig.padding} class="w-full h-8 rounded-md bg-slate-800 border border-slate-600 text-xs px-2">
							<option value={1}>1 (1)</option>
							<option value={2}>2 (01)</option>
							<option value={3}>3 (001)</option>
							<option value={4}>4 (0001)</option>
						</select>
					</div>
				</div>
				<p class="text-xs text-slate-500">Auto-integer will generate: 01, 02, 03...</p>
			{/if}

			<div class="flex gap-2 justify-end">
				<Button variant="ghost" size="sm" onclick={closeDialog}>Cancel</Button>
				<Button size="sm" onclick={addInteractive}>Add</Button>
			</div>
		</div>
	{/if}

	<div class="space-y-2">
		<label class="text-sm font-medium">Preview</label>
		<p class="text-sm font-mono p-3 rounded-lg bg-slate-800/50 truncate">{buildPreview()}</p>
	</div>

	<div class="space-y-2">
		<label class="text-sm font-medium">Example ({filenames[0] || 'No file'})</label>
		<p class="text-xs text-slate-400 truncate">Original: {filenames[0] || 'N/A'}</p>
	</div>

	{#if error}
		<p class="text-sm text-red-400">{error}</p>
	{/if}

	<div class="flex justify-between">
		<Button variant="ghost" onclick={onBack}>Back</Button>
		<Button onclick={handleNext}>Next</Button>
	</div>
</div>

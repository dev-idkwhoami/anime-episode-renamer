<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import { Input } from '$lib/components/ui/input/index.js'
	import type { Format, InteractivePart } from '$lib/types.ts'

	interface Props {
		filenames: string[]
		format: Format
		interactiveParts: InteractivePart[]
		fileValues: Record<string, Record<number, string>>
		onNext: (fileValues: Record<string, Record<number, string>>) => void
		onBack: () => void
	}

	let { filenames, format, interactiveParts, fileValues, onNext, onBack }: Props = $props()

	let currentIndex = $state(0)
	let localValues = $state<Record<number, string>>({})
	let validationError = $state('')

	// Only show user-input parts (skip variable and auto-int)
	let userParts = $derived(interactiveParts.filter(ip => ip.type === 'user'))

	// Windows invalid filename characters: < > : " / \ | ? *
	const INVALID_FILENAME_CHARS = /[<>:"/\\|?*]/g

	function isValidFilename(str: string): boolean {
		if (INVALID_FILENAME_CHARS.test(str)) return false
		return true
	}

	$effect(() => {
		const saved = fileValues[filenames[currentIndex]]
		if (saved) {
			localValues = { ...saved }
		} else {
			localValues = {}
		}
	})

	let currentFilename = $derived(filenames[currentIndex])

	let preview = $derived(
		format.parts.map((p, idx) => {
			if (p.type === 'interactive') {
				const ip = interactiveParts.find(ip => ip.index === idx)
				if (ip && ip.type === 'user') {
					const val = localValues[idx]
					return val || `[${p.value}]`
				} else if (ip && (ip.type === 'auto-int' || ip.type === 'variable')) {
					return `[${p.value}]`
				}
				return localValues[idx] || ''
			}
			return p.value
		}).join('')
	)

	function handleSaveAndNext() {
		// Validate user inputs don't contain invalid filename chars
		for (const ip of userParts) {
			const val = localValues[ip.index] || ''
			if (!isValidFilename(val)) {
				validationError = `Invalid characters in "${ip.label}"`
				return
			}
		}

		fileValues[currentFilename] = { ...localValues }
		validationError = ''

		if (currentIndex < filenames.length - 1) {
			currentIndex++
		} else {
			onNext(fileValues)
		}
	}

	function handleSaveAndBack() {
		fileValues[currentFilename] = { ...localValues }

		if (currentIndex > 0) {
			currentIndex--
		} else {
			onBack()
		}
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Enter Values</h2>
		<p class="text-sm text-slate-400">File {currentIndex + 1} of {filenames.length}</p>
		{#if userParts.length === 0}
			<p class="text-xs text-slate-500 mt-1">No manual input needed. Variables and auto values will be filled automatically.</p>
		{/if}
	</div>

	<div class="space-y-4">
		<div class="space-y-2">
			<p class="text-sm font-medium">Original Name</p>
			<p class="text-sm font-mono p-3 rounded-lg bg-slate-800/50 truncate">{currentFilename}</p>
		</div>

		<div class="space-y-2">
			<p class="text-sm font-medium">New Name Preview</p>
			<p class="text-sm font-mono p-3 rounded-lg bg-slate-700/50 truncate">{preview}</p>
		</div>

		{#if userParts.length > 0}
			<div class="space-y-4">
				{#each userParts as ip}
					<div class="space-y-1">
						<label class="text-sm font-medium" for="input-{ip.index}">{ip.label}</label>
						<Input
							type="text"
							id="input-{ip.index}"
							bind:value={localValues[ip.index]}
							placeholder="Enter {ip.label}..."
						/>
					</div>
				{/each}
			</div>
		{/if}
		{#if validationError}
			<p class="text-sm text-red-400">{validationError}</p>
		{/if}
	</div>

	<div class="flex justify-between">
		<Button variant="ghost" onclick={handleSaveAndBack}>Back</Button>
		<Button onclick={handleSaveAndNext}>
			{currentIndex < filenames.length - 1 ? 'Next' : 'Finish'}
		</Button>
	</div>
</div>

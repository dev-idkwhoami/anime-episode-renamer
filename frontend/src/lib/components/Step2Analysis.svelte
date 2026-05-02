<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import { Input } from '$lib/components/ui/input/index.js'
	import type { Format } from '$lib/types.ts'
	import { ParseFilenames } from '/wailsjs/go/backend/App.js'

	interface Props {
		filenames: string[]
		onNext: (delimiter: string, allFormats: Format[], selectedIndex: number) => void
		onBack: () => void
	}

	let { filenames, onNext, onBack }: Props = $props()

	let delimiter = $state('')
	let allFormats = $state<Format[]>([])
	let formatCounts = $state<Record<number, number>>({})
	let selectedIndex = $state(0)
	let error = $state('')
	let loading = $state(true)

	$effect(() => {
		loadParseResult()
	})

	async function loadParseResult() {
		try {
			const result = await ParseFilenames(filenames)
			delimiter = result.delimiter
			allFormats = result.allFormats
			formatCounts = result.formatCounts
			selectedIndex = result.formatCounts && Object.keys(result.formatCounts).length > 0
				? parseInt(Object.keys(result.formatCounts)[0])
				: 0
			loading = false
		} catch (e) {
			error = 'Failed to parse filenames'
			loading = false
		}
	}

	function formatParts(format: Format): string {
		return format.parts.map(p => p.value).join('')
	}

	async function handleDelimiterChange() {
		if (!delimiter) return
		try {
			const result = await ParseFilenames(filenames)
			allFormats = result.allFormats
			formatCounts = result.formatCounts
		} catch (e) {
			error = 'Failed to re-parse with new delimiter'
		}
	}

	function handleNext() {
		if (allFormats.length === 0) {
			error = 'No formats detected'
			return
		}
		onNext(delimiter, allFormats, selectedIndex)
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Analyze Filenames</h2>
		<p class="text-sm text-slate-400">Review the detected filename format</p>
	</div>

	{#if loading}
		<p class="text-slate-400">Analyzing filenames...</p>
	{:else}
		<div class="space-y-4">
			<div class="space-y-2">
				<label class="text-sm font-medium">Delimiter</label>
				<div class="flex gap-3">
					<Input
						type="text"
						bind:value={delimiter}
						placeholder="Delimiter"
						class="w-24"
						maxlength="1"
					/>
					<Button variant="outline" onclick={handleDelimiterChange}>Re-parse</Button>
				</div>
			</div>

			<div class="space-y-2">
				<label class="text-sm font-medium">Detected Formats ({allFormats.length})</label>
				{#if allFormats.length === 0}
					<p class="text-slate-400">No format detected. Try changing the delimiter.</p>
				{:else}
					<div class="space-y-2 max-h-48 overflow-y-auto">
						{#each allFormats as format, idx}
							<label class="flex items-center gap-3 p-3 rounded-lg bg-slate-800/50 cursor-pointer hover:bg-slate-700/50">
								<input
									type="radio"
									name="format"
									checked={selectedIndex === idx}
									onchange={() => selectedIndex = idx}
							/>
								<div class="flex-1">
									<span class="text-xs text-slate-400">Used by {formatCounts[idx] || 0} files</span>
									<p class="text-sm font-mono truncate">{formatParts(format)}</p>
								</div>
							</label>
						{/each}
					</div>
				{/if}
			</div>

			<div class="space-y-2">
				<label class="text-sm font-medium">Sample Files ({filenames.length} total)</label>
				<div class="max-h-32 overflow-y-auto space-y-1">
					{#each filenames.slice(0, 5) as filename}
						<p class="text-xs font-mono text-slate-400 truncate">{filename}</p>
					{/each}
					{#if filenames.length > 5}
						<p class="text-xs text-slate-500">... and {filenames.length - 5} more</p>
					{/if}
				</div>
			</div>
		</div>
	{/if}

	{#if error}
		<p class="text-sm text-red-400">{error}</p>
	{/if}

	<div class="flex justify-between">
		<Button variant="ghost" onclick={onBack}>Back</Button>
		<Button onclick={handleNext} disabled={loading || allFormats.length === 0}>Next</Button>
	</div>
</div>

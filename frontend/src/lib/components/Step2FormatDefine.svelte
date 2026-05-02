<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import type { Segment } from '$lib/types.ts'

	interface Props {
		filename: string
		onNext: (segments: Segment[], pattern: string, matchCount: number) => void
		onBack: () => void
	}

	let { filename, onNext, onBack }: Props = $props()

	let segments = $state<Segment[]>([])
	let loading = $state(true)

	$effect(() => {
		initializeSegments()
	})

	function initializeSegments() {
		loading = true
		// Split by common delimiters
		const parts = filename.split(/([\s\-_\[\]\(\)])/).filter(s => s)

		let idx = 0
		let segmentsList: Segment[] = []

		for (const part of parts) {
			const start = filename.indexOf(part, idx)
			const end = start + part.length

			// Check if it's a file extension (locked)
			const isLocked = part.startsWith('.') && end === filename.length

			segmentsList.push({
				index: start,
				end: end,
				value: part,
				segType: 'static',
				isLocked: isLocked
			})
			idx = end
		}

		// Mark extension as locked
		for (let i = 0; i < segmentsList.length; i++) {
			if (segmentsList[i].value.startsWith('.') && segmentsList[i].end === filename.length) {
				segmentsList[i].isLocked = true
				segmentsList[i].segType = 'static'
			}
		}

		segments = segmentsList
		loading = false
	}

	function toggleSegment(index: number) {
		if (segments[index].isLocked) return
		segments[index].segType = segments[index].segType === 'static' ? 'variable' : 'static'
		segments = [...segments]
	}

	function escapeRegex(str: string): string {
		return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
	}

	function generatePattern(): string {
		let pattern = '^'
		for (const seg of segments) {
			if (seg.isLocked) {
				pattern += escapeRegex(seg.value)
			} else if (seg.segType === 'variable') {
				pattern += '(.+?)'
			} else {
				pattern += escapeRegex(seg.value)
			}
		}
		pattern += '$'
		return pattern
	}

	function handleDone() {
		const pattern = generatePattern()
		const matchCount = segments.filter(s => s.segType === 'variable').length
		onNext(segments, pattern, matchCount)
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Define Format</h2>
		<p class="text-sm text-slate-400">Click segments to mark which parts to keep as variables</p>
	</div>

	{#if loading}
		<p class="text-slate-400">Loading...</p>
	{:else}
		<div class="space-y-2">
			<p class="text-sm font-medium">Filename:</p>
			<div class="flex flex-wrap gap-2 p-4 rounded-lg bg-slate-800/50 min-h-[80px]">
				{#each segments as seg, idx}
					<button
						type="button"
						class="
							px-3 py-1 rounded-md text-sm font-mono transition-all
							{seg.isLocked
								? 'bg-slate-700 text-slate-500 cursor-not-allowed opacity-60'
								: seg.segType === 'variable'
									? 'bg-green-600 text-white hover:bg-green-500'
									: 'bg-slate-700 text-slate-200 hover:bg-slate-600'}
						"
						onclick={() => toggleSegment(idx)}
						disabled={seg.isLocked}
						title={seg.isLocked ? 'File extension (locked)' : `Click to mark as ${seg.segType === 'static' ? 'variable' : 'static'}`}
					>
						{#if seg.isLocked}
							<span class="inline-flex items-center gap-1">
								🔒 {seg.value}
							</span>
						{:else}
							{seg.value}
						{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="space-y-2">
			<p class="text-sm font-medium">Format Preview:</p>
			<div class="p-3 rounded-lg bg-slate-800/50 font-mono">
				{#each segments as seg}
					{#if seg.segType === 'variable'}
						<span class="text-green-400">[{seg.value}]</span>
					{:else}
						<span class="text-slate-300">{seg.value}</span>
					{/if}
				{/each}
			</div>
		</div>

		<div class="space-y-2">
			<p class="text-sm font-medium">Legend:</p>
			<div class="flex gap-4 text-xs">
				<span class="flex items-center gap-1">
					<span class="w-4 h-4 rounded bg-slate-700"></span>
					Static (removed in new name)
				</span>
				<span class="flex items-center gap-1">
					<span class="w-4 h-4 rounded bg-green-600"></span>
					Variable (kept, auto-filled)
				</span>
				<span class="flex items-center gap-1">
					<span class="w-4 h-4 rounded bg-slate-700 opacity-60"></span>
					Locked (cannot change)
				</span>
			</div>
		</div>
	{/if}

	<div class="flex justify-between">
		<Button variant="ghost" onclick={onBack}>Back</Button>
		<Button onclick={handleDone} disabled={loading}>Done</Button>
	</div>
</div>

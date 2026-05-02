<script lang="ts">
	import type { Format, RenameOp, InteractivePart, Segment } from '$lib/types.ts'
	import Step1FolderSelect from '$lib/components/Step1FolderSelect.svelte'
	import Step2FormatDefine from '$lib/components/Step2FormatDefine.svelte'
	import Step3FormatEditor from '$lib/components/Step3FormatEditor.svelte'
	import Step4InteractiveInput from '$lib/components/Step4InteractiveInput.svelte'
	import Step5Overview from '$lib/components/Step5Overview.svelte'
	import Step6Result from '$lib/components/Step6Result.svelte'

	let step = $state(1)
	let folderPath = $state('')
	let filenames = $state<string[]>([])
	let segments = $state<Segment[]>([])
	let pattern = $state('')
	let format = $state<Format>({ parts: [] })
	let interactiveParts = $state<InteractivePart[]>([])
	let fileValues = $state<Record<string, Record<number, string>>>({})
	let operations = $state<RenameOp[]>([])

	function reset() {
		step = 1
		folderPath = ''
		filenames = []
		segments = []
		pattern = ''
		format = { parts: [] }
		interactiveParts = []
		fileValues = {}
		operations = []
	}

	function handleStep1Next(path: string, files: string[]) {
		folderPath = path
		filenames = files
		step = 2
	}

	function handleStep2Next(segs: Segment[], pat: string, matchCount: number) {
		segments = segs
		pattern = pat
		// Create format from segments - locked segments (like extension) included as static
		format = {
			parts: segs.map((s) => ({
				type: s.segType === 'variable' ? 'interactive' : 'static',
				value: s.value,
				inputType: s.segType === 'variable' ? 'variable' : undefined,
				autoConfig: undefined,
				isLocked: s.isLocked
			}))
		}
		step = 3
	}

	function handleStep3Next(fmt: Format, interactive: InteractivePart[]) {
		format = fmt
		interactiveParts = interactive
		step = 4
	}

	function handleStep4Next(values: Record<string, Record<number, string>>) {
		fileValues = values
		step = 5
	}

	function handleStep5Next(ops: RenameOp[]) {
		operations = ops
		step = 6
	}

	function handleStep6Reset() {
		reset()
	}
</script>

<div class="dark min-h-screen bg-gradient-to-br from-slate-900 to-slate-800 text-white p-8">
	<div class="max-w-4xl mx-auto space-y-8">
		<header class="text-center space-y-2">
			<h1 class="text-4xl font-bold tracking-tight">Anime Renamer</h1>
			<div class="flex items-center justify-center gap-2 text-sm text-slate-400">
				<span class="flex items-center gap-1">
					{#each [1,2,3,4,5,6] as s}
						<span class="w-6 h-6 rounded-full flex items-center justify-center text-xs {s === step ? 'bg-blue-600 text-white' : s < step ? 'bg-green-600 text-white' : 'bg-slate-700 text-slate-400'}">
							{s}
						</span>
						{#if s < 6}
							<span class="w-4 h-0.5 {s < step ? 'bg-green-600' : 'bg-slate-700'}"></span>
						{/if}
					{/each}
				</span>
			</div>
		</header>

		<div class="bg-slate-800/50 backdrop-blur rounded-xl p-6">
			{#if step === 1}
				<Step1FolderSelect
					bind:folderPath
					onNext={handleStep1Next}
				/>
			{:else if step === 2}
				<Step2FormatDefine
					filename={filenames[0] || ''}
					onNext={handleStep2Next}
					onBack={() => step = 1}
				/>
			{:else if step === 3}
				<Step3FormatEditor
					{format}
					{filenames}
					onNext={handleStep3Next}
					onBack={() => step = 2}
				/>
			{:else if step === 4}
				<Step4InteractiveInput
					{filenames}
					{format}
					{interactiveParts}
					{fileValues}
					onNext={handleStep4Next}
					onBack={() => step = 3}
				/>
			{:else if step === 5}
				<Step5Overview
					{folderPath}
					{filenames}
					{format}
					{fileValues}
					{pattern}
					{segments}
					onNext={handleStep5Next}
					onBack={() => step = 4}
				/>
			{:else if step === 6}
				<Step6Result
					{operations}
					onReset={handleStep6Reset}
				/>
			{/if}
		</div>
	</div>
</div>

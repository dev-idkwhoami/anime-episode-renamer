<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import { Input } from '$lib/components/ui/input/index.js'
	import { FileBrowser } from '/wailsjs/go/backend/App.js'
	import { ScanFolder } from '/wailsjs/go/backend/App.js'

	interface Props {
		folderPath: string
		onNext: (path: string, filenames: string[]) => void
	}

	let { folderPath = $bindable(''), onNext }: Props = $props()

	let error = $state('')
	let scanning = $state(false)

	async function browse() {
		try {
			const result = await FileBrowser()
			if (result) {
				folderPath = result
				error = ''
			}
		} catch (e) {
			console.error('FileBrowser error:', e)
		}
	}

	async function handleNext() {
		if (!folderPath.trim()) {
			error = 'Please select a folder'
			return
		}

		scanning = true
		error = ''

		try {
			const filenames = await ScanFolder(folderPath.trim())
			if (filenames.length === 0) {
				error = 'No files found in this folder'
				scanning = false
				return
			}
			onNext(folderPath.trim(), filenames)
		} catch (e) {
			error = 'Failed to scan folder: ' + String(e)
			scanning = false
		}
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Select Folder</h2>
		<p class="text-sm text-slate-400">Choose a folder containing the files you want to rename</p>
	</div>

	<div class="flex gap-3">
		<Input
			type="text"
			bind:value={folderPath}
			placeholder="Paste folder path here..."
			class="flex-1"
			onkeydown={(e) => e.key === 'Enter' && handleNext()}
	/>
		<Button variant="outline" onclick={browse}>Browse</Button>
	</div>

	{#if error}
		<p class="text-sm text-red-400">{error}</p>
	{/if}

	<div class="flex justify-end">
		<Button onclick={handleNext} disabled={scanning}>
			{scanning ? 'Scanning...' : 'Next'}
		</Button>
	</div>
</div>

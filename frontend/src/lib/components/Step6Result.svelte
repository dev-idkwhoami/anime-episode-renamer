<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js'
	import { Input } from '$lib/components/ui/input/index.js'
	import type { RenameOp, RenameResult as RenameResultType } from '$lib/types.ts'
	import { ExecuteRename } from '/wailsjs/go/backend/App.js'

	interface Props {
		operations: RenameOp[]
		onReset: () => void
	}

	let { operations, onReset }: Props = $props()

	let loading = $state(true)
	let result = $state<RenameResultType | null>(null)
	let failedOps = $state<RenameOp[]>([])
	let retryOps = $state<Record<string, string>>({})
	let retryResults = $state<{path: string, success: boolean, message: string}[]>([])

	$effect(() => {
		executeRenameOps()
	})

	async function executeRenameOps() {
		try {
			result = await ExecuteRename(operations)
			// Collect failed operations
			if (result && result.errors.length > 0) {
				const errorPaths = new Set(result.errors.map(e => e.path))
				failedOps = operations.filter(op => errorPaths.has(op.oldPath))
				// Initialize retry values with proposed new path
				for (const op of failedOps) {
					retryOps[op.oldPath] = op.newPath
				}
			}
		} catch (e) {
			result = {
				successCount: 0,
				totalCount: operations.length,
				errors: [{ path: '', message: String(e) }]
			}
		}
		loading = false
	}

	async function retryFailedOps() {
		retryResults = []
		const opsToRetry: RenameOp[] = failedOps.map(op => ({
			oldPath: op.oldPath,
			newPath: retryOps[op.oldPath] || op.newPath
		}))

		for (const op of opsToRetry) {
			try {
				const res = await ExecuteRename([op])
				if (res.errors.length > 0) {
					retryResults.push({ path: op.oldPath, success: false, message: res.errors[0].message })
				} else {
					retryResults.push({ path: op.oldPath, success: true, message: 'Renamed successfully' })
					result!.successCount++
				}
			} catch (e) {
				retryResults.push({ path: op.oldPath, success: false, message: String(e) })
			}
		}
		// Update failedOps to only include still-failed ones
		failedOps = retryResults.filter(r => !r.success).map(r => ({
			oldPath: r.path,
			newPath: retryOps[r.path]
		}))
	}
</script>

<div class="space-y-6">
	<div class="space-y-2">
		<h2 class="text-xl font-semibold">Rename Complete</h2>
		{#if loading}
			<p class="text-sm text-slate-400">Renaming files...</p>
		{:else if result && result.errors.length > 0 && failedOps.length > 0}
			<p class="text-sm text-red-400">Some files could not be renamed</p>
		{:else if result && result.errors.length > 0 && failedOps.length === 0}
			<p class="text-sm text-red-400">Rename completed with errors</p>
		{:else}
			<p class="text-sm text-green-400">All files renamed successfully!</p>
		{/if}
	</div>

	{#if result && !loading}
		<div class="space-y-3">
			<div class="p-4 rounded-lg bg-slate-800/50 space-y-2">
				<div class="flex justify-between">
					<span class="text-sm text-slate-400">Successful</span>
					<span class="text-sm text-green-400">{result.successCount} / {result.totalCount}</span>
				</div>
				{#if result.errors.length > 0}
					<div class="pt-2 space-y-2">
						<span class="text-sm text-red-400">Errors:</span>
						{#each result.errors as err}
							<div class="text-xs text-red-300 font-mono whitespace-pre-wrap break-all p-2 bg-slate-900/50 rounded">{err.path}: {err.message}</div>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{/if}

	{#if failedOps.length > 0 && retryResults.length === 0}
		<div class="space-y-4">
			<h3 class="text-lg font-medium">Fix Failed Renames</h3>
			<p class="text-sm text-slate-400">Edit the filenames below and click "Retry" to rename them individually</p>
			<div class="space-y-3 max-h-64 overflow-y-auto">
				{#each failedOps as op}
					<div class="p-3 rounded-lg bg-slate-800/50 space-y-2">
						<div class="text-xs text-slate-400 truncate">From: {op.oldPath}</div>
						<div class="flex items-center gap-2">
							<span class="text-xs text-slate-500">To:</span>
							<Input
								type="text"
								bind:value={retryOps[op.oldPath]}
								class="flex-1 text-sm font-mono"
							/>
						</div>
					</div>
				{/each}
			</div>
			<div class="flex gap-2">
				<Button onclick={retryFailedOps}>Retry Failed</Button>
			</div>
		</div>
	{/if}

	{#if retryResults.length > 0}
		<div class="space-y-3">
			<h3 class="text-lg font-medium">Retry Results</h3>
			{#each retryResults as res}
				<div class="p-2 rounded-lg {res.success ? 'bg-green-900/30' : 'bg-red-900/30'}">
					<span class="text-xs {res.success ? 'text-green-400' : 'text-red-400'}">{res.success ? '✓' : '✗'}</span>
					<span class="text-sm ml-2">{res.path}</span>
					{#if !res.success}
						<div class="text-xs text-red-400 mt-1">{res.message}</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}

	<div class="flex justify-center">
		<Button onclick={onReset}>Reset & Start Over</Button>
	</div>
</div>

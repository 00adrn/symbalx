<script lang="ts">
	import { BarChart, Tooltip } from 'layerchart';

	type TrackPlay = { name: string; plays: number };

	let { rows, emptyMessage }: { rows: TrackPlay[]; emptyMessage: string } = $props();

	const chartData = $derived(
		rows
			.filter((row) => Number.isFinite(row.plays) && row.plays > 0)
			.toSorted((a, b) => b.plays - a.plays)
			.slice(0, 5)
			.map((row, index) => ({
				name: row.name,
				label: `${index + 1}. ${row.name.length > 12 ? `${row.name.slice(0, 11)}…` : row.name}`,
				plays: row.plays
			}))
	);

	const chartTotal = $derived(chartData.reduce((total, row) => total + row.plays, 0));
</script>

<section class="min-w-0 overflow-hidden rounded-2xl border border-violet-200 bg-white shadow-sm">
	<div
		class="flex flex-wrap items-start justify-between gap-2 border-b border-violet-100 px-5 py-4"
	>
		<div>
			<h2 class="text-xl font-bold text-purple-900">Most played tracks</h2>
			<p class="mt-1 text-sm text-purple-600">Play counts for your top five tracks</p>
		</div>
		<span class="rounded-full bg-violet-50 px-3 py-1 text-xs font-semibold text-violet-700">
			All time
		</span>
	</div>

	{#if chartData.length === 0}
		<p class="px-5 py-10 text-center text-sm text-gray-500">{emptyMessage}</p>
	{:else}
		<div class="px-4 pt-5 pb-4 sm:px-5">
			<p class="mb-2 text-sm text-purple-700">
				<span class="text-2xl font-bold text-purple-900 tabular-nums"
					>{chartTotal.toLocaleString('en-US')}</span
				>
				plays across these tracks
			</p>
			<div role="img" aria-label="Bar chart of plays for the five most played tracks">
				<BarChart
					data={chartData}
					x="plays"
					y="label"
					orientation="horizontal"
					yReverse
					xDomain={[0, null]}
					padding={{ top: 12, right: 20, bottom: 30, left: 120 }}
					grid={{ x: true, y: false }}
					height={270}
				>
					{#snippet tooltip()}
						<Tooltip.Root>
							{#snippet children({ data })}
								<Tooltip.Header>{data.name}</Tooltip.Header>
								<Tooltip.List>
									<Tooltip.Item label="Plays" value={data.plays} format="integer" />
								</Tooltip.List>
							{/snippet}
						</Tooltip.Root>
					{/snippet}
				</BarChart>
			</div>
			<ol class="sr-only">
				{#each chartData as track}
					<li>{track.name}: {track.plays.toLocaleString('en-US')} plays</li>
				{/each}
			</ol>
		</div>
	{/if}
</section>

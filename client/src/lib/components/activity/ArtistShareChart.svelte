<script lang="ts">
	import { PieChart, Tooltip } from 'layerchart';

	type ArtistPlay = { name: string; plays: number };

	let { rows, emptyMessage }: { rows: ArtistPlay[]; emptyMessage: string } = $props();

	const colors = ['#6d28d9', '#8b5cf6', '#a78bfa', '#c4b5fd', '#ddd6fe', '#ede9fe'];
	const chartData = $derived.by(() => {
		const artists = rows
			.filter((row) => Number.isFinite(row.plays) && row.plays > 0)
			.toSorted((a, b) => b.plays - a.plays);
		const visible = artists.slice(0, 5).map((artist, index) => ({
			key: `${index}-${artist.name}`,
			label: artist.name,
			value: artist.plays
		}));
		const otherPlays = artists.slice(5).reduce((total, artist) => total + artist.plays, 0);
		if (otherPlays > 0) {
			visible.push({ key: 'other', label: 'Other listed artists', value: otherPlays });
		}
		return visible;
	});
	const chartTotal = $derived(chartData.reduce((total, artist) => total + artist.value, 0));
</script>

<section class="min-w-0 overflow-hidden rounded-2xl border border-violet-200 bg-white shadow-sm">
	<div
		class="flex flex-wrap items-start justify-between gap-2 border-b border-violet-100 px-5 py-4"
	>
		<div>
			<h2 class="text-xl font-bold text-purple-900">Top Artists</h2>
		</div>
	</div>

	{#if chartData.length === 0}
		<p class="px-5 py-10 text-center text-sm text-gray-500">{emptyMessage}</p>
	{:else}
		<div class="flex flex-col gap-4 px-5 py-5 sm:flex-row sm:items-center">
			<div
				class="relative mx-auto w-full max-w-64 shrink-0"
				role="img"
				aria-label="Donut chart showing artist share of plays among listed top artists"
			>
				<PieChart
					data={chartData}
					key="key"
					label="label"
					value="value"
					cRange={colors}
					innerRadius={0.6}
					height={200}
				>
					{#snippet tooltip()}
						<Tooltip.Root>
							{#snippet children({ data })}
								<Tooltip.Header>{data.label}</Tooltip.Header>
								<Tooltip.List>
									<Tooltip.Item label="Plays" value={data.value} format="integer" />
								</Tooltip.List>
							{/snippet}
						</Tooltip.Root>
					{/snippet}
				</PieChart>
				<div
					class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-center"
				>
					<strong class="text-xl text-purple-900 tabular-nums"
						>{chartTotal.toLocaleString('en-US')}</strong
					>
					<span class="text-xs text-purple-600">listed plays</span>
				</div>
			</div>
			<ol class="min-w-0 flex-1 space-y-2 text-sm">
				{#each chartData as artist, index (artist.key)}
					<li class="flex items-center gap-2">
						<span
							class="h-3 w-3 shrink-0 rounded-sm"
							style:background-color={colors[index]}
							aria-hidden="true"
						></span>
						<span class="min-w-0 flex-1 truncate text-purple-950" title={artist.label}
							>{artist.label}</span
						>
						<span class="font-semibold text-purple-900 tabular-nums"
							>{Math.round((artist.value / chartTotal) * 100)}%</span
						>
						<span class="sr-only">({artist.value.toLocaleString('en-US')} plays)</span>
					</li>
				{/each}
			</ol>
		</div>
	{/if}
</section>

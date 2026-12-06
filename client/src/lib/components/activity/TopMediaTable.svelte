<script lang="ts">
	type Row = {
		id: string;
		name: string;
		subtitle: string;
		image: string;
		href: string;
		plays: number;
	};

	let {
		title,
		itemLabel,
		rows,
		emptyMessage
	}: {
		title: string;
		itemLabel: string;
		rows: Row[];
		emptyMessage: string;
	} = $props();
</script>

<section class="overflow-hidden rounded-2xl border border-violet-200 bg-white shadow-sm">
	<div class="flex items-center justify-between border-b border-violet-100 px-5 py-4">
		<h2 class="text-xl font-bold text-purple-900">{title}</h2>
		<span class="rounded-full bg-violet-50 px-3 py-1 text-xs font-semibold text-violet-700">
			All time
		</span>
	</div>

	{#if rows.length === 0}
		<p class="px-5 py-10 text-center text-sm text-gray-500">{emptyMessage}</p>
	{:else}
		<div class="overflow-x-auto">
			<table class="w-full border-collapse text-left">
				<thead>
					<tr class="bg-violet-50/60 text-xs font-semibold tracking-wide text-violet-700 uppercase">
						<th scope="col" class="w-12 px-5 py-3">#</th>
						<th scope="col" class="px-2 py-3">{itemLabel}</th>
						<th scope="col" class="px-5 py-3 text-right">Plays</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as row, index (row.id)}
						<tr class="border-t border-violet-100">
							<td class="px-5 py-3 text-sm font-semibold text-violet-500">{index + 1}</td>
							<td class="px-2 py-3">
								<div class="flex min-w-0 items-center gap-3">
									{#if row.image}
										<img
											src={row.image}
											alt=""
											loading="lazy"
											class="h-12 w-12 shrink-0 rounded-lg object-cover"
										/>
									{:else}
										<div
											class="flex h-12 w-12 shrink-0 items-center justify-center rounded-lg bg-violet-100 text-lg font-bold text-violet-700"
											aria-hidden="true"
										>
											{row.name.charAt(0)}
										</div>
									{/if}
									<div class="min-w-0">
										{#if row.href}
											<a
												href={row.href}
												target="_blank"
												rel="noopener noreferrer"
												class="block truncate font-semibold text-purple-950 hover:text-violet-600 hover:underline"
												title={row.name}
											>
												{row.name}
											</a>
										{:else}
											<span class="block truncate font-semibold text-purple-950" title={row.name}
												>{row.name}</span
											>
										{/if}
										{#if row.subtitle}
											<p class="truncate text-sm text-purple-500" title={row.subtitle}>
												{row.subtitle}
											</p>
										{/if}
									</div>
								</div>
							</td>
							<td class="px-5 py-3 text-right text-sm font-bold text-purple-900 tabular-nums"
								>{row.plays.toLocaleString('en-US')}</td
							>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>

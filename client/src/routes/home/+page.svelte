<script lang="ts">
    import type { PageProps } from './$types';
    import { albumItem, artistItem, trackItem } from '$lib/types'
    import CurrentTrackCard from '$lib/components/activity/CurrentTrackCard.svelte';
    import RecentTracks from '$lib/components/activity/RecentTracks.svelte';
    import TopMediaTable from '$lib/components/activity/TopMediaTable.svelte';
    import TopTracksChart from '$lib/components/activity/TopTracksChart.svelte';
    import ArtistShareChart from '$lib/components/activity/ArtistShareChart.svelte';
    import * as Avatar from "$lib/components/ui/avatar/index.js"

    const { data }: PageProps = $props();
    const profileData = $derived(data.profileData);
    const currentTrack = $derived(data.currentTrackData ? new trackItem(data.currentTrackData) : null);
    const recentTracks = $derived(data.recentTracksData.map((item: unknown) => new trackItem(item)));
    const topTracks = $derived(data.topTracksData.map((item: unknown) => new trackItem(item)));
    const topAlbums = $derived(data.topAlbumsData.map((item: unknown) => new albumItem(item)));
    const topArtists = $derived(data.topArtistsData.map((item: unknown) => new artistItem(item)));

    const spotifyLink = (type: 'track' | 'album' | 'artist', id: string) =>
        /^[A-Za-z0-9]{22}$/.test(id) ? `https://open.spotify.com/${type}/${id}` : '';

    const topTrackRows = $derived(topTracks.map((track: trackItem) => ({
        id: track.uri,
        name: track.name,
        subtitle: track.getArtistString,
        image: track.getImage,
        href: spotifyLink('track', track.id),
        plays: track.timesListened
    })));
    const topAlbumRows = $derived(topAlbums.map((album: albumItem) => ({
        id: album.uri,
        name: album.name,
        subtitle: album.getArtistString,
        image: album.getImage,
        href: spotifyLink('album', album.id),
        plays: album.timesListened
    })));
    const topArtistRows = $derived(topArtists.map((artist: artistItem) => ({
        id: artist.uri,
        name: artist.name,
        subtitle: '',
        image: artist.getImage,
        href: spotifyLink('artist', artist.id),
        plays: artist.timesListened
    })));

</script>


<div class="min-h-screen w-full bg-gray-200 px-4 py-4 sm:px-8 lg:px-12">
<div class="mx-auto flex w-full max-w-7xl flex-col gap-2">
    <div class="w-full flex flex-col md:flex-row items-center justify-between gap-4 md:gap-2">

        <div class="flex flex-row gap-2 items-center">
            <Avatar.Root class="w-24 h-24">
                <Avatar.Image src="" alt="profile picture" />
                <Avatar.Fallback>{profileData ? profileData.username[0] : "username"}</Avatar.Fallback>
            </Avatar.Root>

            <div class="flex flex-col gap-1 items-start justify-center">
                <p class="text-lg sm:text-xl text-purple-500">Welcome back,</p>
                <p class="text-2xl sm:text-3xl font-bold text-purple-900">{profileData ? profileData.username : "username"}</p>
            </div>
        </div>

        <div class="w-full md:w-auto">
            <CurrentTrackCard track={currentTrack} />
        </div>
    </div>

    <div class="w-full flex flex-row gap-2 pt-8">
        <p class="text-xl text-purple-900 font-bold">Recent Tracks:</p>
    </div>

    <div class="grid w-full gap-5 pt-8 lg:grid-cols-2">
        <ArtistShareChart
            rows={topArtistRows}
            emptyMessage={data.topArtistsUnavailable ? 'Artist plays are unavailable right now.' : 'No artist plays collected yet.'}
        />
        <ArtistShareChart
            rows={topArtistRows}
            emptyMessage={data.topArtistsUnavailable ? 'Artist plays are unavailable right now.' : 'No artist plays collected yet.'}
        />
    </div>

    <div class="w-full flex flex-row gap-2">
    
        <RecentTracks tracks={recentTracks}/>
    
    </div>

    <!-- <div class="grid w-full gap-5 pt-8 lg:grid-cols-2">
        <TopMediaTable
            title="Top Albums"
            itemLabel="Album"
            rows={topAlbumRows}
            emptyMessage={data.topAlbumsUnavailable ? 'Top albums are unavailable right now.' : 'No album plays collected yet.'}
        />
    </div> -->
</div>
</div>

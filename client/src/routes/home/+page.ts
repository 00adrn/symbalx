import type { PageLoad } from './$types'
import { redirect } from '@sveltejs/kit';

export const load: PageLoad = async ({ fetch, parent }) => {
    const { profileData } = await parent();
    if (!profileData) redirect(303, '/auth/login');

    const [currentTrackResponse, recentTracksResponse, topTracksResponse] = await Promise.all([
        fetch('/api/spotify/user/current-track'),
        fetch('/api/user/recent-tracks'),
        fetch('/api/user/top-tracks')
    ]);

    return {
        currentTrackData: currentTrackResponse.ok ? await currentTrackResponse.json() : null,
        recentTracksData: recentTracksResponse.ok ? await recentTracksResponse.json() : [],
        topTracksData: topTracksResponse.ok ? await topTracksResponse.json() : []
    }
}

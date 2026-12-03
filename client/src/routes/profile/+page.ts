import type { PageLoad } from './$types'
import { redirect } from '@sveltejs/kit';

export const load: PageLoad = async ({ fetch, parent, url }) => {
    const { profileData } = await parent();
    if (!profileData) redirect(303, '/auth/login');

    const spotifyProfileResponse = await fetch("/api/spotify/user");
    
    return {
        spotifyProfileData: spotifyProfileResponse.ok ? await spotifyProfileResponse.json() : null,
        spotifyError: url.searchParams.has('spotify_error')
    }
}

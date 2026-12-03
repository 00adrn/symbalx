import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PUBLIC_SPOTIFY_API_BASE_URL } from '$env/static/public'
import { getSpotifyAccessToken } from '$lib/server/spotify';

export const GET: RequestHandler = async ({ cookies, fetch }) => {
    const authToken = await getSpotifyAccessToken(cookies, fetch);

    const endpoint = `${PUBLIC_SPOTIFY_API_BASE_URL}/me/player/currently-playing`;

    const response = await fetch(endpoint, {
        method : "GET",
        headers : {
            "Authorization" : `Bearer ${authToken}`
        }
    });

    if (response.status === 204)
        return error(404, "No track currently playing");

    if (!response.ok)
        return error(response.status, `Spotify API returned ${response.status} ${response.statusText}`);

    const data = await response.json();
    
    return json(data.item);
}

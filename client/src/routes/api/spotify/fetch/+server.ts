import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PUBLIC_SPOTIFY_API_BASE_URL } from '$env/static/public'
import { getSpotifyAccessToken } from '$lib/server/spotify';

export const GET: RequestHandler = async ({ cookies, url, fetch }) => {

    const type = url.searchParams.get('type');
    const uri = url.searchParams.get('uri');
    if (type !== 'tracks' || !uri || !/^[A-Za-z0-9]{22}$/.test(uri))
        return error(400, 'Expected a Spotify track ID');

    const authToken = await getSpotifyAccessToken(cookies, fetch);

    const endpoint = `${PUBLIC_SPOTIFY_API_BASE_URL}/${type}/${uri}`;

    const response = await fetch(endpoint, {
        method : "GET",
        headers : {
            "Authorization" : `Bearer ${authToken}`
        }
    });

    if (!response.ok) 
        return error(response.status, `Spotify API returned ${response.status} ${response.statusText}`);
    const data = await response.json();

    return json(data);
}

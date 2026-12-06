import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PRIVATE_BACKEND_URL } from '$env/static/private'
import { fetchSpotifyArtist, getSpotifyAccessToken } from '$lib/server/spotify';

export const GET: RequestHandler = async ({ cookies, fetch }) => {
    const sessionToken = cookies.get("smblx-session");
    if (!sessionToken)
        return error(401, "No session token found");

    const response = await fetch(`${PRIVATE_BACKEND_URL}/user/top-artists`, {
        method: "GET",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${sessionToken}`
        },
    });

    if (!response.ok) {
        console.error(`Error fetching top artists: ${response.status} - ${response.statusText}`);
        return error(response.status, "Error fetching top artists.");
    }

    const data = await response.json();
    
    const rows: { uri: string; count: number }[] = Array.isArray(data.artists) ? data.artists : [];
    if (rows.length === 0) return json([]);

    const accessToken = await getSpotifyAccessToken(cookies, fetch);
    const artists = await Promise.all(rows.map(async (row) => {
        const artist = await fetchSpotifyArtist(row.uri.split(':').pop() ?? '', accessToken, fetch);
        return artist ? { ...artist, timesListened: row.count } : null;
    }));

    return json(artists.filter((artist) => artist !== null));
}

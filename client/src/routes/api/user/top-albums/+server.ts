import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PRIVATE_BACKEND_URL } from '$env/static/private'
import { fetchSpotifyAlbum, getSpotifyAccessToken } from '$lib/server/spotify';

export const GET: RequestHandler = async ({ cookies, fetch }) => {
    const sessionToken = cookies.get("smblx-session");
    if (!sessionToken)
        return error(401, "No session token found");

    const response = await fetch(`${PRIVATE_BACKEND_URL}/user/top-albums`, {
        method: "GET",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${sessionToken}`
        },
    });

    if (!response.ok) {
        console.error(`Error fetching top albums: ${response.status} - ${response.statusText}`);
        return error(response.status, "Error fetching top albums.");
    }

    const data = await response.json();
    
    const rows: { uri: string; count: number }[] = Array.isArray(data.albums) ? data.albums : [];
    if (rows.length === 0) return json([]);

    const accessToken = await getSpotifyAccessToken(cookies, fetch);
    const albums = await Promise.all(rows.map(async (row) => {
        const album = await fetchSpotifyAlbum(row.uri.split(':').pop() ?? '', accessToken, fetch);
        return album ? { ...album, timesListened: row.count } : null;
    }));

    return json(albums.filter((album) => album !== null));
}

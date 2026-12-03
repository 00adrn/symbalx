import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PRIVATE_BACKEND_URL } from '$env/static/private'
import { fetchSpotifyTrack, getSpotifyAccessToken } from '$lib/server/spotify';

export const GET: RequestHandler = async ({ cookies, fetch }) => {
    const sessionToken = cookies.get("smblx-session");
    if (!sessionToken)
        return error(401, "No session token found");

    const response = await fetch(`${PRIVATE_BACKEND_URL}/user/recent-tracks`, {
        method: "GET",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${sessionToken}`
        },
    });

    if (!response.ok) {
        console.error(`Error fetching recent tracks: ${response.status} - ${response.statusText}`);
        return error(response.status, "Error fetching recent tracks.");
    }

    const data = await response.json();
    const rows: { uri: string }[] = Array.isArray(data.tracks) ? data.tracks : [];
    if (rows.length === 0) return json([]);

    const accessToken = await getSpotifyAccessToken(cookies, fetch);
    const tracks = await Promise.all(rows.map((row) =>
        fetchSpotifyTrack(row.uri.split(':').pop() ?? '', accessToken, fetch)
    ));

    return json(tracks.filter((track) => track !== null));
}

import { error } from '@sveltejs/kit';
import type { RequestEvent } from '@sveltejs/kit';
import { PRIVATE_BACKEND_URL } from '$env/static/private';
import { PUBLIC_SPOTIFY_API_BASE_URL } from '$env/static/public';

type Cookies = RequestEvent['cookies'];
type ServerFetch = RequestEvent['fetch'];

export async function getSpotifyAccessToken(cookies: Cookies, fetch: ServerFetch): Promise<string> {
	const sessionToken = cookies.get('smblx-session');
	if (!sessionToken) error(401, 'Sign in required');

	const response = await fetch(`${PRIVATE_BACKEND_URL}/user/profile`, {
		headers: { Authorization: `Bearer ${sessionToken}` }
	});
	if (!response.ok)
		error(response.status === 406 ? 401 : response.status, 'Unable to read Spotify connection');

	const profile: { access_token?: string } = await response.json();
	if (!profile.access_token) error(401, 'Spotify account not connected');
	return profile.access_token;
}

export async function fetchSpotifyTrack(id: string, accessToken: string, fetch: ServerFetch) {
	return fetchSpotifyCatalogItem('tracks', id, accessToken, fetch);
}

export async function fetchSpotifyAlbum(id: string, accessToken: string, fetch: ServerFetch) {
	return fetchSpotifyCatalogItem('albums', id, accessToken, fetch);
}

export async function fetchSpotifyArtist(id: string, accessToken: string, fetch: ServerFetch) {
	return fetchSpotifyCatalogItem('artists', id, accessToken, fetch);
}

async function fetchSpotifyCatalogItem(
	type: 'tracks' | 'albums' | 'artists',
	id: string,
	accessToken: string,
	fetch: ServerFetch
) {
	if (!/^[A-Za-z0-9]{22}$/.test(id)) return null;

	const response = await fetch(`${PUBLIC_SPOTIFY_API_BASE_URL}/${type}/${id}`, {
		headers: { Authorization: `Bearer ${accessToken}` }
	});
	return response.ok ? response.json() : null;
}

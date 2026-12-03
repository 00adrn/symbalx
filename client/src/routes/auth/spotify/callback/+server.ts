import { PRIVATE_SPOTIFY_CLIENT_ID, PRIVATE_SPOTIFY_CLIENT_SECRET, PRIVATE_BACKEND_URL} from "$env/static/private"
import { PUBLIC_REDIRECT_URL } from "$env/static/public"
import { redirect } from "@sveltejs/kit"
import type { RequestHandler } from "./$types"

export const GET: RequestHandler = async ({ url, cookies, fetch }) => {
    const state = cookies.get("state");
    const sessionToken = cookies.get("smblx-session");
    const code = url.searchParams.get("code");
    const returnedState = url.searchParams.get("state");
    cookies.delete('state', { path: '/auth/spotify' });

    if (!sessionToken) redirect(303, '/auth/login');
    if (url.searchParams.has('error') || !state || !code || !returnedState || state !== returnedState)
        redirect(303, '/profile?spotify_error=1');

    const params = new URLSearchParams();
    params.append("grant_type", "authorization_code");
    params.append("code", code);
    params.append("redirect_uri", PUBLIC_REDIRECT_URL);

    const response = await fetch("https://accounts.spotify.com/api/token", {
        method: "POST",
        headers: {
            "Content-Type": "application/x-www-form-urlencoded",
            "Authorization": "Basic " + btoa(PRIVATE_SPOTIFY_CLIENT_ID + ":" + PRIVATE_SPOTIFY_CLIENT_SECRET)
        },
        body: params
    });

    if (!response.ok) redirect(303, '/profile?spotify_error=1');

    const data = await response.json();
    if (data.error || !data.access_token || !data.refresh_token)
        redirect(303, '/profile?spotify_error=1');
    
    const backendResponse = await fetch(`${PRIVATE_BACKEND_URL}/user/spotify/update`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${sessionToken}`
        },
        body: JSON.stringify({
            access_token: data.access_token,
            refresh_token: data.refresh_token,
        }),
    });

    if (!backendResponse.ok) redirect(303, '/profile?spotify_error=1');

    redirect(303, "/profile");
}

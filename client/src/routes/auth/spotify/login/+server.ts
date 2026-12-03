import { redirect } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { PUBLIC_REDIRECT_URL } from '$env/static/public'
import { PRIVATE_SPOTIFY_CLIENT_ID } from '$env/static/private'
import { dev } from '$app/environment';

export const GET: RequestHandler = async ({ cookies }) => {
    if (!cookies.get('smblx-session')) redirect(303, '/auth/login');

    const state = createRandomString(64);
    const scope = 'user-read-email user-read-private user-read-currently-playing user-read-recently-played';

    const params = new URLSearchParams();
    params.append("response_type", "code");
    params.append("client_id", PRIVATE_SPOTIFY_CLIENT_ID);
    params.append("scope", scope);
    params.append("redirect_uri", PUBLIC_REDIRECT_URL);
    params.append("state", state);

    cookies.set("state", state, {
        path: "/auth/spotify",
        httpOnly: true,
        secure: !dev,
        sameSite: "lax",
        maxAge: 60 * 5
    });

    redirect(302, "https://accounts.spotify.com/authorize?" + params.toString());
}

const createRandomString = (length: number) => {
    const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";
    const randVals = new Uint8Array(length);
    crypto.getRandomValues(randVals);

    let result = "";
    
    for (let i = 0; i < length; i++)
        result += chars[randVals[i] % chars.length];

    return result;
}

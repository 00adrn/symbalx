import { PRIVATE_BACKEND_KEY, PRIVATE_BACKEND_URL } from "$env/static/private";
import { error, json } from '@sveltejs/kit'
import type { RequestHandler } from  '@sveltejs/kit'
import { dev } from '$app/environment';

export const POST: RequestHandler = async ({ request, cookies, fetch }) => {
    const accountData = await request.json().catch(() => null);
    if (typeof accountData?.username !== 'string' || !accountData.username.trim() ||
        typeof accountData?.email !== 'string' || !accountData.email.trim() ||
        typeof accountData?.password !== 'string' || !accountData.password)
        return error(400, 'Username, email, and password are required');

    const response = await fetch(`${PRIVATE_BACKEND_URL}/auth/register`, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            "Authorization": `Bearer ${PRIVATE_BACKEND_KEY}`
        },
        body: JSON.stringify(accountData)
    })

    if (!response.ok)
        return error(response.status, response.status === 409 ? 'Username or email already exists' : 'Error creating user account');

    const data = await response.json();
    if (!data.token) return error(502, 'Registration response did not include a token');
    
    cookies.set("smblx-session", data.token, {
        path: "/",
        httpOnly: true,
        secure: !dev,
        sameSite: "lax",
        maxAge: 60*60*24,
    });

    return json("Success", { status: 200 });
}

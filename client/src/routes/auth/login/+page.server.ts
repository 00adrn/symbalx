import type { Actions } from './$types'
import { fail, redirect } from '@sveltejs/kit'

export const actions = {
    login: async ({ request, fetch }) => {
        const data = await request.formData();
        const password = data.get("password");
        const email = data.get("email")
        if (typeof email !== 'string' || !email.trim() || typeof password !== 'string' || !password)
            return fail(400, { mode: 'login', message: 'Enter your email and password.' });

        const resp = await fetch('/api/auth/login', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ email, password })
        });

        if (resp.ok) {
            throw redirect(303, '/home');
        }

        return fail(resp.status === 401 ? 401 : 502, {
            mode: 'login',
            message: resp.status === 401 ? 'Invalid email or password.' : 'Unable to sign in right now.'
        });
    },
    register: async ({ request, fetch }) => {
        const data = await request.formData();
        const password = data.get("password");
        const email = data.get("email")
        const username = data.get("username")
        if (typeof username !== 'string' || !username.trim() ||
            typeof email !== 'string' || !email.trim() ||
            typeof password !== 'string' || !password)
            return fail(400, { mode: 'register', message: 'Complete all fields to create an account.' });

        const resp = await fetch('/api/auth/register', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ username, email, password })
        });

        if (resp.ok) {
            throw redirect(303, '/home');
        }

        return fail(resp.status === 409 ? 409 : 502, {
            mode: 'register',
            message: resp.status === 409 ? 'Username or email already exists.' : 'Unable to create an account right now.'
        });
    }
} satisfies Actions;

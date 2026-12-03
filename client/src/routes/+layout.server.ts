import type { LayoutServerLoad } from './$types'

export const load: LayoutServerLoad = async ({ fetch }) => {
    const response = await fetch("/api/user/profile-data", {
        method: "GET"
    });

    let data = null;

    if (response.ok) {
        data = await response.json();
    }

    return {
        profileData: data,
    }
}

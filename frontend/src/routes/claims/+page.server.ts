import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch, url }) => {
    if (!locals.user) {
        throw redirect(302, '/login');
    }

    const status = url.searchParams.get('status') || '';
    const response = await fetch(`http://localhost:3001/api/claims?status=${status}`, {
        headers: {
            'Authorization': `Bearer ${locals.jwt}`
        }
    });

    // Actually, hooks.server.ts should handle the token in locals if possible
    // or we can use cookies directly in fetch if we set credentials: include

    // Let's check how hooks.server.ts handles this.

    const claims = await response.json();

    return {
        user: locals.user,
        jwt: locals.jwt,
        claims: Array.isArray(claims) ? claims : []
    };
};

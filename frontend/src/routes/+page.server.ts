import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch }) => {
    if (!locals.user) {
        throw redirect(302, '/login');
    }

    const response = await fetch('http://localhost:3001/api/dashboard/stats', {
        headers: {
            'Authorization': `Bearer ${locals.jwt}`
        }
    });

    let stats = {
        drafts: 0,
        pending: 0,
        approved: 0,
        rejected: 0,
        totalAmount: 0
    };

    if (response.ok) {
        stats = await response.json();
    }

    return {
        user: locals.user,
        jwt: locals.jwt,
        stats
    };
};

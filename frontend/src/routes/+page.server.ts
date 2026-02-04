import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch }) => {
    if (!locals.user) {
        throw redirect(302, '/login');
    }

    let stats = {
        drafts: 0,
        pending: 0,
        approved: 0,
        rejected: 0,
        totalAmount: 0
    };

    try {
        const response = await fetch('http://localhost:3001/api/dashboard/stats', {
            headers: {
                'Authorization': `Bearer ${locals.jwt}`
            }
        });

        if (response.ok) {
            const rawStats = await response.json();
            stats = { ...stats, ...rawStats };
        } else {
            console.error('Fetch stats failed:', response.status);
        }
    } catch (error) {
        console.error('Error in dashboard load:', error);
    }

    return {
        user: locals.user,
        jwt: locals.jwt,
        stats
    };
};

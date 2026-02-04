import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch }) => {
    if (!locals.user) {
        throw redirect(302, '/login');
    }

    const response = await fetch('http://localhost:3001/api/vendors', {
        headers: {
            'Authorization': `Bearer ${locals.jwt}`
        }
    });

    if (!response.ok) {
        const text = await response.text();
        console.error('Fetch vendors failed:', response.status, text);
        return {
            user: locals.user,
            jwt: locals.jwt,
            vendors: []
        };
    }

    const vendors = await response.json();

    return {
        user: locals.user,
        jwt: locals.jwt,
        vendors: Array.isArray(vendors) ? vendors : []
    };
};

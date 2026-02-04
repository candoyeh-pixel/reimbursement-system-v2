import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch }) => {
    if (!locals.user || (locals.user.roleName !== 'admin' && locals.user.roleName !== '財務')) {
        throw redirect(302, '/');
    }

    const response = await fetch('http://localhost:3001/api/vendors', {
        headers: {
            'Authorization': `Bearer ${locals.jwt}`
        }
    });

    const vendors = await response.json();

    return {
        user: locals.user,
        jwt: locals.jwt,
        vendors: Array.isArray(vendors) ? vendors : []
    };
};

import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch }) => {
    if (!locals.user || (locals.user.roleName !== 'admin' && locals.user.roleName !== '財務')) {
        throw redirect(302, '/');
    }

    try {
        const response = await fetch('http://localhost:3001/api/vendors', {
            headers: {
                'Authorization': `Bearer ${locals.jwt}`
            }
        });

        if (!response.ok) {
            console.error('Fetch vendors failed:', response.status);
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
    } catch (error) {
        console.error('Error in vendors load:', error);
        return {
            user: locals.user,
            jwt: locals.jwt,
            vendors: []
        };
    }
};

import type { PageServerLoad } from './$types';
import { redirect } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ locals, fetch, params }) => {
    if (!locals.user) {
        throw redirect(302, '/login');
    }

    const { id } = params;

    try {
        const response = await fetch(`http://localhost:3001/api/claims/${id}`, {
            headers: {
                'Authorization': `Bearer ${locals.jwt}`
            }
        });

        if (!response.ok) {
            return {
                user: locals.user,
                claim: null,
                error: '無法讀取請款單資料'
            };
        }

        const claim = await response.json();

        return {
            user: locals.user,
            jwt: locals.jwt,
            claim
        };
    } catch (err) {
        console.error('Error loading claim:', err);
        return {
            user: locals.user,
            claim: null,
            error: '連線錯誤'
        };
    }
};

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

    if (!response.ok) {
        const text = await response.text();
        console.error('Fetch failed:', response.status, text);
        return {
            user: locals.user,
            jwt: locals.jwt,
            claims: []
        };
    }

    const rawClaims = await response.json();
    const claims = Array.isArray(rawClaims) ? rawClaims : [];

    // DEBUG: Add a hardcoded claim to verify frontend rendering
    const debugClaims = [
        {
            id: 'debug-1',
            type: 'employee',
            payee: '測試管理員-除錯中',
            description: '這是除錯用的測試資料，如果您看到這行，表示前端渲染正常。',
            amount: 999,
            status: 'pending_approval',
            date: new Date().toISOString()
        },
        ...claims
    ];

    console.log(`Returning ${debugClaims.length} claims (including debug)`);

    return {
        user: locals.user,
        jwt: locals.jwt,
        claims: debugClaims
    };
};

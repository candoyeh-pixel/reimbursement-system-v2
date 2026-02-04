import type { Handle } from '@sveltejs/kit';

export const handle: Handle = async ({ event, resolve }) => {
    // BYPASS AUTH FOR TESTING
    event.locals.user = {
        id: 'admin-id',
        name: 'Admin (Test)',
        email: 'admin@example.com',
        roleName: 'admin',
        permissions: 'admin,finance,general'
    };
    event.locals.jwt = 'test-token';

    return resolve(event);
};

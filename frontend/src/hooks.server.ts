import type { Handle } from '@sveltejs/kit';

export const handle: Handle = async ({ event, resolve }) => {
    const jwt = event.cookies.get('jwt');

    if (jwt) {
        try {
            // Validate with backend
            const response = await fetch('http://localhost:3001/api/me', {
                headers: {
                    Authorization: `Bearer ${jwt}`
                }
            });

            if (response.ok) {
                const user = await response.json();
                event.locals.user = user;
                event.locals.jwt = jwt;
            } else {
                event.cookies.delete('jwt', { path: '/' });
                event.locals.user = null;
                event.locals.jwt = null;
            }
        } catch (error) {
            console.error('Auth check failed:', error);
            event.locals.user = null;
        }
    } else {
        event.locals.user = null;
    }

    // Protect routes
    if (event.url.pathname.startsWith('/api') || event.url.pathname === '/login') {
        return resolve(event);
    }

    if (!event.locals.user && event.url.pathname !== '/login') {
        return new Response(null, {
            status: 302,
            headers: { location: '/login' }
        });
    }

    return resolve(event);
};

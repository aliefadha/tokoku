import { CATALOG_URL } from '#lib/server/catalog.ts';
import type { PageServerLoad } from './$types';

// A down service is a result to display here, not a page error.
export const load: PageServerLoad = async ({ fetch }) => {
	try {
		const response = await fetch(`${CATALOG_URL}/api/health`);
		return { catalogHealthy: response.ok };
	} catch (err) {
		console.error('catalog unreachable:', err);
		return { catalogHealthy: false };
	}
};

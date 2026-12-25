import { error } from '@sveltejs/kit';
import { CATALOG_URL } from '#lib/server/catalog.ts';
import type { PageServerLoad } from './$types';

interface Product {
	id: number;
	name: string;
	price: number;
}

export const load: PageServerLoad = async ({ fetch }) => {
	let response: Response;
	try {
		response = await fetch(`${CATALOG_URL}/api/products`);
	} catch (err) {
		console.error('catalog unreachable:', err);
		error(503, 'Products are unavailable right now. Please try again soon.');
	}

	if (!response.ok) {
		console.error('catalog returned status:', response.status);
		error(502, 'Something went wrong while loading products. Please try again in a few minutes.');
	}

	const products = (await response.json()) as Product[];
	return { products };
};

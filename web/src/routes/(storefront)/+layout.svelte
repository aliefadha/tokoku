<script lang="ts">
	import { resolve } from '$app/paths';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<header><a href={resolve('/(storefront)')}>Tokoku</a></header>

<main>
	{@render children()}
</main>

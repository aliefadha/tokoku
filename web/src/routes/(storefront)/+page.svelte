<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<h1>Products</h1>

<ul>
	{#each data.products as product (product.id)}
		<li>{product.name}: {product.price}</li>
	{/each}
</ul>

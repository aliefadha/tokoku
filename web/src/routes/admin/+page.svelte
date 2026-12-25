<script lang="ts">
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<h1>Admin</h1>

<p>Catalog service: {data.catalogHealthy ? 'up' : 'down'}</p>

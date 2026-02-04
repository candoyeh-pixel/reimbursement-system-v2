<script lang="ts">
	import '../app.css';
	let { children, data } = $props();
</script>

<div class="min-h-screen">
	{@render children()}
</div>

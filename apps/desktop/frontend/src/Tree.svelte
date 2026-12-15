<script lang="ts">
  let { data }: { data: unknown } = $props() // Recibimos un nodo JSON.
</script>

{#snippet branch(value: unknown, depth: number)}
  {#if value && typeof value === 'object'}
    <details open={depth < 2}>
      <summary>{Array.isArray(value) ? 'Array' : 'Object'} · {Object.keys(value).length}</summary>
      {#each Object.entries(value) as [key, item]}
        <div class="tree"><b>{key}</b> {@render branch(item, depth + 1)}</div>
      {/each}
    </details>
  {:else}<code>{JSON.stringify(value)}</code>{/if}
{/snippet}
{@render branch(data, 0)}

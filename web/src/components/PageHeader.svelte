<script>
  let { title = '', subtitle = '', children } = $props();
</script>

<div class="page-header">
  <div class="header-text">
    <h2 class="page-title">{title}</h2>
    {#if subtitle}
      <p class="page-subtitle">{subtitle}</p>
    {/if}
  </div>
  {#if children}
    <div class="header-actions">
      {@render children()}
    </div>
  {/if}
</div>

<style>
  .page-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 20px;
    gap: 16px;
    flex-wrap: wrap;
  }
  .page-title {
    font-family: var(--font-ui);
    font-size: 22px;
    font-weight: 600;
  }
  .page-subtitle {
    font-size: 13px;
    color: var(--text-muted);
    margin-top: 2px;
  }
  .header-actions {
    display: flex;
    gap: 8px;
    align-items: center;
    flex-wrap: wrap;
    max-width: 100%;
    min-width: 0;
  }

  .header-text {
    min-width: 0;
  }

  @media (max-width: 768px), (orientation: landscape) and (max-height: 500px) {
    :global(:root[data-platform='android']) .page-header {
      margin-bottom: 10px;
      gap: 8px;
    }
    :global(:root[data-platform='android']) .page-title {
      font-size: 18px;
      line-height: 1.2;
      letter-spacing: 0.04em;
      margin: 0;
      padding: 0;
      border: 0;
    }
    :global(:root[data-platform='android']) .page-subtitle {
      font-size: 12px;
      line-height: 1.3;
      margin-top: 2px;
    }
  }
</style>

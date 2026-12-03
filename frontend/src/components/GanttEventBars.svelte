<script lang="ts">
  import type { ITaskTemplateProps } from '@svar-ui/svelte-gantt';

  type EventBar = {
    id: string;
    left: number;
    width: number;
    type: 'phep' | 'tranh-thu';
    title: string;
  };

  type Props = Omit<ITaskTemplateProps, 'data'> & {
    data: ITaskTemplateProps['data'] & { eventBars?: EventBar[] };
  };

  let { data }: Props = $props();
</script>

<div class="event-bars">
  {#each data.eventBars ?? [] as bar (bar.id)}
    <span
      class={['event-bar', bar.type]}
      style:left="{bar.left}%"
      style:width="{bar.width}%"
      title={bar.title}
    ></span>
  {/each}
</div>

<style>
  .event-bars {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }

  .event-bar {
    position: absolute;
    top: calc(50% - 8px);
    height: 16px;
    min-width: 2px;
    border: 1px solid transparent;
    border-radius: 4px;
    box-sizing: border-box;
    pointer-events: auto;
  }

  .event-bar.phep {
    border-color: var(--color-amber-600);
    background: var(--color-amber-500);
  }

  .event-bar.tranh-thu {
    border-color: var(--primary-hover);
    background: var(--primary);
  }
</style>

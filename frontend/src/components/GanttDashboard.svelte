<script lang="ts">
  import { SvelteMap } from 'svelte/reactivity';
  import { Gantt, Willow, type IApi, type IColumnConfig, type ITask, type IZoomConfig } from '@svar-ui/svelte-gantt';
  import { api } from '../lib/api';
  import GanttEventBars from './GanttEventBars.svelte';

  type GanttEvent = {
    quan_nhan_id: number;
    ho_ten: string;
    cap_bac: string;
    don_vi: string;
    loai_hinh: string;
    tu_ngay: string;
    den_ngay: string;
  };

  type GanttPerson = Pick<GanttEvent, 'ho_ten' | 'cap_bac' | 'don_vi'> & {
    items: GanttEvent[];
  };

  type MiniEvent = {
    id: string;
    left: number;
    width: number;
    type: 'phep' | 'tranh-thu';
  };

  type EventBar = MiniEvent & { title: string };
  type SoldierTask = ITask & { eventBars: EventBar[] };

  const now = new Date();
  let viewMode = $state<'month' | 'year'>('month');
  let thang = $state(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`);
  let nam = $state(now.getFullYear());
  let donViFilter = $state('');
  let events = $state<GanttEvent[]>([]);
  let loading = $state(false);
  let error = $state('');
  let ganttShell = $state<HTMLDivElement>();
  let minimapTrack = $state<HTMLDivElement>();
  let minimapThumb = $state<HTMLDivElement>();
  let ganttApi = $state<IApi>();
  let scrollPosition = $state(0);
  let viewportRatio = $state(1);
  let minimapDragging = $state(false);
  let minimapDragOffset = 0;
  let scrubbing = $state<{ pointerId: number; lastX: number }>();
  let crosshair = $state<{ left: number; top: number; height: number; label: string }>();

  const years = $derived(Array.from({ length: 7 }, (_, index) => now.getFullYear() - 3 + index));
  const columns: IColumnConfig[] = [
    { id: 'text', header: 'Quân nhân', flexgrow: 1, sort: false },
    {
      id: 'don_vi',
      header: 'Đơn vị',
      width: 60,
      sort: false,
      getter: (row) => row.don_vi ?? '',
    },
  ];
  const taskTypes = [
    { id: 'soldier', label: 'Quân nhân' },
  ];
  const scales = [
    { unit: 'month', step: 1, format: '%F %Y' },
    { unit: 'day', step: 1, format: '%j' },
  ];
  const zoom: IZoomConfig = {
    level: 0,
    minCellWidth: 12,
    maxCellWidth: 72,
    levels: [{ minCellWidth: 12, maxCellWidth: 72, scales }],
  };

  function parseDate(value: string) {
    const [year, month, day] = value.split('-').map(Number);
    return new Date(year, month - 1, day);
  }

  function addDays(date: Date, count: number) {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate() + count);
  }

  function dateKey(date: Date) {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
  }

  function daysBetween(start: Date, end: Date) {
    const startUtc = Date.UTC(start.getFullYear(), start.getMonth(), start.getDate());
    const endUtc = Date.UTC(end.getFullYear(), end.getMonth(), end.getDate());
    return Math.round((endUtc - startUtc) / 86_400_000);
  }

  function getRange(mode: 'month' | 'year', month: string, year: number) {
    if (mode === 'month') {
      const [selectedYear, selectedMonth] = month.split('-').map(Number);
      return {
        start: new Date(selectedYear, selectedMonth - 1, 1),
        end: new Date(selectedYear, selectedMonth, 1),
      };
    }

    return { start: new Date(year, 0, 1), end: new Date(year + 1, 0, 1) };
  }

  const range = $derived(getRange(viewMode, thang, nam));
  const rangeDays = $derived(daysBetween(range.start, range.end));
  const ganttTasks = $derived.by(() => {
    const grouped = new SvelteMap<number, GanttPerson>();
    for (const event of events) {
      let person = grouped.get(event.quan_nhan_id);
      if (!person) {
        person = {
          ho_ten: event.ho_ten,
          cap_bac: event.cap_bac,
          don_vi: event.don_vi,
          items: [],
        };
        grouped.set(event.quan_nhan_id, person);
      }
      person.items.push(event);
    }

    const tasks: SoldierTask[] = [];
    for (const [personId, person] of grouped) {
      const items = [...person.items].sort((a, b) => a.tu_ngay.localeCompare(b.tu_ngay));
      const start = parseDate(items[0].tu_ngay);
      const end = items.reduce((latest, item) => {
        const eventEnd = addDays(parseDate(item.den_ngay), 1);
        return eventEnd > latest ? eventEnd : latest;
      }, addDays(parseDate(items[0].den_ngay), 1));
      const spanDays = daysBetween(start, end);
      const eventBars = items.map((item, index) => {
        const eventStart = parseDate(item.tu_ngay);
        const eventEnd = addDays(parseDate(item.den_ngay), 1);
        const type: EventBar['type'] = item.loai_hinh === 'PHEP' ? 'phep' : 'tranh-thu';
        return {
          id: `${personId}-${index}`,
          left: (daysBetween(start, eventStart) / spanDays) * 100,
          width: (daysBetween(eventStart, eventEnd) / spanDays) * 100,
          type,
          title: `${type === 'phep' ? 'Nghỉ phép' : 'Tranh thủ'} · ${item.tu_ngay} – ${item.den_ngay}`,
        };
      });

      tasks.push({
        id: `person-${personId}`,
        text: `${person.cap_bac} ${person.ho_ten}`.trim(),
        don_vi: person.don_vi,
        start,
        end,
        type: 'soldier',
        eventBars,
      });
    }
    return tasks;
  });
  const ganttHeight = $derived(Math.min(680, Math.max(240, ganttTasks.length * 30 + 70)));

  const miniEvents = $derived.by((): MiniEvent[] => {
    if (!rangeDays) return [];
    return events.flatMap((event, index) => {
      const start = Math.max(0, daysBetween(range.start, parseDate(event.tu_ngay)));
      const end = Math.min(rangeDays, daysBetween(range.start, addDays(parseDate(event.den_ngay), 1)));
      if (end <= start) return [];
      return [{
        id: `${event.quan_nhan_id}-${index}`,
        left: (start / rangeDays) * 100,
        width: ((end - start) / rangeDays) * 100,
        type: event.loai_hinh === 'PHEP' ? 'phep' : 'tranh-thu',
      }];
    });
  });

  $effect(() => {
    const { start, end } = getRange(viewMode, thang, nam);
    const filter = donViFilter.trim();
    let cancelled = false;
    const timer = window.setTimeout(async () => {
      loading = true;
      error = '';
      try {
        const result = await api.getGantt(dateKey(start), dateKey(addDays(end, -1)), filter);
        if (!cancelled) events = result;
      } catch (cause) {
        if (!cancelled) {
          events = [];
          error = cause instanceof Error ? cause.message : 'Không tải được dữ liệu biểu đồ.';
        }
      } finally {
        if (!cancelled) loading = false;
      }
    }, 180);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  });

  $effect(() => {
    const start = range.start;
    if (!ganttApi) return;
    const frame = requestAnimationFrame(() => {
      ganttApi?.exec('scroll-chart', { date: start });
    });
    return () => cancelAnimationFrame(frame);
  });

  function chartElement() {
    return ganttShell?.querySelector<HTMLElement>('.wx-chart');
  }

  function syncMinimap() {
    const chart = chartElement();
    if (!chart) return;
    const maxScroll = Math.max(0, chart.scrollWidth - chart.clientWidth);
    scrollPosition = maxScroll ? chart.scrollLeft / maxScroll : 0;
    viewportRatio = chart.scrollWidth ? Math.min(1, chart.clientWidth / chart.scrollWidth) : 1;
  }

  function setChartScrollFromPointer(event: PointerEvent) {
    const chart = chartElement();
    const track = minimapTrack;
    if (!chart || !track) return;
    const maxScroll = Math.max(0, chart.scrollWidth - chart.clientWidth);
    if (!maxScroll) return;
    const trackWidth = track.clientWidth;
    const thumbWidth = trackWidth * viewportRatio;
    const availableWidth = Math.max(1, trackWidth - thumbWidth);
    const pointerPosition = event.clientX - track.getBoundingClientRect().left - minimapDragOffset;
    chart.scrollLeft = (Math.max(0, Math.min(availableWidth, pointerPosition)) / availableWidth) * maxScroll;
    syncMinimap();
  }

  function handleMinimapPointerDown(event: PointerEvent) {
    if (!minimapTrack) return;
    const onThumb = event.target instanceof Element && event.target.closest('.minimap-window');
    const thumbRect = minimapThumb?.getBoundingClientRect();
    minimapDragOffset = onThumb && thumbRect
      ? event.clientX - thumbRect.left
      : (minimapTrack.clientWidth * viewportRatio) / 2;
    minimapDragging = true;
    minimapTrack.setPointerCapture(event.pointerId);
    setChartScrollFromPointer(event);
  }

  function handleMinimapPointerMove(event: PointerEvent) {
    if (minimapDragging) setChartScrollFromPointer(event);
  }

  function handleMinimapPointerUp() {
    minimapDragging = false;
  }

  function handlePointerDown(event: PointerEvent) {
    if (!(event.target instanceof Element) || !event.target.closest('.wx-scale')) return;
    event.preventDefault();
    scrubbing = { pointerId: event.pointerId, lastX: event.clientX };
    crosshair = undefined;
    if (event.currentTarget instanceof HTMLElement) {
      event.currentTarget.setPointerCapture(event.pointerId);
    }
  }

  function handlePointerMove(event: PointerEvent) {
    if (scrubbing?.pointerId === event.pointerId) {
      const delta = event.clientX - scrubbing.lastX;
      if (Math.abs(delta) >= 1) {
        ganttApi?.exec('zoom-scale', {
          dir: delta > 0 ? 1 : -1,
          ratio: Math.min(0.2, Math.max(0.01, Math.abs(delta) / 220)),
          offset: event.clientX,
        });
        scrubbing = { ...scrubbing, lastX: event.clientX };
        requestAnimationFrame(syncMinimap);
      }
      return;
    }

    const chart = chartElement();
    if (!(event.target instanceof Element) || !chart || !event.target.closest('.wx-chart')) {
      crosshair = undefined;
      return;
    }

    const chartRect = chart.getBoundingClientRect();
    const shellRect = ganttShell!.getBoundingClientRect();
    const dayCell = ganttShell!.querySelector<HTMLElement>('.wx-scale .wx-row:last-child .wx-cell');
    const cellWidth = dayCell?.getBoundingClientRect().width || 32;
    const dayIndex = Math.max(
      0,
      Math.min(rangeDays - 1, Math.floor((event.clientX - chartRect.left + chart.scrollLeft) / cellWidth)),
    );
    const date = addDays(range.start, dayIndex);
    crosshair = {
      left: event.clientX - shellRect.left,
      top: chartRect.top - shellRect.top,
      height: chart.clientHeight,
      label: new Intl.DateTimeFormat('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' }).format(date),
    };
  }

  function handlePointerUp(event: PointerEvent) {
    if (scrubbing?.pointerId === event.pointerId) scrubbing = undefined;
  }

  function handlePointerLeave() {
    if (!scrubbing) crosshair = undefined;
  }

  function handleGanttInit(instance: IApi) {
    ganttApi = instance;
    instance.on('scroll-chart', syncMinimap);
    instance.on('resize-chart', () => requestAnimationFrame(syncMinimap));
    instance.on('zoom-scale', () => requestAnimationFrame(syncMinimap));
    requestAnimationFrame(syncMinimap);
  }

  function scrollMinimapBy(amount: number) {
    const chart = chartElement();
    if (!chart) return;
    chart.scrollLeft += amount * chart.clientWidth * 0.1;
    syncMinimap();
  }
</script>

<section class="gantt-card">
  <header class="gantt-toolbar">
    <div class="title-group">
      <div>
        <p class="eyebrow">LỊCH NGHỈ</p>
        <h2>Quân số theo thời gian</h2>
      </div>
      <div class="view-switch" aria-label="Chế độ xem">
        <button type="button" class={{ active: viewMode === 'month' }} onclick={() => (viewMode = 'month')}>Tháng</button>
        <button type="button" class={{ active: viewMode === 'year' }} onclick={() => (viewMode = 'year')}>Năm</button>
      </div>
    </div>

    <div class="filters">
      {#if viewMode === 'month'}
        <label class="sr-only" for="gantt-month">Chọn tháng</label>
        <input id="gantt-month" type="month" bind:value={thang} />
      {:else}
        <label class="sr-only" for="gantt-year">Chọn năm</label>
        <select id="gantt-year" bind:value={nam}>
          {#each years as year (year)}
            <option value={year}>Năm {year}</option>
          {/each}
        </select>
      {/if}
      <label class="sr-only" for="gantt-unit">Lọc đơn vị</label>
      <input id="gantt-unit" type="search" bind:value={donViFilter} placeholder="Lọc đơn vị..." />
      <span class="loading-state" role="status">{loading ? 'Đang tải…' : ''}</span>
    </div>
  </header>

  <div class="legend" aria-label="Chú giải">
    <span><i class="legend-dot leave"></i>Nghỉ phép</span>
    <span><i class="legend-dot pass"></i>Tranh thủ</span>
    <span class="scrub-hint">Giữ và kéo trên trục ngày để co giãn thang thời gian</span>
  </div>

  {#if error}
    <p class="error-message" role="alert">{error}</p>
  {/if}

  <div
    class="gantt-shell"
    style:height="{ganttHeight}px"
    bind:this={ganttShell}
    onpointerdown={handlePointerDown}
    onpointermove={handlePointerMove}
    onpointerup={handlePointerUp}
    onpointercancel={handlePointerUp}
    onpointerleave={handlePointerLeave}
    role="region"
    aria-label="Biểu đồ lịch nghỉ quân nhân"
  >
    <Willow fonts={false}>
      <Gantt
        {columns}
        {taskTypes}
        {zoom}
        {scales}
        taskTemplate={GanttEventBars}
        tasks={ganttTasks}
        start={range.start}
        end={range.end}
        autoScale={false}
        cellWidth={viewMode === 'month' ? 32 : 18}
        cellHeight={30}
        scaleHeight={34}
        gridWidth={293}
        readonly={true}
        inclusiveEnd={false}
        init={handleGanttInit}
      />
    </Willow>

    {#if crosshair}
      <div
        class="crosshair"
        aria-hidden="true"
        style:left="{crosshair.left}px"
        style:top="{crosshair.top}px"
        style:height="{crosshair.height}px"
      >
        <span>{crosshair.label}</span>
      </div>
    {/if}
  </div>

  <footer class="minimap-footer">
    <span class="minimap-label">Tổng quan</span>
    <button type="button" class="mini-step" aria-label="Cuộn biểu đồ sang trái" onclick={() => scrollMinimapBy(-1)}>‹</button>
    <div
      bind:this={minimapTrack}
      class={['minimap-track', { dragging: minimapDragging }]}
      role="slider"
      tabindex="0"
      aria-label="Điều hướng thời gian"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(scrollPosition * 100)}
      onpointerdown={handleMinimapPointerDown}
      onpointermove={handleMinimapPointerMove}
      onpointerup={handleMinimapPointerUp}
      onpointercancel={handleMinimapPointerUp}
      onkeydown={(event) => {
        if (event.key === 'ArrowLeft') scrollMinimapBy(-1);
        if (event.key === 'ArrowRight') scrollMinimapBy(1);
      }}
    >
      <div class="minimap-events" aria-hidden="true">
        {#each miniEvents as event (event.id)}
          <span class={{ leave: event.type === 'phep', pass: event.type === 'tranh-thu' }} style:left="{event.left}%" style:width="{event.width}%"></span>
        {/each}
      </div>
      <div
        bind:this={minimapThumb}
        class="minimap-window"
        style:left="{scrollPosition * (1 - viewportRatio) * 100}%"
        style:width="{viewportRatio * 100}%"
      ></div>
    </div>
    <button type="button" class="mini-step" aria-label="Cuộn biểu đồ sang phải" onclick={() => scrollMinimapBy(1)}>›</button>
    <span class="range-label">{dateKey(range.start)} – {dateKey(addDays(range.end, -1))}</span>
  </footer>

  {#if !loading && !error && events.length === 0}
    <p class="empty-state">Không có lịch nghỉ trong khoảng thời gian này.</p>
  {/if}
</section>

<style>
  .gantt-card {
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--background);
    box-shadow: 0 1px 3px rgb(10 37 64 / 8%);
  }

  .gantt-toolbar {
    display: flex;
    min-height: 72px;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 14px 18px 10px;
    border-bottom: 1px solid var(--border);
  }

  .title-group,
  .filters,
  .view-switch,
  .legend,
  .minimap-footer {
    display: flex;
    align-items: center;
  }

  .title-group {
    gap: 20px;
  }

  .eyebrow {
    margin: 0 0 2px;
    color: var(--muted);
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.1em;
  }

  h2 {
    margin: 0;
    font-size: 17px;
    font-weight: 650;
    letter-spacing: -0.02em;
  }

  .view-switch {
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 2px;
    background: var(--muted-background);
  }

  .view-switch button,
  .mini-step {
    border: 0;
    background: transparent;
    color: var(--muted);
  }

  .view-switch button {
    min-width: 52px;
    border-radius: 4px;
    padding: 5px 9px;
    font: inherit;
    font-size: 12px;
  }

  .view-switch button:hover,
  .mini-step:hover {
    color: var(--foreground);
  }

  .view-switch button.active {
    background: var(--background);
    color: var(--foreground);
    box-shadow: 0 1px 2px rgb(10 37 64 / 10%);
  }

  .filters {
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
  }

  .filters input,
  .filters select {
    height: 34px;
    min-width: 138px;
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 0 9px;
    background: var(--background);
    font: inherit;
    font-size: 12px;
  }

  .filters input[type='search'] {
    width: 180px;
  }

  .loading-state {
    min-width: 52px;
    color: var(--muted);
    font-size: 11px;
  }

  .legend {
    min-height: 38px;
    flex-wrap: wrap;
    gap: 16px;
    padding: 5px 18px;
    color: var(--muted);
    font-size: 11px;
  }

  .legend > span:not(.scrub-hint) {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .legend-dot {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }

  .legend-dot.leave,
  .minimap-events .leave {
    background: var(--color-amber-500);
  }

  .legend-dot.pass,
  .minimap-events .pass {
    background: var(--primary);
  }

  .scrub-hint {
    margin-left: auto;
  }

  .error-message,
  .empty-state {
    margin: 0;
    padding: 10px 18px;
    color: var(--muted);
    font-size: 12px;
  }

  .error-message {
    color: var(--color-red-700);
    background: var(--color-red-50);
  }

  .gantt-shell {
    position: relative;
    min-height: 240px;
    overflow: hidden;
    touch-action: pan-y;
  }

  .crosshair {
    position: absolute;
    z-index: 20;
    width: 1px;
    border-left: 1px dashed rgb(10 37 64 / 42%);
    pointer-events: none;
  }

  .crosshair span {
    position: absolute;
    top: 4px;
    left: 0;
    transform: translateX(-50%);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 3px 6px;
    background: var(--background);
    color: var(--foreground);
    font-size: 10px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    box-shadow: 0 1px 3px rgb(10 37 64 / 10%);
  }

  .minimap-footer {
    min-height: 45px;
    gap: 8px;
    padding: 7px 14px;
    border-top: 1px solid var(--border);
    background: var(--background);
  }

  .minimap-label,
  .range-label {
    color: var(--muted);
    font-size: 10px;
    white-space: nowrap;
  }

  .minimap-label {
    width: 54px;
    font-weight: 600;
  }

  .range-label {
    min-width: 155px;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }

  .mini-step {
    width: 20px;
    height: 24px;
    border-radius: 4px;
    font-size: 18px;
    line-height: 1;
  }

  .minimap-track {
    position: relative;
    flex: 1;
    height: 20px;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 4px;
    background:
      repeating-linear-gradient(90deg, transparent 0, transparent calc(8.33% - 1px), rgb(10 37 64 / 6%) calc(8.33% - 1px), rgb(10 37 64 / 6%) 8.33%),
      var(--muted-background);
    cursor: grab;
    touch-action: none;
  }

  .minimap-track.dragging {
    cursor: grabbing;
  }

  .minimap-events,
  .minimap-window {
    position: absolute;
    inset: 0;
  }

  .minimap-events {
    opacity: 0.65;
  }

  .minimap-events span {
    position: absolute;
    top: 6px;
    height: 6px;
    min-width: 2px;
    border-radius: 3px;
  }

  .minimap-window {
    box-sizing: border-box;
    border: 1px solid var(--primary);
    border-radius: 3px;
    background: rgb(99 91 255 / 10%);
    cursor: grab;
  }

  .dragging .minimap-window {
    cursor: grabbing;
  }

  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    clip-path: inset(50%);
  }

  :global(.wx-willow-theme) {
    --wx-font-family: var(--font-sans);
    --wx-color-font: var(--foreground);
    --wx-background: var(--background);
    --wx-background-alt: var(--muted-background);
    --wx-gantt-border-color: var(--border);
    --wx-gantt-border: 1px solid var(--border);
    --wx-timescale-font-color: var(--muted);
    --wx-gantt-task-color: var(--primary);
    --wx-gantt-task-fill-color: var(--primary);
    --wx-gantt-task-border-color: var(--primary);
    --wx-gantt-summary-color: var(--muted-background);
    --wx-gantt-summary-fill-color: var(--color-slate-400);
    --wx-gantt-summary-border-color: var(--color-slate-400);
    --wx-gantt-summary-font-color: var(--foreground);
    --wx-gantt-holiday-background: var(--muted-background);
    --wx-gantt-holiday-color: var(--muted);
  }

  :global(.wx-willow-theme .wx-bar.wx-task.soldier) {
    border-color: transparent;
    background: transparent;
    box-shadow: none;
  }

  @media (max-width: 760px) {
    .gantt-toolbar {
      align-items: flex-start;
      flex-direction: column;
      padding: 12px;
    }

    .title-group {
      width: 100%;
      justify-content: space-between;
    }

    .filters {
      width: 100%;
      justify-content: flex-start;
    }

    .filters input[type='search'] {
      flex: 1;
      min-width: 120px;
    }

    .scrub-hint {
      display: none;
    }

    .range-label {
      display: none;
    }

    .gantt-shell {
      min-height: 240px;
    }
  }
</style>

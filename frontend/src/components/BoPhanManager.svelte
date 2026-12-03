<!-- File: frontend/src/components/BoPhanManager.svelte -->
<script lang="ts">
  import { onMount } from 'svelte';
  import { SvelteMap, SvelteSet } from 'svelte/reactivity';
  import { api, currentRole } from '../lib/api';

  type BoPhan = { id: number; ten_bo_phan: string };
  type Unit = { id?: number; ten_bo_phan: string; isLamThoi: boolean };

  let boPhanDB = $state<BoPhan[]>([]);
  let quanNhanList = $state<any[]>([]);
  let tenBoPhanMoi = $state('');
  let targetBoPhan = $state('');
  let showModalDieuDong = $state(false);
  let selectedIDs = $state<number[]>([]);
  let filterDonViGoc = $state('');
  let errorMsg = $state('');
  let loadError = $state('');
  let orderError = $state('');
  let isSavingOrder = $state(false);

  onMount(() => {
    void loadAll();
  });

  async function loadAll() {
    loadError = '';
    try {
      [boPhanDB, quanNhanList] = await Promise.all([api.getBoPhanList(), api.getQuanNhanList()]);
    } catch (error) {
      loadError = error instanceof Error ? error.message : 'Không tải được danh sách đơn vị.';
    }
  }

  // Chỉ lấy quân nhân đang hoạt động (không bị khóa đi công tác/chuyển đơn vị)
  const activeQuanNhan = $derived(quanNhanList.filter((q) => !q.trang_thai || q.trang_thai === 'HOAT_DONG'));

  const unitsGoc = $derived.by(() => {
    const rootUnits = new SvelteSet<string>();
    for (const q of activeQuanNhan) {
      const name = (q.don_vi_goc || q.don_vi || '').trim();
      if (name) rootUnits.add(name);
    }

    return boPhanDB.filter((unit) => rootUnits.has(unit.ten_bo_phan)).map((unit) => unit.ten_bo_phan);
  });

  const unitsHienTai = $derived.by(() => {
    const rootUnits = new SvelteSet(unitsGoc);
    const map = new SvelteMap<string, Unit>();
    for (const bp of boPhanDB) {
      if (bp.ten_bo_phan) {
        const isLamThoi = !rootUnits.has(bp.ten_bo_phan);
        map.set(bp.ten_bo_phan, { id: bp.id, ten_bo_phan: bp.ten_bo_phan, isLamThoi });
      }
    }
    for (const q of activeQuanNhan) {
      const ht = (q.don_vi_thuc_te || q.don_vi_goc || q.don_vi || '').trim();
      if (ht && !map.has(ht)) {
        map.set(ht, { ten_bo_phan: ht, isLamThoi: !rootUnits.has(ht) });
      }
    }

    return Array.from(map.values());
  });

  const ungVienList = $derived(activeQuanNhan.filter((q) => {
    const bpThucTe = q.don_vi_thuc_te || q.don_vi_goc || q.don_vi;
    const bpGoc = q.don_vi_goc || q.don_vi;
    return bpThucTe !== targetBoPhan && (!filterDonViGoc || bpGoc === filterDonViGoc);
  }));

  async function themBoPhan() {
    if (!tenBoPhanMoi.trim()) return;
    try {
      const res = await fetch('/api/bophan', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-User-Role': $currentRole },
        body: JSON.stringify({ ten_bo_phan: tenBoPhanMoi.trim() }),
      });
      if (!res.ok) {
        const err = await res.json();
        alert(err.error || 'Lỗi thêm bộ phận');
        return;
      }
      tenBoPhanMoi = '';
      await loadAll();
    } catch (error) {
      loadError = error instanceof Error ? error.message : 'Không thể thêm bộ phận.';
    }
  }

  async function suaTenBoPhan(unit: Unit) {
    if (!unit.id) {
      alert('Đơn vị này phiên tự động từ dữ liệu gốc quân nhân. Hãy sửa trong hồ sơ quân nhân.');
      return;
    }
    const tenMoi = prompt('Nhập tên mới cho bộ phận:', unit.ten_bo_phan);
    if (!tenMoi || !tenMoi.trim() || tenMoi.trim() === unit.ten_bo_phan) return;
    const res = await fetch(`/api/bophan/${unit.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', 'X-User-Role': $currentRole },
      body: JSON.stringify({ ten_bo_phan: tenMoi.trim() }),
    });
    if (!res.ok) {
      const err = await res.json();
      alert(err.error || 'Lỗi sửa tên bộ phận');
      return;
    }
    await loadAll();
  }

  async function xoaBoPhan(unit: Unit) {
    if (!unit.id) return;
    if (!confirm(`Xác nhận xóa bộ phận "${unit.ten_bo_phan}"? (Quân nhân tại đây sẽ tự trả về đơn vị gốc)`)) return;
    const res = await fetch(`/api/bophan/${unit.id}`, {
      method: 'DELETE',
      headers: { 'X-User-Role': $currentRole },
    });
    if (!res.ok) {
      const err = await res.json();
      alert(err.error || 'Lỗi xóa bộ phận');
      return;
    }
    await loadAll();
  }

  async function moveUnit(unitName: string, direction: -1 | 1, visibleNames: string[]) {
    if (isSavingOrder) return;
    const visibleIndex = visibleNames.indexOf(unitName);
    const nextName = visibleNames[visibleIndex + direction];
    if (visibleIndex < 0 || !nextName) return;

    const currentIndex = boPhanDB.findIndex((unit) => unit.ten_bo_phan === unitName);
    const nextIndex = boPhanDB.findIndex((unit) => unit.ten_bo_phan === nextName);
    if (currentIndex < 0 || nextIndex < 0) {
      orderError = 'Không tìm thấy đơn vị trong danh sách thứ tự. Hãy tải lại trang.';
      return;
    }

    const previous = boPhanDB;
    const next = [...previous];
    [next[currentIndex], next[nextIndex]] = [next[nextIndex], next[currentIndex]];
    boPhanDB = next;
    orderError = '';
    isSavingOrder = true;
    try {
      await api.updateBoPhanOrder(next.map((unit) => unit.id));
    } catch (error) {
      boPhanDB = previous;
      orderError = error instanceof Error ? error.message : 'Không lưu được thứ tự đơn vị.';
    } finally {
      isSavingOrder = false;
    }
  }

  function moPopupDieuDong(tenBoPhan: string) {
    targetBoPhan = tenBoPhan;
    selectedIDs = [];
    errorMsg = '';
    showModalDieuDong = true;
  }

  function toggleCheck(id: number) {
    if (selectedIDs.includes(id)) {
      selectedIDs = selectedIDs.filter((x) => x !== id);
    } else {
      selectedIDs = [...selectedIDs, id];
    }
  }

  async function xacNhanDieuDong() {
    errorMsg = '';
    if (!selectedIDs.length) return;
    const res = await fetch('/api/bophan/dieu-dong', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', 'X-User-Role': $currentRole },
      body: JSON.stringify({ don_vi_moi: targetBoPhan, quan_nhan_ids: selectedIDs }),
    });
    const data = await res.json();
    if (!res.ok) {
      errorMsg = data.error;
      return;
    }
    showModalDieuDong = false;
    await loadAll();
  }

</script>

<div class="space-y-6">
  <!-- HEADER: QUẢN LÝ BỘ PHẬN / ĐƠN VỊ + THÊM BỘ PHẬN -->
  <div class="bg-white p-4 rounded-lg shadow flex flex-wrap items-center justify-between gap-4">
    <div>
      <h2 class="text-lg font-bold text-slate-800">Quản lý Bộ phận / Đơn vị</h2>
      <p class="text-xs text-slate-500">Dùng mũi tên lên/xuống để đặt thứ tự dùng chung cho các màn hình.</p>
    </div>

    {#if $currentRole !== 'viewer'}
      <div class="flex gap-2">
        <input
          type="text"
          bind:value={tenBoPhanMoi}
          placeholder="Tên bộ phận lâm thời mới..."
          class="border rounded px-3 py-1.5 text-sm w-64"
        />
        <button onclick={themBoPhan} class="bg-blue-600 text-white px-4 py-1.5 rounded text-sm font-semibold hover:bg-blue-700">
          + Thêm bộ phận
        </button>
      </div>
    {/if}
  </div>

  {#if loadError || orderError}
    <div role="alert" class="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700">
      {loadError || orderError}
    </div>
  {/if}
  {#if isSavingOrder}
    <p role="status" class="text-xs text-slate-500">Đang lưu thứ tự đơn vị...</p>
  {/if}

  <!-- BODY: CHIA 2 CỘT LỚN -->
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 items-start">
    <!-- ==================== CỘT 1: BIÊN CHẾ GỐC ==================== -->
    <div class="bg-slate-200/70 p-4 rounded-xl border border-slate-300 space-y-4">
      <div class="flex items-center justify-between border-b border-slate-300 pb-2">
        <h3 class="font-bold text-base text-slate-800 uppercase tracking-wide">1. Biên chế Gốc</h3>
        <span class="text-xs bg-slate-800 text-white px-2.5 py-0.5 rounded-full font-semibold">
          {unitsGoc.length} đơn vị
        </span>
      </div>

      <!-- Các thẻ đơn vị gốc -->
      <div class="space-y-3">
        {#each unitsGoc as unitName (unitName)}
          {@const unitPosition = unitsGoc.indexOf(unitName)}
          {@const dsGoc = activeQuanNhan.filter((q) => (q.don_vi_goc || q.don_vi) === unitName)}
          <div class="bg-white rounded-lg shadow-sm border border-slate-200 overflow-hidden">
            <div class="bg-slate-800 text-white px-3.5 py-2 flex justify-between items-center">
              <div class="flex min-w-0 items-center gap-2">
                <span class="grid size-5 shrink-0 place-items-center rounded bg-white/15 text-[11px] font-semibold">{unitPosition + 1}</span>
                <span class="truncate font-bold text-sm">{unitName}</span>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <span class="text-xs bg-slate-700 px-2 py-0.5 rounded">{dsGoc.length} đ/c</span>
                {#if $currentRole !== 'viewer'}
                  <div class="flex gap-1">
                    <button
                      type="button"
                      onclick={() => moveUnit(unitName, -1, unitsGoc)}
                      disabled={unitPosition === 0 || isSavingOrder}
                      aria-label={`Chuyển ${unitName} lên`}
                      title="Chuyển lên"
                      class="rounded border border-white/30 px-1.5 text-xs hover:bg-white/15 focus-visible:outline focus-visible:outline-2 focus-visible:outline-white disabled:cursor-not-allowed disabled:opacity-40"
                    >↑</button>
                    <button
                      type="button"
                      onclick={() => moveUnit(unitName, 1, unitsGoc)}
                      disabled={unitPosition === unitsGoc.length - 1 || isSavingOrder}
                      aria-label={`Chuyển ${unitName} xuống`}
                      title="Chuyển xuống"
                      class="rounded border border-white/30 px-1.5 text-xs hover:bg-white/15 focus-visible:outline focus-visible:outline-2 focus-visible:outline-white disabled:cursor-not-allowed disabled:opacity-40"
                    >↓</button>
                  </div>
                {/if}
              </div>
            </div>

            <ul class="p-3 space-y-1.5 text-xs max-h-60 overflow-y-auto">
              {#each dsGoc as qn (qn.id)}
                {@const noiHienTai = qn.don_vi_thuc_te || qn.don_vi_goc || qn.don_vi}
                {@const daDieuDi = noiHienTai !== unitName}
                <li class="p-2 rounded border flex justify-between items-center {daDieuDi ? 'bg-blue-50/70 border-blue-200' : 'bg-slate-50 border-slate-100'}">
                  <div>
                    <span class="font-semibold text-slate-800">{qn.cap_bac} {qn.ho_ten}</span>
                    <span class="text-slate-500 ml-1">({qn.chuc_vu})</span>
                  </div>
                  {#if daDieuDi}
                    <span class="text-[10px] font-semibold bg-blue-100 text-blue-800 px-2 py-0.5 rounded">
                      ➔ Đang ở: {noiHienTai}
                    </span>
                  {/if}
                </li>
              {/each}
            </ul>
          </div>
        {:else}
          <div class="bg-white p-8 rounded-lg text-center text-xs text-slate-400">
            Chưa có dữ liệu biên chế gốc. Hãy nhập quân số ở Tab <strong>3. Quân số</strong>.
          </div>
        {/each}
      </div>
    </div>

    <!-- ==================== CỘT 2: QUÂN SỐ HIỆN TẠI ==================== -->
    <div class="bg-emerald-50/80 p-4 rounded-xl border border-emerald-200 space-y-4">
      <div class="flex items-center justify-between border-b border-emerald-200 pb-2">
        <h3 class="font-bold text-base text-emerald-900 uppercase tracking-wide">2. Quân số Hiện tại</h3>
        <span class="text-xs bg-emerald-700 text-white px-2.5 py-0.5 rounded-full font-semibold">
          {unitsHienTai.length} bộ phận
        </span>
      </div>

      <!-- Các thẻ bộ phận hiện tại (gồm cả bộ phận lâm thời mới thêm) -->
      <div class="space-y-3">
        {#each unitsHienTai as unit (unit.ten_bo_phan)}
          {@const unitPosition = unitsHienTai.findIndex((item) => item.ten_bo_phan === unit.ten_bo_phan)}
          {@const dsHienTai = activeQuanNhan.filter((q) => (q.don_vi_thuc_te || q.don_vi_goc || q.don_vi) === unit.ten_bo_phan)}
          <div class="bg-white rounded-lg shadow-sm border {unit.isLamThoi ? 'border-emerald-400' : 'border-slate-200'} overflow-hidden">
            <div class="{unit.isLamThoi ? 'bg-emerald-800' : 'bg-slate-700'} text-white px-3.5 py-2 flex flex-wrap justify-between items-center gap-2">
              <div class="flex min-w-0 items-center gap-2">
                <span class="grid size-5 shrink-0 place-items-center rounded bg-white/15 text-[11px] font-semibold">{unitPosition + 1}</span>
                <span class="font-bold text-sm">{unit.ten_bo_phan}</span>
                <span class="text-[11px] bg-black/25 px-2 py-0.5 rounded">{dsHienTai.length} đ/c</span>
                {#if unit.isLamThoi}
                  <span class="text-[10px] bg-amber-400 text-slate-900 px-1.5 py-0.5 rounded font-bold">Lâm thời</span>
                {/if}
                {#if $currentRole !== 'viewer' && unit.id}
                  <button onclick={() => suaTenBoPhan(unit)} class="text-[11px] text-amber-200 hover:underline">Sửa</button>
                  <button onclick={() => xoaBoPhan(unit)} class="text-[11px] text-red-200 hover:underline">Xóa</button>
                {/if}
              </div>

              <div class="flex shrink-0 items-center gap-1">
                {#if $currentRole !== 'viewer'}
                  <button
                    type="button"
                    onclick={() => moveUnit(unit.ten_bo_phan, -1, unitsHienTai.map((item) => item.ten_bo_phan))}
                    disabled={unitPosition === 0 || isSavingOrder}
                    aria-label={`Chuyển ${unit.ten_bo_phan} lên`}
                    title="Chuyển lên"
                    class="rounded border border-white/30 px-1.5 text-xs hover:bg-white/15 focus-visible:outline focus-visible:outline-2 focus-visible:outline-white disabled:cursor-not-allowed disabled:opacity-40"
                  >↑</button>
                  <button
                    type="button"
                    onclick={() => moveUnit(unit.ten_bo_phan, 1, unitsHienTai.map((item) => item.ten_bo_phan))}
                    disabled={unitPosition === unitsHienTai.length - 1 || isSavingOrder}
                    aria-label={`Chuyển ${unit.ten_bo_phan} xuống`}
                    title="Chuyển xuống"
                    class="rounded border border-white/30 px-1.5 text-xs hover:bg-white/15 focus-visible:outline focus-visible:outline-2 focus-visible:outline-white disabled:cursor-not-allowed disabled:opacity-40"
                  >↓</button>
                  <button
                    onclick={() => moPopupDieuDong(unit.ten_bo_phan)}
                    class="bg-blue-600 hover:bg-blue-500 text-white px-2.5 py-1 rounded text-xs font-semibold"
                  >
                    + Thêm người vào đây
                  </button>
                {/if}
              </div>
            </div>

            <ul class="p-3 space-y-1.5 text-xs max-h-60 overflow-y-auto">
              {#each dsHienTai as qn (qn.id)}
                {@const goc = qn.don_vi_goc || qn.don_vi}
                {@const laTangCuong = goc !== unit.ten_bo_phan}
                <li class="p-2 rounded border flex justify-between items-center gap-2 {laTangCuong ? 'bg-amber-50 border-amber-300' : 'bg-slate-50 border-slate-100'}">
                  <div>
                    <span class="font-semibold text-slate-800">{qn.cap_bac} {qn.ho_ten}</span>
                    <span class="text-slate-500 ml-1">({qn.chuc_vu})</span>
                    {#if laTangCuong}
                      <span class="block text-[10px] font-semibold text-amber-800 mt-0.5">
                        ⬅ Điều động từ gốc: {goc}
                      </span>
                    {/if}
                  </div>

                  {#if laTangCuong && $currentRole !== 'viewer'}
                    <button
                      onclick={async () => {
                        selectedIDs = [qn.id];
                        targetBoPhan = goc;
                        await xacNhanDieuDong();
                      }}
                      class="text-[11px] text-blue-600 hover:underline whitespace-nowrap font-medium"
                    >
                      Trả về gốc
                    </button>
                  {/if}
                </li>
              {:else}
                <li class="text-slate-400 italic py-4 text-center">
                  Chưa có quân số. Bấm <strong>"+ Thêm người vào đây"</strong> để điều động quân nhân.
                </li>
              {/each}
            </ul>
          </div>
        {:else}
          <div class="bg-white p-8 rounded-lg text-center text-xs text-slate-400">
            Chưa có bộ phận hiện tại nào.
          </div>
        {/each}
      </div>
    </div>
  </div>
</div>

<!-- POPUP CHECKBOX CHỌN NHANH QUÂN NHÂN ĐIỀU ĐỘNG -->
{#if showModalDieuDong}
  <div class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
    <div class="bg-white rounded-lg shadow-xl max-w-xl w-full p-5 space-y-3">
      <div class="flex justify-between items-center border-b pb-2">
        <h3 class="font-bold text-base text-slate-800">
          Điều động quân nhân sang: <span class="text-blue-700">{targetBoPhan}</span>
        </h3>
        <select bind:value={filterDonViGoc} class="border rounded px-2 py-1 text-xs">
          <option value="">-- Lọc theo ĐV gốc --</option>
          {#each unitsGoc as dv (dv)}
            <option value={dv}>{dv}</option>
          {/each}
        </select>
      </div>

      <p class="text-xs text-slate-500">
        * Quân nhân được chọn sẽ cập nhật cột <strong>Hiện tại</strong> sang <strong>{targetBoPhan}</strong> và giữ nguyên <strong>Biên chế Gốc</strong>.
      </p>

      {#if errorMsg}
        <div class="bg-red-50 text-red-700 p-2 rounded text-xs font-medium border-l-4 border-red-600">⚠️ {errorMsg}</div>
      {/if}

      <div class="max-h-72 overflow-y-auto border rounded divide-y text-xs">
        {#each ungVienList as qn (qn.id)}
          <label class="flex items-center justify-between p-2.5 hover:bg-blue-50 cursor-pointer">
            <div class="flex items-center gap-2.5">
              <input type="checkbox" checked={selectedIDs.includes(qn.id)} onchange={() => toggleCheck(qn.id)} class="w-4 h-4 accent-blue-600" />
              <div>
                <div class="font-bold text-slate-800">{qn.cap_bac} {qn.ho_ten}</div>
                <div class="text-slate-500">
                  Gốc: <strong>{qn.don_vi_goc || qn.don_vi}</strong> • Hiện tại: <strong>{qn.don_vi_thuc_te || qn.don_vi_goc || qn.don_vi}</strong>
                </div>
              </div>
            </div>
          </label>
        {:else}
          <div class="p-6 text-center text-slate-400">Không có quân nhân khả dụng để điều động</div>
        {/each}
      </div>

      <div class="flex justify-between items-center pt-2">
        <span class="text-xs font-semibold text-blue-700">Đã chọn: {selectedIDs.length} đồng chí</span>
        <div class="flex gap-2">
          <button onclick={() => (showModalDieuDong = false)} class="px-4 py-1.5 rounded text-sm bg-slate-200">Đóng</button>
          <button onclick={xacNhanDieuDong} class="px-4 py-1.5 rounded text-sm bg-blue-600 text-white font-semibold">
            Xác nhận điều động
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}


<!-- File: frontend/src/components/DangKyTrinhKy.svelte -->
<script lang="ts">
  import { onMount } from 'svelte';
  import { api, currentRole, type KyNghi } from '../lib/api';

  let namFilter = $state(new Date().getFullYear());
  let kyNghiList = $state<KyNghi[]>([]);
  let activeDot = $state<KyNghi | null>(null);

  // Dữ liệu nền
  let boPhanList = $state<Array<{ id: number; ten_bo_phan: string }>>([]);
  let quanNhanList = $state<any[]>([]);

  // Modal tạo đợt mới
  let showModalTaoDot = $state(false);
  let tenDotMoi = $state('');

  // Trạng thái Accordion: lưu tên các đơn vị đang mở
  let expandedUnits = $state<Record<string, boolean>>({});

  interface DraftRow {
    db_id?: number;
    quan_nhan_id: number;
    ho_ten: string;
    cap_bac: string;
    chuc_vu: string;
    don_vi_thuc_te: string;
    don_vi_goc: string;
    nhom_quan_ly: string;
    loai_hinh: 'TRANH_THU' | 'PHEP';
    tu_ngay: string;
    den_ngay: string;
    ma_xa_noi_nghi: string;
    dia_diem_hien_thi: string;
    sdt: string;
    ly_do_ghi_chu: string;
    error?: string;
    saved?: boolean;
    phoneSaving?: boolean;
  }

  let rowsByUnit = $state<Record<string, DraftRow[]>>({});
  let isSavingAll = $state(false);
  let isLoading = $state(false);
  let loadError = $state('');
  let deletingDotId = $state<number | null>(null);

  // Modal Thêm nhanh quân nhân
  let showQuickAddModal = $state(false);
  let quickAddUnit = $state('');
  let quickSelectedIds = $state<number[]>([]);

  onMount(async () => {
    try {
      await Promise.all([loadDanhSachDot(), loadMasterData()]);
    } catch (error) {
      loadError = error instanceof Error ? error.message : 'Không tải được dữ liệu đợt nghỉ.';
    }
  });

  async function loadMasterData() {
    boPhanList = await api.getBoPhanList();
    quanNhanList = (await api.getQuanNhanList()) || [];
  }

  // Sửa lỗi lệch múi giờ UTC: định dạng YYYY-MM-DD theo giờ Việt Nam
  function formatLocalDate(d: Date): string {
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
  }

  // Tự động tính ngày Thứ 7 và Chủ Nhật gần nhất
  function getDefaultWeekend(): { sat: string; sun: string } {
    const now = new Date();
    const day = now.getDay(); // 0 = CN, 6 = T7
    const diffToSat = day === 0 ? -1 : 6 - day;
    const satDate = new Date(now);
    satDate.setDate(now.getDate() + diffToSat);
    const sunDate = new Date(satDate);
    sunDate.setDate(satDate.getDate() + 1);

    return {
      sat: formatLocalDate(satDate),
      sun: formatLocalDate(sunDate),
    };
  }

  function getWeekNumber(d: Date) {
    const firstDay = new Date(d.getFullYear(), 0, 1);
    const pastDays = Math.floor((d.getTime() - firstDay.getTime()) / 86400000);
    return Math.ceil((pastDays + firstDay.getDay() + 1) / 7);
  }

  function moModalTaoDot() {
    tenDotMoi = `Đăng ký tranh thủ phép tuần ${getWeekNumber(new Date())}`;
    showModalTaoDot = true;
  }

  async function loadDanhSachDot() {
    isLoading = true;
    loadError = '';
    try {
      const all = (await api.getKyNghiList()) || [];
      kyNghiList = all
        .filter((k) => k.ngay_tao.startsWith(String(namFilter)))
        .sort((a, b) => b.id - a.id);
    } catch (error) {
      loadError = error instanceof Error ? error.message : 'Không tải được danh sách đợt nghỉ.';
    } finally {
      isLoading = false;
    }
  }

  async function xacNhanTaoDot() {
    if (!tenDotMoi.trim()) return;
    const created = await api.createKyNghi(tenDotMoi.trim());
    showModalTaoDot = false;
    await loadDanhSachDot();
    await moChiTietDot(created);
  }

  async function xoaDot(dot: KyNghi) {
    if (!confirm(`Xác nhận xóa đợt "${dot.ten_ky_nghi}"?\nTất cả lượt đăng ký trong đợt và dữ liệu trình ký liên quan sẽ bị xóa.`)) {
      return;
    }
    deletingDotId = dot.id;
    loadError = '';
    try {
      await api.deleteKyNghi(dot.id);
      if (activeDot?.id === dot.id) activeDot = null;
      await loadDanhSachDot();
    } catch (error) {
      loadError = error instanceof Error ? error.message : 'Không thể xóa đợt đăng ký.';
    } finally {
      deletingDotId = null;
    }
  }

  async function moChiTietDot(dot: KyNghi) {
    activeDot = dot;
    const res = await api.getDanhSachTrinhKy(dot.id);
    const allSaved = [...(res.can_bo_quan_ly || []), ...(res.quan_luc_quan_ly || [])];

    const grouped: Record<string, DraftRow[]> = {};
    const allUnitNames = [
      ...new Set([
        ...boPhanList.map((b) => b.ten_bo_phan),
        ...quanNhanList.map((q) => q.don_vi_thuc_te || q.don_vi),
      ]),
    ].filter(Boolean);

    for (const u of allUnitNames) {
      grouped[u] = [];
      if (expandedUnits[u] === undefined) expandedUnits[u] = true;
    }

    for (const item of allSaved) {
      const qn = quanNhanList.find((q) => q.id === item.quan_nhan_id);
      const dvThucTe = qn?.don_vi_thuc_te || item.don_vi;
      const dvGoc = qn?.don_vi_goc || item.don_vi;
      if (!grouped[dvThucTe]) grouped[dvThucTe] = [];

      grouped[dvThucTe].push({
        db_id: item.id,
        quan_nhan_id: item.quan_nhan_id,
        ho_ten: item.ho_ten,
        cap_bac: item.cap_bac,
        chuc_vu: item.chuc_vu,
        don_vi_thuc_te: dvThucTe,
        don_vi_goc: dvGoc,
        nhom_quan_ly: item.nhom_quan_ly,
        loai_hinh: item.loai_hinh,
        tu_ngay: item.tu_ngay,
        den_ngay: item.den_ngay,
        ma_xa_noi_nghi: item.ma_xa_noi_nghi || qn?.ma_xa_que_quan || '',
        dia_diem_hien_thi: item.ten_noi_nghi || qn?.dia_chi_hien_thi || '',
        sdt: item.sdt || qn?.sdt || '',
        ly_do_ghi_chu: item.ly_do_ghi_chu || '',
        saved: true,
      });
    }

    rowsByUnit = grouped;
  }

  // Đếm tổng số dòng chưa lưu để cảnh báo nếu người dùng thoát ra ngoài
  let unsavedCount = $derived(Object.values(rowsByUnit)
    .flat()
    .filter((r) => !r.saved).length);

  function quayLaiDanhSachDot() {
    if (unsavedCount > 0) {
      if (!confirm(`Đang có ${unsavedCount} dòng chưa được lưu. Bạn có chắc chắn muốn thoát mà không lưu?`)) {
        return;
      }
    }
    activeDot = null;
    loadDanhSachDot();
  }

  function moQuickAdd(unitName: string) {
    quickAddUnit = unitName;
    quickSelectedIds = [];
    showQuickAddModal = true;
  }

  function toggleQuickSelect(id: number) {
    if (quickSelectedIds.includes(id)) {
      quickSelectedIds = quickSelectedIds.filter((x) => x !== id);
    } else {
      quickSelectedIds = [...quickSelectedIds, id];
    }
  }

  function xacNhanQuickAdd() {
    const weekend = getDefaultWeekend();
    const currentRows = rowsByUnit[quickAddUnit] || [];

    for (const id of quickSelectedIds) {
      if (currentRows.some((r) => r.quan_nhan_id === id)) continue;
      const qn = quanNhanList.find((q) => q.id === id);
      if (!qn) continue;

      currentRows.push({
        quan_nhan_id: qn.id,
        ho_ten: qn.ho_ten,
        cap_bac: qn.cap_bac,
        chuc_vu: qn.chuc_vu,
        don_vi_thuc_te: quickAddUnit,
        don_vi_goc: qn.don_vi_goc || qn.don_vi,
        nhom_quan_ly: qn.nhom_quan_ly,
        loai_hinh: 'TRANH_THU',
        tu_ngay: weekend.sat,
        den_ngay: weekend.sun,
        ma_xa_noi_nghi: qn.ma_xa_que_quan || '',
        dia_diem_hien_thi: qn.dia_chi_hien_thi || '',
        sdt: qn.sdt || '',
        ly_do_ghi_chu: '',
        saved: false,
      });
    }

    rowsByUnit[quickAddUnit] = [...currentRows];
    expandedUnits[quickAddUnit] = true;
    showQuickAddModal = false;
  }

  async function luuDongDangKy(unitName: string, idx: number) {
    if (!activeDot) return;
    const row = rowsByUnit[unitName][idx];
    row.error = '';
    if (!(await tuDongLuuSDT(row))) {
      rowsByUnit = { ...rowsByUnit };
      return;
    }
    const canGhiChu = row.loai_hinh === 'TRANH_THU'
      && coNgayHanhChinh(row.tu_ngay, row.den_ngay);
    const lyDo = row.ly_do_ghi_chu.trim();
    const soTuLyDo = lyDo ? lyDo.split(/\s+/).length : 0;
    if (canGhiChu && soTuLyDo < 3) {
      row.error = 'Tranh thủ ngày hành chính cần lý do ít nhất 3 từ';
      row.saved = false;
      rowsByUnit = { ...rowsByUnit };
      return;
    }
    if (!canGhiChu) {
      row.ly_do_ghi_chu = '';
    }

    try {
      if (row.db_id) {
        await api.deleteDangKy(row.db_id);
      }
      const created: any = await api.dangKyNghi({
        ky_nghi_id: activeDot.id,
        quan_nhan_id: row.quan_nhan_id,
        loai_hinh: row.loai_hinh,
        ma_xa_noi_nghi: row.ma_xa_noi_nghi,
        ten_noi_nghi: row.dia_diem_hien_thi,
        sdt: row.sdt,
        tu_ngay: row.tu_ngay,
        den_ngay: row.den_ngay,
        ly_do_ghi_chu: row.ly_do_ghi_chu,
      });
      row.db_id = created.id;
      row.saved = true;
    } catch (e: any) {
      row.error = e.message;
      row.saved = false;
    }
    rowsByUnit = { ...rowsByUnit };
  }

  async function tuDongLuuSDT(row: DraftRow): Promise<boolean> {
    const sdt = row.sdt.trim();
    if (!/^0\d{9}$/.test(sdt)) {
      row.error = 'Sai định dạng';
      row.saved = false;
      return false;
    }

    const quanNhan = quanNhanList.find((item) => item.id === row.quan_nhan_id);
    if (quanNhan?.sdt !== sdt) {
      row.phoneSaving = true;
      try {
        await api.updateQuanNhanPhone(row.quan_nhan_id, sdt);
        for (const other of Object.values(rowsByUnit).flat()) {
          if (other.quan_nhan_id === row.quan_nhan_id) other.sdt = sdt;
        }
        if (quanNhan) quanNhan.sdt = sdt;
      } catch (error) {
        row.error = error instanceof Error ? error.message : 'Không thể cập nhật số điện thoại.';
        row.saved = false;
        return false;
      } finally {
        row.phoneSaving = false;
      }
    }
    return true;
  }

  async function onBlurSoDienThoai(row: DraftRow) {
    row.error = '';
    await tuDongLuuSDT(row);
    rowsByUnit = { ...rowsByUnit };
  }

  // Lưu đồng loạt tất cả các dòng chưa lưu trong toàn bộ các đơn vị
  async function luuTatCa() {
    isSavingAll = true;
    for (const [unitName, rows] of Object.entries(rowsByUnit)) {
      for (let i = 0; i < rows.length; i++) {
        if (!rows[i].saved) {
          await luuDongDangKy(unitName, i);
        }
      }
    }
    isSavingAll = false;
  }

  async function xoaDong(unitName: string, idx: number) {
    const row = rowsByUnit[unitName][idx];
    if (row.db_id) {
      await api.deleteDangKy(row.db_id);
    }
    rowsByUnit[unitName] = rowsByUnit[unitName].filter((_, i) => i !== idx);
  }

  function coNgayHanhChinh(tuNgay: string, denNgay: string): boolean {
    if (!tuNgay || !denNgay || denNgay < tuNgay) return false;
    const d1 = new Date(tuNgay);
    const d2 = new Date(denNgay);
    for (let d = new Date(d1); d <= d2; d.setDate(d.getDate() + 1)) {
      const wd = d.getDay();
      if (wd !== 0 && wd !== 6) return true;
    }
    return false;
  }

  type PeriodStatus = 'empty' | 'upcoming' | 'active' | 'completed';

  function getDotStatus(dot: KyNghi): PeriodStatus {
    if (!dot.tong_nguoi) return 'empty';
    const today = formatLocalDate(new Date());
    if (dot.max_den_ngay && dot.max_den_ngay < today) return 'completed';
    if (dot.min_tu_ngay && dot.min_tu_ngay > today) return 'upcoming';
    return 'active';
  }

  function getDotStatusLabel(status: PeriodStatus) {
    const labels: Record<PeriodStatus, string> = {
      empty: 'Chưa có lượt đăng ký',
      upcoming: 'Sắp diễn ra',
      active: 'Đang diễn ra',
      completed: 'Đã kết thúc',
    };
    return labels[status];
  }

  let periodSummary = $derived(
    kyNghiList.reduce(
      (summary, dot) => ({
        registrations: summary.registrations + dot.tong_nguoi,
        upcoming: summary.upcoming + (getDotStatus(dot) === 'upcoming' ? 1 : 0),
      }),
      { registrations: 0, upcoming: 0 }
    )
  );

  let candidatesForQuickAdd = $derived(quanNhanList.filter(
    (q) =>
      (q.don_vi_thuc_te || q.don_vi) === quickAddUnit &&
      (!q.trang_thai || q.trang_thai === 'HOAT_DONG')
  ));

</script>

<!-- MÀN HÌNH 1: DANH SÁCH CÁC ĐỢT ĐĂNG KÝ -->
{#if !activeDot}
  <section class="period-panel">
    <div class="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-4">
      <div>
        <p class="mb-1 text-[10px] font-bold uppercase tracking-[0.12em] text-slate-500">Quản lý nghỉ phép</p>
        <div class="flex items-center gap-3">
          <h2 class="text-lg font-bold text-slate-800">Đợt nghỉ & trình ký</h2>
        <select bind:value={namFilter} onchange={loadDanhSachDot} class="border rounded px-3 py-1.5 text-sm font-semibold bg-slate-50">
          <option value={2025}>Năm 2025</option>
          <option value={2026}>Năm 2026</option>
          <option value={2027}>Năm 2027</option>
        </select>
        </div>
      </div>

      {#if $currentRole !== 'viewer'}
        <button onclick={moModalTaoDot} class="bg-blue-600 text-white px-4 py-2 rounded text-sm font-semibold hover:bg-blue-700">
          + Tạo đợt nghỉ
        </button>
      {/if}
    </div>

    <div class="period-summary" aria-label="Tổng quan các đợt nghỉ">
      <div class="period-metric">
        <strong>{isLoading ? '—' : kyNghiList.length}</strong>
        <span>Đợt trong năm</span>
      </div>
      <div class="period-metric">
        <strong>{isLoading ? '—' : periodSummary.registrations}</strong>
        <span>Lượt đăng ký</span>
      </div>
      <div class="period-metric">
        <strong>{isLoading ? '—' : periodSummary.upcoming}</strong>
        <span>Sắp diễn ra</span>
      </div>
    </div>

    {#if loadError}
      <div role="alert" class="flex items-center justify-between gap-3 rounded border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
        <span>{loadError}</span>
        <button onclick={loadDanhSachDot} class="font-semibold hover:underline">Thử lại</button>
      </div>
    {:else if isLoading}
      <div class="rounded border border-slate-200 bg-white px-4 py-10 text-center text-sm text-slate-500" aria-live="polite">
        Đang tải danh sách đợt nghỉ…
      </div>
    {:else if kyNghiList.length === 0}
      <div class="rounded border border-slate-200 bg-white px-4 py-10 text-center text-sm text-slate-500">
        Chưa có đợt đăng ký nào trong năm {namFilter}
      </div>
    {:else}
      <div class="period-list">
        {#each kyNghiList as dot (dot.id)}
          {@const status = getDotStatus(dot)}
          <div class="period-row">
            <button type="button" onclick={() => moChiTietDot(dot)} class="period-open">
              <span class="period-indicator period-indicator--{status}" aria-hidden="true"></span>
              <span class="period-copy">
                <span class="period-title">{dot.ten_ky_nghi}</span>
                <span class="period-date">Tạo ngày {dot.ngay_tao} · {dot.tong_nguoi} lượt đăng ký</span>
              </span>
              <span class="period-status period-status--{status}">{getDotStatusLabel(status)}</span>
              <span class="period-arrow" aria-hidden="true">→</span>
            </button>
            {#if $currentRole !== 'viewer'}
              <button
                type="button"
                onclick={() => xoaDot(dot)}
                disabled={deletingDotId === dot.id}
                class="period-delete"
                title={`Xóa đợt: ${dot.ten_ky_nghi}`}
                aria-label={`Xóa đợt: ${dot.ten_ky_nghi}`}
              >
                {deletingDotId === dot.id ? '...' : '×'}
              </button>
            {/if}
          </div>
        {/each}
      </div>
    {/if}
  </section>
<!-- MÀN HÌNH 2: CHI TIẾT BÊN TRONG 1 ĐỢT (ACCORDION LIST THEO TỪNG ĐƠN VỊ) -->
{:else}
  <div class="space-y-4">
    <!-- Thanh tiêu đề, Lưu tất cả & Xuất Excel theo đợt -->
    <div class="bg-white p-4 rounded-lg shadow flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <button onclick={quayLaiDanhSachDot} class="bg-slate-200 hover:bg-slate-300 px-3 py-1.5 rounded text-sm font-medium">
          ← Danh sách đợt
        </button>
        <div>
          <h2 class="text-lg font-bold text-slate-800">{activeDot.ten_ky_nghi}</h2>
          <div class="text-xs text-slate-500">Ngày lập: {activeDot.ngay_tao}</div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        {#if $currentRole !== 'viewer'}
          <button
            type="button"
            onclick={() => activeDot && xoaDot(activeDot)}
            disabled={activeDot ? deletingDotId === activeDot.id : true}
            class="bg-red-50 text-red-700 border border-red-200 hover:bg-red-100 px-3 py-2 rounded text-xs font-semibold"
          >
            {deletingDotId === activeDot.id ? 'Đang xóa...' : 'Xóa đợt'}
          </button>
        {/if}
        {#if $currentRole !== 'viewer' && unsavedCount > 0}
          <button
            type="button"
            onclick={luuTatCa}
            disabled={isSavingAll}
            class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded text-xs font-bold shadow animate-pulse"
          >
            {isSavingAll ? 'Đang lưu...' : `💾 Lưu tất cả (${unsavedCount} dòng chưa lưu)`}
          </button>
        {/if}
        <a href={api.getExportUrl(activeDot.id, 'CAN_BO')} class="bg-emerald-700 text-white px-3.5 py-2 rounded text-xs font-semibold hover:bg-emerald-600">
          ⬇ Xuất Excel Trình Ký (Cán bộ QL)
        </a>
        <a href={api.getExportUrl(activeDot.id, 'QUAN_LUC')} class="bg-indigo-700 text-white px-3.5 py-2 rounded text-xs font-semibold hover:bg-indigo-600">
          ⬇ Xuất Excel Trình Ký (Quân lực QL)
        </a>
      </div>
    </div>

    <!-- Accordion List theo từng Đơn vị / Bộ phận -->
    <div class="space-y-3">
      {#each Object.entries(rowsByUnit) as [unitName, rows] (unitName)}
        <div class="bg-white rounded-lg shadow border overflow-hidden">
          <!-- Header Cha: Tên Đơn vị + Nút Thêm nhanh -->
          <div class="bg-slate-800 text-white px-4 py-2.5 flex items-center justify-between">
            <button
              type="button"
              onclick={() => (expandedUnits[unitName] = !expandedUnits[unitName])}
              class="flex items-center gap-2 font-bold text-sm text-left"
            >
              <span>{expandedUnits[unitName] ? '▼' : '▶'}</span>
              <span>{unitName}</span>
              <span class="text-xs font-normal bg-slate-700 px-2 py-0.5 rounded-full">
                {rows.length} đồng chí đăng ký
              </span>
            </button>

            {#if $currentRole !== 'viewer'}
              <button
                type="button"
                onclick={() => moQuickAdd(unitName)}
                class="bg-blue-600 hover:bg-blue-500 text-white px-3 py-1 rounded text-xs font-semibold"
              >
                + Thêm nhanh quân nhân
              </button>
            {/if}
          </div>

          <!-- Nội dung Con: Bảng chi tiết từng quân nhân đăng ký -->
          {#if expandedUnits[unitName]}
            <div class="p-3 overflow-x-auto">
              {#if rows.length === 0}
                <div class="text-center text-xs text-slate-400 py-4">
                  Chưa có quân nhân nào đăng ký trong {unitName}. Bấm <strong>"+ Thêm nhanh quân nhân"</strong> để chọn người đi.
                </div>
              {:else}
                <table class="w-full text-xs border-collapse border">
                  <thead>
                    <tr class="bg-slate-100 text-slate-700">
                      <th class="border p-2 text-left min-w-[160px]">Họ và tên</th>
                      <th class="border p-2 min-w-[90px]">Cấp bậc</th>
                      <th class="border p-2 min-w-[110px]">Chức vụ</th>
                      <th class="border p-2 min-w-[110px]">TT / Phép</th>
                      <th class="border p-2 min-w-[125px]">Thời gian đi</th>
                      <th class="border p-2 min-w-[125px]">Thời gian dừng</th>
                      <th class="border p-2 min-w-[160px]">Địa điểm (Nơi ở hiện nay)</th>
                      <th class="border p-2 min-w-[105px]">Số điện thoại</th>
                      <th class="border p-2 min-w-[180px]">Ghi chú</th>
                      {#if $currentRole !== 'viewer'}
                        <th class="border p-2 min-w-[100px]">Thao tác</th>
                      {/if}
                    </tr>
                  </thead>
                  <tbody>
                    {#each rows as row, idx (row.db_id ?? row.quan_nhan_id)}
                      {@const isTangCuong = row.don_vi_goc && row.don_vi_goc !== unitName}
                        {@const canGhiChu = row.loai_hinh === 'TRANH_THU' && coNgayHanhChinh(row.tu_ngay, row.den_ngay)}
                      <tr class="{row.error ? 'bg-red-50' : row.saved ? 'bg-emerald-50/40' : 'bg-white'}">
                        <td class="border p-1.5">
                          <div class="font-bold text-slate-800">{row.ho_ten}</div>
                          {#if isTangCuong}
                            <span class="inline-block mt-0.5 px-1.5 py-0.5 rounded text-[10px] bg-amber-100 text-amber-800 font-semibold">
                              Tăng cường từ: {row.don_vi_goc}
                            </span>
                          {/if}
                          {#if row.error}
                            <div class="text-[11px] text-red-600 font-semibold mt-1">⚠️ {row.error}</div>
                          {/if}
                        </td>

                        <td class="border p-1.5 text-center">{row.cap_bac}</td>
                        <td class="border p-1.5 text-center">{row.chuc_vu}</td>

                        <td class="border p-1">
                            <select bind:value={row.loai_hinh} onchange={() => (row.saved = false)} class="w-full border rounded px-1.5 py-1 bg-white">
                            <option value="TRANH_THU">Tranh thủ</option>
                            <option value="PHEP">Nghỉ phép</option>
                          </select>
                        </td>

                        <td class="border p-1">
                          <input type="date" bind:value={row.tu_ngay} onchange={() => (row.saved = false)} class="w-full border rounded px-1.5 py-1" />
                        </td>

                        <td class="border p-1">
                          <input type="date" bind:value={row.den_ngay} onchange={() => (row.saved = false)} class="w-full border rounded px-1.5 py-1" />
                        </td>

                        <td class="border p-1">
                          <input
                            type="text"
                            bind:value={row.dia_diem_hien_thi}
                            oninput={() => (row.saved = false)}
                            placeholder="Nơi ở hiện nay..."
                            class="w-full border rounded px-1.5 py-1"
                          />
                        </td>

                        <td class="border p-1">
                          <input
                            type="tel"
                            bind:value={row.sdt}
                            oninput={() => { row.saved = false; row.error = ''; }}
                            onblur={() => onBlurSoDienThoai(row)}
                            inputmode="numeric"
                            autocomplete="tel-national"
                            maxlength="10"
                            pattern="0[0-9]{9}"
                            required
                            disabled={row.phoneSaving}
                            placeholder="Số điện thoại *"
                            aria-label={`Số điện thoại của ${row.ho_ten}`}
                            class="w-full border rounded px-1.5 py-1 invalid:border-red-400"
                          />
                        </td>

                        <td class="border p-1">
                          <input
                            type="text"
                            bind:value={row.ly_do_ghi_chu}
                            oninput={() => (row.saved = false)}
                            readonly={!canGhiChu}
                            placeholder={canGhiChu ? 'Tối thiểu 3 từ, VD: Đưa con đi khám' : 'Không bắt buộc lý do'}
                            class="w-full border rounded px-1.5 py-1 {canGhiChu ? 'bg-white' : 'bg-slate-100 text-slate-500'} {canGhiChu && row.ly_do_ghi_chu.trim().split(/\s+/).filter(Boolean).length < 3 ? 'border-amber-400 bg-amber-50/50' : ''}"
                          />
                        </td>

                       {#if $currentRole !== 'viewer'}
                          <td class="border p-1.5 text-center whitespace-nowrap space-x-1.5">
                            <button
                              type="button"
                              onclick={() => luuDongDangKy(unitName, idx)}
                              class="px-2 py-1 rounded text-[11px] font-semibold {row.saved ? 'bg-slate-200 text-slate-700' : 'bg-blue-600 text-white hover:bg-blue-700'}"
                            >
                              {row.saved ? 'Đã lưu' : 'Lưu'}
                            </button>
                            <button
                              type="button"
                              onclick={() => xoaDong(unitName, idx)}
                              class="text-red-600 hover:underline text-[11px]"
                            >
                              Xóa
                            </button>
                          </td>
                        {/if}
                      </tr>
                    {/each}
                  </tbody>
                </table>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
    </div>
  </div>
{/if}

<!-- MODAL 1: TẠO ĐỢT MỚI -->
{#if showModalTaoDot}
  <div class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
    <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-5 space-y-4">
      <h3 class="font-bold text-base text-slate-800">Tạo Đợt Đăng ký Mới</h3>
      <div>
        <label for="ten-dot-dang-ky" class="block text-xs text-slate-600 mb-1">Tên đợt đăng ký</label>
        <input id="ten-dot-dang-ky" type="text" bind:value={tenDotMoi} class="w-full border rounded px-3 py-2 text-sm font-medium" />
      </div>
      <div class="flex justify-end gap-2">
        <button onclick={() => (showModalTaoDot = false)} class="px-4 py-1.5 rounded text-sm bg-slate-200">Hủy</button>
        <button onclick={xacNhanTaoDot} class="px-4 py-1.5 rounded text-sm bg-blue-600 text-white font-semibold">Tạo đợt</button>
      </div>
    </div>
  </div>
{/if}

<!-- MODAL 2: THÊM NHANH QUÂN NHÂN (CHỈ CHỌN CHECKBOX NGƯỜI ĐI) -->
{#if showQuickAddModal}
  <div class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
    <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-5 space-y-3">
      <div class="flex justify-between items-center border-b pb-2">
        <h3 class="font-bold text-base text-slate-800">Chọn quân nhân đi — <span class="text-blue-700">{quickAddUnit}</span></h3>
        <button onclick={() => (showQuickAddModal = false)} class="text-slate-400 hover:text-slate-700 text-lg">×</button>
      </div>

      <div class="max-h-72 overflow-y-auto border rounded divide-y text-xs">
        {#each candidatesForQuickAdd as qn (qn.id)}
          {@const daCoTrongList = (rowsByUnit[quickAddUnit] || []).some((r) => r.quan_nhan_id === qn.id)}
          <label class="flex items-center justify-between p-2.5 {daCoTrongList ? 'bg-slate-100 opacity-60' : 'hover:bg-blue-50 cursor-pointer'}">
            <div class="flex items-center gap-2.5">
              <input
                type="checkbox"
                disabled={daCoTrongList}
                checked={daCoTrongList || quickSelectedIds.includes(qn.id)}
                onchange={() => toggleQuickSelect(qn.id)}
                class="w-4 h-4 accent-blue-600"
              />
              <div>
                <div class="font-bold text-slate-800">{qn.cap_bac} {qn.ho_ten}</div>
                <div class="text-slate-500">
                  {qn.chuc_vu}
                  {#if (qn.don_vi_goc || qn.don_vi) !== quickAddUnit}
                    • <span class="text-amber-700 font-medium">ĐV gốc: {qn.don_vi_goc || qn.don_vi}</span>
                  {/if}
                </div>
              </div>
            </div>
            {#if daCoTrongList}
              <span class="text-[11px] text-slate-500">Đã chọn</span>
            {/if}
          </label>
        {:else}
          <div class="p-6 text-center text-slate-400">Không có quân số thuộc bộ phận này</div>
        {/each}
      </div>

      <div class="flex justify-between items-center pt-2 border-t">
        <span class="text-xs font-semibold text-blue-700">Đang chọn: {quickSelectedIds.length} đồng chí</span>
        <div class="flex gap-2">
          <button onclick={() => (showQuickAddModal = false)} class="px-4 py-1.5 rounded text-sm bg-slate-200">Đóng</button>
          <button onclick={xacNhanQuickAdd} class="px-4 py-1.5 rounded text-sm bg-blue-600 text-white font-semibold hover:bg-blue-700">
            Thêm ({quickSelectedIds.length})
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
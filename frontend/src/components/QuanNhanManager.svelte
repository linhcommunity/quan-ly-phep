<!-- File: frontend/src/components/QuanNhanManager.svelte -->
<script lang="ts">
  import { onMount } from "svelte";
  import { api, currentRole } from "../lib/api";

  type ImportWarning = {
    dong: number;
    ho_ten: string;
    nhap_vao: string;
    trang_thai: "AUTO_FIXED" | "NOT_FOUND";
    goi_y: string;
  };

  let list = $state<any[]>([]);
  let boPhanList = $state<Array<{ id: number; ten_bo_phan: string }>>([]);
  let chiTiet = $state<any>(null);
  let namXem = $state(new Date().getFullYear());

  // Danh mục Tỉnh & Xã cho Combobox 2 cấp
  let tinhList = $state<Array<{ ma_tinh: string; ten_tinh: string }>>([]);
  let xaList = $state<Array<{ ma_xa: string; ten_xa: string }>>([]);
  let selectedMaTinh = $state("");

  // Bộ lọc & Tìm kiếm
  let filterDonVi = $state("");
  let filterTrangThai = $state("ALL"); // ALL | HOAT_DONG | LOCKED
  let searchTen = $state("");

  // Import file CSV/Excel
  let isImporting = $state(false);

  // Trạng thái Form Thêm / Sửa
  let editingId = $state<number | null>(null);
  let formQN = $state({
    ho_ten: "",
    cap_bac: "",
    chuc_vu: "",
    don_vi_goc: "",
    don_vi_thuc_te: "",
    sdt: "",
    ma_xa_que_quan: "",
    nhom_quan_ly: "QUAN_LUC",
    nhap_ngu: "",
  });

  let formMsg = $state("");
  let formError = $state("");
  let importWarnings = $state<ImportWarning[]>([]);

  // Modal Khóa / Mở khóa quân nhân
  let showLockModal = $state(false);
  let lockingQN = $state<any>(null);
  let lockForm = $state({
    trang_thai: "CONG_TAC", // CONG_TAC | CHUYEN_DON_VI | HOAT_DONG
    ly_do_khoa: "",
  });

  // Form thưởng ngày tranh thủ
  let thuongForm = $state({ so_ngay_thuong: 2, ly_do: "" });
  let thuongError = $state("");
  let thuongMessage = $state("");
  let isAdjustingBonus = $state(false);

  onMount(async () => {
    try {
      await Promise.all([loadList(), loadBoPhan(), loadTinhList()]);
    } catch (error) {
      formError =
        error instanceof Error
          ? error.message
          : "Không tải được dữ liệu quân nhân.";
    }
  });

  async function loadList() {
    list = (await api.getQuanNhanList()) || [];
  }

  async function loadBoPhan() {
    boPhanList = (await api.getBoPhanList()) || [];
  }

  async function loadTinhList() {
    tinhList = (await api.getTinhList()) || [];
  }

  async function onChangeTinh(maTinh: string, preselectMaXa = "") {
    selectedMaTinh = maTinh;
    if (!maTinh) {
      xaList = [];
      formQN.ma_xa_que_quan = "";
      return;
    }
    xaList = (await api.getXaList(maTinh)) || [];
    formQN.ma_xa_que_quan = preselectMaXa;
  }

  let donViOptions = $derived(
    [
      ...new Set([
        ...boPhanList.map((b) => b.ten_bo_phan),
        ...list.map((q) => q.don_vi_goc),
        ...list.map((q) => q.don_vi_thuc_te),
      ]),
    ].filter(Boolean),
  );

  let filteredList = $derived(
    list.filter((q) => {
      const dvGoc = q.don_vi_goc || q.don_vi || "";
      const dvThucTe = q.don_vi_thuc_te || dvGoc;
      const matchDonVi =
        !filterDonVi || dvGoc === filterDonVi || dvThucTe === filterDonVi;

      const tt = q.trang_thai || "HOAT_DONG";
      const matchTT =
        filterTrangThai === "ALL" ||
        (filterTrangThai === "HOAT_DONG" && tt === "HOAT_DONG") ||
        (filterTrangThai === "LOCKED" && tt !== "HOAT_DONG");

      const kw = searchTen.trim().toLowerCase();
      const matchTen =
        !kw ||
        q.ho_ten.toLowerCase().includes(kw) ||
        q.cap_bac.toLowerCase().includes(kw) ||
        q.chuc_vu.toLowerCase().includes(kw);

      return matchDonVi && matchTT && matchTen;
    }),
  );

  async function handleImportFile(e: Event) {
    const target = e.target as HTMLInputElement;
    const file = target.files?.[0];
    if (!file) return;
    isImporting = true;
    formMsg = "";
    formError = "";

    try {
      const data = await api.importQuanNhan(file);
      formMsg = data.message;
      importWarnings = data.warnings || [];
      await Promise.all([loadList(), loadBoPhan()]);
    } catch (err: any) {
      formError = err.message;
    } finally {
      isImporting = false;
      target.value = "";
    }
  }

  async function batDauSua(qn: any) {
    editingId = qn.id;
    const dvGoc = qn.don_vi_goc || qn.don_vi || "";
    formQN = {
      ho_ten: qn.ho_ten,
      cap_bac: qn.cap_bac,
      chuc_vu: qn.chuc_vu,
      don_vi_goc: dvGoc,
      don_vi_thuc_te: qn.don_vi_thuc_te || dvGoc,
      sdt: qn.sdt || "",
      ma_xa_que_quan: qn.ma_xa_que_quan || "",
      nhom_quan_ly: qn.nhom_quan_ly,
      nhap_ngu: qn.nhap_ngu,
    };
    formMsg = "";
    formError = "";

    // Tự động chọn đúng Tỉnh & Xã trên combobox
    if (qn.ma_tinh) {
      await onChangeTinh(qn.ma_tinh, qn.ma_xa_que_quan || "");
    } else if (qn.ma_xa_que_quan) {
      // Tra cứu ngược mã tỉnh từ API tìm kiếm hành chính
      const res = await api.searchHanhChinh(
        qn.dia_chi_hien_thi?.split(",")[0]?.trim() || "",
      );
      const found = res.find((x: any) => x.ma_xa === qn.ma_xa_que_quan);
      if (found) await onChangeTinh(found.ma_tinh, qn.ma_xa_que_quan);
    }
  }

  function huySua() {
    editingId = null;
    formQN = {
      ho_ten: "",
      cap_bac: "",
      chuc_vu: "",
      don_vi_goc: "",
      don_vi_thuc_te: "",
      sdt: "",
      ma_xa_que_quan: "",
      nhom_quan_ly: "QUAN_LUC",
      nhap_ngu: "",
    };
    selectedMaTinh = "";
    xaList = [];
  }

  async function luuQuanNhan() {
    formMsg = "";
    formError = "";
    if (
      !formQN.ho_ten.trim() ||
      !formQN.don_vi_goc.trim() ||
      !formQN.nhap_ngu.trim()
    ) {
      formError =
        "Vui lòng nhập đầy đủ Họ tên, Đơn vị gốc và Thời gian nhập ngũ (MM/YYYY)";
      return;
    }

    const nhapNgu = formQN.nhap_ngu.trim();
    if (!/^(?:0?[1-9]|1[0-2])\/\d{4}$/.test(nhapNgu)) {
      formError =
        "Thời gian nhập ngũ phải theo định dạng MM/YYYY hoặc M/YYYY (ví dụ: 09/2002 hoặc 9/2002)";
      return;
    }

    const payload = {
      ...formQN,
      nhap_ngu: nhapNgu,
      don_vi: formQN.don_vi_goc.trim(),
      don_vi_thuc_te: formQN.don_vi_thuc_te.trim() || formQN.don_vi_goc.trim(),
    };

    try {
      if (editingId) {
        await api.updateQuanNhan(editingId, payload);
        formMsg = "Đã cập nhật hồ sơ quân nhân!";
        if (chiTiet && chiTiet.id === editingId) await xemChiTiet(editingId);
      } else {
        await api.createQuanNhan(payload);
        formMsg = "Đã thêm quân nhân mới!";
      }
      huySua();
      await Promise.all([loadList(), loadBoPhan()]);
    } catch (e: any) {
      formError = e.message;
    }
  }

  async function xoaQuanNhan(qn: any) {
    if (!confirm(`Xác nhận xóa vĩnh viễn đồng chí ${qn.cap_bac} ${qn.ho_ten}?`))
      return;
    try {
      await api.deleteQuanNhan(qn.id);
      if (chiTiet && chiTiet.id === qn.id) chiTiet = null;
      if (editingId === qn.id) huySua();
      await loadList();
    } catch (e: any) {
      alert(e.message);
    }
  }

  function moModalKhoa(qn: any) {
    lockingQN = qn;
    const isLocked = qn.trang_thai && qn.trang_thai !== "HOAT_DONG";
    lockForm = {
      trang_thai: isLocked ? "HOAT_DONG" : "CONG_TAC",
      ly_do_khoa: qn.ly_do_khoa || "",
    };
    showLockModal = true;
  }

  async function xacNhanKhoa() {
    if (!lockingQN) return;
    try {
      await api.updateQuanNhanStatus(lockingQN.id, lockForm);
      showLockModal = false;
      await loadList();
      if (chiTiet && chiTiet.id === lockingQN.id)
        await xemChiTiet(lockingQN.id);
    } catch (error) {
      formError =
        error instanceof Error
          ? error.message
          : "Lỗi cập nhật trạng thái quân nhân.";
    }
  }

  async function xemChiTiet(id: number) {
    chiTiet = await api.getChiTietQuanNhan(id, namXem);
  }

  async function capNgayThuong() {
    const soNgay = Number(thuongForm.so_ngay_thuong);
    if (!chiTiet || !Number.isInteger(soNgay) || soNgay < 1 || !thuongForm.ly_do.trim()) {
      thuongError = "Nhập số ngày hợp lệ và lý do điều chỉnh.";
      return;
    }

    thuongError = "";
    thuongMessage = "";
    isAdjustingBonus = true;
    try {
      await api.thuongTranhThu({
        quan_nhan_id: chiTiet.id,
        so_ngay_thuong: soNgay,
        ly_do: thuongForm.ly_do.trim(),
      });
      thuongForm.ly_do = "";
      await xemChiTiet(chiTiet.id);
      thuongMessage = `Đã cộng ${soNgay} ngày thưởng.`;
    } catch (error) {
      thuongError = error instanceof Error ? error.message : "Không thể cộng ngày thưởng.";
    } finally {
      isAdjustingBonus = false;
    }
  }

  async function giamNgayThuong() {
    const soNgay = Number(thuongForm.so_ngay_thuong);
    if (!chiTiet || !Number.isInteger(soNgay) || soNgay < 1 || !thuongForm.ly_do.trim()) {
      thuongError = "Nhập số ngày hợp lệ và lý do điều chỉnh.";
      return;
    }
    if (soNgay > chiTiet.ngay_thuong_con_lai) {
      thuongError = "Không thể giảm nhiều hơn số ngày thưởng còn lại.";
      return;
    }
    if (!confirm(`Xác nhận giảm ${soNgay} ngày thưởng chưa sử dụng?`)) return;

    thuongError = "";
    thuongMessage = "";
    isAdjustingBonus = true;
    try {
      await api.giamThuongTranhThu({
        quan_nhan_id: chiTiet.id,
        so_ngay_thuong: soNgay,
        ly_do: thuongForm.ly_do.trim(),
      });
      thuongForm.ly_do = "";
      await xemChiTiet(chiTiet.id);
      thuongMessage = `Đã giảm ${soNgay} ngày thưởng.`;
    } catch (error) {
      thuongError = error instanceof Error ? error.message : "Không thể giảm ngày thưởng.";
    } finally {
      isAdjustingBonus = false;
    }
  }
</script>

<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
  <div class="lg:col-span-2 space-y-4">
    {#if $currentRole !== "viewer"}
      <div
        class="bg-white p-4 rounded-lg shadow border-t-4 {editingId
          ? 'border-amber-500'
          : 'border-blue-600'}"
      >
        <div class="flex flex-wrap justify-between items-center gap-2 mb-3">
          <h3 class="font-bold text-sm text-slate-800">
            {editingId
              ? `Đang sửa hồ sơ: ${formQN.ho_ten}`
              : "Thêm Quân nhân mới"}
          </h3>

          <div class="flex items-center gap-2">
            {#if editingId}
              <button
                onclick={huySua}
                class="text-xs text-slate-500 hover:text-slate-800 underline mr-2"
                >Hủy sửa</button
              >
            {/if}
            <input
              id="quan-nhan-import-file"
              type="file"
              accept=".csv,.xlsx"
              onchange={handleImportFile}
              disabled={isImporting}
              class="peer sr-only"
            />
            <label
              for="quan-nhan-import-file"
              aria-disabled={isImporting}
              title="Định dạng 10 cột: TT | Họ và tên | nhập ngũ | C.bậc | Chức vụ | Gốc | Hiện tại | Loại | Xã | Tỉnh"
              class="bg-emerald-700 text-white px-3 py-1.5 rounded text-xs font-semibold transition peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-blue-600 {isImporting
                ? 'pointer-events-none opacity-60'
                : 'cursor-pointer hover:bg-emerald-600'}"
            >
              {isImporting ? "Đang nạp..." : "⬆ Nhập từ Excel / CSV"}
            </label>
          </div>
        </div>

        {#if formError}
          <div
            class="bg-red-50 text-red-700 p-2 rounded text-xs mb-2 font-medium"
          >
            ⚠️ {formError}
          </div>
        {/if}
        {#if formMsg}
          <div
            class="bg-emerald-50 text-emerald-700 p-2 rounded text-xs mb-2 font-medium"
          >
            ✓ {formMsg}
          </div>
        {/if}
        {#if importWarnings.length > 0}
          <div
            class="bg-amber-50 border border-amber-300 rounded p-3 mb-3 text-xs space-y-1.5"
          >
            <div
              class="flex justify-between items-center font-bold text-amber-900"
            >
              <span
                >⚠️ Kết quả đối chiếu địa danh hành chính ({importWarnings.length}
                lưu ý):</span
              >
              <button
                onclick={() => (importWarnings = [])}
                class="text-slate-500 hover:underline">Đóng</button
              >
            </div>
            <ul
              class="max-h-36 overflow-y-auto space-y-1 divide-y divide-amber-200/60"
            >
              {#each importWarnings as w (w.dong)}
                <li class="pt-1 flex justify-between gap-2">
                  <span>
                    <strong>Dòng {w.dong} ({w.ho_ten}):</strong> Nhập
                    <code>"{w.nhap_vao}"</code>
                  </span>
                  <span
                    class={w.trang_thai === "AUTO_FIXED"
                      ? "text-emerald-700 font-medium"
                      : "text-red-700 font-semibold"}
                  >
                    {w.goi_y}
                  </span>
                </li>
              {/each}
            </ul>
          </div>
        {/if}
        <div class="grid grid-cols-2 md:grid-cols-4 gap-2.5 text-sm">
          <div>
            <label
              for="qn-ho-ten"
              class="block text-[11px] text-slate-500 mb-0.5">Họ và tên *</label
            >
            <input
              id="qn-ho-ten"
              bind:value={formQN.ho_ten}
              placeholder="Họ và tên"
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>
          <div>
            <label
              for="qn-cap-bac"
              class="block text-[11px] text-slate-500 mb-0.5">Cấp bậc *</label
            >
            <input
              id="qn-cap-bac"
              bind:value={formQN.cap_bac}
              placeholder="2//..."
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>
          <div>
            <label
              for="qn-chuc-vu"
              class="block text-[11px] text-slate-500 mb-0.5">Chức vụ</label
            >
            <input
              id="qn-chuc-vu"
              bind:value={formQN.chuc_vu}
              placeholder="HĐT..."
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>
          <div>
            <label
              for="qn-nhap-ngu"
              class="block text-[11px] text-slate-500 mb-0.5"
              >Nhập ngũ (tháng/năm) *</label
            >
            <input
              id="qn-nhap-ngu"
              bind:value={formQN.nhap_ngu}
              placeholder="MM/YYYY"
              inputmode="text"
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>

          <div>
            <label
              for="qn-don-vi-goc"
              class="block text-[11px] text-slate-500 mb-0.5"
              >Bộ phận Gốc *</label
            >
            <input
              id="qn-don-vi-goc"
              list="bophan-datalist"
              bind:value={formQN.don_vi_goc}
              placeholder="CHHĐ, HC..."
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>
          <div>
            <label
              for="qn-don-vi-thuc-te"
              class="block text-[11px] text-slate-500 mb-0.5"
              >Bộ phận Hiện tại</label
            >
            <input
              id="qn-don-vi-thuc-te"
              list="bophan-datalist"
              bind:value={formQN.don_vi_thuc_te}
              placeholder="Mặc định theo Gốc"
              class="w-full border rounded px-2.5 py-1.5 bg-slate-50"
            />
          </div>
          <div>
            <label for="qn-sdt" class="block text-[11px] text-slate-500 mb-0.5"
              >Số điện thoại</label
            >
            <input
              id="qn-sdt"
              bind:value={formQN.sdt}
              placeholder="098..."
              class="w-full border rounded px-2.5 py-1.5"
            />
          </div>
          <div>
            <label
              for="qn-nhom-quan-ly"
              class="block text-[11px] text-slate-500 mb-0.5"
              >Loại quản lý</label
            >
            <select
              id="qn-nhom-quan-ly"
              bind:value={formQN.nhom_quan_ly}
              class="w-full border rounded px-2 py-1.5 bg-white"
            >
              <option value="CAN_BO">Cán bộ</option>
              <option value="QUAN_LUC">Quân lực</option>
            </select>
          </div>

          <!-- Combobox 2 cấp {Tỉnh | Xã} -->
          <div class="col-span-1 md:col-span-2">
            <label for="qn-tinh" class="block text-[11px] text-slate-500 mb-0.5"
              >Tỉnh / Thành phố</label
            >
            <select
              id="qn-tinh"
              value={selectedMaTinh}
              onchange={(e) => onChangeTinh(e.currentTarget.value)}
              class="w-full border rounded px-2.5 py-1.5 bg-white"
            >
              <option value="">-- Chọn Tỉnh / Thành phố --</option>
              {#each tinhList as t (t.ma_tinh)}
                <option value={t.ma_tinh}>{t.ten_tinh}</option>
              {/each}
            </select>
          </div>

          <div class="col-span-1 md:col-span-2">
            <label for="qn-xa" class="block text-[11px] text-slate-500 mb-0.5"
              >Phường / Xã</label
            >
            <select
              id="qn-xa"
              bind:value={formQN.ma_xa_que_quan}
              disabled={!selectedMaTinh}
              class="w-full border rounded px-2.5 py-1.5 bg-white disabled:bg-slate-100"
            >
              <option value="">-- Chọn Phường / Xã --</option>
              {#each xaList as x (x.ma_xa)}
                <option value={x.ma_xa}>{x.ten_xa} ({x.ma_xa})</option>
              {/each}
            </select>
          </div>
        </div>

        <datalist id="bophan-datalist">
          {#each donViOptions as dv (dv)}
            <option value={dv}>{dv}</option>
          {/each}
        </datalist>

        <div class="mt-3 flex gap-2">
          <button
            onclick={luuQuanNhan}
            class="{editingId
              ? 'bg-amber-600 hover:bg-amber-700'
              : 'bg-blue-600 hover:bg-blue-700'} text-white px-4 py-1.5 rounded text-sm font-medium transition"
          >
            {editingId ? "Cập nhật quân nhân" : "+ Lưu quân nhân"}
          </button>
          {#if editingId}
            <button
              onclick={huySua}
              class="bg-slate-200 text-slate-700 px-3 py-1.5 rounded text-sm hover:bg-slate-300"
              >Hủy</button
            >
          {/if}
        </div>
      </div>
    {/if}

    <!-- Bảng danh sách quân số -->
    <div class="bg-white p-4 rounded-lg shadow">
      <div class="flex flex-wrap justify-between items-center gap-2 mb-3">
        <h3 class="font-bold text-sm text-slate-800">
          Danh sách Quân số ({filteredList.length}/{list.length})
        </h3>
        <div class="flex flex-wrap gap-2">
          <select
            bind:value={filterDonVi}
            class="border rounded px-2.5 py-1 text-xs bg-white"
          >
            <option value="">-- Tất cả đơn vị / bộ phận --</option>
            {#each donViOptions as dv (dv)}
              <option value={dv}>{dv}</option>
            {/each}
          </select>
          <select
            bind:value={filterTrangThai}
            class="border rounded px-2.5 py-1 text-xs bg-white"
          >
            <option value="ALL">Tất cả trạng thái</option>
            <option value="HOAT_DONG">Đang công tác tại ĐV</option>
            <option value="LOCKED">Đã khóa (Công tác / Chuyển ĐV)</option>
          </select>
          <input
            type="text"
            bind:value={searchTen}
            placeholder="Tìm tên, cấp bậc, chức vụ..."
            class="border rounded px-2.5 py-1 text-xs w-44"
          />
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-xs border-collapse border">
          <thead>
            <tr class="bg-slate-100">
              <th class="border p-2 text-left">Họ và tên</th>
              <th class="border p-2">C.bậc / Chức vụ</th>
              <th class="border p-2">Gốc / Hiện tại</th>
              <th class="border p-2">Nhập ngũ</th>
              <th class="border p-2">Loại</th>
              {#if $currentRole !== "viewer"}
                <th class="border p-2">Thao tác</th>
              {/if}
            </tr>
          </thead>
          <tbody>
            {#each filteredList as qn (qn.id)}
              {@const dvGoc = qn.don_vi_goc || qn.don_vi}
              {@const dvHienTai = qn.don_vi_thuc_te || dvGoc}
              {@const isLocked = qn.trang_thai && qn.trang_thai !== "HOAT_DONG"}
              <tr
                class="{isLocked
                  ? 'bg-slate-100 text-slate-500'
                  : 'hover:bg-blue-50'} {chiTiet?.id === qn.id
                  ? 'bg-blue-50/80'
                  : ''}"
              >
                <td class="border p-2">
                  <button
                    type="button"
                    onclick={() => xemChiTiet(qn.id)}
                    class="font-semibold {isLocked
                      ? 'line-through text-slate-600'
                      : 'text-blue-700'} hover:underline text-left"
                  >
                    {qn.ho_ten}
                  </button>
                  {#if isLocked}
                    <div class="text-[10px] font-semibold text-red-600 mt-0.5">
                      🔒 {qn.trang_thai === "CONG_TAC"
                        ? "Đi công tác"
                        : "Chuyển đơn vị"}
                      {qn.ly_do_khoa ? `(${qn.ly_do_khoa})` : ""}
                    </div>
                  {:else}
                    <div class="text-[11px] text-slate-500">
                      {qn.dia_chi_hien_thi || "Chưa rõ quê quán"}
                    </div>
                  {/if}
                </td>
                <td class="border p-2 text-center"
                  >{qn.cap_bac} • {qn.chuc_vu}</td
                >
                <td class="border p-2 text-center">
                  <div class="font-medium">{dvGoc}</div>
                  {#if dvGoc !== dvHienTai}
                    <span
                      class="inline-block mt-0.5 px-1.5 py-0.5 rounded text-[10px] bg-amber-100 text-amber-800 font-medium"
                    >
                      Hiện tại: {dvHienTai}
                    </span>
                  {/if}
                </td>
                <td class="border p-2 text-center">{qn.nhap_ngu}</td>
                <td class="border p-2 text-center">
                  <span
                    class="px-1.5 py-0.5 rounded text-[11px] {qn.nhom_quan_ly ===
                    'CAN_BO'
                      ? 'bg-purple-100 text-purple-800'
                      : 'bg-slate-200 text-slate-700'}"
                  >
                    {qn.nhom_quan_ly === "CAN_BO" ? "Cán bộ" : "Quân lực"}
                  </span>
                </td>
                {#if $currentRole !== "viewer"}
                  <td
                    class="border p-2 text-center whitespace-nowrap space-x-2"
                  >
                    <button
                      onclick={() => batDauSua(qn)}
                      class="text-amber-600 hover:underline font-medium"
                      >Sửa</button
                    >
                    <button
                      onclick={() => moModalKhoa(qn)}
                      class="text-slate-700 hover:underline font-medium"
                    >
                      {isLocked ? "Mở khóa" : "Khóa"}
                    </button>
                    <button
                      onclick={() => xoaQuanNhan(qn)}
                      class="text-red-600 hover:underline font-medium"
                      >Xóa</button
                    >
                  </td>
                {/if}
              </tr>
            {:else}
              <tr
                ><td colspan="6" class="p-6 text-center text-slate-400"
                  >Không tìm thấy quân nhân phù hợp</td
                ></tr
              >
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  </div>

  <!-- Cột phải: Chi tiết Phép năm, Ngày hành chính & Thưởng tranh thủ -->
  <div class="bg-white p-4 rounded-lg shadow h-fit sticky top-4">
    {#if chiTiet}
      <div class="border-b pb-3 mb-3 flex justify-between items-start">
        <div>
          <div class="text-xs text-slate-500">
            Gốc: {chiTiet.don_vi_goc || chiTiet.don_vi} • Nhập ngũ: {chiTiet.nhap_ngu}
            ({chiTiet.tham_nien_nam} năm)
          </div>
          <h3 class="text-lg font-bold text-slate-800 mt-0.5">
            {chiTiet.cap_bac}
            {chiTiet.ho_ten}
          </h3>
          <div class="text-xs text-slate-600">{chiTiet.dia_chi_hien_thi}</div>
        </div>
        <select
          bind:value={namXem}
          onchange={() => xemChiTiet(chiTiet.id)}
          class="border rounded px-2 py-1 text-xs"
        >
          <option value={2025}>2025</option>
          <option value={2026}>2026</option>
          <option value={2027}>2027</option>
        </select>
      </div>

      <div class="grid grid-cols-2 gap-3 mb-4">
        <div class="bg-amber-50 border border-amber-200 p-3 rounded">
          <div class="text-xs text-amber-800 font-medium">
            Quỹ Phép Năm {namXem}
          </div>
          <div class="text-xl font-bold text-amber-900 mt-1">
            {chiTiet.da_nghi_phep} / {chiTiet.tong_phep_nam}
            <span class="text-xs font-normal">ngày</span>
          </div>
          <div class="text-[11px] text-amber-700 mt-1">
            ({chiTiet.phep_tham_nien} thâm niên + {chiTiet.phep_duong_di} đi đường)
          </div>
        </div>

        <div class="bg-blue-50 border border-blue-200 p-3 rounded">
          <div class="text-xs text-blue-800 font-medium">Tranh thủ ngày HC</div>
          <div class="text-xl font-bold text-blue-900 mt-1">
            {chiTiet.ngay_tranh_thu_hanh_chinh}
            <span class="text-xs font-normal">ngày (T2–T6)</span>
          </div>
          <div class="text-[11px] text-blue-700 mt-1">
            Thưởng còn lại: <strong>+{chiTiet.ngay_thuong_con_lai} ngày</strong>
          </div>
        </div>
      </div>

      <!-- Thưởng thêm ngày tranh thủ -->
      {#if $currentRole !== "viewer"}
        <div class="bg-slate-50 p-3 rounded border mb-4">
          <div class="text-xs font-bold text-slate-700 mb-2">
            Điều chỉnh ngày thưởng tranh thủ
          </div>
          <div class="flex gap-2 mb-2">
            <input
              type="number"
              min="1"
              max="15"
              bind:value={thuongForm.so_ngay_thuong}
              class="w-16 border rounded px-2 py-1 text-xs"
            />
            <input
              type="text"
              bind:value={thuongForm.ly_do}
              placeholder="Lý do điều chỉnh..."
              class="flex-1 border rounded px-2 py-1 text-xs"
            />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <button
              type="button"
              onclick={capNgayThuong}
              disabled={isAdjustingBonus}
              class="bg-slate-800 text-white py-1.5 rounded text-xs hover:bg-slate-700 disabled:opacity-50"
            >
              Cộng ngày
            </button>
            <button
              type="button"
              onclick={giamNgayThuong}
              disabled={isAdjustingBonus || chiTiet.ngay_thuong_con_lai < Number(thuongForm.so_ngay_thuong)}
              class="bg-red-700 text-white py-1.5 rounded text-xs hover:bg-red-600 disabled:cursor-not-allowed disabled:opacity-50"
            >
              Giảm ngày còn lại
            </button>
          </div>
          <p class="mt-1 text-[10px] text-slate-500">Chỉ giảm được số ngày thưởng chưa sử dụng.</p>
          {#if thuongError}
            <p role="alert" class="mt-2 text-xs text-red-700">{thuongError}</p>
          {/if}
          {#if thuongMessage}
            <p role="status" class="mt-2 text-xs text-emerald-700">{thuongMessage}</p>
          {/if}
        </div>
      {/if}

      <!-- Lịch sử nghỉ trong năm -->
      <h4 class="text-xs font-bold text-slate-700 mb-2">
        Lịch sử nghỉ năm {namXem}
      </h4>
      <div class="space-y-2 max-h-64 overflow-y-auto">
        {#each chiTiet.lich_su_nghi || [] as ls (ls.id)}
          <div class="border rounded p-2 text-xs">
            <div class="flex justify-between font-semibold">
              <span
                class={ls.loai_hinh === "PHEP"
                  ? "text-amber-700"
                  : "text-blue-700"}
              >
                {ls.loai_hinh === "PHEP" ? "Nghỉ phép" : "Tranh thủ"} ({ls.tong_so_ngay}
                ngày)
              </span>
              <span>{ls.tu_ngay} → {ls.den_ngay}</span>
            </div>
            <div class="text-slate-500 mt-0.5">{ls.ly_do_ghi_chu}</div>
          </div>
        {:else}
          <div class="text-xs text-slate-400">
            Chưa có dữ liệu nghỉ trong năm {namXem}
          </div>
        {/each}
      </div>
        {:else}
      <div class="space-y-4">
        <div class="border-b pb-2.5">
          <h3 class="font-bold text-base text-slate-800">Tổng hợp Quân số Đơn vị</h3>
          <p class="text-xs text-slate-500">Bấm vào tên bất kỳ quân nhân nào ở bảng bên trái để xem chi tiết phép năm & thưởng tranh thủ.</p>
        </div>

        <!-- Thống kê nhanh 4 chỉ số quân số -->
        <div class="grid grid-cols-2 gap-2.5 text-xs">
          <div class="bg-slate-50 border rounded p-3">
            <div class="text-slate-500">Tổng quân số quản lý</div>
            <div class="text-xl font-bold text-slate-800 mt-0.5">{list.length} <span class="text-xs font-normal">đ/c</span></div>
          </div>

          <div class="bg-emerald-50 border border-emerald-200 rounded p-3">
            <div class="text-emerald-700">Đang công tác tại ĐV</div>
            <div class="text-xl font-bold text-emerald-800 mt-0.5">
              {list.filter((q) => !q.trang_thai || q.trang_thai === 'HOAT_DONG').length} <span class="text-xs font-normal">đ/c</span>
            </div>
          </div>

          <div class="bg-amber-50 border border-amber-200 rounded p-3">
            <div class="text-amber-800">Đang điều động lâm thời</div>
            <div class="text-xl font-bold text-amber-900 mt-0.5">
              {list.filter((q) => (!q.trang_thai || q.trang_thai === 'HOAT_DONG') && (q.don_vi_thuc_te || q.don_vi) !== (q.don_vi_goc || q.don_vi)).length}
              <span class="text-xs font-normal">đ/c</span>
            </div>
          </div>

          <div class="bg-red-50 border border-red-200 rounded p-3">
            <div class="text-red-700">Đi công tác / Chuyển ĐV</div>
            <div class="text-xl font-bold text-red-800 mt-0.5">
              {list.filter((q) => q.trang_thai && q.trang_thai !== 'HOAT_DONG').length} <span class="text-xs font-normal">đ/c</span>
            </div>
          </div>
        </div>

        <!-- Phân bổ theo nhóm trình ký -->
        <div class="bg-slate-50 border rounded p-3 text-xs space-y-2">
          <div class="font-bold text-slate-700">Phân loại diện quản lý ký duyệt:</div>
          <div class="flex justify-between">
            <span class="text-slate-600">• Diện Cán bộ quản lý:</span>
            <strong>{list.filter((q) => q.nhom_quan_ly === 'CAN_BO').length} đồng chí</strong>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-600">• Diện Quân lực quản lý:</span>
            <strong>{list.filter((q) => q.nhom_quan_ly !== 'CAN_BO').length} đồng chí</strong>
          </div>
        </div>

        <!-- Gợi ý thao tác nhanh -->
        <div class="bg-blue-50/70 border border-blue-200 rounded p-3 text-xs text-blue-900 space-y-1">
          <div class="font-bold">💡 Hướng dẫn tra cứu nhanh:</div>
          <p>• Bấm trực tiếp vào <strong>Họ và tên</strong> quân nhân để xem số ngày phép đã nghỉ, ngày tranh thủ trùng ngày hành chính và cấp thưởng ngày nghỉ.</p>
          <p>• Dùng nút <strong>Khóa</strong> đối với quân nhân đi học, đi công tác dài ngày hoặc chuyển đơn vị.</p>
        </div>
      </div>
    {/if}

  </div>
</div>

<!-- MODAL KHÓA / MỞ KHÓA QUÂN NHÂN -->
{#if showLockModal && lockingQN}
  <div
    class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4"
  >
    <div class="bg-white rounded-lg shadow-xl max-w-md w-full p-5 space-y-4">
      <h3 class="font-bold text-base text-slate-800">
        Cập nhật trạng thái: {lockingQN.cap_bac}
        {lockingQN.ho_ten}
      </h3>
      <div class="space-y-3 text-sm">
        <div>
          <label for="qn-trang-thai" class="block text-xs text-slate-600 mb-1"
            >Trạng thái quân số</label
          >
          <select
            id="qn-trang-thai"
            bind:value={lockForm.trang_thai}
            class="w-full border rounded px-3 py-2 bg-white"
          >
            <option value="CONG_TAC"
              >Khóa — Đi công tác / Đi học dài ngày</option
            >
            <option value="CHUYEN_DON_VI">Khóa — Chuyển đơn vị khác</option>
            <option value="HOAT_DONG"
              >Mở khóa — Trở lại công tác tại đơn vị</option
            >
          </select>
        </div>
        <div>
          <label for="qn-ly-do-khoa" class="block text-xs text-slate-600 mb-1"
            >Ghi chú / Quyết định (VD: QĐ số 12 ngày 15/11)</label
          >
          <input
            id="qn-ly-do-khoa"
            type="text"
            bind:value={lockForm.ly_do_khoa}
            placeholder="Nhập lý do..."
            class="w-full border rounded px-3 py-2"
          />
        </div>
      </div>
      <div class="flex justify-end gap-2 pt-2 border-t">
        <button
          onclick={() => (showLockModal = false)}
          class="px-4 py-1.5 rounded text-sm bg-slate-200">Hủy</button
        >
        <button
          onclick={xacNhanKhoa}
          class="px-4 py-1.5 rounded text-sm bg-slate-900 text-white font-semibold"
          >Xác nhận</button
        >
      </div>
    </div>
  </div>
{/if}

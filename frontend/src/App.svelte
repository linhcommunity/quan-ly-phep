<!-- File: frontend/src/App.svelte -->
<script lang="ts">
  import { onMount } from "svelte";
  import { currentRole, api } from "./lib/api";
  import GanttDashboard from "./components/GanttDashboard.svelte";
  import DangKyTrinhKy from "./components/DangKyTrinhKy.svelte";
  import QuanNhanManager from "./components/QuanNhanManager.svelte";
  import BoPhanManager from "./components/BoPhanManager.svelte";

  let activeTab = $state<
    "dangky" | "gantt" | "quannhan" | "bophan" | "cauhinh"
  >("dangky");
  const isAdmin = $derived($currentRole === "admin");

  // Trạng thái cấu hình quy tắc động
  let maxTranhThu = $state("4");
  let chanVuotPhep = $state(true);
  let batBuocLyDoTranhThu = $state(true);

  // Cấu hình ngày đi đường theo mã tỉnh
  let maTinhInput = $state("");
  let soNgayDiDuongInput = $state(2);

  // Upload danh mục xã/tỉnh
  let csvFile = $state<FileList | undefined>();
  let configMsg = $state("");
  let configError = $state("");
  // Danh sách & form quy định thâm niên
  let thamNienList = $state<any[]>([]);
  let newThamNien = $state({ tu_nam: 0, den_nam: 14, so_ngay_phep: 20 });
  let isLoadingThamNien = $state(false);

  onMount(async () => {
    isLoadingThamNien = true;
    try {
      thamNienList = (await api.getThamNienList()) || [];
    } catch (error) {
      configError =
        error instanceof Error ? error.message : "Không tải được quy định thâm niên.";
    } finally {
      isLoadingThamNien = false;
    }
  });

  async function luuQuyTac() {
    configMsg = "";
    configError = "";
    try {
      await api.updateQuyTac({
        ma_quy_tac: "MAX_TRANH_THU",
        gia_tri: String(maxTranhThu),
        dang_kich_hoat: true,
      });
      await api.updateQuyTac({
        ma_quy_tac: "CHAN_VUOT_PHEP",
        gia_tri: String(chanVuotPhep),
        dang_kich_hoat: chanVuotPhep,
      });
      await api.updateQuyTac({
        ma_quy_tac: "BAT_BUOC_LY_DO_TRANH_THU",
        gia_tri: String(batBuocLyDoTranhThu),
        dang_kich_hoat: batBuocLyDoTranhThu,
      });
      configMsg = "Đã lưu thay đổi quy tắc nghiệp vụ thành công!";
    } catch (e: any) {
      configError = e.message;
    }
  }

  async function luuNgayDiDuong() {
    configMsg = "";
    configError = "";
    if (!maTinhInput.trim()) {
      configError = "Vui lòng nhập mã tỉnh (VD: 01, 79...)";
      return;
    }
    try {
      await api.updateQuyDinhDuongDi({
          ma_tinh: maTinhInput.trim(),
          so_ngay_di_duong: Number(soNgayDiDuongInput),
      });
      configMsg = `Đã cập nhật ngày đi đường cho mã tỉnh ${maTinhInput}: ${soNgayDiDuongInput} ngày.`;
      maTinhInput = "";
    } catch (e: any) {
      configError = e.message;
    }
  }

  async function uploadCSV() {
    configMsg = "";
    configError = "";
    if (!csvFile || !csvFile.length) {
      configError = "Vui lòng chọn file CSV trước khi tải lên";
      return;
    }
    try {
      const res: any = await api.importHanhChinhCSV(csvFile[0]);
      configMsg = res.message;
    } catch (e: any) {
      configError = e.message;
    }
  }

  async function themMucThamNien() {
    configMsg = "";
    configError = "";
    if (newThamNien.den_nam < newThamNien.tu_nam) {
      configError = "Đến năm không được nhỏ hơn Từ năm";
      return;
    }
    try {
      await api.createThamNien({
        tu_nam: Number(newThamNien.tu_nam),
        den_nam: Number(newThamNien.den_nam),
        so_ngay_phep: Number(newThamNien.so_ngay_phep),
      });
      thamNienList = (await api.getThamNienList()) || [];
      configMsg = "Đã thêm mức quy định phép theo thâm niên!";
    } catch (e: any) {
      configError = e.message;
    }
  }

  async function xoaMucThamNien(id: number) {
    try {
      await api.deleteThamNien(id);
      thamNienList = (await api.getThamNienList()) || [];
      configMsg = "Đã xóa mức quy định thâm niên.";
    } catch (e: any) {
      configError = e.message;
    }
  }
</script>

<div class="app-shell">
  <header class="app-header">
    <div class="app-topbar">
      <a class="app-brand" href="/" aria-label="Quản lý phép - Trang chủ">
        <span class="brand-mark" aria-hidden="true">HĐ</span>
        <span class="brand-copy">
          <span class="brand-overline">HĐ102</span>
          <span class="brand-name">Quản lý phép</span>
        </span>
      </a>
      <label class="role-control">
        <span>Vai trò</span>
        <select
          bind:value={$currentRole}
          onchange={() => {
            if ($currentRole !== "admin" && activeTab === "cauhinh")
              activeTab = "dangky";
          }}
        >
          <option value="admin">Quản trị</option>
          <option value="operator">Cán bộ tổng hợp</option>
          <option value="viewer">Thủ trưởng · Chỉ xem</option>
        </select>
      </label>
    </div>

    <nav class="app-nav" aria-label="Điều hướng chính">
      <button
        aria-current={activeTab === "dangky" ? "page" : undefined}
        onclick={() => (activeTab = "dangky")}
        class={{ active: activeTab === "dangky" }}
      >Đợt nghỉ</button>
      <button
        aria-current={activeTab === "gantt" ? "page" : undefined}
        onclick={() => (activeTab = "gantt")}
        class={{ active: activeTab === "gantt" }}
      >Lịch quân số</button>
      <button
        aria-current={activeTab === "quannhan" ? "page" : undefined}
        onclick={() => (activeTab = "quannhan")}
        class={{ active: activeTab === "quannhan" }}
      >Quân nhân</button>
      <button
        aria-current={activeTab === "bophan" ? "page" : undefined}
        onclick={() => (activeTab = "bophan")}
        class={{ active: activeTab === "bophan" }}
      >Đơn vị</button>
      {#if isAdmin}
        <button
          aria-current={activeTab === "cauhinh" ? "page" : undefined}
          onclick={() => (activeTab = "cauhinh")}
          class={{ active: activeTab === "cauhinh" }}
        >Cấu hình</button>
      {/if}
    </nav>
  </header>

  <!-- Khu vực hiển thị nội dung chính -->
  <main class="app-main">
    {#if activeTab === "dangky"}
      <DangKyTrinhKy />
    {:else if activeTab === "gantt"}
      <GanttDashboard />
    {:else if activeTab === "quannhan"}
      <QuanNhanManager />
    {:else if activeTab === "bophan"}
      <BoPhanManager />
    {:else if activeTab === "cauhinh"}
      <div class="max-w-3xl mx-auto space-y-6">
        {#if configMsg}
          <div
            class="bg-emerald-50 border-l-4 border-emerald-600 text-emerald-800 p-3 rounded text-sm font-medium"
          >
            ✓ {configMsg}
          </div>
        {/if}
        {#if configError}
          <div
            class="bg-red-50 border-l-4 border-red-600 text-red-800 p-3 rounded text-sm font-medium"
          >
            ⚠️ {configError}
          </div>
        {/if}

        <!-- Khối 1: Quản lý Quy tắc động -->
        <div class="bg-white p-6 rounded-lg shadow space-y-4">
          <h2 class="text-base font-bold text-slate-800 border-b pb-2">
            1. Cấu hình Quy tắc Nghiệp vụ Động
          </h2>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 items-center">
            <div>
              <label
                for="max-tranh-thu"
                class="block text-sm font-medium text-slate-700"
              >
                Trần ngày nghỉ tranh thủ liên tục (khi chưa có ngày thưởng)
              </label>
              <span class="text-xs text-slate-500"
                >Nếu vượt mức này, hệ thống sẽ tự trừ vào quỹ ngày thưởng tranh
                thủ.</span
              >
            </div>
            <div>
              <input
                id="max-tranh-thu"
                type="number"
                min="1"
                max="15"
                bind:value={maxTranhThu}
                class="border rounded px-3 py-1.5 w-28 text-sm font-semibold"
              />
              <span class="text-sm text-slate-600 ml-1">ngày</span>
            </div>
          </div>

          <div class="space-y-2 pt-2">
            <label class="flex items-center gap-2.5 text-sm cursor-pointer">
              <input
                type="checkbox"
                bind:checked={chanVuotPhep}
                class="w-4 h-4 accent-blue-600"
              />
              <span
                >Chặn không cho lưu nếu tổng số ngày nghỉ vượt quá quỹ phép năm
                của quân nhân</span
              >
            </label>

            <label class="flex items-center gap-2.5 text-sm cursor-pointer">
              <input
                type="checkbox"
                bind:checked={batBuocLyDoTranhThu}
                class="w-4 h-4 accent-blue-600"
              />
              <span
                >Bắt buộc nhập lý do / ghi chú khi đăng ký nghỉ tranh thủ</span
              >
            </label>
          </div>

          <div class="pt-2">
            <button
              onclick={luuQuyTac}
              class="bg-blue-600 text-white px-4 py-2 rounded text-sm font-medium hover:bg-blue-700"
            >
              Lưu cấu hình quy tắc
            </button>
          </div>
        </div>

        <!-- Khối mới: Quy định Ngày phép theo Thâm niên -->
        <div class="bg-white p-6 rounded-lg shadow space-y-4">
          <h2 class="text-base font-bold text-slate-800 border-b pb-2">
            Bảng Quy định Ngày phép theo Thâm niên
          </h2>
          <p class="text-xs text-slate-500">
            Hệ thống tự động lấy <code>Năm hiện tại - Năm nhập ngũ</code> để đối
            chiếu vào bảng dưới đây.
          </p>

          <!-- Form thêm mức thâm niên -->
          <div
            class="flex flex-wrap gap-3 items-end bg-slate-50 p-3 rounded border"
          >
            <div>
              <label
                for="tham-nien-tu"
                class="block text-xs text-slate-600 mb-1"
                >Từ năm (thâm niên)</label
              >
              <input
                id="tham-nien-tu"
                type="number"
                min="0"
                bind:value={newThamNien.tu_nam}
                class="border rounded px-2.5 py-1.5 text-sm w-28"
              />
            </div>
            <div>
              <label
                for="tham-nien-den"
                class="block text-xs text-slate-600 mb-1">Đến năm</label
              >
              <input
                id="tham-nien-den"
                type="number"
                min="0"
                bind:value={newThamNien.den_nam}
                class="border rounded px-2.5 py-1.5 text-sm w-28"
              />
            </div>
            <div>
              <label
                for="tham-nien-ngay-phep"
                class="block text-xs text-slate-600 mb-1"
                >Số ngày phép được hưởng</label
              >
              <input
                id="tham-nien-ngay-phep"
                type="number"
                min="1"
                bind:value={newThamNien.so_ngay_phep}
                class="border rounded px-2.5 py-1.5 text-sm w-32 font-semibold"
              />
            </div>
            <button
              onclick={themMucThamNien}
              class="bg-blue-600 text-white px-4 py-1.5 rounded text-sm font-medium hover:bg-blue-700"
            >
              + Thêm mức
            </button>
          </div>

          <!-- Bảng danh sách các mức hiện có -->
          <table class="w-full text-xs border-collapse border">
            <thead>
              <tr class="bg-slate-100">
                <th class="border p-2">Khung thâm niên công tác</th>
                <th class="border p-2">Số ngày phép tiêu chuẩn</th>
                <th class="border p-2 w-24">Thao tác</th>
              </tr>
            </thead>
            <tbody>
              {#if isLoadingThamNien}
                <tr>
                  <td colspan="3" class="p-4 text-center text-slate-400">Đang tải quy định…</td>
                </tr>
              {:else}
              {#each thamNienList as item (item.id)}
                <tr class="hover:bg-slate-50">
                  <td class="border p-2 text-center font-medium">
                    Từ <strong>{item.tu_nam}</strong> đến
                    <strong>{item.den_nam}</strong> năm
                  </td>
                  <td class="border p-2 text-center font-bold text-blue-700">
                    {item.so_ngay_phep} ngày / năm
                  </td>
                  <td class="border p-2 text-center">
                    <button
                      onclick={() => xoaMucThamNien(item.id)}
                      class="text-red-600 hover:underline"
                    >
                      Xóa
                    </button>
                  </td>
                </tr>
              {:else}
                <tr>
                  <td colspan="3" class="p-4 text-center text-slate-400"
                    >Chưa có cấu hình thâm niên</td
                  >
                </tr>
              {/each}
              {/if}
            </tbody>
          </table>
        </div>

        <!-- Khối 2: Cấu hình Ngày đi đường theo Tỉnh -->
        <div class="bg-white p-6 rounded-lg shadow space-y-4">
          <h2 class="text-base font-bold text-slate-800 border-b pb-2">
            2. Quy định Ngày đi đường theo Tỉnh/Thành phố
          </h2>
          <p class="text-xs text-slate-500">
            Nhập mã tỉnh (khớp với cột <code>ma_tinh</code> trong file CSV hành chính)
            và số ngày đi đường được cộng thêm vào phép năm.
          </p>
          <div class="flex flex-wrap gap-3 items-end">
            <div>
              <label for="ma-tinh" class="block text-xs text-slate-600 mb-1"
                >Mã Tỉnh (VD: 01, 79)</label
              >
              <input
                id="ma-tinh"
                type="text"
                bind:value={maTinhInput}
                placeholder="Mã tỉnh..."
                class="border rounded px-3 py-1.5 text-sm w-36"
              />
            </div>
            <div>
              <label
                for="so-ngay-di-duong"
                class="block text-xs text-slate-600 mb-1"
                >Số ngày đi đường</label
              >
              <input
                id="so-ngay-di-duong"
                type="number"
                min="0"
                max="10"
                bind:value={soNgayDiDuongInput}
                class="border rounded px-3 py-1.5 text-sm w-32"
              />
            </div>
            <button
              onclick={luuNgayDiDuong}
              class="bg-slate-800 text-white px-4 py-1.5 rounded text-sm hover:bg-slate-700"
            >
              Cập nhật ngày đi đường
            </button>
          </div>
        </div>

        <!-- Khối 3: Import danh mục Xã / Tỉnh mới -->
        <div class="bg-white p-6 rounded-lg shadow space-y-3">
          <h2 class="text-base font-bold text-slate-800 border-b pb-2">
            3. Nạp Danh mục Xã / Tỉnh mới (CSV)
          </h2>
          <p class="text-xs text-slate-500">
            File CSV định dạng UTF-8 gồm 5 cột: <code
              >Mã, Tên, Cấp, Mã TP, Tỉnh / Thành Phố</code
            >.
          </p>
          <div class="flex flex-wrap items-center gap-3">
            <input
              type="file"
              accept=".csv"
              bind:files={csvFile}
              class="text-sm border rounded p-1.5 bg-slate-50"
            />
            <button
              onclick={uploadCSV}
              class="bg-emerald-700 text-white px-4 py-2 rounded text-sm font-medium hover:bg-emerald-600"
            >
              Tải lên dữ liệu Xã/Tỉnh
            </button>
          </div>
        </div>
      </div>
    {/if}
  </main>
</div>

// File: frontend/src/lib/api.ts
import { writable, get } from 'svelte/store';

export type UserRole = 'admin' | 'operator' | 'viewer';
export type KyNghi = {
  id: number;
  ten_ky_nghi: string;
  ngay_tao: string;
  tong_nguoi: number;
  min_tu_ngay: string;
  max_den_ngay: string;
};
export const currentRole = writable<UserRole>('admin'); // Mặc định bản 1 người dùng là admin

const BASE_URL = '/api';

async function request<T>(endpoint: string, options: RequestInit = {}): Promise<T> {
  const role = get(currentRole);
  const headers: Record<string, string> = {
    'X-User-Role': role,
    ...(options.headers as Record<string, string>),
  };

  if (!(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json';
  }

  const res = await fetch(`${BASE_URL}${endpoint}`, { ...options, headers });
  const data = await res.json().catch(() => ({}));

  if (!res.ok) {
    throw new Error(data.error || 'Lỗi kết nối máy chủ');
  }
  return data as T;
}

export const api = {
  // Quân nhân
    // Quân nhân
  getQuanNhanList: (donVi = '') => request<any[]>(`/quannhan?don_vi=${encodeURIComponent(donVi)}`),
  getChiTietQuanNhan: (id: number, nam: number) => request<any>(`/quannhan/${id}?nam=${nam}`),
  createQuanNhan: (data: any) => request('/quannhan', { method: 'POST', body: JSON.stringify(data) }),
  updateQuanNhan: (id: number, data: any) => request(`/quannhan/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  updateQuanNhanPhone: (id: number, sdt: string) =>
    request(`/quannhan/${id}/sdt`, { method: 'PUT', body: JSON.stringify({ sdt }) }),
  deleteQuanNhan: (id: number) => request(`/quannhan/${id}`, { method: 'DELETE' }),
  updateQuanNhanStatus: (id: number, data: { trang_thai: string; ly_do_khoa: string }) =>
    request(`/quannhan/${id}/trang-thai`, { method: 'PUT', body: JSON.stringify(data) }),
  importQuanNhan: (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    return request<{ message: string; warnings: Array<{
      dong: number;
      ho_ten: string;
      nhap_vao: string;
      trang_thai: 'AUTO_FIXED' | 'NOT_FOUND';
      goi_y: string;
    }> }>('/quannhan/import', { method: 'POST', body: fd });
  },
  getBoPhanList: () => request<Array<{ id: number; ten_bo_phan: string }>>('/bophan'),
  updateBoPhanOrder: (ids: number[]) =>
    request('/bophan/order', { method: 'PUT', body: JSON.stringify({ ids }) }),
  getTinhList: () =>
    request<Array<{ ma_tinh: string; ten_tinh: string }>>('/tinh'),
  getXaList: (maTinh: string) =>
    request<Array<{ ma_xa: string; ten_xa: string }>>(`/xa?ma_tinh=${encodeURIComponent(maTinh)}`),

  // Đợt nghỉ & Đăng ký
  getKyNghiList: () => request<KyNghi[]>('/kynghi'),
  createKyNghi: (ten_ky_nghi: string) => request<KyNghi>('/kynghi', { method: 'POST', body: JSON.stringify({ ten_ky_nghi }) }),
  deleteKyNghi: (id: number) => request<{ message: string }>(`/kynghi/${id}`, { method: 'DELETE' }),
  dangKyNghi: (data: any) => request('/dang-ky', { method: 'POST', body: JSON.stringify(data) }),
  deleteDangKy: (id: number) => request(`/dang-ky/${id}`, { method: 'DELETE' }),
  thuongTranhThu: (data: any) => request('/thuong-tranh-thu', { method: 'POST', body: JSON.stringify(data) }),
  giamThuongTranhThu: (data: { quan_nhan_id: number; so_ngay_thuong: number; ly_do: string }) =>
    request('/thuong-tranh-thu/giam', { method: 'POST', body: JSON.stringify(data) }),

  // Trình ký & Xuất Excel
  getDanhSachTrinhKy: (kyNghiId: number) => request<any>(`/kynghi/${kyNghiId}/trinh-ky`),
  getExportUrl: (kyNghiId: number, nhom: 'CAN_BO' | 'QUAN_LUC') => `${BASE_URL}/kynghi/${kyNghiId}/export?nhom=${nhom}`,

  // Gantt & Địa giới hành chính
  getGantt: (tuNgay: string, denNgay: string, donVi = '') =>
    request<any[]>(`/gantt?tu_ngay=${tuNgay}&den_ngay=${denNgay}&don_vi=${encodeURIComponent(donVi)}`),
  searchHanhChinh: (q: string) => request<any[]>(`/hanh-chinh?q=${encodeURIComponent(q)}`),
  importHanhChinhCSV: (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    return request('/hanh-chinh/import', { method: 'POST', body: fd });
  },

  // Cấu hình quy tắc động
  updateQuyTac: (data: { ma_quy_tac: string; gia_tri: string; dang_kich_hoat: boolean }) =>
    request('/quy-tac', { method: 'PUT', body: JSON.stringify(data) }),
  updateQuyDinhDuongDi: (data: { ma_tinh: string; so_ngay_di_duong: number }) =>
    request('/quy-dinh/duong-di', { method: 'PUT', body: JSON.stringify(data) }),

    // Quy định thâm niên
  getThamNienList: () => request<any[]>('/quy-dinh/tham-nien'),
  createThamNien: (data: { tu_nam: number; den_nam: number; so_ngay_phep: number }) =>
    request('/quy-dinh/tham-nien', { method: 'POST', body: JSON.stringify(data) }),
  deleteThamNien: (id: number) => request(`/quy-dinh/tham-nien/${id}`, { method: 'DELETE' }),

};

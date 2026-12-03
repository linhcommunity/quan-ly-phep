// File: internal/handlers/api.go
package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"quan-ly-phep/internal/models"
	"quan-ly-phep/internal/rules"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type APIHandler struct {
	DB     *sql.DB
	Engine *rules.RuleEngine
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Middleware phân quyền đơn giản qua Header X-User-Role (Mặc định bản 1 máy là admin)
func RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := r.Header.Get("X-User-Role")
			if role == "" {
				role = "admin" // Chế độ đơn lẻ tự động quyền admin
			}
			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeError(w, http.StatusForbidden, "Tài khoản của bạn không có quyền thực hiện thao tác này")
		})
	}
}

// 1. Lấy chi tiết 1 quân nhân (Phép năm, ngày hành chính, thưởng tranh thủ)
func (h *APIHandler) GetChiTietQuanNhan(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	namStr := r.URL.Query().Get("nam")
	nam := time.Now().Year()
	if namStr != "" {
		nam, _ = strconv.Atoi(namStr)
	}

	res, err := h.Engine.GetChiTietQuanNhan(id, nam)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// 2. Đăng ký Phép / Tranh thủ (Chạy qua RuleEngine kiểm tra quy tắc)
func (h *APIHandler) PostDangKyNghi(w http.ResponseWriter, r *http.Request) {
	var req models.ChiTietDangKy
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu gửi lên không hợp lệ")
		return
	}

	if err := h.Engine.DangKyNghi(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, req)
}

// 3. Thưởng thêm ngày tranh thủ cho quân nhân
func (h *APIHandler) PostThuongTranhThu(w http.ResponseWriter, r *http.Request) {
	var req models.ThuongTranhThu
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	req.LyDo = strings.TrimSpace(req.LyDo)
	if req.QuanNhanID <= 0 || req.SoNgayThuong <= 0 || req.LyDo == "" {
		writeError(w, http.StatusBadRequest, "Quân nhân, số ngày thưởng và lý do là bắt buộc")
		return
	}
	req.NgayCap = time.Now().Format("2006-01-02")
	_, err := h.DB.Exec(`INSERT INTO Thuong_TranhThu (quan_nhan_id, so_ngay_thuong, ly_do, ngay_cap) VALUES (?, ?, ?, ?)`,
		req.QuanNhanID, req.SoNgayThuong, req.LyDo, req.NgayCap)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Đã cộng ngày thưởng tranh thủ"})
}

func (h *APIHandler) PostGiamThuongTranhThu(w http.ResponseWriter, r *http.Request) {
	var req models.ThuongTranhThu
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	req.LyDo = strings.TrimSpace(req.LyDo)
	if req.QuanNhanID <= 0 || req.SoNgayThuong <= 0 || req.LyDo == "" {
		writeError(w, http.StatusBadRequest, "Quân nhân, số ngày giảm và lý do là bắt buộc")
		return
	}

	var exists int
	if err := h.DB.QueryRow(`SELECT 1 FROM QuanNhan WHERE id = ?`, req.QuanNhanID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Không tìm thấy quân nhân")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
		SELECT id, so_ngay_thuong, so_ngay_da_dung
		FROM Thuong_TranhThu
		WHERE quan_nhan_id = ? AND so_ngay_thuong > so_ngay_da_dung
		ORDER BY id DESC`, req.QuanNhanID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	type award struct {
		id, total, used int
	}
	awards := make([]award, 0)
	balance := 0
	for rows.Next() {
		var item award
		if err := rows.Scan(&item.id, &item.total, &item.used); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		balance += item.total - item.used
		awards = append(awards, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := rows.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if balance < req.SoNgayThuong {
		writeError(w, http.StatusUnprocessableEntity, "Số ngày giảm vượt quá số ngày thưởng còn lại")
		return
	}

	remaining := req.SoNgayThuong
	for _, item := range awards {
		toReduce := item.total - item.used
		if toReduce > remaining {
			toReduce = remaining
		}
		result, err := tx.Exec(`
			UPDATE Thuong_TranhThu
			SET so_ngay_thuong = so_ngay_thuong - ?, ly_do = ly_do || ?
			WHERE id = ? AND so_ngay_thuong - so_ngay_da_dung >= ?`,
			toReduce, " [Giảm "+strconv.Itoa(toReduce)+" ngày: "+req.LyDo+"]", item.id, toReduce)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		affected, err := result.RowsAffected()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if affected != 1 {
			writeError(w, http.StatusConflict, "Số ngày thưởng vừa thay đổi, vui lòng tải lại")
			return
		}
		remaining -= toReduce
		if remaining == 0 {
			break
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Đã giảm ngày thưởng tranh thủ"})
}

// 4. Xuất 2 danh sách trình ký theo đợt nghỉ (Cán bộ quản lý vs Quân lực quản lý)
func (h *APIHandler) GetDanhSachTrinhKy(w http.ResponseWriter, r *http.Request) {
	kyNghiID := chi.URLParam(r, "kyNghiId")
	if err := h.syncBoPhanFromQuanNhan(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	rows, err := h.DB.Query(`
		SELECT c.id, c.ky_nghi_id, c.quan_nhan_id, q.ho_ten, q.cap_bac, q.chuc_vu, q.don_vi_thuc_te, q.nhom_quan_ly, COALESCE(q.sdt,''),
		       c.loai_hinh, COALESCE(h.ten_xa || ', ' || h.ten_tinh, ''), c.tu_ngay, c.den_ngay, c.tong_so_ngay, COALESCE(c.ly_do_ghi_chu,'')
		FROM ChiTiet_DangKy c
		JOIN QuanNhan q ON c.quan_nhan_id = q.id
		LEFT JOIN DanhMuc_HanhChinh h ON c.ma_xa_noi_nghi = h.ma_xa
		LEFT JOIN BoPhan bp ON bp.ten_bo_phan = COALESCE(NULLIF(q.don_vi_thuc_te, ''), q.don_vi_goc)
		WHERE c.ky_nghi_id = ?
		ORDER BY COALESCE(bp.thu_tu, 2147483647), q.don_vi_thuc_te ASC, q.id ASC`, kyNghiID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	nhomCanBo := make([]models.ChiTietDangKy, 0)
	nhomQuanLuc := make([]models.ChiTietDangKy, 0)
	for rows.Next() {
		var d models.ChiTietDangKy
		rows.Scan(&d.ID, &d.KyNghiID, &d.QuanNhanID, &d.HoTen, &d.CapBac, &d.ChucVu, &d.DonVi, &d.NhomQuanLy, &d.SDT,
			&d.LoaiHinh, &d.TenNoiNghi, &d.TuNgay, &d.DenNgay, &d.TongSoNgay, &d.LyDoGhiChu)
		if d.NhomQuanLy == "CAN_BO" {
			nhomCanBo = append(nhomCanBo, d)
		} else {
			nhomQuanLuc = append(nhomQuanLuc, d)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"can_bo_quan_ly":   nhomCanBo,
		"quan_luc_quan_ly": nhomQuanLuc,
	})
}

// 5. Cập nhật Quy tắc động (Admin)
func (h *APIHandler) PutQuyTac(w http.ResponseWriter, r *http.Request) {
	var req models.CauHinhQuyTac
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	_, err := h.DB.Exec(`UPDATE CauHinh_QuyTac SET gia_tri = ?, dang_kich_hoat = ? WHERE ma_quy_tac = ?`,
		req.GiaTri, req.DangKichHoat, req.MaQuyTac)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật quy tắc"})
}

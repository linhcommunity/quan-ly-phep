// File: internal/handlers/crud_gantt_export.go
package handlers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"quan-ly-phep/internal/export"
	"quan-ly-phep/internal/models"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

// ==================== 1. CRUD QUÂN NHÂN ====================

func (h *APIHandler) GetDanhSachQuanNhan(w http.ResponseWriter, r *http.Request) {
	donVi := r.URL.Query().Get("don_vi")
	if err := h.syncBoPhanFromQuanNhan(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	query := `
		SELECT q.id, q.ho_ten, q.cap_bac, q.chuc_vu, q.don_vi_thuc_te, q.don_vi_goc,
		       COALESCE(q.sdt,''), COALESCE(q.ma_xa_que_quan,''),
		       COALESCE(h.ten_xa || ', ' || h.ten_tinh, ''),
		       q.nhom_quan_ly, q.nhap_ngu, q.trang_thai, q.ly_do_khoa
		FROM QuanNhan q
		LEFT JOIN BoPhan bp ON bp.ten_bo_phan = COALESCE(NULLIF(q.don_vi_thuc_te, ''), q.don_vi_goc)
		LEFT JOIN DanhMuc_HanhChinh h ON q.ma_xa_que_quan = h.ma_xa`
	var args []any
	if donVi != "" {
		query += ` WHERE q.don_vi_goc = ? OR q.don_vi_thuc_te = ?`
		args = append(args, donVi, donVi)
	}
	query += ` ORDER BY COALESCE(bp.thu_tu, 2147483647), q.don_vi_goc ASC, q.id ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	list := make([]models.QuanNhan, 0)
	for rows.Next() {
		var q models.QuanNhan
		if err := rows.Scan(&q.ID, &q.HoTen, &q.CapBac, &q.ChucVu, &q.DonViThucTe,
			&q.DonViGoc, &q.SDT, &q.MaXaQueQuan, &q.DiaChiHienThi, &q.NhomQuanLy,
			&q.NhapNgu, &q.TrangThai, &q.LyDoKhoa); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		q.DonVi = q.DonViThucTe
		list = append(list, q)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *APIHandler) PostQuanNhan(w http.ResponseWriter, r *http.Request) {
	var q models.QuanNhan
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	if err := normalizeQuanNhanInput(&q); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	res, err := h.DB.Exec(`
		INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, sdt, ma_xa_que_quan, nhom_quan_ly, nhap_ngu)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		q.HoTen, q.CapBac, q.ChucVu, q.DonViGoc, q.DonViThucTe, q.SDT, q.MaXaQueQuan, q.NhomQuanLy, q.NhapNgu)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	q.ID = int(id)
	writeJSON(w, http.StatusCreated, q)
}

func (h *APIHandler) PutQuanNhan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var q models.QuanNhan
	if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	if err := normalizeQuanNhanInput(&q); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	_, err := h.DB.Exec(`
		UPDATE QuanNhan SET ho_ten=?, cap_bac=?, chuc_vu=?, don_vi_goc=?, don_vi_thuc_te=?, sdt=?, ma_xa_que_quan=?, nhom_quan_ly=?, nhap_ngu=?
		WHERE id=?`,
		q.HoTen, q.CapBac, q.ChucVu, q.DonViGoc, q.DonViThucTe, q.SDT, q.MaXaQueQuan, q.NhomQuanLy, q.NhapNgu, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật hồ sơ quân nhân"})
}

func (h *APIHandler) PutSoDienThoaiQuanNhan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		SDT string `json:"sdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	sdt := strings.TrimSpace(req.SDT)
	if len(sdt) != 10 || sdt[0] != '0' {
		writeError(w, http.StatusUnprocessableEntity, "Số điện thoại phải gồm 10 chữ số và bắt đầu bằng 0")
		return
	}
	for _, digit := range sdt {
		if digit < '0' || digit > '9' {
			writeError(w, http.StatusUnprocessableEntity, "Số điện thoại chỉ được chứa chữ số")
			return
		}
	}

	result, err := h.DB.Exec(`UPDATE QuanNhan SET sdt = ? WHERE id = ?`, sdt, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "Không tìm thấy quân nhân")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật số điện thoại quân nhân"})
}

func (h *APIHandler) DeleteQuanNhan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.DB.Exec(`DELETE FROM QuanNhan WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã xóa quân nhân"})
}

func normalizeQuanNhanInput(q *models.QuanNhan) error {
	q.HoTen = strings.TrimSpace(q.HoTen)
	q.CapBac = strings.TrimSpace(q.CapBac)
	q.ChucVu = strings.TrimSpace(q.ChucVu)
	q.DonViGoc = strings.TrimSpace(q.DonViGoc)
	if q.DonViGoc == "" {
		q.DonViGoc = strings.TrimSpace(q.DonVi)
	}
	q.DonViThucTe = strings.TrimSpace(q.DonViThucTe)
	if q.DonViThucTe == "" {
		q.DonViThucTe = q.DonViGoc
	}
	q.SDT = strings.TrimSpace(q.SDT)
	q.MaXaQueQuan = strings.TrimSpace(q.MaXaQueQuan)
	q.NhomQuanLy = strings.ToUpper(strings.TrimSpace(q.NhomQuanLy))
	q.DonVi = q.DonViThucTe

	if q.HoTen == "" || q.DonViGoc == "" {
		return fmt.Errorf("Vui lòng nhập họ tên và đơn vị gốc")
	}
	if q.NhomQuanLy == "" {
		q.NhomQuanLy = "QUAN_LUC"
	}
	if q.NhomQuanLy != "CAN_BO" && q.NhomQuanLy != "QUAN_LUC" {
		return fmt.Errorf("Loại quản lý không hợp lệ")
	}
	nhapNgu, err := normalizeNhapNgu(q.NhapNgu)
	if err != nil {
		return err
	}
	q.NhapNgu = nhapNgu
	return nil
}

// ==================== 2. IMPORT XÃ/TỈNH & CẤU HÌNH PHÉP ====================
// ImportCSVHanhChinh đọc file định dạng 5 cột: Mã, Tên, Cấp, Mã TP, Tỉnh / Thành Phố
func (h *APIHandler) ImportCSVHanhChinh(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Vui lòng chọn file danh mục xã/tỉnh")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Cho phép số cột linh hoạt nếu có dòng trống cuối file

	tx, err := h.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	stmtHanhChinh, _ := tx.Prepare(`INSERT OR REPLACE INTO DanhMuc_HanhChinh (ma_xa, ten_xa, ma_tinh, ten_tinh) VALUES (?, ?, ?, ?)`)
	stmtDuongDi, _ := tx.Prepare(`INSERT OR IGNORE INTO QuyDinh_DuongDi (ma_tinh, so_ngay_di_duong) VALUES (?, 0)`)

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(record) < 5 {
			continue
		}

		// Làm sạch khoảng trắng và ký tự UTF-8 BOM (\ufeff) ở cột đầu tiên
		maXa := strings.TrimSpace(strings.TrimPrefix(record[0], "\ufeff"))
		tenXa := strings.TrimSpace(record[1])
		// record[2] là cột "Cấp" (Phường/Xã) -> bỏ qua vì tenXa đã có sẵn chữ "Phường/Xã"
		maTinh := strings.TrimSpace(record[3])
		tenTinh := strings.TrimSpace(record[4])

		// Bỏ qua dòng tiêu đề ("Mã") hoặc dòng rỗng
		if maXa == "" || strings.EqualFold(maXa, "Mã") || strings.EqualFold(maXa, "ma_xa") {
			continue
		}

		stmtHanhChinh.Exec(maXa, tenXa, maTinh, tenTinh)
		stmtDuongDi.Exec(maTinh)
		count++
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Lỗi lưu dữ liệu: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": fmt.Sprintf("Đã nạp thành công %d đơn vị hành chính Xã/Phường", count),
	})
}

func (h *APIHandler) SearchHanhChinh(w http.ResponseWriter, r *http.Request) {
	q := "%" + r.URL.Query().Get("q") + "%"
	rows, _ := h.DB.Query(`SELECT ma_xa, ten_xa, ma_tinh, ten_tinh FROM DanhMuc_HanhChinh WHERE ten_xa LIKE ? OR ten_tinh LIKE ? LIMIT 30`, q, q)
	defer rows.Close()
	list := make([]models.HanhChinh, 0)
	for rows.Next() {
		var item models.HanhChinh
		rows.Scan(&item.MaXa, &item.TenXa, &item.MaTinh, &item.TenTinh)
		list = append(list, item)
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *APIHandler) PutQuyDinhDuongDi(w http.ResponseWriter, r *http.Request) {
	var req models.QuyDinhDuongDi
	json.NewDecoder(r.Body).Decode(&req)
	_, err := h.DB.Exec(`INSERT OR REPLACE INTO QuyDinh_DuongDi (ma_tinh, so_ngay_di_duong) VALUES (?, ?)`, req.MaTinh, req.SoNgayDiDuong)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã lưu ngày đi đường cho tỉnh"})
}

// ==================== 3. ĐỢT NGHỈ & BIỂU ĐỒ GANTT ====================

func (h *APIHandler) PostKyNghi(w http.ResponseWriter, r *http.Request) {
	var kn models.KyNghi
	if err := json.NewDecoder(r.Body).Decode(&kn); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	kn.TenKyNghi = strings.TrimSpace(kn.TenKyNghi)
	if kn.TenKyNghi == "" {
		writeError(w, http.StatusBadRequest, "Tên đợt đăng ký không được để trống")
		return
	}
	kn.NgayTao = time.Now().Format("2006-01-02")
	res, err := h.DB.Exec(`INSERT INTO KyNghi (ten_ky_nghi, ngay_tao) VALUES (?, ?)`, kn.TenKyNghi, kn.NgayTao)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	kn.ID = int(id)
	writeJSON(w, http.StatusCreated, kn)
}

func (h *APIHandler) DeleteKyNghi(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	tx, err := h.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	var name string
	if err := tx.QueryRow(`SELECT ten_ky_nghi FROM KyNghi WHERE id = ?`, id).Scan(&name); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Không tìm thấy đợt đăng ký")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := tx.Query(`
		SELECT quan_nhan_id, COALESCE(SUM(so_ngay_thuong_su_dung), 0)
		FROM ChiTiet_DangKy
		WHERE ky_nghi_id = ?
		GROUP BY quan_nhan_id
	`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type refund struct {
		quanNhanID int
		used       int
	}
	refunds := make([]refund, 0)
	for rows.Next() {
		var item refund
		if err := rows.Scan(&item.quanNhanID, &item.used); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		refunds = append(refunds, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	rows.Close()

	for _, item := range refunds {
		if item.used <= 0 {
			continue
		}
		if _, err := tx.Exec(`
			UPDATE Thuong_TranhThu
			SET so_ngay_da_dung = MAX(0, so_ngay_da_dung - ?)
			WHERE quan_nhan_id = ?
		`, item.used, item.quanNhanID); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	if _, err := tx.Exec(`DELETE FROM KyNghi WHERE id = ?`, id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Đã xóa đợt đăng ký: " + name,
	})
}

func (h *APIHandler) GetKyNghiList(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT k.id, k.ten_ky_nghi, k.ngay_tao, COUNT(c.id),
		       COALESCE(MIN(c.tu_ngay), ''), COALESCE(MAX(c.den_ngay), '')
		FROM KyNghi k
		LEFT JOIN ChiTiet_DangKy c ON c.ky_nghi_id = k.id
		GROUP BY k.id, k.ten_ky_nghi, k.ngay_tao
		ORDER BY k.id DESC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	list := make([]models.KyNghi, 0)
	for rows.Next() {
		var k models.KyNghi
		if err := rows.Scan(&k.ID, &k.TenKyNghi, &k.NgayTao, &k.TongNguoi, &k.MinTuNgay, &k.MaxDenNgay); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *APIHandler) DeleteDangKy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	// Nếu đợt đăng ký có dùng ngày thưởng tranh thủ thì hoàn lại quỹ thưởng trước khi xóa
	var qnID, ngayThuongDung int
	h.DB.QueryRow(`SELECT quan_nhan_id, so_ngay_thuong_su_dung FROM ChiTiet_DangKy WHERE id = ?`, id).Scan(&qnID, &ngayThuongDung)
	if ngayThuongDung > 0 {
		h.DB.Exec(`UPDATE Thuong_TranhThu SET so_ngay_da_dung = MAX(0, so_ngay_da_dung - ?) WHERE quan_nhan_id = ?`, ngayThuongDung, qnID)
	}
	h.DB.Exec(`DELETE FROM ChiTiet_DangKy WHERE id = ?`, id)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã hủy đăng ký và hoàn lại quỹ ngày"})
}

// GetGanttData trả về toàn bộ khoảng nghỉ giao với khoảng thời gian [tu_ngay, den_ngay] để vẽ Gantt
func (h *APIHandler) GetGanttData(w http.ResponseWriter, r *http.Request) {
	tuNgay := r.URL.Query().Get("tu_ngay")   // VD: 2026-11-01
	denNgay := r.URL.Query().Get("den_ngay") // VD: 2026-11-30
	donVi := r.URL.Query().Get("don_vi")
	if err := h.syncBoPhanFromQuanNhan(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	query := `
		SELECT c.id, c.quan_nhan_id, q.ho_ten, q.cap_bac, q.don_vi_thuc_te, c.loai_hinh, 
		       c.tu_ngay, c.den_ngay, c.tong_so_ngay, COALESCE(c.ly_do_ghi_chu,'')
		FROM ChiTiet_DangKy c
		JOIN QuanNhan q ON c.quan_nhan_id = q.id
		LEFT JOIN BoPhan bp ON bp.ten_bo_phan = COALESCE(NULLIF(q.don_vi_thuc_te, ''), q.don_vi_goc)
		WHERE c.tu_ngay <= ? AND c.den_ngay >= ?`
	args := []any{denNgay, tuNgay}

	if donVi != "" {
		query += ` AND q.don_vi_thuc_te = ?`
		args = append(args, donVi)
	}
	query += ` ORDER BY COALESCE(bp.thu_tu, 2147483647), q.don_vi_thuc_te ASC, q.ho_ten ASC, c.tu_ngay ASC`

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	events := make([]models.ChiTietDangKy, 0)
	for rows.Next() {
		var e models.ChiTietDangKy
		rows.Scan(&e.ID, &e.QuanNhanID, &e.HoTen, &e.CapBac, &e.DonVi, &e.LoaiHinh,
			&e.TuNgay, &e.DenNgay, &e.TongSoNgay, &e.LyDoGhiChu)
		events = append(events, e)
	}
	writeJSON(w, http.StatusOK, events)
}

// ==================== 4. XUẤT FILE EXCEL TRÌNH 2 THỦ TRƯỞNG KÝ ====================

// ExportExcelTrinhKy: GET /api/kynghi/{kyNghiId}/export?nhom=CAN_BO hoặc QUAN_LUC
func (h *APIHandler) ExportExcelTrinhKy(w http.ResponseWriter, r *http.Request) {
	kyNghiID := chi.URLParam(r, "kyNghiId")
	nhom := r.URL.Query().Get("nhom") // "CAN_BO" hoặc "QUAN_LUC"
	if nhom != "CAN_BO" && nhom != "QUAN_LUC" {
		writeError(w, http.StatusBadRequest, "Tham số nhom phải là CAN_BO hoặc QUAN_LUC")
		return
	}
	if err := h.syncBoPhanFromQuanNhan(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var tenKyNghi string
	if err := h.DB.QueryRow(`SELECT ten_ky_nghi FROM KyNghi WHERE id = ?`, kyNghiID).Scan(&tenKyNghi); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "Không tìm thấy đợt nghỉ")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := h.DB.Query(`
		SELECT q.ho_ten, q.cap_bac, q.chuc_vu, q.don_vi_thuc_te, COALESCE(q.sdt,''),
		       c.loai_hinh, COALESCE(h.ten_xa || ', ' || h.ten_tinh, ''), c.tu_ngay, c.den_ngay, c.tong_so_ngay, COALESCE(c.ly_do_ghi_chu,'')
		FROM ChiTiet_DangKy c
		JOIN QuanNhan q ON c.quan_nhan_id = q.id
		LEFT JOIN DanhMuc_HanhChinh h ON c.ma_xa_noi_nghi = h.ma_xa
		LEFT JOIN BoPhan bp ON bp.ten_bo_phan = COALESCE(NULLIF(q.don_vi_thuc_te, ''), q.don_vi_goc)
		WHERE c.ky_nghi_id = ? AND q.nhom_quan_ly = ?
		ORDER BY COALESCE(bp.thu_tu, 2147483647), q.don_vi_thuc_te ASC, q.id ASC`, kyNghiID, nhom)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	danhSach := make([]models.ChiTietDangKy, 0)
	for rows.Next() {
		var d models.ChiTietDangKy
		if err := rows.Scan(&d.HoTen, &d.CapBac, &d.ChucVu, &d.DonVi, &d.SDT,
			&d.LoaiHinh, &d.TenNoiNghi, &d.TuNgay, &d.DenNgay, &d.TongSoNgay, &d.LyDoGhiChu); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		danhSach = append(danhSach, d)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	buf, err := export.TaoFileTrinhKy(tenKyNghi, nhom, danhSach)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Lỗi tạo file Excel: "+err.Error())
		return
	}

	fileName := fmt.Sprintf("TrinhKy_%s_Dot_%s.xlsx", nhom, strconv.Itoa(len(danhSach)))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	w.Write(buf.Bytes())
}

// ==================== 5. QUẢN LÝ QUY ĐỊNH THÂM NIÊN ====================

func (h *APIHandler) GetQuyDinhThamNien(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, tu_nam, den_nam, so_ngay_phep FROM QuyDinh_ThamNien ORDER BY tu_nam ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var list []models.QuyDinhThamNien
	for rows.Next() {
		var item models.QuyDinhThamNien
		rows.Scan(&item.ID, &item.TuNam, &item.DenNam, &item.SoNgayPhep)
		list = append(list, item)
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *APIHandler) PostQuyDinhThamNien(w http.ResponseWriter, r *http.Request) {
	var req models.QuyDinhThamNien
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	res, err := h.DB.Exec(`INSERT INTO QuyDinh_ThamNien (tu_nam, den_nam, so_ngay_phep) VALUES (?, ?, ?)`,
		req.TuNam, req.DenNam, req.SoNgayPhep)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	req.ID = int(id)
	writeJSON(w, http.StatusCreated, req)
}

func (h *APIHandler) DeleteQuyDinhThamNien(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.DB.Exec(`DELETE FROM QuyDinh_ThamNien WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã xóa mức quy định thâm niên"})
}

// GET /api/tinh -> Trả về danh sách Tỉnh/TP duy nhất
func (h *APIHandler) GetDanhSachTinh(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.DB.Query(`SELECT DISTINCT ma_tinh, ten_tinh FROM DanhMuc_HanhChinh ORDER BY ma_tinh ASC`)
	defer rows.Close()
	list := make([]map[string]string, 0)
	for rows.Next() {
		var ma, ten string
		rows.Scan(&ma, &ten)
		list = append(list, map[string]string{"ma_tinh": ma, "ten_tinh": ten})
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/xa?ma_tinh=01 -> Trả về danh sách Xã/Phường thuộc Tỉnh đó
func (h *APIHandler) GetDanhSachXaTheoTinh(w http.ResponseWriter, r *http.Request) {
	maTinh := r.URL.Query().Get("ma_tinh")
	rows, _ := h.DB.Query(`SELECT ma_xa, ten_xa FROM DanhMuc_HanhChinh WHERE ma_tinh = ? ORDER BY ten_xa ASC`, maTinh)
	defer rows.Close()
	list := make([]map[string]string, 0)
	for rows.Next() {
		var ma, ten string
		rows.Scan(&ma, &ten)
		list = append(list, map[string]string{"ma_xa": ma, "ten_xa": ten})
	}
	writeJSON(w, http.StatusOK, list)
}

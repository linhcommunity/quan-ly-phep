// File: internal/handlers/bophan_import.go
package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/xuri/excelize/v2"
)

// File: internal/handlers/bophan_import.go

type HanhChinhCache struct {
	MaXa      string
	TenXa     string
	CleanXa   string
	MaTinh    string
	TenTinh   string
	CleanTinh string
}

type ImportWarning struct {
	Dong      int    `json:"dong"`
	HoTen     string `json:"ho_ten"`
	NhapVao   string `json:"nhap_vao"`
	TrangThai string `json:"trang_thai"` // "AUTO_FIXED" | "NOT_FOUND"
	GoiY      string `json:"goi_y"`
}

func normalizeNhapNgu(value string) (string, error) {
	parts := strings.Split(strings.TrimSpace(value), "/")
	if len(parts) != 2 || len(strings.TrimSpace(parts[1])) != 4 {
		return "", fmt.Errorf("Thời gian nhập ngũ phải theo định dạng MM/YYYY hoặc M/YYYY")
	}
	monthText := strings.TrimSpace(parts[0])
	if len(monthText) < 1 || len(monthText) > 2 {
		return "", fmt.Errorf("Tháng nhập ngũ không hợp lệ")
	}
	month, err := strconv.Atoi(monthText)
	if err != nil || month < 1 || month > 12 {
		return "", fmt.Errorf("Tháng nhập ngũ không hợp lệ")
	}
	yearText := strings.TrimSpace(parts[1])
	for _, digit := range yearText {
		if digit < '0' || digit > '9' {
			return "", fmt.Errorf("Năm nhập ngũ không hợp lệ")
		}
	}
	return fmt.Sprintf("%02d/%s", month, yearText), nil
}

// Hàm làm sạch tiền tố hành chính để so khớp chính xác
func cleanAdminName(s string, isProvince bool) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var prefixes []string
	if isProvince {
		prefixes = []string{"thành phố ", "tp. ", "tp.", "tp ", "tỉnh "}
	} else {
		prefixes = []string{"phường ", "xã ", "thị trấn ", "tt. ", "tt.", "tt "}
	}
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			s = strings.TrimPrefix(s, p)
			break
		}
	}
	return strings.TrimSpace(s)
}

// Thuật toán Levenshtein tính độ sai khác ký tự (tự động sửa lỗi chính tả nhẹ)
func levenshtein(s1, s2 string) int {
	r1, r2 := []rune(s1), []rune(s2)
	n, m := len(r1), len(r2)
	if n == 0 {
		return m
	}
	if m == 0 {
		return n
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
		dp[i][0] = i
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = j
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 1
			if r1[i-1] == r2[j-1] {
				cost = 0
			}
			a := dp[i-1][j] + 1
			b := dp[i][j-1] + 1
			c := dp[i-1][j-1] + cost
			if b < a {
				a = b
			}
			if c < a {
				a = c
			}
			dp[i][j] = a
		}
	}
	return dp[n][m]
}

// ImportQuanNhanFile nhận tên Xã & Tỉnh bằng chữ, tự động tìm mã và cảnh báo sai lệch
func (h *APIHandler) ImportQuanNhanFile(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Vui lòng chọn file danh sách quân nhân (.csv hoặc .xlsx)")
		return
	}
	defer file.Close()

	var rows [][]string
	switch strings.ToLower(filepath.Ext(header.Filename)) {
	case ".xlsx":
		f, err := excelize.OpenReader(file)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Lỗi đọc file Excel: "+err.Error())
			return
		}
		defer f.Close()
		rows, err = f.GetRows(f.GetSheetName(0))
		if err != nil {
			writeError(w, http.StatusBadRequest, "Lỗi đọc nội dung file Excel: "+err.Error())
			return
		}
	case ".csv":
		reader := csv.NewReader(file)
		reader.FieldsPerRecord = -1
		rows, err = reader.ReadAll()
		if err != nil {
			writeError(w, http.StatusBadRequest, "Lỗi đọc nội dung file CSV: "+err.Error())
			return
		}
	default:
		writeError(w, http.StatusBadRequest, "Định dạng file không được hỗ trợ; vui lòng chọn .csv hoặc .xlsx")
		return
	}

	// Nạp toàn bộ danh mục hành chính vào RAM để đối chiếu siêu tốc
	hcRows, err := h.DB.Query(`SELECT ma_xa, ten_xa, ma_tinh, ten_tinh FROM DanhMuc_HanhChinh`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer hcRows.Close()
	danhMuc := make([]HanhChinhCache, 0)
	for hcRows.Next() {
		var item HanhChinhCache
		if err := hcRows.Scan(&item.MaXa, &item.TenXa, &item.MaTinh, &item.TenTinh); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		item.CleanXa = cleanAdminName(item.TenXa, false)
		item.CleanTinh = cleanAdminName(item.TenTinh, true)
		danhMuc = append(danhMuc, item)
	}
	if err := hcRows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	count := 0
	warnings := make([]ImportWarning, 0)

	for i, row := range rows {
		if i == 0 {
			continue
		}
		emptyRow := true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				emptyRow = false
				break
			}
		}
		if emptyRow {
			continue
		}
		if len(row) < 8 {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Dòng %d không đủ cột dữ liệu", i+1))
			return
		}
		hoTen := strings.TrimSpace(row[1])
		if hoTen == "" || strings.EqualFold(hoTen, "Họ và tên") {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Dòng %d thiếu họ tên quân nhân", i+1))
			return
		}

		nhapNgu, err := normalizeNhapNgu(row[2])
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Dòng %d: %s", i+1, err))
			return
		}

		capBac := strings.TrimSpace(row[3])
		chucVu := strings.TrimSpace(row[4])
		donViGoc := strings.TrimSpace(row[5])
		donViHienTai := strings.TrimSpace(row[6])
		if donViGoc == "" {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Dòng %d thiếu đơn vị gốc", i+1))
			return
		}
		if donViHienTai == "" {
			donViHienTai = donViGoc
		}

		loaiRaw := strings.ToLower(strings.TrimSpace(row[7]))
		nhomQL := "QUAN_LUC"
		if strings.Contains(loaiRaw, "cán bộ") || loaiRaw == "can_bo" {
			nhomQL = "CAN_BO"
		}

		// Đọc tên Xã (cột 9) và tên Tỉnh (cột 10)
		rawXa := ""
		rawTinh := ""
		if len(row) > 8 {
			rawXa = strings.TrimSpace(row[8])
		}
		if len(row) > 9 {
			rawTinh = strings.TrimSpace(row[9])
		}

		matchedMaXa := ""
		if rawXa != "" || rawTinh != "" {
			cXa := cleanAdminName(rawXa, false)
			cTinh := cleanAdminName(rawTinh, true)

			// Bước 1: Tìm khớp chính xác sau khi bỏ tiền tố (Phường/Xã/Tỉnh/TP)
			for _, dm := range danhMuc {
				if dm.CleanXa == cXa && (cTinh == "" || dm.CleanTinh == cTinh) {
					matchedMaXa = dm.MaXa
					break
				}
			}

			// Bước 2: Nếu chưa khớp, dùng Levenshtein tìm địa danh sai lệch <= 2 ký tự trong cùng Tỉnh
			if matchedMaXa == "" {
				bestDist := 999
				var bestMatch *HanhChinhCache
				for idx := range danhMuc {
					dm := &danhMuc[idx]
					if cTinh != "" && levenshtein(dm.CleanTinh, cTinh) > 2 {
						continue // Khác tỉnh thì bỏ qua
					}
					dist := levenshtein(dm.CleanXa, cXa)
					if dist < bestDist {
						bestDist = dist
						bestMatch = dm
					}
				}

				if bestMatch != nil && bestDist <= 2 {
					// Tự động sửa & ghi nhận cảnh báo đã tự sửa
					matchedMaXa = bestMatch.MaXa
					warnings = append(warnings, ImportWarning{
						Dong:      i + 1,
						HoTen:     hoTen,
						NhapVao:   fmt.Sprintf("%s - %s", rawXa, rawTinh),
						TrangThai: "AUTO_FIXED",
						GoiY:      fmt.Sprintf("Đã tự động sửa thành: %s, %s", bestMatch.TenXa, bestMatch.TenTinh),
					})
				} else {
					// Sai hoàn toàn -> Báo lỗi để người dùng sửa tay
					goiYText := "Không tìm thấy địa danh tương ứng trong danh mục hành chính"
					if bestMatch != nil {
						goiYText = fmt.Sprintf("Có phải ý bạn là: %s, %s?", bestMatch.TenXa, bestMatch.TenTinh)
					}
					warnings = append(warnings, ImportWarning{
						Dong:      i + 1,
						HoTen:     hoTen,
						NhapVao:   fmt.Sprintf("%s - %s", rawXa, rawTinh),
						TrangThai: "NOT_FOUND",
						GoiY:      goiYText,
					})
				}
			}
		}

		if _, err := tx.Exec(`INSERT OR IGNORE INTO BoPhan (ten_bo_phan) VALUES (?)`, donViGoc); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Lỗi lưu đơn vị ở dòng %d: %s", i+1, err))
			return
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO BoPhan (ten_bo_phan) VALUES (?)`, donViHienTai); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Lỗi lưu đơn vị ở dòng %d: %s", i+1, err))
			return
		}
		if _, err := tx.Exec(`
			INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, ma_xa_que_quan, nhom_quan_ly, nhap_ngu, trang_thai)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'HOAT_DONG')`,
			hoTen, capBac, chucVu, donViGoc, donViHienTai, matchedMaXa, nhomQL, nhapNgu); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Lỗi lưu quân nhân ở dòng %d: %s", i+1, err))
			return
		}
		count++
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message":  fmt.Sprintf("Đã nạp %d quân nhân", count),
		"warnings": warnings,
	})
}

// 2. API Khóa / Mở khóa quân nhân (Đi công tác / Chuyển đơn vị)
func (h *APIHandler) PutTrangThaiQuanNhan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		TrangThai string `json:"trang_thai"` // "HOAT_DONG" | "CONG_TAC" | "CHUYEN_DON_VI"
		LyDoKhoa  string `json:"ly_do_khoa"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}

	_, err := h.DB.Exec(`UPDATE QuanNhan SET trang_thai = ?, ly_do_khoa = ? WHERE id = ?`,
		req.TrangThai, strings.TrimSpace(req.LyDoKhoa), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật trạng thái quân nhân"})
}

// 1. Lấy danh sách Bộ phận & Thêm Bộ phận mới
func (h *APIHandler) GetBoPhanList(w http.ResponseWriter, r *http.Request) {
	if err := h.syncBoPhanFromQuanNhan(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rows, err := h.DB.Query(`SELECT id, ten_bo_phan FROM BoPhan ORDER BY thu_tu ASC, id ASC`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	list := make([]map[string]any, 0)
	for rows.Next() {
		var id int
		var ten string
		if err := rows.Scan(&id, &ten); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		list = append(list, map[string]any{"id": id, "ten_bo_phan": ten})
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *APIHandler) syncBoPhanFromQuanNhan() error {
	_, err := h.DB.Exec(`
		INSERT OR IGNORE INTO BoPhan (ten_bo_phan)
		SELECT ten_bo_phan
		FROM (
			SELECT TRIM(don_vi_goc) AS ten_bo_phan FROM QuanNhan
			UNION
			SELECT TRIM(don_vi_thuc_te) AS ten_bo_phan FROM QuanNhan
		)
		WHERE ten_bo_phan <> ''
		ORDER BY ten_bo_phan ASC`)
	return err
}

func (h *APIHandler) PutBoPhanOrder(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []int `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu thứ tự bộ phận không hợp lệ")
		return
	}

	seen := make(map[int]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			writeError(w, http.StatusBadRequest, "Mã bộ phận không hợp lệ")
			return
		}
		if _, exists := seen[id]; exists {
			writeError(w, http.StatusBadRequest, "Danh sách thứ tự có mã bộ phận bị lặp")
			return
		}
		seen[id] = struct{}{}
	}

	tx, err := h.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM BoPhan`).Scan(&count); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if count != len(req.IDs) {
		writeError(w, http.StatusConflict, "Danh sách bộ phận đã thay đổi, vui lòng tải lại")
		return
	}

	for position, id := range req.IDs {
		result, err := tx.Exec(`UPDATE BoPhan SET thu_tu = ? WHERE id = ?`, position, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		changed, err := result.RowsAffected()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if changed == 0 {
			writeError(w, http.StatusConflict, "Danh sách bộ phận đã thay đổi, vui lòng tải lại")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật thứ tự bộ phận"})
}

func (h *APIHandler) PostBoPhan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenBoPhan string `json:"ten_bo_phan"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	ten := strings.TrimSpace(req.TenBoPhan)
	if ten == "" {
		writeError(w, http.StatusBadRequest, "Tên bộ phận không được để trống")
		return
	}
	_, err := h.DB.Exec(`INSERT OR IGNORE INTO BoPhan (ten_bo_phan) VALUES (?)`, ten)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Đã thêm bộ phận"})
}

func (h *APIHandler) PutBoPhan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TenBoPhan string `json:"ten_bo_phan"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}
	ten := strings.TrimSpace(req.TenBoPhan)
	if ten == "" {
		writeError(w, http.StatusBadRequest, "Tên bộ phận không được để trống")
		return
	}
	result, err := h.DB.Exec(`UPDATE BoPhan SET ten_bo_phan = ? WHERE id = ?`, ten, chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	changed, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if changed == 0 {
		writeError(w, http.StatusNotFound, "Không tìm thấy bộ phận")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã cập nhật bộ phận"})
}

func (h *APIHandler) DeleteBoPhan(w http.ResponseWriter, r *http.Request) {
	result, err := h.DB.Exec(`DELETE FROM BoPhan WHERE id = ?`, chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	changed, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if changed == 0 {
		writeError(w, http.StatusNotFound, "Không tìm thấy bộ phận")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã xóa bộ phận"})
}

// 2. Điều động lâm thời hàng loạt bằng danh sách ID quân nhân
func (h *APIHandler) PostDieuDongLamThoi(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DonViMoi    string `json:"don_vi_moi"`
		QuanNhanIDs []int  `json:"quan_nhan_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Dữ liệu không hợp lệ")
		return
	}

	today := time.Now().Format("2006-01-02")
	tx, _ := h.DB.Begin()
	defer tx.Rollback()

	for _, id := range req.QuanNhanIDs {
		// Quy tắc: Kiểm tra xem quân nhân có đang đăng ký nghỉ ở bộ phận gốc chưa kết thúc không
		var dangNghiOGoc int
		tx.QueryRow(`
			SELECT COUNT(*) FROM ChiTiet_DangKy c
			JOIN QuanNhan q ON c.quan_nhan_id = q.id
			WHERE c.quan_nhan_id = ? AND c.den_ngay >= ? AND q.don_vi_goc = q.don_vi_thuc_te`,
			id, today).Scan(&dangNghiOGoc)

		if dangNghiOGoc > 0 {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Quân nhân ID %d đang có lịch nghỉ tại bộ phận gốc, không thể điều động", id))
			return
		}

		// Ghi đè don_vi_thuc_te (tự động rời bộ phận điều động cũ, giữ nguyên don_vi_goc)
		tx.Exec(`UPDATE QuanNhan SET don_vi_thuc_te = ? WHERE id = ?`, req.DonViMoi, id)
	}

	tx.Commit()
	writeJSON(w, http.StatusOK, map[string]string{"message": "Đã điều động lâm thời thành công"})
}

// 3. Import danh sách Quân nhân từ file Excel (.xlsx)
// Cột Excel chuẩn: [0]Họ tên | [1]Cấp bậc | [2]Chức vụ | [3]Đơn vị gốc | [4]Nhập ngũ (MM/YYYY hoặc M/YYYY) | [5]SĐT | [6]Mã xã | [7]Diện QL (CAN_BO/QUAN_LUC)
func (h *APIHandler) ImportExcelQuanNhan(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Vui lòng chọn file Excel (.xlsx)")
		return
	}
	defer file.Close()

	f, err := excelize.OpenReader(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Không đọc được file Excel: "+err.Error())
		return
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	rows, _ := f.GetRows(sheetName)

	tx, _ := h.DB.Begin()
	defer tx.Rollback()

	count := 0
	for i, row := range rows {
		if i == 0 || len(row) < 5 {
			continue // Bỏ qua dòng tiêu đề
		}
		hoTen := strings.TrimSpace(row[0])
		if hoTen == "" {
			continue
		}
		capBac := strings.TrimSpace(row[1])
		chucVu := strings.TrimSpace(row[2])
		donViGoc := strings.TrimSpace(row[3])
		nhapNgu := strings.TrimSpace(row[4])
		nhapNgu, err = normalizeNhapNgu(nhapNgu)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Dòng %d: %s", i+1, err))
			return
		}
		sdt := ""
		if len(row) > 5 {
			sdt = strings.TrimSpace(row[5])
		}
		maXa := ""
		if len(row) > 6 {
			maXa = strings.TrimSpace(row[6])
		}
		nhomQL := "QUAN_LUC"
		if len(row) > 7 && strings.TrimSpace(row[7]) == "CAN_BO" {
			nhomQL = "CAN_BO"
		}

		// Tự động thêm bộ phận vào danh mục nếu chưa có
		tx.Exec(`INSERT OR IGNORE INTO BoPhan (ten_bo_phan) VALUES (?)`, donViGoc)
		tx.Exec(`
			INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, sdt, ma_xa_que_quan, nhom_quan_ly, nhap_ngu)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			hoTen, capBac, chucVu, donViGoc, donViGoc, sdt, maXa, nhomQL, nhapNgu)
		count++
	}

	tx.Commit()
	writeJSON(w, http.StatusOK, map[string]any{"message": fmt.Sprintf("Đã nhập thành công %d quân nhân từ Excel", count)})
}

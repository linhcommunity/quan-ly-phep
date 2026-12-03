// File: internal/rules/engine.go
package rules

import (
	"database/sql"
	"errors"
	"fmt"
	"quan-ly-phep/internal/models"
	"strconv"
	"strings"
	"time"
)

type RuleEngine struct {
	DB *sql.DB
}

func NewRuleEngine(db *sql.DB) *RuleEngine {
	return &RuleEngine{DB: db}
}

// Tính tổng số ngày và số ngày rơi vào hành chính (Thứ 2 -> Thứ 6)
func TinhSoNgay(tuNgayStr, denNgayStr string) (tongNgay int, ngayHanhChinh int, err error) {
	tuNgay, err := time.Parse("2006-01-02", tuNgayStr)
	if err != nil {
		return 0, 0, errors.New("định dạng Từ ngày không hợp lệ (YYYY-MM-DD)")
	}
	denNgay, err := time.Parse("2006-01-02", denNgayStr)
	if err != nil {
		return 0, 0, errors.New("định dạng Đến ngày không hợp lệ (YYYY-MM-DD)")
	}
	if denNgay.Before(tuNgay) {
		return 0, 0, errors.New("đến ngày không được nhỏ hơn từ ngày")
	}

	for d := tuNgay; !d.After(denNgay); d = d.AddDate(0, 0, 1) {
		tongNgay++
		wd := d.Weekday()
		if wd != time.Saturday && wd != time.Sunday {
			ngayHanhChinh++
		}
	}
	return tongNgay, ngayHanhChinh, nil
}

// Lấy thông tin chi tiết phép, ngày hành chính và ngày thưởng của 1 quân nhân theo năm
func (r *RuleEngine) GetChiTietQuanNhan(quanNhanID int, nam int) (*models.ChiTietQuanNhan, error) {
	var qn models.QuanNhan
	var maTinh string
	err := r.DB.QueryRow(`
		SELECT q.id, q.ho_ten, q.cap_bac, q.chuc_vu, q.don_vi_thuc_te, q.don_vi_goc,
		       COALESCE(q.sdt,''), COALESCE(q.ma_xa_que_quan,''), q.nhom_quan_ly, q.nhap_ngu,
		       q.trang_thai, q.ly_do_khoa,
		       COALESCE(h.ten_xa || ', ' || h.ten_tinh, ''), COALESCE(h.ma_tinh, '')
		FROM QuanNhan q
		LEFT JOIN DanhMuc_HanhChinh h ON q.ma_xa_que_quan = h.ma_xa
		WHERE q.id = ?`, quanNhanID).Scan(
		&qn.ID, &qn.HoTen, &qn.CapBac, &qn.ChucVu, &qn.DonViThucTe, &qn.DonViGoc, &qn.SDT,
		&qn.MaXaQueQuan, &qn.NhomQuanLy, &qn.NhapNgu, &qn.TrangThai, &qn.LyDoKhoa,
		&qn.DiaChiHienThi, &maTinh,
	)
	if err != nil {
		return nil, errors.New("không tìm thấy quân nhân")
	}
	qn.DonVi = qn.DonViThucTe

	// 1. Tính thâm niên từ MM/YYYY
	parts := strings.Split(qn.NhapNgu, "/")
	thamNien := 0
	if len(parts) == 2 {
		namNhapNgu, _ := strconv.Atoi(parts[1])
		if nam >= namNhapNgu {
			thamNien = nam - namNhapNgu
		}
	}

	// 2. Tra cứu phép thâm niên
	var phepThamNien int
	r.DB.QueryRow(`SELECT COALESCE(so_ngay_phep, 0) FROM QuyDinh_ThamNien WHERE ? BETWEEN tu_nam AND den_nam LIMIT 1`, thamNien).Scan(&phepThamNien)

	// 3. Tra cứu ngày đi đường theo mã Tỉnh quê quán
	var phepDuongDi int
	if maTinh != "" {
		r.DB.QueryRow(`SELECT COALESCE(so_ngay_di_duong, 0) FROM QuyDinh_DuongDi WHERE ma_tinh = ?`, maTinh).Scan(&phepDuongDi)
	}

	tongPhep := phepThamNien + phepDuongDi

	// 4. Tính tổng phép đã nghỉ & ngày tranh thủ hành chính trong năm
	namPrefix := fmt.Sprintf("%d-%%", nam)
	var daNghiPhep, tranhThuHanhChinh int
	r.DB.QueryRow(`
		SELECT 
			COALESCE(SUM(CASE WHEN loai_hinh = 'PHEP' THEN tong_so_ngay ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN loai_hinh = 'TRANH_THU' THEN so_ngay_hanh_chinh ELSE 0 END), 0)
		FROM ChiTiet_DangKy 
		WHERE quan_nhan_id = ? AND tu_ngay LIKE ?`, quanNhanID, namPrefix).Scan(&daNghiPhep, &tranhThuHanhChinh)

	// 5. Tính quỹ ngày thưởng tranh thủ còn lại
	var ngayThuongConLai int
	r.DB.QueryRow(`SELECT COALESCE(SUM(so_ngay_thuong - so_ngay_da_dung), 0) FROM Thuong_TranhThu WHERE quan_nhan_id = ?`, quanNhanID).Scan(&ngayThuongConLai)

	// 6. Lấy lịch sử nghỉ
	rows, _ := r.DB.Query(`
		SELECT c.id, c.ky_nghi_id, c.quan_nhan_id, c.loai_hinh, COALESCE(c.ma_xa_noi_nghi,''),
		       COALESCE(h.ten_xa || ', ' || h.ten_tinh, ''), c.tu_ngay, c.den_ngay, 
		       c.tong_so_ngay, c.so_ngay_hanh_chinh, c.so_ngay_thuong_su_dung, COALESCE(c.ly_do_ghi_chu,'')
		FROM ChiTiet_DangKy c
		LEFT JOIN DanhMuc_HanhChinh h ON c.ma_xa_noi_nghi = h.ma_xa
		WHERE c.quan_nhan_id = ? AND c.tu_ngay LIKE ?
		ORDER BY c.tu_ngay DESC`, quanNhanID, namPrefix)
	defer rows.Close()

	var lichSu []models.ChiTietDangKy
	for rows.Next() {
		var item models.ChiTietDangKy
		rows.Scan(&item.ID, &item.KyNghiID, &item.QuanNhanID, &item.LoaiHinh, &item.MaXaNoiNghi,
			&item.TenNoiNghi, &item.TuNgay, &item.DenNgay, &item.TongSoNgay,
			&item.SoNgayHanhChinh, &item.SoNgayThuongSuDung, &item.LyDoGhiChu)
		lichSu = append(lichSu, item)
	}

	return &models.ChiTietQuanNhan{
		QuanNhan:              qn,
		ThamNienNam:           thamNien,
		PhepThamNien:          phepThamNien,
		PhepDuongDi:           phepDuongDi,
		TongPhepNam:           tongPhep,
		DaNghiPhep:            daNghiPhep,
		ConLaiPhep:            tongPhep - daNghiPhep,
		NgayTranhThuHanhChinh: tranhThuHanhChinh,
		NgayThuongConLai:      ngayThuongConLai,
		LichSuNghi:            lichSu,
	}, nil
}

// Đọc tham số quy tắc động từ DB
func (r *RuleEngine) getQuyTac(ma string) (giaTri string, active bool) {
	r.DB.QueryRow(`SELECT gia_tri, dang_kich_hoat FROM CauHinh_QuyTac WHERE ma_quy_tac = ?`, ma).Scan(&giaTri, &active)
	return
}

// Kiểm tra hợp lệ & Lưu đăng ký nghỉ (Phép hoặc Tranh thủ)
func validateLyDoTranhThu(loaiHinh string, ngayHanhChinh int, lyDo string) (string, error) {
	lyDo = strings.TrimSpace(lyDo)
	if loaiHinh == "PHEP" || ngayHanhChinh == 0 {
		return "", nil
	}
	if loaiHinh == "TRANH_THU" && len(strings.Fields(lyDo)) < 3 {
		return lyDo, errors.New("tranh thủ ngày hành chính cần lý do ít nhất 3 từ (ví dụ: Đưa con đi khám)")
	}
	return lyDo, nil
}

func (r *RuleEngine) DangKyNghi(req *models.ChiTietDangKy) error {

	var trangThai, lyDoKhoa string
	r.DB.QueryRow(`SELECT COALESCE(trang_thai,'HOAT_DONG'), COALESCE(ly_do_khoa,'') FROM QuanNhan WHERE id = ?`, req.QuanNhanID).Scan(&trangThai, &lyDoKhoa)
	if trangThai != "HOAT_DONG" {
		return fmt.Errorf("quân nhân đang ở trạng thái khóa (%s: %s), không thể đăng ký nghỉ", trangThai, lyDoKhoa)
	}

	tongNgay, ngayHanhChinh, err := TinhSoNgay(req.TuNgay, req.DenNgay)
	if err != nil {
		return err
	}
	req.TongSoNgay = tongNgay
	req.SoNgayHanhChinh = ngayHanhChinh
	var reasonErr error
	req.LyDoGhiChu, reasonErr = validateLyDoTranhThu(req.LoaiHinh, ngayHanhChinh, req.LyDoGhiChu)
	if reasonErr != nil {
		return reasonErr
	}

	nam, _ := strconv.Atoi(req.TuNgay[:4])
	chiTiet, err := r.GetChiTietQuanNhan(req.QuanNhanID, nam)
	if err != nil {
		return err
	}

	// KIỂM TRA QUY TẮC 1: NGHỈ PHÉP
	if req.LoaiHinh == "PHEP" {
		val, active := r.getQuyTac("CHAN_VUOT_PHEP")
		if active && val == "true" {
			if tongNgay > chiTiet.ConLaiPhep {
				return fmt.Errorf("vượt quá quỹ phép năm: còn lại %d ngày, đang đăng ký %d ngày", chiTiet.ConLaiPhep, tongNgay)
			}
		}
	}

	// KIỂM TRA QUY TẮC 2: NGHỈ TRANH THỦ
	if req.LoaiHinh == "TRANH_THU" {
		valMax, activeMax := r.getQuyTac("MAX_TRANH_THU")
		maxTranhThu := 4
		if activeMax {
			if parsed, err := strconv.Atoi(valMax); err == nil {
				maxTranhThu = parsed
			}
		}

		if tongNgay > maxTranhThu {
			soNgayVuot := tongNgay - maxTranhThu
			if chiTiet.NgayThuongConLai < soNgayVuot {
				return fmt.Errorf("tranh thủ tối đa %d ngày liên tục (đang đăng ký %d ngày, thiếu %d ngày thưởng tranh thủ)",
					maxTranhThu, tongNgay, soNgayVuot-chiTiet.NgayThuongConLai)
			}
			req.SoNgayThuongSuDung = soNgayVuot
		}
	}

	// Bắt đầu Transaction lưu đăng ký & trừ ngày thưởng (nếu có)
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO ChiTiet_DangKy (ky_nghi_id, quan_nhan_id, loai_hinh, ma_xa_noi_nghi, tu_ngay, den_ngay, tong_so_ngay, so_ngay_hanh_chinh, so_ngay_thuong_su_dung, ly_do_ghi_chu)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.KyNghiID, req.QuanNhanID, req.LoaiHinh, req.MaXaNoiNghi, req.TuNgay, req.DenNgay,
		req.TongSoNgay, req.SoNgayHanhChinh, req.SoNgayThuongSuDung, req.LyDoGhiChu)
	if err != nil {
		return err
	}
	lastID, _ := res.LastInsertId()
	req.ID = int(lastID)

	// Khấu trừ ngày thưởng tranh thủ theo thứ tự cấp trước dùng trước (FIFO)
	if req.SoNgayThuongSuDung > 0 {
		canTru := req.SoNgayThuongSuDung
		rows, err := tx.Query(`SELECT id, (so_ngay_thuong - so_ngay_da_dung) as con_lai FROM Thuong_TranhThu WHERE quan_nhan_id = ? AND so_ngay_thuong > so_ngay_da_dung ORDER BY id ASC`, req.QuanNhanID)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() && canTru > 0 {
			var tID, conLai int
			rows.Scan(&tID, &conLai)
			tru := conLai
			if canTru < conLai {
				tru = canTru
			}
			tx.Exec(`UPDATE Thuong_TranhThu SET so_ngay_da_dung = so_ngay_da_dung + ? WHERE id = ?`, tru, tID)
			canTru -= tru
		}
	}

	return tx.Commit()
}

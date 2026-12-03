// File: internal/database/sqlite.go
package database

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) *sql.DB {
	// Bật WAL mode và busy_timeout để hỗ trợ nhiều người truy cập qua LAN
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Fatalf("Lỗi mở database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Lỗi kết nối database: %v", err)
	}

	createTables(db)
	seedDefaultData(db)
	return db
}

func CopySQLiteDatabase(sourcePath, destinationPath string) error {
	db, err := sql.Open("sqlite", sourcePath+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return err
	}
	_, err = db.Exec(`VACUUM INTO ?`, destinationPath)
	return err
}

func createTables(db *sql.DB) {
	schema := `
	CREATE TABLE IF NOT EXISTS Users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		ho_ten TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'viewer'
	);

	CREATE TABLE IF NOT EXISTS DanhMuc_HanhChinh (
		ma_xa TEXT PRIMARY KEY,
		ten_xa TEXT NOT NULL,
		ma_tinh TEXT NOT NULL,
		ten_tinh TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS QuyDinh_ThamNien (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		tu_nam INTEGER NOT NULL,
		den_nam INTEGER NOT NULL,
		so_ngay_phep INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS QuyDinh_DuongDi (
		ma_tinh TEXT PRIMARY KEY,
		so_ngay_di_duong INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS CauHinh_QuyTac (
		ma_quy_tac TEXT PRIMARY KEY,
		ten_quy_tac TEXT NOT NULL,
		gia_tri TEXT NOT NULL,
		dang_kich_hoat BOOLEAN NOT NULL DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS QuanNhan (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ho_ten TEXT NOT NULL,
		cap_bac TEXT NOT NULL,
		chuc_vu TEXT NOT NULL,
		don_vi_goc TEXT NOT NULL DEFAULT '',
		don_vi_thuc_te TEXT NOT NULL DEFAULT '',
		sdt TEXT,
		ma_xa_que_quan TEXT,
		nhom_quan_ly TEXT NOT NULL, -- CAN_BO | QUAN_LUC
		nhap_ngu TEXT NOT NULL,     -- MM/YYYY
		trang_thai TEXT NOT NULL DEFAULT 'HOAT_DONG',
		ly_do_khoa TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS Thuong_TranhThu (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		quan_nhan_id INTEGER NOT NULL,
		so_ngay_thuong INTEGER NOT NULL,
		so_ngay_da_dung INTEGER NOT NULL DEFAULT 0,
		ly_do TEXT NOT NULL,
		ngay_cap TEXT NOT NULL,
		FOREIGN KEY (quan_nhan_id) REFERENCES QuanNhan(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS KyNghi (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ten_ky_nghi TEXT NOT NULL,
		ngay_tao TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS ChiTiet_DangKy (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ky_nghi_id INTEGER NOT NULL,
		quan_nhan_id INTEGER NOT NULL,
		loai_hinh TEXT NOT NULL, -- PHEP | TRANH_THU
		ma_xa_noi_nghi TEXT,
		tu_ngay TEXT NOT NULL,   -- YYYY-MM-DD
		den_ngay TEXT NOT NULL,  -- YYYY-MM-DD
		tong_so_ngay INTEGER NOT NULL,
		so_ngay_hanh_chinh INTEGER NOT NULL,
		so_ngay_thuong_su_dung INTEGER NOT NULL DEFAULT 0,
		ly_do_ghi_chu TEXT,
		FOREIGN KEY (ky_nghi_id) REFERENCES KyNghi(id) ON DELETE CASCADE,
		FOREIGN KEY (quan_nhan_id) REFERENCES QuanNhan(id) ON DELETE CASCADE
	);
	
		CREATE TABLE IF NOT EXISTS BoPhan (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
			ten_bo_phan TEXT UNIQUE NOT NULL,
			thu_tu INTEGER NOT NULL DEFAULT 2147483647
	);`

	if _, err := db.Exec(schema); err != nil {
		log.Fatalf("Lỗi khởi tạo bảng: %v", err)
	}

	hasBoPhanOrder, err := hasColumn(db, "BoPhan", "thu_tu")
	if err != nil {
		log.Fatalf("Lỗi kiểm tra thứ tự bộ phận: %v", err)
	}
	if !hasBoPhanOrder {
		if err := ensureColumn(db, "BoPhan", "thu_tu", "INTEGER NOT NULL DEFAULT 2147483647"); err != nil {
			log.Fatalf("Lỗi thêm thứ tự bộ phận: %v", err)
		}
		if _, err := db.Exec(`UPDATE BoPhan SET thu_tu = id`); err != nil {
			log.Fatalf("Lỗi chuyển thứ tự bộ phận hiện có: %v", err)
		}
	}

	for _, column := range []struct {
		name       string
		definition string
	}{
		{name: "don_vi_goc", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "don_vi_thuc_te", definition: "TEXT NOT NULL DEFAULT ''"},
		{name: "trang_thai", definition: "TEXT NOT NULL DEFAULT 'HOAT_DONG'"},
		{name: "ly_do_khoa", definition: "TEXT NOT NULL DEFAULT ''"},
	} {
		if err := ensureColumn(db, "QuanNhan", column.name, column.definition); err != nil {
			log.Fatalf("Lỗi cập nhật bảng QuanNhan: %v", err)
		}
	}

	hasLegacyDonVi, err := hasColumn(db, "QuanNhan", "don_vi")
	if err != nil {
		log.Fatalf("Lỗi kiểm tra bảng QuanNhan: %v", err)
	}
	if hasLegacyDonVi {
		if _, err := db.Exec(`
			UPDATE QuanNhan
			SET don_vi_goc = CASE WHEN don_vi_goc = '' THEN don_vi ELSE don_vi_goc END,
			    don_vi_thuc_te = CASE WHEN don_vi_thuc_te = '' THEN don_vi ELSE don_vi_thuc_te END
		`); err != nil {
			log.Fatalf("Lỗi chuyển dữ liệu đơn vị quân nhân: %v", err)
		}
		if _, err := db.Exec(`ALTER TABLE QuanNhan DROP COLUMN don_vi`); err != nil {
			log.Fatalf("Lỗi loại bỏ cột đơn vị cũ: %v", err)
		}
	}
}

func ensureColumn(db *sql.DB, table, column, definition string) error {
	exists, err := hasColumn(db, table, column)
	if err != nil || exists {
		return err
	}
	_, err = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	return err
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var index int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue any
		if err := rows.Scan(&index, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

func seedDefaultData(db *sql.DB) {
	// 1. Tài khoản mặc định
	db.Exec(`INSERT OR IGNORE INTO Users (username, password, ho_ten, role) VALUES 
		('admin', 'admin123', 'Quản trị hệ thống', 'admin'),
		('tonghop', '123456', 'Cán bộ Tổng hợp', 'operator'),
		('thutruong', '123456', 'Thủ trưởng Đơn vị', 'viewer')`)

	// 2. Quy tắc động mặc định
	db.Exec(`INSERT OR IGNORE INTO CauHinh_QuyTac (ma_quy_tac, ten_quy_tac, gia_tri, dang_kich_hoat) VALUES 
		('MAX_TRANH_THU', 'Số ngày nghỉ tranh thủ liên tục tối đa (chưa tính thưởng)', '4', 1),
		('CHAN_VUOT_PHEP', 'Chặn không cho đăng ký nếu vượt quá quỹ phép năm', 'true', 1),
		('BAT_BUOC_LY_DO_TRANH_THU', 'Bắt buộc nhập lý do khi đăng ký tranh thủ', 'true', 1)`)

	// 3. Quy định thâm niên mặc định (chỉ thêm nếu bảng trống)
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM QuyDinh_ThamNien`).Scan(&count)
	if count == 0 {
		db.Exec(`INSERT INTO QuyDinh_ThamNien (tu_nam, den_nam, so_ngay_phep) VALUES 
			(0, 14, 20),
			(15, 24, 25),
			(25, 99, 30)`)
	}
}

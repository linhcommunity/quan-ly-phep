package database

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestCopySQLiteDatabaseIncludesCommittedData(t *testing.T) {
	sourcePath := filepath.Join(t.TempDir(), "source.db")
	sourceDB := InitDB(sourcePath)
	defer sourceDB.Close()

	if _, err := sourceDB.Exec(`
		INSERT INTO Users (username, password, ho_ten, role)
		VALUES ('migration-test', 'secret', 'Migration Test', 'admin')
	`); err != nil {
		t.Fatal(err)
	}

	destinationPath := filepath.Join(t.TempDir(), "destination.db")
	if err := CopySQLiteDatabase(sourcePath, destinationPath); err != nil {
		t.Fatalf("copy database: %v", err)
	}

	destinationDB, err := sql.Open("sqlite", destinationPath)
	if err != nil {
		t.Fatal(err)
	}
	defer destinationDB.Close()

	var name string
	if err := destinationDB.QueryRow(`SELECT ho_ten FROM Users WHERE username = 'migration-test'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Migration Test" {
		t.Fatalf("copied user name = %q, want %q", name, "Migration Test")
	}
}

func TestCreateTablesMigratesLegacyUnitAndStatusFields(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`
		CREATE TABLE QuanNhan (
			id INTEGER PRIMARY KEY,
			ho_ten TEXT NOT NULL,
			cap_bac TEXT NOT NULL,
			chuc_vu TEXT NOT NULL,
			don_vi TEXT NOT NULL,
			sdt TEXT,
			ma_xa_que_quan TEXT,
			nhom_quan_ly TEXT NOT NULL,
			nhap_ngu TEXT NOT NULL
		);
		CREATE TABLE BoPhan (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ten_bo_phan TEXT UNIQUE NOT NULL
		);
		INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi, nhom_quan_ly, nhap_ngu)
		VALUES ('Test', '', '', 'Don vi cu', 'QUAN_LUC', '01/2020');
		INSERT INTO BoPhan (ten_bo_phan) VALUES ('Don vi cu');
	`)
	if err != nil {
		t.Fatal(err)
	}

	createTables(db)

	var donViGoc, donViThucTe, trangThai, lyDoKhoa string
	err = db.QueryRow(`
		SELECT don_vi_goc, don_vi_thuc_te, trang_thai, ly_do_khoa
		FROM QuanNhan WHERE id = 1
	`).Scan(&donViGoc, &donViThucTe, &trangThai, &lyDoKhoa)
	if err != nil {
		t.Fatal(err)
	}
	if donViGoc != "Don vi cu" || donViThucTe != "Don vi cu" {
		t.Fatalf("legacy unit was not preserved: root=%q current=%q", donViGoc, donViThucTe)
	}
	if trangThai != "HOAT_DONG" || lyDoKhoa != "" {
		t.Fatalf("unexpected migrated status: status=%q reason=%q", trangThai, lyDoKhoa)
	}
	if hasLegacyDonVi, err := hasColumn(db, "QuanNhan", "don_vi"); err != nil {
		t.Fatal(err)
	} else if hasLegacyDonVi {
		t.Fatal("legacy don_vi column was not removed")
	}

	var order int
	if err := db.QueryRow(`SELECT thu_tu FROM BoPhan WHERE ten_bo_phan = 'Don vi cu'`).Scan(&order); err != nil {
		t.Fatal(err)
	}
	if order != 1 {
		t.Fatalf("legacy department order = %d, want initial ID order 1", order)
	}
}

package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/xuri/excelize/v2"
	"quan-ly-phep/internal/database"
)

func newLegacyQuanNhanDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE QuanNhan (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ho_ten TEXT NOT NULL,
			cap_bac TEXT NOT NULL,
			chuc_vu TEXT NOT NULL,
			don_vi TEXT NOT NULL,
			sdt TEXT,
			ma_xa_que_quan TEXT,
			nhom_quan_ly TEXT NOT NULL,
			nhap_ngu TEXT NOT NULL
		)
	`)
	closeErr := legacyDB.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}

	db := database.InitDB(dbPath)
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateAndImportQuanNhanAgainstMigratedLegacySchema(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	_, err := db.Exec(`
		INSERT INTO DanhMuc_HanhChinh (ma_xa, ten_xa, ma_tinh, ten_tinh)
		VALUES ('001', 'Test Xa', '01', 'Test Province')
	`)
	if err != nil {
		t.Fatal(err)
	}

	createRequest := httptest.NewRequest(http.MethodPost, "/api/quannhan", strings.NewReader(`{
		"ho_ten": "Manual Test",
		"cap_bac": "2//",
		"chuc_vu": "Test Role",
		"don_vi_goc": "Manual Unit",
		"nhom_quan_ly": "QUAN_LUC",
		"nhap_ngu": "9/2002"
	}`))
	createResponse := httptest.NewRecorder()
	handler.PostQuanNhan(createResponse, createRequest)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("manual create status = %d, want %d: %s", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	var manualMonth, manualRoot, manualCurrent string
	err = db.QueryRow(`
		SELECT nhap_ngu, don_vi_goc, don_vi_thuc_te
		FROM QuanNhan WHERE ho_ten = 'Manual Test'
	`).Scan(&manualMonth, &manualRoot, &manualCurrent)
	if err != nil {
		t.Fatal(err)
	}
	if manualMonth != "09/2002" || manualRoot != "Manual Unit" || manualCurrent != "Manual Unit" {
		t.Fatalf("manual record was not normalized: month=%q root=%q current=%q", manualMonth, manualRoot, manualCurrent)
	}

	var csvBody bytes.Buffer
	writer := multipart.NewWriter(&csvBody)
	file, err := writer.CreateFormFile("file", "qs.csv")
	if err != nil {
		t.Fatal(err)
	}
	csvWriter := csv.NewWriter(file)
	rows := [][]string{
		{"TT", "Họ và tên", "nhập ngũ", "C.bậc", "Chức vụ", "Gốc", "Hiện tại", "Loại", "Xã", "Tỉnh"},
		{"1", "CSV Test", "9/2001", "3//", "Test Role", "Root Unit", "Current Unit", "Cán bộ", "Xã Test Xa", "Tỉnh Test Province"},
	}
	if err := csvWriter.WriteAll(rows); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	importRequest := httptest.NewRequest(http.MethodPost, "/api/quannhan/import", &csvBody)
	importRequest.Header.Set("Content-Type", writer.FormDataContentType())
	importResponse := httptest.NewRecorder()
	handler.ImportQuanNhanFile(importResponse, importRequest)
	if importResponse.Code != http.StatusOK {
		t.Fatalf("CSV import status = %d, want %d: %s", importResponse.Code, http.StatusOK, importResponse.Body.String())
	}
	var result struct {
		Message  string          `json:"message"`
		Warnings []ImportWarning `json:"warnings"`
	}
	if err := json.Unmarshal(importResponse.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Message, "1 quân nhân") {
		t.Fatalf("unexpected import result: %q", result.Message)
	}
	if len(result.Warnings) != 0 {
		t.Fatalf("unexpected administrative lookup warnings: %+v", result.Warnings)
	}

	var csvMonth, csvRoot, csvCurrent, nhomQuanLy, xa string
	err = db.QueryRow(`
		SELECT nhap_ngu, don_vi_goc, don_vi_thuc_te, nhom_quan_ly, ma_xa_que_quan
		FROM QuanNhan WHERE ho_ten = 'CSV Test'
	`).Scan(&csvMonth, &csvRoot, &csvCurrent, &nhomQuanLy, &xa)
	if err != nil {
		t.Fatal(err)
	}
	if csvMonth != "09/2001" || csvRoot != "Root Unit" || csvCurrent != "Current Unit" || nhomQuanLy != "CAN_BO" || xa != "001" {
		t.Fatalf("CSV row was mapped incorrectly: month=%q root=%q current=%q group=%q xa=%q", csvMonth, csvRoot, csvCurrent, nhomQuanLy, xa)
	}
}

func TestImportQuanNhanRejectsInvalidRowsWithoutPartialWrites(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	var csvBody bytes.Buffer
	writer := multipart.NewWriter(&csvBody)
	file, err := writer.CreateFormFile("file", "qs.csv")
	if err != nil {
		t.Fatal(err)
	}
	csvWriter := csv.NewWriter(file)
	if err := csvWriter.WriteAll([][]string{
		{"TT", "Họ và tên", "nhập ngũ", "C.bậc", "Chức vụ", "Gốc", "Hiện tại", "Loại", "Xã", "Tỉnh"},
		{"1", "Valid Test", "9/2001", "3//", "Role", "Unit", "", "QUAN_LUC", "", ""},
		{"2", "Invalid Test", "13/2001", "3//", "Role", "Unit", "", "QUAN_LUC", "", ""},
	}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/quannhan/import", &csvBody)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	handler.ImportQuanNhanFile(response, request)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid CSV status = %d, want %d: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM QuanNhan`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid import partially inserted %d rows", count)
	}
}

func TestImportQuanNhanXLSX(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	workbook := excelize.NewFile()
	defer workbook.Close()
	sheetName := workbook.GetSheetName(0)
	rows := [][]interface{}{
		{"TT", "Họ và tên", "nhập ngũ", "C.bậc", "Chức vụ", "Gốc", "Hiện tại", "Loại", "Xã", "Tỉnh"},
		{"1", "Excel Test", "10/2011", "3//", "Test Role", "Root Unit", "Current Unit", "QUAN_LUC", "", ""},
	}
	for i, row := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		if err != nil {
			t.Fatal(err)
		}
		if err := workbook.SetSheetRow(sheetName, cell, &row); err != nil {
			t.Fatal(err)
		}
	}
	workbookData, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", "qs.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(workbookData.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/quannhan/import", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	handler.ImportQuanNhanFile(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("XLSX import status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM QuanNhan WHERE ho_ten = 'Excel Test'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("XLSX import inserted %d rows, want 1", count)
	}
}

func TestDeleteKyNghiCascadesAndRefundsAwards(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	res, err := db.Exec(`
		INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, nhom_quan_ly, nhap_ngu)
		VALUES ('Test Person', '1//', 'Test', 'Unit', 'Unit', 'QUAN_LUC', '01/2000')
	`)
	if err != nil {
		t.Fatal(err)
	}
	personID, _ := res.LastInsertId()

	res, err = db.Exec(`INSERT INTO Thuong_TranhThu (quan_nhan_id, so_ngay_thuong, so_ngay_da_dung, ly_do, ngay_cap) VALUES (?, 4, 3, 'Test', '2026-11-24')`, personID)
	if err != nil {
		t.Fatal(err)
	}
	res, err = db.Exec(`INSERT INTO KyNghi (ten_ky_nghi, ngay_tao) VALUES ('Test period', '2026-11-24')`)
	if err != nil {
		t.Fatal(err)
	}
	periodID, _ := res.LastInsertId()

	_, err = db.Exec(`
		INSERT INTO ChiTiet_DangKy
		(ky_nghi_id, quan_nhan_id, loai_hinh, ma_xa_noi_nghi, tu_ngay, den_ngay, tong_so_ngay, so_ngay_hanh_chinh, so_ngay_thuong_su_dung, ly_do_ghi_chu)
		VALUES (?, ?, 'TRANH_THU', '', '2026-11-28', '2026-11-29', 2, 2, 2, 'Test')
	`, periodID, personID)
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodDelete, "/api/kynghi/"+strconv.FormatInt(periodID, 10), nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", strconv.FormatInt(periodID, 10))
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	response := httptest.NewRecorder()
	handler.DeleteKyNghi(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("delete period status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	var periodCount, detailCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM KyNghi WHERE id = ?`, periodID).Scan(&periodCount); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM ChiTiet_DangKy WHERE ky_nghi_id = ?`, periodID).Scan(&detailCount); err != nil {
		t.Fatal(err)
	}
	var used int
	if err := db.QueryRow(`SELECT so_ngay_da_dung FROM Thuong_TranhThu WHERE quan_nhan_id = ?`, personID).Scan(&used); err != nil {
		t.Fatal(err)
	}
	if periodCount != 0 || detailCount != 0 || used != 1 {
		t.Fatalf("delete period result: period=%d detail=%d used=%d", periodCount, detailCount, used)
	}
}

func TestPutSoDienThoaiQuanNhanValidatesAndUpdatesPhone(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}
	res, err := db.Exec(`
		INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, nhom_quan_ly, nhap_ngu)
		VALUES ('Phone Test', '1//', 'Test', 'Unit', 'Unit', 'QUAN_LUC', '01/2000')
	`)
	if err != nil {
		t.Fatal(err)
	}
	personID, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	for _, invalid := range []string{"", "012345678", "1234567890", "012345678a", "+84123456789"} {
		requestBody, err := json.Marshal(map[string]string{"sdt": invalid})
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPut, "/api/quannhan/"+strconv.FormatInt(personID, 10)+"/sdt", bytes.NewReader(requestBody))
		routeContext := chi.NewRouteContext()
		routeContext.URLParams.Add("id", strconv.FormatInt(personID, 10))
		request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
		response := httptest.NewRecorder()
		handler.PutSoDienThoaiQuanNhan(response, request)
		if response.Code != http.StatusUnprocessableEntity {
			t.Errorf("phone %q: status = %d, want %d", invalid, response.Code, http.StatusUnprocessableEntity)
		}
	}

	request := httptest.NewRequest(http.MethodPut, "/api/quannhan/"+strconv.FormatInt(personID, 10)+"/sdt", strings.NewReader(`{"sdt":"0912345678"}`))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", strconv.FormatInt(personID, 10))
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	response := httptest.NewRecorder()
	handler.PutSoDienThoaiQuanNhan(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("valid phone status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}

	var saved string
	if err := db.QueryRow(`SELECT sdt FROM QuanNhan WHERE id = ?`, personID).Scan(&saved); err != nil {
		t.Fatal(err)
	}
	if saved != "0912345678" {
		t.Fatalf("saved phone does not match valid input")
	}
}

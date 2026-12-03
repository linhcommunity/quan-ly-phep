package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostGiamThuongTranhThuReducesOnlyUnusedDays(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	personResult, err := db.Exec(`
		INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, nhom_quan_ly, nhap_ngu)
		VALUES ('Test Person', '1//', 'Trợ lý', 'Đơn vị', 'Đơn vị', 'QUAN_LUC', '01/2000')
	`)
	if err != nil {
		t.Fatal(err)
	}
	personID, err := personResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO Thuong_TranhThu (quan_nhan_id, so_ngay_thuong, so_ngay_da_dung, ly_do, ngay_cap)
		VALUES (?, 5, 2, 'Thưởng ban đầu', '2026-11-24')
	`, personID); err != nil {
		t.Fatal(err)
	}

	sendReduction := func(days int) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(map[string]any{
			"quan_nhan_id":   personID,
			"so_ngay_thuong": days,
			"ly_do":          "Điều chỉnh cấp nhầm",
		})
		if err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/api/thuong-tranh-thu/giam", bytes.NewReader(body))
		response := httptest.NewRecorder()
		handler.PostGiamThuongTranhThu(response, request)
		return response
	}

	response := sendReduction(2)
	if response.Code != http.StatusCreated {
		t.Fatalf("reduction status = %d, want %d: %s", response.Code, http.StatusCreated, response.Body.String())
	}

	var balance int
	if err := db.QueryRow(`
		SELECT COALESCE(SUM(so_ngay_thuong - so_ngay_da_dung), 0)
		FROM Thuong_TranhThu WHERE quan_nhan_id = ?
	`, personID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 1 {
		t.Fatalf("remaining bonus days = %d, want 1", balance)
	}

	var adjustedTotal, used int
	var adjustmentReason string
	if err := db.QueryRow(`
		SELECT so_ngay_thuong, so_ngay_da_dung, ly_do
		FROM Thuong_TranhThu
		WHERE quan_nhan_id = ? AND ly_do LIKE 'Thưởng ban đầu%'
	`, personID).Scan(&adjustedTotal, &used, &adjustmentReason); err != nil {
		t.Fatal(err)
	}
	if adjustedTotal != 3 || used != 2 || !strings.Contains(adjustmentReason, "Giảm 2 ngày: Điều chỉnh cấp nhầm") {
		t.Fatalf("adjusted award = (%d, %d, %q), want total 3, used 2, and adjustment reason", adjustedTotal, used, adjustmentReason)
	}

	response = sendReduction(2)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("excessive reduction status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	if err := db.QueryRow(`
		SELECT COALESCE(SUM(so_ngay_thuong - so_ngay_da_dung), 0)
		FROM Thuong_TranhThu WHERE quan_nhan_id = ?
	`, personID).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if balance != 1 {
		t.Fatalf("balance after rejected reduction = %d, want 1", balance)
	}
}

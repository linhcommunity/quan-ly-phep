package handlers

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/xuri/excelize/v2"
)

func TestExportExcelTrinhKySeparatesFieldsAndUsesReadableCellFill(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	if _, err := db.Exec(`
		INSERT INTO DanhMuc_HanhChinh (ma_xa, ten_xa, ma_tinh, ten_tinh)
		VALUES ('001', 'Test Xa', '01', 'Test Province')
	`); err != nil {
		t.Fatal(err)
	}
	periodResult, err := db.Exec(`INSERT INTO KyNghi (ten_ky_nghi, ngay_tao) VALUES ('Test period', '2026-11-20')`)
	if err != nil {
		t.Fatal(err)
	}
	periodID, err := periodResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}

	groups := []struct {
		name         string
		managerGroup string
		phone        string
		note         string
		leaveType    string
		description  string
	}{
		{name: "Can Bo Test", managerGroup: "CAN_BO", phone: "0912345678", note: "Cong tac", leaveType: "PHEP", description: "Nghỉ phép"},
		{name: "Quan Luc Test", managerGroup: "QUAN_LUC", phone: "0987654321", note: "Ve tham nha", leaveType: "TRANH_THU", description: "Tranh thủ"},
	}
	for _, group := range groups {
		personResult, err := db.Exec(`
			INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, sdt, nhom_quan_ly, nhap_ngu)
			VALUES (?, '1//', 'Trợ lý', 'Đơn vị gốc', 'Đơn vị hiện tại', ?, ?, '01/2000')
		`, group.name, group.phone, group.managerGroup)
		if err != nil {
			t.Fatal(err)
		}
		personID, err := personResult.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`
			INSERT INTO ChiTiet_DangKy
			(ky_nghi_id, quan_nhan_id, loai_hinh, ma_xa_noi_nghi, tu_ngay, den_ngay, tong_so_ngay, so_ngay_hanh_chinh, ly_do_ghi_chu)
			VALUES (?, ?, ?, '001', '2026-11-21', '2026-11-22', 2, 2, ?)
		`, periodID, personID, group.leaveType, group.note); err != nil {
			t.Fatal(err)
		}
	}

	for _, group := range groups {
		t.Run(group.description, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/kynghi/%d/export?nhom=%s", periodID, group.managerGroup), nil)
			routeContext := chi.NewRouteContext()
			routeContext.URLParams.Add("kyNghiId", strconv.FormatInt(periodID, 10))
			request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
			response := httptest.NewRecorder()

			handler.ExportExcelTrinhKy(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("export status = %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
			}

			workbook, err := excelize.OpenReader(bytes.NewReader(response.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer workbook.Close()

			for cell, want := range map[string]string{
				"L4": "Ghi chú",
				"B5": group.name,
				"F5": group.description,
				"G5": "21/11/2026",
				"H5": "22/11/2026",
				"J5": "Test Xa, Test Province",
				"K5": group.phone,
				"L5": group.note,
			} {
				got, err := workbook.GetCellValue("DanhSach", cell)
				if err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("%s = %q, want %q", cell, got, want)
				}
			}

			for _, cell := range []string{"A3", "B5"} {
				styleID, err := workbook.GetCellStyle("DanhSach", cell)
				if err != nil {
					t.Fatal(err)
				}
				style, err := workbook.GetStyle(styleID)
				if err != nil {
					t.Fatal(err)
				}
				if style.Fill.Type != "pattern" || len(style.Fill.Color) == 0 || style.Fill.Color[0] != "FFFFFF" {
					t.Errorf("%s fill = %#v, want explicit white fill", cell, style.Fill)
				}
			}
		})
	}
}

func TestExportExcelTrinhKyReturnsNotFoundForUnknownPeriod(t *testing.T) {
	handler := &APIHandler{DB: newLegacyQuanNhanDB(t)}
	request := httptest.NewRequest(http.MethodGet, "/api/kynghi/999/export?nhom=CAN_BO", nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("kyNghiId", "999")
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	response := httptest.NewRecorder()

	handler.ExportExcelTrinhKy(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("unknown period status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestBoPhanOrderPersistsAcrossConsumers(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}

	personIDs := make(map[string]int64)
	for _, unit := range []string{"Don vi A", "Don vi B"} {
		result, err := db.Exec(`
			INSERT INTO QuanNhan (ho_ten, cap_bac, chuc_vu, don_vi_goc, don_vi_thuc_te, nhom_quan_ly, nhap_ngu)
			VALUES (?, '1//', 'Trợ lý', ?, ?, 'CAN_BO', '01/2000')
		`, unit, unit, unit)
		if err != nil {
			t.Fatal(err)
		}
		personIDs[unit], err = result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
	}
	periodResult, err := db.Exec(`INSERT INTO KyNghi (ten_ky_nghi, ngay_tao) VALUES ('Test', '2026-11-24')`)
	if err != nil {
		t.Fatal(err)
	}
	periodID, err := periodResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	for _, unit := range []string{"Don vi A", "Don vi B"} {
		if _, err := db.Exec(`
			INSERT INTO ChiTiet_DangKy
			(ky_nghi_id, quan_nhan_id, loai_hinh, tu_ngay, den_ngay, tong_so_ngay, so_ngay_hanh_chinh)
			VALUES (?, ?, 'PHEP', '2026-11-24', '2026-11-24', 1, 1)
		`, periodID, personIDs[unit]); err != nil {
			t.Fatal(err)
		}
	}

	listResponse := httptest.NewRecorder()
	handler.GetBoPhanList(listResponse, httptest.NewRequest(http.MethodGet, "/api/bophan", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("get departments status = %d: %s", listResponse.Code, listResponse.Body.String())
	}
	var departments []struct {
		ID   int    `json:"id"`
		Name string `json:"ten_bo_phan"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &departments); err != nil {
		t.Fatal(err)
	}
	idsByName := make(map[string]int, len(departments))
	for _, department := range departments {
		idsByName[department.Name] = department.ID
	}
	orderedIDs := []int{idsByName["Don vi B"], idsByName["Don vi A"]}
	if orderedIDs[0] == 0 || orderedIDs[1] == 0 {
		t.Fatalf("department IDs were not returned: %#v", idsByName)
	}

	reorderBody, err := json.Marshal(map[string][]int{"ids": orderedIDs})
	if err != nil {
		t.Fatal(err)
	}
	reorderResponse := httptest.NewRecorder()
	handler.PutBoPhanOrder(reorderResponse, httptest.NewRequest(http.MethodPut, "/api/bophan/order", bytes.NewReader(reorderBody)))
	if reorderResponse.Code != http.StatusOK {
		t.Fatalf("reorder status = %d, want %d: %s", reorderResponse.Code, http.StatusOK, reorderResponse.Body.String())
	}

	assertNames := func(label string, got []string) {
		t.Helper()
		want := []string{"Don vi B", "Don vi A"}
		if len(got) != len(want) {
			t.Fatalf("%s returned %d rows, want %d: %#v", label, len(got), len(want), got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s order = %#v, want %#v", label, got, want)
			}
		}
	}

	listResponse = httptest.NewRecorder()
	handler.GetBoPhanList(listResponse, httptest.NewRequest(http.MethodGet, "/api/bophan", nil))
	var orderedDepartments []struct {
		Name string `json:"ten_bo_phan"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &orderedDepartments); err != nil {
		t.Fatal(err)
	}
	departmentNames := make([]string, len(orderedDepartments))
	for i, department := range orderedDepartments {
		departmentNames[i] = department.Name
	}
	assertNames("department list", departmentNames)

	rosterResponse := httptest.NewRecorder()
	handler.GetDanhSachQuanNhan(rosterResponse, httptest.NewRequest(http.MethodGet, "/api/quannhan", nil))
	var roster []struct {
		HoTen string `json:"ho_ten"`
	}
	if err := json.Unmarshal(rosterResponse.Body.Bytes(), &roster); err != nil {
		t.Fatal(err)
	}
	rosterNames := make([]string, len(roster))
	for i, person := range roster {
		rosterNames[i] = person.HoTen
	}
	assertNames("personnel list", rosterNames)

	ganttResponse := httptest.NewRecorder()
	handler.GetGanttData(ganttResponse, httptest.NewRequest(http.MethodGet, "/api/gantt?tu_ngay=2026-11-24&den_ngay=2026-11-24", nil))
	var ganttRows []struct {
		HoTen string `json:"ho_ten"`
	}
	if err := json.Unmarshal(ganttResponse.Body.Bytes(), &ganttRows); err != nil {
		t.Fatal(err)
	}
	ganttNames := make([]string, len(ganttRows))
	for i, row := range ganttRows {
		ganttNames[i] = row.HoTen
	}
	assertNames("Gantt list", ganttNames)

	trinhKyRequest := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/kynghi/%d/trinh-ky", periodID), nil)
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("kyNghiId", strconv.FormatInt(periodID, 10))
	trinhKyRequest = trinhKyRequest.WithContext(context.WithValue(trinhKyRequest.Context(), chi.RouteCtxKey, routeContext))
	trinhKyResponse := httptest.NewRecorder()
	handler.GetDanhSachTrinhKy(trinhKyResponse, trinhKyRequest)
	var trinhKy struct {
		CanBo []struct {
			HoTen string `json:"ho_ten"`
		} `json:"can_bo_quan_ly"`
	}
	if err := json.Unmarshal(trinhKyResponse.Body.Bytes(), &trinhKy); err != nil {
		t.Fatal(err)
	}
	trinhKyNames := make([]string, len(trinhKy.CanBo))
	for i, row := range trinhKy.CanBo {
		trinhKyNames[i] = row.HoTen
	}
	assertNames("approval list", trinhKyNames)
}

func TestPutBoPhanOrderRejectsDuplicateIDs(t *testing.T) {
	db := newLegacyQuanNhanDB(t)
	handler := &APIHandler{DB: db}
	if _, err := db.Exec(`INSERT INTO BoPhan (ten_bo_phan) VALUES ('Don vi A')`); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := db.QueryRow(`SELECT id FROM BoPhan WHERE ten_bo_phan = 'Don vi A'`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	body, err := json.Marshal(map[string][]int{"ids": {id, id}})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.PutBoPhanOrder(response, httptest.NewRequest(http.MethodPut, "/api/bophan/order", bytes.NewReader(body)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("duplicate IDs status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

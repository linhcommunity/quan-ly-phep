// File: internal/export/excel.go
package export

import (
	"bytes"
	"fmt"
	"quan-ly-phep/internal/models"
	"time"

	"github.com/xuri/excelize/v2"
)

// TaoFileTrinhKy xuất file Excel chuẩn mẫu trình ký cho từng nhóm (CAN_BO hoặc QUAN_LUC)
func TaoFileTrinhKy(tenKyNghi string, nhom string, danhSach []models.ChiTietDangKy) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	sheet := "DanhSach"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}

	// Thiết lập khổ giấy A4 ngang để in đủ các cột
	if err := f.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Size:        func(v int) *int { return &v }(9), // A4
		Orientation: func(v string) *string { return &v }("landscape"),
	}); err != nil {
		return nil, err
	}

	border := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
	}
	baseStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "000000", Family: "Times New Roman"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FFFFFF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	titleStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Family: "Times New Roman", Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FFFFFF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Family: "Times New Roman", Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E2E8F0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    border,
	})
	if err != nil {
		return nil, err
	}
	cellStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 11, Family: "Times New Roman", Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FFFFFF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
		Border:    border,
	})
	if err != nil {
		return nil, err
	}
	signStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Family: "Times New Roman", Color: "000000"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"FFFFFF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, err
	}

	// Tiêu đề đầu trang
	tieuDeNhom := "DIỆN CÁN BỘ QUẢN LÝ"
	chucDanhKy := "THỦ TRƯỞNG PHỤ TRÁCH CÁN BỘ"
	if nhom == "QUAN_LUC" {
		tieuDeNhom = "DIỆN QUÂN LỰC QUẢN LÝ"
		chucDanhKy = "THỦ TRƯỞNG PHỤ TRÁCH QUÂN LỰC"
	}

	signRow := len(danhSach) + 7
	if err := f.SetCellStyle(sheet, "A1", fmt.Sprintf("L%d", signRow), baseStyle); err != nil {
		return nil, err
	}
	for _, merge := range [][2]string{{"A1", "L1"}, {"A2", "L2"}} {
		if err := f.MergeCell(sheet, merge[0], merge[1]); err != nil {
			return nil, err
		}
	}
	if err := f.SetCellValue(sheet, "A1", fmt.Sprintf("DANH SÁCH ĐĂNG KÝ NGHỈ PHÉP, TRANH THỦ (%s)", tieuDeNhom)); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, "A1", "L1", titleStyle); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, "A2", fmt.Sprintf("Đợt: %s", tenKyNghi)); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, "A2", "L2", signStyle); err != nil {
		return nil, err
	}

	// Header bảng
	headers := []string{"STT", "Họ và tên", "Cấp bậc", "Chức vụ", "Đơn vị", "Hình thức", "Từ ngày", "Đến ngày", "Số ngày", "Nơi nghỉ", "Số điện thoại", "Ghi chú"}
	cols := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L"}
	widths := []float64{6, 22, 12, 16, 15, 13, 13, 13, 9, 25, 17, 22}

	for i, h := range headers {
		cell := fmt.Sprintf("%s4", cols[i])
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, cell, cell, headerStyle); err != nil {
			return nil, err
		}
		if err := f.SetColWidth(sheet, cols[i], cols[i], widths[i]); err != nil {
			return nil, err
		}
	}
	if err := f.SetRowHeight(sheet, 4, 28); err != nil {
		return nil, err
	}

	// Đổ dữ liệu từng quân nhân
	rowIdx := 5
	for idx, item := range danhSach {
		hinhThuc := "Tranh thủ"
		if item.LoaiHinh == "PHEP" {
			hinhThuc = "Nghỉ phép"
		}

		values := []any{
			idx + 1, item.HoTen, item.CapBac, item.ChucVu, item.DonVi,
			hinhThuc, formatVietnameseDate(item.TuNgay), formatVietnameseDate(item.DenNgay), item.TongSoNgay,
			item.TenNoiNghi, item.SDT, item.LyDoGhiChu,
		}
		for cIdx, val := range values {
			cell := fmt.Sprintf("%s%d", cols[cIdx], rowIdx)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return nil, err
			}
			if err := f.SetCellStyle(sheet, cell, cell, cellStyle); err != nil {
				return nil, err
			}
		}
		if err := f.SetRowHeight(sheet, rowIdx, 30); err != nil {
			return nil, err
		}
		rowIdx++
	}

	// Khu vực ký duyệt cuối trang
	leftStart, leftEnd := fmt.Sprintf("B%d", signRow), fmt.Sprintf("D%d", signRow)
	rightStart, rightEnd := fmt.Sprintf("H%d", signRow), fmt.Sprintf("L%d", signRow)
	for _, merge := range [][2]string{{leftStart, leftEnd}, {rightStart, rightEnd}} {
		if err := f.MergeCell(sheet, merge[0], merge[1]); err != nil {
			return nil, err
		}
	}
	if err := f.SetCellValue(sheet, leftStart, "NGƯỜI TỔNG HỢP"); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, leftStart, leftEnd, signStyle); err != nil {
		return nil, err
	}
	if err := f.SetCellValue(sheet, rightStart, chucDanhKy); err != nil {
		return nil, err
	}
	if err := f.SetCellStyle(sheet, rightStart, rightEnd, signStyle); err != nil {
		return nil, err
	}

	return f.WriteToBuffer()
}

func formatVietnameseDate(value string) string {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return value
	}
	return date.Format("02/01/2006")
}

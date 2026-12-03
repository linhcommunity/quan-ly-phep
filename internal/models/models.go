// File: internal/models/models.go
package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // Ẩn khi trả về JSON
	HoTen    string `json:"ho_ten"`
	Role     string `json:"role"` // "admin" | "operator" | "viewer"
}

type HanhChinh struct {
	MaXa    string `json:"ma_xa"`
	TenXa   string `json:"ten_xa"`
	MaTinh  string `json:"ma_tinh"`
	TenTinh string `json:"ten_tinh"`
}

type QuyDinhThamNien struct {
	ID         int `json:"id"`
	TuNam      int `json:"tu_nam"`
	DenNam     int `json:"den_nam"`
	SoNgayPhep int `json:"so_ngay_phep"`
}

type QuyDinhDuongDi struct {
	MaTinh        string `json:"ma_tinh"`
	TenTinh       string `json:"ten_tinh"`
	SoNgayDiDuong int    `json:"so_ngay_di_duong"`
}

type CauHinhQuyTac struct {
	MaQuyTac     string `json:"ma_quy_tac"`
	TenQuyTac    string `json:"ten_quy_tac"`
	GiaTri       string `json:"gia_tri"`
	DangKichHoat bool   `json:"dang_kich_hoat"`
}

type QuanNhan struct {
	ID            int    `json:"id"`
	HoTen         string `json:"ho_ten"`
	CapBac        string `json:"cap_bac"`
	ChucVu        string `json:"chuc_vu"`
	DonVi         string `json:"don_vi"`
	DonViGoc      string `json:"don_vi_goc,omitempty"`
	DonViThucTe   string `json:"don_vi_thuc_te,omitempty"`
	SDT           string `json:"sdt"`
	MaXaQueQuan   string `json:"ma_xa_que_quan"`
	DiaChiHienThi string `json:"dia_chi_hien_thi,omitempty"`
	NhomQuanLy    string `json:"nhom_quan_ly"` // "CAN_BO" | "QUAN_LUC"
	NhapNgu       string `json:"nhap_ngu"`     // Chấp nhận "MM/YYYY" hoặc "M/YYYY"; lưu chuẩn "MM/YYYY"
	TrangThai     string `json:"trang_thai"`
	LyDoKhoa      string `json:"ly_do_khoa,omitempty"`
}

type ChiTietQuanNhan struct {
	QuanNhan
	ThamNienNam           int             `json:"tham_nien_nam"`
	PhepThamNien          int             `json:"phep_tham_nien"`
	PhepDuongDi           int             `json:"phep_duong_di"`
	TongPhepNam           int             `json:"tong_phep_nam"`
	DaNghiPhep            int             `json:"da_nghi_phep"`
	ConLaiPhep            int             `json:"con_lai_phep"`
	NgayTranhThuHanhChinh int             `json:"ngay_tranh_thu_hanh_chinh"`
	NgayThuongConLai      int             `json:"ngay_thuong_con_lai"`
	LichSuNghi            []ChiTietDangKy `json:"lich_su_nghi"`
}

type ThuongTranhThu struct {
	ID           int    `json:"id"`
	QuanNhanID   int    `json:"quan_nhan_id"`
	SoNgayThuong int    `json:"so_ngay_thuong"`
	SoNgayDaDung int    `json:"so_ngay_da_dung"`
	LyDo         string `json:"ly_do"`
	NgayCap      string `json:"ngay_cap"`
}

type KyNghi struct {
	ID         int    `json:"id"`
	TenKyNghi  string `json:"ten_ky_nghi"`
	NgayTao    string `json:"ngay_tao"`
	TongNguoi  int    `json:"tong_nguoi"`
	MinTuNgay  string `json:"min_tu_ngay"`
	MaxDenNgay string `json:"max_den_ngay"`
}

type ChiTietDangKy struct {
	ID                 int    `json:"id"`
	KyNghiID           int    `json:"ky_nghi_id"`
	QuanNhanID         int    `json:"quan_nhan_id"`
	HoTen              string `json:"ho_ten,omitempty"`
	CapBac             string `json:"cap_bac,omitempty"`
	ChucVu             string `json:"chuc_vu,omitempty"`
	DonVi              string `json:"don_vi,omitempty"`
	NhomQuanLy         string `json:"nhom_quan_ly,omitempty"`
	SDT                string `json:"sdt,omitempty"`
	LoaiHinh           string `json:"loai_hinh"` // "PHEP" | "TRANH_THU"
	MaXaNoiNghi        string `json:"ma_xa_noi_nghi"`
	TenNoiNghi         string `json:"ten_noi_nghi,omitempty"`
	TuNgay             string `json:"tu_ngay"`  // "YYYY-MM-DD"
	DenNgay            string `json:"den_ngay"` // "YYYY-MM-DD"
	TongSoNgay         int    `json:"tong_so_ngay"`
	SoNgayHanhChinh    int    `json:"so_ngay_hanh_chinh"`
	SoNgayThuongSuDung int    `json:"so_ngay_thuong_su_dung"`
	LyDoGhiChu         string `json:"ly_do_ghi_chu"`
}

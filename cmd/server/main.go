// File: cmd/server/main.go
package main

import (
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	frontendassets "quan-ly-phep/frontend"
	"quan-ly-phep/internal/database"
	"quan-ly-phep/internal/handlers"
	"quan-ly-phep/internal/rules"
	"runtime"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	dbPath, err := resolveDatabasePath()
	if err != nil {
		log.Fatalf("Lỗi xác định đường dẫn database: %v", err)
	}
	log.Printf("Database SQLite: %s", dbPath)
	db := database.InitDB(dbPath)
	defer db.Close()

	engine := rules.NewRuleEngine(db)
	api := &handlers.APIHandler{DB: db, Engine: engine}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-User-Role"},
	}))

	r.Route("/api", func(r chi.Router) {
		// 1. Nhóm Viewer + Operator + Admin (Chỉ xem, tra cứu, tải báo cáo)
		r.Group(func(r chi.Router) {
			r.Use(handlers.RoleMiddleware("viewer", "operator", "admin"))
			r.Get("/quannhan", api.GetDanhSachQuanNhan)
			r.Get("/quannhan/{id}", api.GetChiTietQuanNhan)
			r.Get("/bophan", api.GetBoPhanList)
			r.Get("/kynghi", api.GetKyNghiList)
			r.Get("/kynghi/{kyNghiId}/trinh-ky", api.GetDanhSachTrinhKy)
			r.Get("/kynghi/{kyNghiId}/export", api.ExportExcelTrinhKy)
			r.Get("/gantt", api.GetGanttData)
			r.Get("/hanh-chinh", api.SearchHanhChinh)
			r.Get("/tinh", api.GetDanhSachTinh)
			r.Get("/xa", api.GetDanhSachXaTheoTinh)
			r.Get("/quy-dinh/tham-nien", api.GetQuyDinhThamNien)
		})

		// 2. Nhóm Operator + Admin (Quản lý quân số, lập đợt nghỉ, thưởng tranh thủ)
		r.Group(func(r chi.Router) {
			r.Use(handlers.RoleMiddleware("operator", "admin"))
			r.Post("/quannhan", api.PostQuanNhan)
			r.Put("/quannhan/{id}", api.PutQuanNhan)
			r.Put("/quannhan/{id}/sdt", api.PutSoDienThoaiQuanNhan)
			r.Delete("/quannhan/{id}", api.DeleteQuanNhan)
			r.Put("/quannhan/{id}/trang-thai", api.PutTrangThaiQuanNhan)
			r.Post("/quannhan/import", api.ImportQuanNhanFile)

			r.Post("/bophan", api.PostBoPhan)
			r.Post("/bophan/dieu-dong", api.PostDieuDongLamThoi)
			r.Put("/bophan/order", api.PutBoPhanOrder)
			r.Put("/bophan/{id}", api.PutBoPhan)
			r.Delete("/bophan/{id}", api.DeleteBoPhan)
			r.Post("/kynghi", api.PostKyNghi)
			r.Delete("/kynghi/{id}", api.DeleteKyNghi)
			r.Post("/dang-ky", api.PostDangKyNghi)
			r.Delete("/dang-ky/{id}", api.DeleteDangKy)
			r.Post("/thuong-tranh-thu/giam", api.PostGiamThuongTranhThu)
			r.Post("/thuong-tranh-thu", api.PostThuongTranhThu)
		})

		// 3. Nhóm chỉ Admin (Cấu hình quy tắc, quy định phép, import địa giới hành chính)
		r.Group(func(r chi.Router) {
			r.Use(handlers.RoleMiddleware("admin"))
			r.Put("/quy-tac", api.PutQuyTac)
			r.Put("/quy-dinh/duong-di", api.PutQuyDinhDuongDi)
			r.Post("/hanh-chinh/import", api.ImportCSVHanhChinh)
			r.Post("/quy-dinh/tham-nien", api.PostQuyDinhThamNien)
			r.Delete("/quy-dinh/tham-nien/{id}", api.DeleteQuyDinhThamNien)
		})
	})
	distFS, err := fs.Sub(frontendassets.FS, "dist")
	if err != nil {
		log.Fatalf("Lỗi nạp giao diện nhúng: %v", err)
	}

	r.NotFound(serveFrontend(distFS))

	addr := "0.0.0.0:8080"
	log.Printf("Hệ thống Quản lý Phép & Tranh thủ đang chạy tại http://localhost:8080")
	if ip := getLocalIP(); ip != "" {
		log.Printf("Truy cập trong mạng LAN: http://%s:8080", ip)
	}
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func resolveDatabasePath() (string, error) {
	configuredDataDir := os.Getenv("QUAN_LY_PHEP_DATA_DIR")
	if configuredDataDir != "" {
		return resolveDatabasePathFor("", configuredDataDir)
	}

	var executable string
	var err error
	executable, err = os.Executable()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		return resolveWindowsDatabasePath(executable)
	}
	return resolveDatabasePathFor(executable, "")
}

func resolveDatabasePathFor(executable, configuredDataDir string) (string, error) {
	dataDir := configuredDataDir
	if dataDir == "" {
		dataDir = filepath.Join(filepath.Dir(executable), "data")
	}
	dataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dataDir, "don_vi.db"), nil
}

func resolveWindowsDatabasePath(executable string) (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	workingDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return resolveWindowsDatabasePathFor(executable, configDir, workingDir)
}

func resolveWindowsDatabasePathFor(executable, configDir, workingDir string) (string, error) {
	targetDir := filepath.Join(configDir, "QuanLyPhep", "data")
	targetPath, err := resolveDatabasePathFor("", targetDir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(targetPath); err == nil {
		return targetPath, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}

	legacyPaths := []string{
		filepath.Join(filepath.Dir(executable), "data", "don_vi.db"),
		filepath.Join(workingDir, "data", "don_vi.db"),
	}
	for _, sourcePath := range legacyPaths {
		if filepath.Clean(sourcePath) == filepath.Clean(targetPath) {
			continue
		}
		if _, err := os.Stat(sourcePath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", err
		}
		if err := database.CopySQLiteDatabase(sourcePath, targetPath); err != nil {
			return "", fmt.Errorf("sao chép database cũ từ %s: %w", sourcePath, err)
		}
		log.Printf("Đã chuyển database cũ từ %s sang %s", sourcePath, targetPath)
		return targetPath, nil
	}
	return targetPath, nil
}

func serveFrontend(distFS fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/api" || strings.HasPrefix(req.URL.Path, "/api/") {
			http.NotFound(w, req)
			return
		}

		cleanPath := path.Clean(strings.TrimPrefix(req.URL.Path, "/"))
		if cleanPath == "." {
			cleanPath = "index.html"
		}
		if !fs.ValidPath(cleanPath) {
			http.NotFound(w, req)
			return
		}

		data, err := fs.ReadFile(distFS, cleanPath)
		if err != nil {
			if path.Ext(cleanPath) != "" {
				http.NotFound(w, req)
				return
			}
			cleanPath = "index.html"
			data, err = fs.ReadFile(distFS, cleanPath)
			if err != nil {
				http.Error(w, "Không tìm thấy giao diện đã nhúng", http.StatusInternalServerError)
				return
			}
		}

		var contentType string
		switch path.Ext(cleanPath) {
		case ".html":
			contentType = "text/html; charset=utf-8"
		case ".js":
			contentType = "text/javascript; charset=utf-8"
		case ".css":
			contentType = "text/css; charset=utf-8"
		case ".svg":
			contentType = "image/svg+xml"
		default:
			contentType = mime.TypeByExtension(path.Ext(cleanPath))
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		if _, err := w.Write(data); err != nil {
			log.Printf("Lỗi gửi file giao diện %q: %v", cleanPath, err)
		}
	}
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, address := range addrs {
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() && ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return ""
}

func openBrowser(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "linux":
		exec.Command("xdg-open", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	}
}

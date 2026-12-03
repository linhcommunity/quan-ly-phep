# Quy tắc làm việc bắt buộc cho dự án Go + Svelte 5

## 1. Backend (Go)
- Luôn sử dụng công cụ từ `gopls` MCP để kiểm tra định nghĩa struct, tìm references, kiểm tra lỗi biên dịch (`diagnostics`) trước và sau khi sửa code Go.

## 2. Frontend (Svelte 5 trong thư mục `frontend/`)
- **Thẩm mỹ (Chống "mùi AI"):** Tuyệt đối không tự bịa màu tím/xanh gradient mặc định, không dùng layout 3 card bo góc lặp lại nhàm chán. Luôn gọi `better-design` MCP để lấy design tokens chuẩn thương hiệu trước khi tạo hoặc sửa style.
- **Component:** Ưu tiên tìm và dùng component chuẩn từ `shadcn-svelte` MCP thay vì tự viết lại CSS thủ công.
- **Cú pháp Svelte 5:** Bắt buộc dùng Runes (`$state`, `$derived`, `$effect`, `$props`). Sau khi viết hoặc sửa file `.svelte`, bắt buộc chạy qua `svelte-autofixer` của `svelte` MCP để kiểm tra lỗi reactivity.
- **Kiểm tra hiển thị:** Sau khi hoàn thành giao diện, sử dụng `playwright` MCP mở URL dev (thường là `http://localhost:5173`) chụp ảnh màn hình để tự kiểm tra khoảng cách, độ tương phản và sửa lỗi bố cục nếu có.

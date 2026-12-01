# Bật WebSocket Stage 7 trong Docker Compose

## Mục đích và phạm vi

`docker-compose.yml` truyền `WEBSOCKET_ENABLED` cho cả Nginx và Go. Mặc định `false`: Nginx trả `404` cho `/v1/ws`. Khi bật, Nginx kiểm JWT qua socket Unix riêng trước khi chuyển tiếp Upgrade tới Go. Go xác thực lại và kiểm quyền membership khi client subscribe. Tuyến signed PUT và listener playback Stage 8 dùng cấu hình và cờ riêng.

Nginx gốc vẫn nghe HTTP cổng 80. Nếu client truy cập từ ngoài, phục vụ `wss://` qua HTTPS edge hiện có và xác minh edge chuyển Upgrade tới Nginx. Việc bật cờ không cấu hình TLS, tunnel hay chứng nhận rollout.

## Điều kiện tiên quyết và kích hoạt

1. Trong `.env` của đúng Compose project, đặt `WEBSOCKET_ENABLED=true` và thêm origin chính xác của trang Flutter Web vào `CORS_ALLOWED_ORIGINS`. Để `AUTH_UNIX_SOCKET_PATH` trống với Compose gốc để Go dùng `/run/iot-auth/auth.sock`.
2. Build backend từ revision mới và tái tạo backend/Nginx. Từ Compose gốc, không cần file `docker-compose.p7-ws.yml`:

   ```sh
   docker compose config --quiet
   docker compose up -d --build backend nginx
   docker compose exec -T nginx nginx -t
   ```

3. Kiểm `/readyz`, sau đó kiểm handshake `101` và subscribe có ACK. Với Stage 8 đang bật, kiểm lại signed PUT và GET Range trên các origin hiện có. Chỉ gửi JWT theo [Giao thức WebSocket v1](../../docs/protocols/websocket-v1.md); không đưa JWT vào query hoặc log.

Volume `auth_socket` chỉ dùng giữa backend và Nginx. Backend image đặt thư mục socket `1883:101` mode `2710`; Go tạo socket `0660`, Nginx mount read-only. Không mount host socket hoặc nới quyền. Nếu backend dừng bất thường và báo socket cũ, chỉ xử lý socket đã xác định là stale sau khi chắc chắn tiến trình Go cũ không còn chạy.

## Quy trình hủy kích hoạt và phạm vi ảnh hưởng

- **Khi tắt:** Đặt `WEBSOCKET_ENABLED=false` và tạo lại `backend` và `nginx` bằng `docker compose up -d backend nginx`. Nếu đang dùng file tương thích `docker-compose.p7-ws.yml` cũ trong lệnh triển khai, bỏ `-f` tương ứng vì file này ép cờ `true`.
- **Phân biệt mã phản hồi HTTP:** Đường dẫn chính xác `/v1/ws` trên Nginx mặc định trả về mã lỗi `404`; trong khi đó, nếu một yêu cầu đến được handler Go tương thích đã xác thực trong trạng thái tắt WebSocket thì sẽ nhận mã phản hồi `501`. Đây là hai đường định tuyến và trạng thái xử lý tách biệt, không phải là kết quả mâu thuẫn nhau.
- Cờ không thay đổi cấu hình uplink, REST, điều khiển hay media. Tái tạo backend/Nginx có thể làm gián đoạn ngắn các request đang chạy và kết nối tới hai service này.

## Các giới hạn vận hành

- **Đặc tính sự kiện viễn trắc:** Các sự kiện WebSocket mang tính chất phi bền vững (nondurable), có thể đến trễ (late) hoặc bị mất mát (lost/gap); client tự khắc phục và bắt kịp dữ liệu (catch-up) thông qua các khoảng thời gian giới hạn (bounded temporal windows) qua REST API.
- **Giới hạn bộ đệm:** Các ngưỡng giới hạn phiên và dung lượng bộ đệm (session/buffer caps) là các chặn trên mang tính logic (logical bounds), không phản ánh mức tiêu thụ bộ nhớ thường trú thực tế (RSS).
- **Giới hạn P8 hiện hành:** `WS_MAX_SESSIONS` cấu hình được từ 1 đến 10.000, mặc định 32; `WS_SESSION_REFERENCE_BYTES` cấu hình được 1–256 MiB, mặc định 8 MiB. Đây là giới hạn admission/accounting, không phải đã đo hoặc bảo đảm 10.000 sessions hay RSS cap. Runtime kiểm tra membership theo composite user/Gateway/Sensor; mặc định recheck interval 5s, tổng sweep budget 2s, concurrency 2; không phải thu hồi tức thời. Tối đa 16 filter pairs/session vẫn áp dụng. Ring giữ tối đa 32 close observations. Xem [protocol v1](../../docs/protocols/websocket-v1.md) và [báo cáo P8 source-qualified](../../docs/backend/paper-p8-experiments-and-acceptance.md).
- **Rà soát quyền thành viên:** Quy trình kiểm tra định kỳ quyền thành viên (periodic membership recheck) không phải là cơ chế thu hồi quyền tức thời (immediate revocation).
- **Tài liệu tham chiếu:** Xem thêm chi tiết tại [Báo cáo P7](../../docs/backend/paper-p7-websocket-telemetry.md) và [Các giới hạn và công việc tồn đọng chung](../../docs/dynsec/limitations-and-backlog.md).

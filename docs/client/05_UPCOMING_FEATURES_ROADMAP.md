# Tài liệu Client — 05: Lộ trình và Thiết kế Định hướng Tính năng Mới trên Client Dashboard (Upcoming Features Roadmap)

**Cập nhật:** 2026-11-30
**Dự án:** IoT Gateway–Server Platform (Đồ án 1 — ET3290)  
**Tài liệu tham chiếu:** `AGENTS.md` (Mục 0, 1, 2, 3, 4, 5.6, 6, 7, 10, 12, 13, 15, 16, 17, 18), `../docs/backend_plan/Backend_summary_plan.md` (Kế hoạch 9 giai đoạn backend), `docs/protocols/stage4-read-and-entity-api.md`, `docs/client/01_OVERVIEW_AND_ARCHITECTURE.md`, `docs/client/03_USER_GATEWAY_AUTHORIZATION.md`, `docs/client/04_REST_API_CLIENT_CONTRACT.md`, `docs/client/07_ADMIN_API_CLIENT_CONTRACT.md`, `docs/client/08_API_INTEGRATION_AND_STATE_HANDLING.md`.

---

## 1. Mục đích tài liệu và Phân định ranh giới tính năng (Architecture Roadmap & Feature Boundaries)

### 1.1. Hiện trạng triển khai tại Go Backend và Kết quả kiểm chứng Stage 4

Hệ thống backend Go đã hoàn thành các mốc kỹ thuật quan trọng theo lộ trình 9 giai đoạn:
- **Giai đoạn 2 (Xác thực, phân quyền và quản lý trạm cơ bản):** Định danh tập trung qua Supabase Auth, kiểm tra JWT nội bộ kết hợp quan hệ `user_gateways` và quyền quản trị `platform_admins`. Các API danh mục (`GET /v1/gateways`, `GET /v1/gateways/{gateway_id}/sensors`) và khởi tạo cảm biến (`PUT /v1/gateways/{gateway_id}/sensors/{sensor_id}`) hoạt động với quy tắc fail-closed chặt chẽ. Quản trị MQTT Dynamic Security được thiết lập qua endpoint admin.
- **Giai đoạn 3 (Uplink hoàn chỉnh: MQTT → Ingress → Lưu DB → Commit ACK):** Pipeline thu thập dữ liệu từ trạm hoàn chỉnh: Gateway simulator lưu SQLite outbox trước khi phát qua MQTT TLS, Go subscriber nhận qua hàng đợi có giới hạn và fixed worker pool, ghi đồng thời vào PostgreSQL transaction (raw telemetry, dedup ledger `processed_messages`, cập nhật `reported_state` cảm biến và bản ghi temporal `sample_interval_us` trong `twin_temporal_values`), chỉ gửi application commit ACK khi giao dịch đã commit thành công.
- **Giai đoạn 4 (API Lịch sử, Đọc Digital Twin & Quản lý Metadata Thực thể - ĐÃ HOÀN TẤT & CHUYỂN ĐỔI SANG 5 ENDPOINT ETSI GS CIM 009 V1.9.1 PROFILE):**
  Hệ thống ban đầu triển khai 7 endpoint Stage 4 (commit `aa7436d`, CI run 39103564379). Sau đó, hệ thống đã hoàn tất kế hoạch chuyển đổi theo chuẩn ETSI GS CIM 009 V1.9.1 profile thành **đúng năm (05) endpoint chính thức** trên Go Backend (`src/internal/httpserver/router.go`), bao gồm:
  1. `GET /v1/digital-twins`: Danh sách thực thể Digital Twin dạng mảng root array `[...]` (`application/ld+json`), lọc `type=Gateway\|Sensor`, phân trang qua HTTP Header `Link: <URI>; rel="next"`.
  2. `POST /v1/digital-twins`: Khởi tạo thực thể mới hoặc phát lại chính xác (create-or-exact-replay) cho Gateway (yêu cầu Platform Admin) hoặc Sensor (yêu cầu Platform Admin hoặc Gateway Owner), trả về header `Location: /v1/digital-twins/<escaped_urn>` khi `201 Created`.
  3. `GET /v1/digital-twins/{entity_id}`: Chi tiết thực thể dạng chuẩn JSON-LD (`application/ld+json`) kèm `@context` V1.9 nội tuyến và mảng quan hệ `hasSensor` (`objectType: "Sensor"`), phân trang quan hệ qua header `Link`. Hỗ trợ extension dự án `?format=simplified` đọc trạng thái phẳng `twin_states` (`application/json`).
  4. `PATCH /v1/digital-twins/{entity_id}/attrs`: Cập nhật siêu dữ liệu thực thể qua Property fragment (Gateway: sửa `name`, `description`; Sensor: sửa `name`; xóa mô tả Gateway bằng sentinel `urn:ngsi-ld:null`; `unit` bất biến). Đường dẫn gốc không có `/attrs` nhận `405 Method Not Allowed`.
  5. `GET /v1/digital-twins/{entity_id}/temporal`: Hợp nhất truy vấn lịch sử viễn trắc telemetry (`attrs=measurement`) và chu kỳ đo (`attrs=sample_interval_us`) cho Sensor; yêu cầu `timerel=between`, `timeAt`/`endTimeAt` UTCZ, hỗ trợ raw tuples và bucket triples với 9 canonical durations; `totalCount` là số nguyên exact integer.
  *(Bốn route cũ `/v1/telemetry/history`, `/{id}/state`, `/{id}/history`, và `PATCH /{id}` đã thu hồi hoàn toàn, trả về 404 hoặc 405).*

  *Bằng chứng kiểm chứng backend:* Bộ kiểm thử tích hợp đa dịch vụ thực `scripts/test-stage4-api.sh --scenario all` đã PASS toàn bộ. Trên hệ thống CI từ xa GitHub Actions, **run 39185129590** tại commit `449697ddbd8ba53173a3cd885c0d6804458cc81e` đã hoàn thành thành công toàn bộ **16/16 jobs** (bao gồm `stage4-api-integration`, `stage3-uplink-integration` và `native-compose-smoke`). Kết quả kiểm chứng CI này xác nhận tính đúng đắn của mã nguồn backend nhưng **không phải là chứng nhận chất lượng cho môi trường sản xuất (production certification)**, và **không đồng nghĩa với việc giao diện người dùng Flutter Web đã được hiện thực hóa hay hoàn thiện**.

### 1.2. Tính năng backend đã có và phạm vi tích hợp client

- **Stage 4:** Tích hợp năm endpoint ở trên theo [hợp đồng REST](04_REST_API_CLIENT_CONTRACT.md); không gọi lại `/v1/telemetry/history`, `/{entity_id}/state`, `/{entity_id}/history` hoặc `PATCH /{entity_id}` dạng cũ.
- **Stage 5–6:** Điều khiển sampling, polling lệnh và hủy trước dispatch đã có trong code, mặc định tắt. [Stage 6 tổng thể vẫn PARTIAL](../backend/stage-6-control-resilience.md).
- **Stage 7:** WebSocket telemetry đã triển khai và được kiểm thử ở phạm vi Local MVP, cần bật backend và proxy hỗ trợ Upgrade.
- **Stage 8:** Gateway upload video; Flutter Web đọc danh sách, xin URL và phát qua playback origin riêng. [Phần 2 đã có bàn giao local](../backend/stage-8-part2-local-handoff.md); availability tùy cấu hình môi trường.
- **Stage 9:** Nghiệm thu, đo tải và triển khai là các mốc riêng. Trạng thái backend không xác nhận Flutter UI đã phát hành.

---

## 2. Tính năng 1: Biểu đồ Chuỗi thời gian Lịch sử (Historical Time-Series Charts — Backend Stage 4 đã hoàn thành)

### 2.1. Rào cản Dữ liệu Lớn và Nguyên lý Gom mẫu Thích ứng trên Backend
- Cảm biến tần số cao trong hệ thống có thể thu thập dữ liệu với tốc độ lên tới **100 Hz** (100 mẫu/giây = 8.640.000 mẫu/ngày cho mỗi kênh đo).
- Giai đoạn 3 của backend đã hoàn thiện việc tiếp nhận và lưu trữ toàn bộ các mẫu thô này vào TimescaleDB hypertable (`telemetry`), ghi nhận bản ghi temporal `sample_interval_us` trong `twin_temporal_values`, và cập nhật `reported_state` cảm biến.
- **Tại Giai đoạn 4**, backend đã chính thức cung cấp endpoint truy vấn chuỗi thời gian hợp nhất theo chuẩn ETSI GS CIM 009 V1.9.1:
  `GET /v1/digital-twins/{entity_id}/temporal` (hỗ trợ `attrs=measurement` cho viễn trắc telemetry và `attrs=sample_interval_us` cho chu kỳ đo).
  *(Lưu ý: Route cũ `GET /v1/telemetry/history` và `GET /v1/digital-twins/{entity_id}/history` đã được thu hồi và trả về `404 Not Found`).*
- Backend sử dụng hàm `time_bucket()` của **TimescaleDB** để tính toán gộp mẫu thích ứng (Adaptive Downsampling). Phía Client sẽ nhận dữ liệu đã được tổng hợp theo các khoảng thời gian đều nhau với số lượng điểm tối ưu từ 500 đến 1.000 điểm cho một biểu đồ hiển thị. Toàn bộ mẫu thô vẫn được lưu trữ đầy đủ trong TimescaleDB để phục vụ phân tích chuyên sâu.

### 2.2. Trạng thái Endpoint và Quy chuẩn Hợp đồng Chính thức

> **Thông tin trạng thái chính thức:** Endpoint lịch sử hiện hành là `GET /v1/digital-twins/{entity_id}/temporal` **ĐÃ HOẠT ĐỘNG HOÀN TOÀN TRÊN BACKEND**. Hợp đồng chính thức với đầy đủ thông số được ghi nhận tại [`docs/client/04_REST_API_CLIENT_CONTRACT.md`](04_REST_API_CLIENT_CONTRACT.md) (Mục 5.4).

Tóm tắt các quy chuẩn quan trọng mà client cần tuân thủ khi tích hợp:
- **Phương thức & Đường dẫn:** `GET /v1/digital-twins/{entity_id}/temporal` (với `{entity_id}` là URN của Sensor).
- **Xác thực:** Yêu cầu Bearer JWT (`authenticated`). Kiểm tra phân quyền theo bảng `user_gateways` (các vai trò `owner`, `operator`, `viewer` thuộc trạm đều được đọc; người dùng không thuộc trạm nhận `404 Not Found`).
- **Tham số truy vấn (Query Parameters):**
  - `attrs` (bắt buộc): `measurement` (alias `value`) hoặc `sample_interval_us`.
  - `timerel` (bắt buộc): `between`.
  - `timeAt` & `endTimeAt` (bắt buộc): Khoảng thời gian nửa mở $[timeAt, endTimeAt)$ theo định dạng UTC ISO 8601 / RFC 3339 microsecond kết thúc bằng `Z` (ví dụ `2026-10-01T00:00:00.000000Z`). Yêu cầu $timeAt < endTimeAt$ và khoảng cách $(endTimeAt - timeAt) \le 744$ giờ (31 ngày).
  - `aggrPeriodDuration` (tùy chọn): Kích hoạt chế độ aggregated values với 9 canonical durations: `PT0.1S`, `PT1S`, `PT10S`, `PT1M`, `PT5M`, `PT15M`, `PT1H`, `PT6H`, `P1D`.
  - `aggrMethods` (tùy chọn, mặc định `avg,min,max,totalCount`): Tập con các phương thức tổng hợp.
  - `format` (tùy chọn): `temporalValues` (cho raw) hoặc `aggregatedValues` (cho bucket).
- **Cấu trúc DTO phản hồi chính thức từ backend (`200 OK`, `application/ld+json; charset=utf-8`):**
  - Trong chế độ raw (`format=temporalValues`): Property `measurement` chứa mảng `values: [[val, time], ...]`.
  - Trong chế độ gom cụm (`format=aggregatedValues`): Property `measurement` chứa các mảng bộ ba `[kết_quả, bắt_đầu, kết_thúc]` cho `avg`, `min`, `max`, và `totalCount`. Trường `totalCount` là số nguyên JSON exact integer.

### 2.3. Định hướng Trải nghiệm Trực quan hóa Biểu đồ trên Client (Flutter UI Roadmap)
- **Tình trạng UI:** Phía backend đã sẵn sàng phục vụ dữ liệu, tuy nhiên màn hình biểu đồ lịch sử trên Flutter Web hiện **đang nằm trong lộ trình xây dựng giao diện** và chưa được xuất xưởng.
- **Kỹ thuật vẽ dải biên độ (Line with Min-Max Band):** Đối với dữ liệu dạng `bucket`, client vẽ đường liền cho giá trị trung bình (`avg`) và vùng mờ bao quanh giữa giá trị cực tiểu (`min`) và cực đại (`max`) giúp sinh viên dễ dàng quan sát được đỉnh nhọn bất thường mà không cần tải toàn bộ hàng triệu điểm thô.
- **Xử lý khoảng trống dữ liệu (Data Gaps):** Khi khoảng cách thời gian giữa các điểm vượt quá chu kỳ lấy mẫu dự kiến (trạm tắt nguồn hoặc mất mạng), client cần ngắt nét vẽ thay vì nối thẳng giả mạo dữ liệu.

---

## 3. Telemetry trực tiếp qua WebSocket (Stage 7)

Khi môi trường bật WebSocket, kết nối `GET /v1/ws` qua WSS, dùng hai subprotocol `iot.telemetry.v1` và `bearer.<JWT>` trên browser. Chỉ batch đã commit mới được phát tới subscription có quyền. Sau gián đoạn, lấy JWT hiện hành, đăng ký lại subscription và tải bù qua Temporal REST. Trên môi trường chưa bật, màn hình vẫn đọc được dữ liệu lịch sử qua REST. Xem [cách kết nối, error và reconnect](08_API_INTEGRATION_AND_STATE_HANDLING.md#websocket-telemetry-stage-7).

---

## 4. Phát video đã lưu (Stage 8)

Gateway dùng MQTT để xin grant và signed PUT để tải clip vào bucket `media-video` riêng tư. Sau kiểm định, Flutter Web gọi `GET /v1/gateways/{gateway_id}/media` để chọn clip, `POST /v1/gateways/{gateway_id}/media/{media_id}/playback-url` để xin grant, rồi đưa URL vào video player để browser tự gửi GET/Range. Đây là phát MP4 đã lưu. Xem [hợp đồng REST/GET ký](04_REST_API_CLIENT_CONTRACT.md#63-danh-sách-và-phát-video-stage-8) và [luồng play, seek, phục hồi](08_API_INTEGRATION_AND_STATE_HANDLING.md#phát-video-stage-8).

---

## 5. Điều khiển sampling và theo dõi lệnh (Stage 5–6)

### 5.1. Khái niệm cốt lõi: Phân biệt `reported_state`, `desired_state`, Đọc State và Chỉnh sửa Metadata

Để tránh hiểu nhầm nghiêm trọng trong quá trình phát triển hệ thống IoT, cần nắm vững 4 khái niệm riêng biệt:
1. **`reported_state` (Trạng thái thực tế):** Phản ánh những gì phần cứng Gateway thực tế đã đo đạc hoặc xác nhận thông qua MQTT. Backend cập nhật trường này khi nhận telemetry hoặc kết quả thực thi lệnh (`command_result`) từ Gateway.
2. **`desired_state` (Cấu hình mục tiêu):** Tần số yêu cầu qua `frequency_hz`, lưu dưới dạng `sample_interval_us`. Một intent mới có thể sinh lệnh; nếu desired và cấu hình xác nhận đều đã khớp thì trả `200 unchanged`.
3. **Đọc trạng thái Digital Twin (`GET /v1/digital-twins/{entity_id}?format=simplified`):** **ĐÃ ĐƯỢC HIỆN THỰC HÓA VÀ KIỂM CHỨNG TẠI STAGE 4 BACKEND**. Endpoint này cho phép người dùng có quyền đọc xem nội dung hiện tại của cả `reported_state` và `desired_state` qua project extension đọc trực tiếp `twin_states` (thay thế route cũ `/{id}/state` đã thu hồi 404). **Lưu ý quan trọng: Quyền đọc cấu hình mong muốn (`desired_state`) hoàn toàn KHÔNG ĐỒNG NGHĨA với quyền ghi hay sửa đổi cấu hình đó.**
4. **Chỉnh sửa siêu dữ liệu (`PATCH /v1/digital-twins/{entity_id}/attrs`):** **ĐÃ ĐƯỢC HIỆN THỰC HÓA VÀ KIỂM CHỨNG TẠI STAGE 4 BACKEND**. Thao tác này chỉ cho phép sửa thông tin mô tả hành chính qua Property fragment (`name`, `description` của Gateway bởi Admin; `name` của Sensor bởi Owner; xóa mô tả Gateway qua `urn:ngsi-ld:null`). Đường dẫn gốc `PATCH /v1/digital-twins/{entity_id}` nhận `405 Method Not Allowed`. **Thao tác này tuyệt đối KHÔNG PHẢI là lệnh điều khiển thiết bị (device command)**, không gửi bất kỳ bản tin nào qua MQTT xuống trạm và không làm thay đổi trạng thái hoạt động của thiết bị vật lý.

### 5.2. Phân quyền và theo dõi kết quả

`owner` và `operator` được PATCH sampling và hủy lệnh đủ điều kiện khi tính năng bật; `viewer` đọc danh sách/chi tiết. Không phát MQTT trực tiếp từ Flutter. Poll qua `GET /v1/digital-twins/{entity_id}/commands/{command_id}`; `202` chỉ xác nhận đã ghi intent, `succeeded` mới xác nhận Gateway áp dụng. Không có `POST .../commands` để tạo lệnh tùy ý. Xem [contract Stage 5–6](04_REST_API_CLIENT_CONTRACT.md#62-điều-khiển-sensor-và-tra-cứu-lệnh-stage-56).

---

## 6. Khung Tổ chức Mã nguồn Tham khảo Định hướng trên Client

Cấu trúc thư mục dưới đây là **mô hình tham khảo định hướng phân chia tính năng (Feature-First Reference Layout)**, nhằm hỗ trợ sinh viên và kỹ sư phát triển hình dung việc tổ chức mã nguồn Flutter khi tích hợp các tính năng tương lai. Đây **không phải là bằng chứng cho thấy các thành phần giao diện này đã được hiện thực hóa** trên client:

```text
lib/
├── features/
│   ├── auth/                      # Module xác thực Supabase Auth & phiên làm việc
│   ├── gateways/                  # Module danh sách Gateway/Sensor và quản lý cơ bản
│   ├── telemetry/                 # Tích hợp History Charts (Backend Stage 4 đã sẵn sàng API)
│   │   │                          # & Realtime WebSocket (Stage 7 opt-in)
│   │   ├── bloc/
│   │   │   ├── telemetry_history_cubit.dart
│   │   │   └── telemetry_realtime_bloc.dart
│   │   ├── models/
│   │   │   ├── telemetry_point.dart
│   │   │   └── history_query_params.dart
│   │   ├── repositories/
│   │   │   └── telemetry_repository.dart
│   │   └── widgets/
│   │       ├── time_series_chart.dart
│   │       └── chart_range_selector.dart
│   ├── media/                     # Danh sách và trình phát video Stage 8
│   │   ├── cubit/
│   │   ├── models/
│   │   ├── repositories/
│   │   └── widgets/
│   │       ├── media_grid.dart
│   │       └── video_player_view.dart
│   └── digital_twin/              # Tích hợp Twin List/Detail/State/History/Metadata (Backend Stage 4)
│                                  # & Khung điều khiển Downlink Commands (Định hướng Giai đoạn 5-6)
│       ├── cubit/
│       ├── models/
│       ├── repositories/
│       └── widgets/
│           ├── twin_state_card.dart
│           └── control_panel.dart
```

### Lưu ý khi triển khai:
- Để biết chi tiết hợp đồng và quy chuẩn tích hợp năm endpoint Digital Twin & History của Stage 4 và các API mới, tham khảo:
  - [`docs/client/04_REST_API_CLIENT_CONTRACT.md`](04_REST_API_CLIENT_CONTRACT.md) (Quy chuẩn chi tiết từng endpoint, query, body, DTO).
  - [`docs/client/08_API_INTEGRATION_AND_STATE_HANDLING.md`](08_API_INTEGRATION_AND_STATE_HANDLING.md) (Xử lý trạng thái tải, ranh giới lỗi, phân trang keyset cursor).
  - [`docs/client/07_ADMIN_API_CLIENT_CONTRACT.md`](07_ADMIN_API_CLIENT_CONTRACT.md) (Hợp đồng quản trị hạ tầng trạm và chứng thực MQTT).
- Dự án không yêu cầu xây dựng ứng dụng quản trị riêng biệt; việc quản trị tài khoản người dùng và trạm được thực hiện qua Supabase Studio và các công cụ quản trị chuyên dụng của Platform Admin.
- Nền tảng ứng dụng client mục tiêu được lựa chọn theo `AGENTS.md` (Mục 3 và 17) là Flutter Web cho bản MVP; các ứng dụng di động (mobile) nằm ngoài phạm vi đồ án hiện tại và được hoãn lại (deferred). Kiến trúc API và cấu trúc dữ liệu client được thiết kế để có thể tái sử dụng cho ứng dụng di động sau này nếu được kích hoạt lại; không ưu tiên Android hay native-mobile trong phạm vi đồ án hiện hành.

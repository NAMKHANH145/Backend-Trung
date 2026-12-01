# Tài liệu Client — 06: Khởi tạo Dự án và Quản lý Môi trường Client (Project Setup & Environment)

**Cập nhật:** 2026-11-30
**Dự án:** IoT Gateway–Server Platform (Đồ án 1 — ET3290)
**Tài liệu tham chiếu:**
- `AGENTS.md` (Mục 1, 2, 4, 5.3, 5.5, 6.5, 10, 15, 17, 18)
- `config/nginx/nginx.conf.template` (Định tuyến Nginx thực tế)
- `config/envoy/lds.template.yaml` (Cấu hình Envoy API Gateway)
- `.env.example` (Biến môi trường mẫu phía hạ tầng)
- `docs/client/01_OVERVIEW_AND_ARCHITECTURE.md` (Kiến trúc tổng quan)
- `docs/client/02_AUTHENTICATION_AND_SESSION.md` (Xác thực và Phiên làm việc)
- `docs/client/03_USER_GATEWAY_AUTHORIZATION.md` (Phân quyền người dùng và trạm)
- `docs/client/04_REST_API_CLIENT_CONTRACT.md` (Hợp đồng REST API đọc nghiệp vụ)
- `docs/client/05_UPCOMING_FEATURES_ROADMAP.md` (Lộ trình tính năng tương lai)
- `docs/client/07_ADMIN_API_CLIENT_CONTRACT.md` (Hợp đồng Platform Admin API)
- `docs/client/08_API_INTEGRATION_AND_STATE_HANDLING.md` (Tích hợp API và Quản lý trạng thái)

---

## 1. Tổng quan và Mục tiêu tài liệu

Tài liệu này đóng vai trò là cẩm nang kỹ thuật thực hành (Implementation & Operations Manual) dành cho việc thiết lập môi trường phát triển, khởi tạo dự án và quản trị biến môi trường cho ứng dụng Client trong hệ thống IoT Gateway–Server.

### 1.1. Định vị nền tảng và Ranh giới kiến trúc
- **Nền tảng mục tiêu MVP:** Flutter Web. Kiểm thử bằng trình duyệt để bao quát CORS, WebSocket handshake và phát video cross-origin.
- **Tính chất mã nguồn minh họa:** Repository hiện tại **chưa chứa thư mục mã nguồn Flutter chính thức**. Toàn bộ cấu trúc thư mục, mô hình kiến trúc (Clean Architecture / BLoC) và danh mục thư viện trong tài liệu này mang tính chất **tùy chọn minh họa kỹ thuật (illustrative framework options)**. Dự án **không ép buộc** sinh viên phải áp dụng toàn bộ cấu trúc Clean Architecture đa tầng hay BLoC phức tạp; sinh viên có toàn quyền lựa chọn giải pháp quản lý trạng thái tinh gọn, dễ hiểu nhất (như `ChangeNotifier`, `setState` hoặc Cubit đơn giản) để hoàn thành MVP đúng tiến độ.

### 1.2. Mục tiêu kỹ thuật cốt lõi
1. **Phân định ranh giới Base URL và Ghép nối URI:** Làm rõ sự tách biệt tuyệt đối giữa Go Backend REST API base (`/v1`) và Supabase API Gateway root URL, hướng dẫn ghép nối URI tương đối chuẩn xác để tránh lỗi lặp tiền tố (`/v1/v1`) hoặc xóa mất path.
2. **Quy chuẩn an ninh biến môi trường Client:** Khẳng định nguyên tắc bất biến: Mọi cấu hình đóng gói trong Client (Android APK hay Web bundle) đều là **CÔNG KHAI (PUBLIC)**; Client tuyệt đối không phải là kho lưu trữ bí mật.
3. **Khai báo trung thực hạ tầng mạng và CORS:** Khảo sát trực tiếp từ `config/nginx/nginx.conf.template` và `src/internal/httpserver/router.go` để chỉ rõ hiện trạng định tuyến, không ngộ nhận tính năng lưu trữ web tĩnh hay cơ chế CORS OPTIONS đã sẵn sàng trên Go Backend. Loại bỏ hoàn toàn các đề xuất tắt bảo mật trình duyệt hay dùng tiện ích unblocker.
4. **Phân biệt Endpoint Health:** Nginx tự trả `/healthz`; proxy `/v1/health` và `/readyz` tới Go.
5. **Chẩn đoán lỗi cấu hình hệ thống:** Hướng dẫn phân tích chính xác các mã trạng thái HTTP chuẩn (`401`, `403`, `404`, `501`, `503`) dựa trên hành vi thực tế của mã nguồn backend.

---

## 2. Yêu cầu môi trường phát triển (Prerequisites)

Để xây dựng và biên dịch ứng dụng Flutter ổn định, máy trạm phát triển cần đáp ứng các tiêu chuẩn công cụ sau:

### 2.1. Bộ công cụ phát triển phần mềm (SDKs)

| Thành phần | Phiên bản khuyến nghị | Yêu cầu tối thiểu | Ghi chú kỹ thuật |
|---|---|---|---|
| **Flutter SDK** | `3.22.x` (stable) | `3.22.0` | Kênh `stable`, hỗ trợ Dart 3 và Flutter Web. |
| **Dart SDK** | `3.4.x` | `3.4.0` | Đi kèm sẵn trong bộ Flutter SDK. Hỗ trợ đầy đủ Null Safety. |
| **Google Chrome** | Bản mới nhất | Phiên bản 110+ | Phục vụ chạy debug Web và kiểm tra DevTools trong quá trình phát triển. |
| **IDE / Editor** | VS Code / Android Studio | Bản mới nhất | Khuyến nghị VS Code kèm extension `Flutter`, `Dart`. |

Kiểm tra trạng thái môi trường bằng lệnh:
```bash
flutter doctor -v
```
Đảm bảo mục **Chrome** sẵn sàng để chạy Flutter Web.

---

## 3. Khởi tạo cấu trúc dự án Flutter (Illustrative Setup)

### 3.1. Lệnh khởi tạo dự án
Khởi tạo dự án Flutter Web nếu chưa có:

```bash
flutter create \
  --org com.iotplatform.client \
  --platforms web \
  --project-name iot_client_app \
  iot_client_app
```

### 3.2. Cấu trúc thư mục minh họa (Illustrative Clean / Feature-First Option)

Dưới đây là một phương án tổ chức mã nguồn tham khảo theo hướng module hóa nghiệp vụ. Sinh viên có thể thu gọn hoặc tinh giản cấu trúc này tùy theo mức độ phức tạp thực tế của ứng dụng:

```text
iot_client_app/
├── web/                            # Tệp cấu hình Web Native (index.html, manifest.json)
├── assets/                         # Thư mục tài nguyên cục bộ
│   ├── .env.example                # Bản mẫu biến môi trường (an toàn, commit lên Git)
│   └── .env                        # Biến môi trường thực tế (ĐÃ BỎ QUA trong .gitignore)
├── lib/
│   ├── core/                       # Thành phần dùng chung toàn ứng dụng
│   │   ├── config/                 # Nạp cấu hình môi trường (.env, AppConfig)
│   │   ├── constants/              # Hằng số giao diện, endpoint, storage keys
│   │   ├── network/                # Cấu hình HTTP Client, Interceptors (Bearer JWT, X-Request-ID)
│   │   ├── router/                 # Cấu hình điều hướng, AuthGuard, AdminGuard
│   │   └── theme/                  # Cấu hình Material 3 Theme
│   ├── features/                   # Phân rã theo chức năng nghiệp vụ
│   │   ├── auth/                   # Xác thực Supabase Auth, quản lý phiên
│   │   ├── gateway/                # Danh mục trạm & chi tiết cảm biến (Stage 2)
│   │   ├── admin/                  # Quản trị nền tảng (Platform Admin - xem doc 07)
│   │   ├── telemetry/              # Lịch sử Temporal REST và WebSocket opt-in
│   │   └── digital_twin/           # Quản lý bản sao số & Lệnh (Tùy chọn Stage 4 - xem doc 05)
│   ├── app.dart                    # Widget gốc ứng dụng (MaterialApp)
│   └── main.dart                   # Điểm khởi chạy ứng dụng (Entry Point)
├── pubspec.yaml                    # Khai báo thư viện phụ thuộc và assets
└── .gitignore                      # Danh sách loại trừ Git
```

---

## 4. Danh mục thư viện phụ thuộc (`pubspec.yaml`)

### 4.1. Phân định vai trò và Giai đoạn hỗ trợ của các gói thư viện

Vì repository hiện chưa chứa dự án Flutter chính thức, danh mục gói dưới đây là **tùy chọn khung tham khảo (illustrative framework options)**:

1. **Nhóm thiết yếu cho Giai đoạn 2 (Stage 2 Core Options):** Phục vụ xác thực người dùng qua Supabase, gọi HTTP REST API và điều hướng cơ bản.
2. **Nhóm tính năng tùy chọn:** Biểu đồ lịch sử qua Temporal REST, realtime qua WebSocket opt-in và trình phát video khi môi trường bật playback.

| Tên thư viện | Phiên bản khuyến nghị | Vai trò trong ứng dụng Client | Tình trạng hỗ trợ Backend |
|---|---|---|---|
| **`supabase_flutter`** | `^2.5.6` | Xác thực Supabase Auth, quản lý phiên và token refresh. | Đã sẵn sàng (`/auth/v1/*` qua Envoy). |
| **`dio`** (hoặc `http`) | `^5.5.0+1` | HTTP Client gọi Go REST API, gắn Bearer JWT, `X-Request-ID`. | Đã sẵn sàng (`/v1/*` qua Nginx). |
| **`go_router`** | `^14.2.0` | Quản lý điều hướng, phân quyền route (AuthGuard, AdminGuard). | Tùy chọn điều hướng khai báo. |
| **`flutter_bloc`** / Cubit | `^8.1.6` | Quản lý trạng thái ứng dụng. *(Có thể thay bằng `ChangeNotifier`).* | Tùy chọn kiến trúc Client. |
| **`equatable`** | `^2.0.5` | So sánh giá trị đối tượng State, tránh re-render không cần thiết. | Tùy chọn hỗ trợ State. |
| **`flutter_dotenv`** | `^5.1.0` | Nạp biến môi trường từ tệp `assets/.env`. | Đã sẵn sàng. |
| **`intl`** | `^0.19.0` | Định dạng thời gian chuẩn UTC ISO-8601 sang giờ địa phương. | Đã sẵn sàng. |
| **`uuid`** | `^4.4.2` | Khuyến nghị sinh mã UUID cho `X-Request-ID` và `Idempotency-Key`. | Đã sẵn sàng. |
| **`fl_chart`** | `^0.68.0` | Vẽ biểu đồ chuỗi thời gian. | Lịch sử dùng `/v1/digital-twins/{entity_id}/temporal`. |
| **`web_socket_channel`** | `^3.0.0` | Kết nối WebSocket nhận telemetry. | `/v1/ws` qua proxy opt-in; [tích hợp và reconnect](08_API_INTEGRATION_AND_STATE_HANDLING.md#websocket-telemetry-stage-7). |
| **`video_player`** hoặc HTML `<video>` | Theo Flutter SDK | Phát MP4 từ signed URL. | [Quy trình phát Stage 8](08_API_INTEGRATION_AND_STATE_HANDLING.md#phát-video-stage-8). |

### 4.2. Tệp cấu hình mẫu `pubspec.yaml` (Minh họa)

```yaml
name: iot_client_app
description: "Client Dashboard giam sat va van hanh he thong IoT Gateway-Server (Do an 1)"
publish_to: "none"
version: 1.0.0+1

environment:
  sdk: ">=3.4.0 <4.0.0"
  flutter: ">=3.22.0"

dependencies:
  flutter:
    sdk: flutter

  # --- GIAI DOAN 2: XAC THUC & DIEU HUONG (STAGE 2 CORE) ---
  supabase_flutter: ^2.5.6
  go_router: ^14.2.0

  # --- GIAI DOAN 2: MANG & QUAN LY TRANG THAI ---
  dio: ^5.5.0+1
  # Luu y: Co the su dung ChangeNotifier hoac Cubit tuy nhu cau MVP
  flutter_bloc: ^8.1.6
  equatable: ^2.0.5

  # --- GIAI DOAN 2: CAU HINH & TIEN ICH ---
  flutter_dotenv: ^5.1.0
  intl: ^0.19.0
  uuid: ^4.4.2
  cupertino_icons: ^1.0.8

  # --- GIAI DOAN 3+: TUY CHON TUONG LAI (FUTURE OPTIONAL) ---
  # fl_chart: ^0.68.0
  # web_socket_channel: ^3.0.0
  # cached_network_image: ^3.3.1

dev_dependencies:
  flutter_test:
    sdk: flutter
  flutter_lints: ^4.0.0

flutter:
  uses-material-design: true
  assets:
    - assets/.env
```

---

## 5. Quản lý cấu hình biến môi trường (`.env`) trên Client

### 5.1. Quy tắc an ninh cốt lõi: Client Bundle là CÔNG KHAI (PUBLIC)

> ⚠️ **CẢNH BÁO AN NINH TUYỆT ĐỐI:**
> Trong kiến trúc ứng dụng Client (dù là Android APK hay Web JavaScript/WASM), mọi chuỗi ký tự được đóng gói trong mã nguồn hoặc tệp asset đều có thể bị dịch ngược và trích xuất dễ dàng. **Client KHÔNG BAO GIỜ là kho lưu trữ bí mật.**
>
> **DANH MỤC CẤM TUYỆT ĐỐI (NEVER BUNDLE IN CLIENT):**
> 1. `SERVICE_ROLE_KEY`: Khóa siêu quyền của Supabase (cho phép vượt mọi chính sách RLS).
> 2. `JWT_SECRET`: Khóa bí mật dùng để ký và xác thực JWT.
> 3. Mật khẩu cơ sở dữ liệu (`POSTGRES_PASSWORD`, `DATABASE_URL`, `AUTH_DB_PASSWORD`, `STORAGE_DB_PASSWORD`).
> 4. Mật khẩu MQTT Mosquitto (`MQTT_PASSWORD`, `MQTT_DYNSEC_MANAGER_PASSWORD`).
> 5. Khóa riêng tư TLS (`server.key`, `ca.key`).
> 6. Token đường hầm (`CLOUDFLARE_TUNNEL_TOKEN`, Rathole tokens).

### 5.2. Danh mục biến môi trường Client hợp lệ

Client chỉ được phép chứa các thông số công khai phục vụ định tuyến và khóa ẩn danh (Anon Key):

| Tên biến | Kiểu dữ liệu | Bản chất kỹ thuật | Ví dụ Môi trường Cục bộ (Local) | Ví dụ Môi trường Triển khai (Public/Domain) |
|---|---|---|---|---|
| `BACKEND_API_BASE_URL` | String (URL) | Go REST API base, có tiền tố `/v1`. | `http://localhost/v1` | `https://api.example.com/v1` |
| `SUPABASE_URL` | String (URL) | Gốc Supabase API Gateway; SDK tự nối `/auth/v1`. | `http://localhost` | `https://supabase.example.com` (hoặc `https://api.example.com`) |
| `SUPABASE_ANON_KEY` | String | **Supabase Public Anon Key**: Khóa công khai định danh ứng dụng gọi GoTrue Auth. Không có quyền admin. | `<public_anon_key>` (mô tả an toàn) | Khóa public sinh ra từ hạ tầng |
| `BACKEND_WS_URL` | String (URI) | Tùy chọn; để trống nếu môi trường không mở Upgrade. Dùng `wss://` cho trang HTTPS. | `ws://localhost/v1/ws` (proxy opt-in) | `wss://api.example.com/v1/ws` |
| `ENVIRONMENT` | Enum String | Định danh môi trường thực thi (`development`, `staging`, `production`). | `development` | `production` |

### 5.3. Quy tắc Ghép nối URI Tương đối (URI Relative Join Rules)

Thống nhất với quy chuẩn trong `01_OVERVIEW_AND_ARCHITECTURE.md` và `04_REST_API_CLIENT_CONTRACT.md`, `BACKEND_API_BASE_URL` luôn được cấu hình chứa sẵn tiền tố `/v1` (ví dụ `http://localhost/v1` hoặc `https://api.example.com/v1`). Khi gọi API từ Client:

1. **Tránh lỗi lặp tiền tố (Double Prefix):** Không nối thêm `/v1/gateways` vào base URL đã có `/v1`, tránh tạo thành `/v1/v1/gateways` dẫn tới lỗi `404 Not Found`.
2. **Tránh lỗi xóa mất Path (Path Reset Bug trong Dart `Uri.resolve`):**
   - Nếu thực hiện: `Uri.parse("http://localhost/v1").resolve("/gateways")` (có dấu `/` ở đầu), Dart sẽ hiểu là điều hướng về gốc domain và trả về `http://localhost/gateways` (mất `/v1`).
   - **Cách ghép nối đúng:** Luôn dùng đường dẫn tương đối không có dấu gạch chéo đầu dòng:
     ```dart
     // Cách 1: Sử dụng Uri.resolve với đường dẫn tương đối (đảm bảo base URL có dấu gạch chéo cuối)
     final baseUri = Uri.parse(AppConfig.backendApiBaseUrl.endsWith('/')
         ? AppConfig.backendApiBaseUrl
         : '${AppConfig.backendApiBaseUrl}/');
     final gatewaysUri = baseUri.resolve('gateways'); // -> http://localhost/v1/gateways

     // Cách 2: Ghép chuỗi trực tiếp an toàn
     final cleanBase = AppConfig.backendApiBaseUrl.replaceAll(RegExp(r'/+$'), '');
     final url = '$cleanBase/gateways'; // -> http://localhost/v1/gateways
     ```
3. **Cấu hình Supabase SDK Root URL:** Khởi tạo `Supabase.initialize` bằng `SUPABASE_URL` gốc (ví dụ `http://localhost`), **không đưa** `http://localhost/auth/v1` vào tham số `url` vì SDK sẽ tự động gọi tới `http://localhost/auth/v1/auth/v1/...` gây lỗi 404.

### 5.4. Mẫu tệp cấu hình `assets/.env.example`

```ini
# ==============================================================================
# IoT Gateway-Server Platform — Client Environment Configuration Template
# Tệp mẫu an toàn (assets/.env.example) — Sao chép thành assets/.env trước khi chạy
# Tuyệt đối KHÔNG chứa mật khẩu, private key, token hạ tầng hoặc domain thực tế
# ==============================================================================

# 1. Go Backend REST API Base URL (Đầy đủ tiền tố /v1)
# Khi chạy Web cục bộ (qua Nginx cổng 80):
BACKEND_API_BASE_URL=http://localhost/v1
# Khi chạy môi trường Production:
# BACKEND_API_BASE_URL=https://api.example.com/v1

# 2. WebSocket URL tùy chọn (chỉ cấu hình khi đã mở Upgrade)
BACKEND_WS_URL=
# BACKEND_WS_URL=ws://localhost/v1/ws
# BACKEND_WS_URL=wss://api.example.com/v1/ws

# 3. Supabase API Gateway Root URL (Dành cho Auth và Storage - KHÔNG kèm /auth/v1 hoặc /v1)
SUPABASE_URL=http://localhost
# SUPABASE_URL=http://10.0.2.2
# SUPABASE_URL=https://supabase.example.com

# 4. Supabase Public Anonymous Key (TUYỆT ĐỐI KHÔNG DÙNG service_role_key)
# Thay the bang public anon key hop le tu ha tang
SUPABASE_ANON_KEY=<public_anon_key>

# 5. Định danh môi trường (development | staging | production)
ENVIRONMENT=development
```

### 5.5. Lớp nạp cấu hình an toàn trong Dart (`AppConfig`)

```dart
import 'package:flutter_dotenv/flutter_dotenv.dart';

class AppConfig {
  static late final String backendApiBaseUrl;
  static late final String backendWsUrl;
  static late final String supabaseUrl;
  static late final String supabaseAnonKey;
  static late final String environment;

  /// Khởi tạo cấu hình và thẩm định các biến bắt buộc (fail-fast)
  static Future<void> initialize({String envPath = 'assets/.env'}) async {
    await dotenv.load(fileName: envPath);

    backendApiBaseUrl = _getRequired('BACKEND_API_BASE_URL');
    supabaseUrl = _getRequired('SUPABASE_URL');
    supabaseAnonKey = _getRequired('SUPABASE_ANON_KEY');

    // Chỉ kết nối WebSocket nếu môi trường có URL opt-in.
    backendWsUrl = dotenv.get('BACKEND_WS_URL', fallback: '');

    environment = dotenv.get('ENVIRONMENT', fallback: 'development');

    // Thẩm tra tính hợp lệ cơ bản của URL
    _validateUrl(backendApiBaseUrl, 'BACKEND_API_BASE_URL');
    _validateUrl(supabaseUrl, 'SUPABASE_URL');
  }

  static String _getRequired(String key) {
    final value = dotenv.get(key, fallback: '').trim();
    if (value.isEmpty) {
      throw StateError('Thiếu biến môi trường bắt buộc trên Client: $key');
    }
    return value;
  }

  static void _validateUrl(String urlString, String key) {
    final uri = Uri.tryParse(urlString);
    if (uri == null || (!uri.isScheme('http') && !uri.isScheme('https'))) {
      throw FormatError('Biến môi trường $key không phải là HTTP/HTTPS URL hợp lệ: $urlString');
    }
  }

  static bool get isProduction => environment == 'production';
}
```

---

## 6. Ranh giới Mạng, Định tuyến Nginx và Thực trạng CORS

### 6.1. Khảo sát Định tuyến Nginx thực tế (`config/nginx/nginx.conf.template`)

Kiểm tra trực tiếp tệp mẫu Nginx trong repository cho thấy Nginx thực tế chỉ đóng vai trò reverse proxy cho các dịch vụ nội bộ:

```nginx
# Trích xuất từ config/nginx/nginx.conf.template:
location /auth/v1/ {
    proxy_pass $supabase_upstream; # Kong/Envoy:8000
    ...
}
location /storage/v1/ {
    proxy_pass $supabase_upstream; # Kong/Envoy:8000
    ...
}
location = /v1/ws {
    if ($ws_enabled = 0) { return 404; }
    auth_request /_p7_ws_auth;
    # ... chuyển tiếp Upgrade tới Go khi WEBSOCKET_ENABLED=true
}
location /v1/ {
    proxy_pass http://backend_api; # backend:8080
    ...
}
location /healthz {
    return 200 'OK';
}
location = /readyz {
    proxy_pass http://backend_api;
    ...
}
```

**Hai kết luận kiến trúc quan trọng từ cấu hình thực tế:**
1. **KHÔNG CÓ cấu hình phục vụ Web tĩnh:** Tệp Nginx hoàn toàn không có chỉ thị `root`, `try_files` hay phục vụ thư mục `build/web/`. Việc cho rằng Nginx đã sẵn sàng lưu trữ bản build tĩnh của Flutter Web là **không có căn cứ trong mã nguồn**.
2. **KHÔNG CÓ cấu hình CORS trên Nginx:** Nginx không cấu hình bất kỳ header `Access-Control-Allow-*` nào cho các location `/v1/`.

### 6.2. Phân định Endpoint Kiểm tra Sức khỏe (Proxied vs Backend-Direct)

Cần phân biệt rõ hai cấp độ kiểm tra sức khỏe hệ thống:

| Endpoint | Nơi phục vụ thực tế | Tính chất qua Nginx Reverse Proxy | Mục đích sử dụng |
|---|---|---|---|
| **`/healthz` (Nginx)** | Nginx Container | **Proxied / Phục vụ trực tiếp từ Nginx cổng 80**. Trả về HTTP 200 text `'OK'`. | Kiểm tra trạng thái sống của tiến trình Nginx Reverse Proxy (Liveness). Không phản ánh tình trạng kết nối CSDL của Go backend. |
| **`/v1/health`** | Go Backend (`cmd/server`) | **Proxied qua Nginx** (nằm trong khối `/v1/`). Trả về JSON `{"status":"running","service":"iot-backend","version":"v1"}`. | Client sử dụng để kiểm tra kết nối từ ứng dụng tới Go Backend qua Nginx. |
| **`GET /readyz`** | Go Backend (`cmd/server`) | Gọi trực tiếp hoặc qua Nginx. Trả `200 {"status":"ready"}` hoặc `503 service_unavailable` khi DB/điều kiện readiness không sẵn sàng. | Probe sẵn sàng; không cần gọi định kỳ từ dashboard. |
| **`/healthz` (Backend)** | Go Backend (`cmd/server`) | **Backend-Direct ONLY (Cổng nội bộ 8080)**. Trả về text `'OK'`. | Sử dụng nội bộ cho container liveness probe trực tiếp trên backend. |

### 6.3. CORS và origin cho Flutter Web

Khi phát triển hoặc chạy ứng dụng trên Trình duyệt Web (Flutter Web) từ một Origin khác (ví dụ `http://localhost:3000`), trình duyệt sẽ thực hiện kiểm tra Preflight bằng HTTP method `OPTIONS` trước khi gửi các request thực tế có header đặc biệt (`Authorization`, `Idempotency-Key`, `Content-Type`).

- Thêm origin chính xác của trang (scheme + host + port, ví dụ `http://localhost:3000`) vào `CORS_ALLOWED_ORIGINS` của Go. `OPTIONS` hợp lệ có `Origin` và `Access-Control-Request-Method` trả `204` trước JWT; origin/method/header không được phép trả `403`. Go cho phép `Authorization`, `Content-Type`, `Idempotency-Key`, `X-Request-ID` và expose `Link`, `Location`, `X-Request-ID`. CORS preflight không chứng minh route nghiệp vụ đã bật.
- WebSocket kiểm `Origin` ở Go handler dùng cùng allowlist; nó không phải REST preflight. Bật `WEBSOCKET_ENABLED=true` trong Compose gốc để mở Upgrade; edge HTTPS (nếu có) cũng phải chuyển tiếp Upgrade.
- Kiểm Origin/Header riêng với tuyến Auth qua Envoy. Với Stage 8, Nginx playback đọc cùng danh sách `CORS_ALLOWED_ORIGINS` từ Compose và xử lý CORS riêng với Go; thay đổi `.env` cần recreate Nginx. Tuyến signed playback cũng trả `Cross-Origin-Resource-Policy: cross-origin` để hỗ trợ trang bật COEP; token vẫn bắt buộc. Playback edge/NPM không được thêm header CORS/CORP trùng và cần chuyển tiếp `OPTIONS`, `Origin`, `Range` và `If-Range`. Kiểm tra lại `200`/`206` và preflight qua toàn tuyến sau triển khai.
- Có thể dùng proxy dev cùng origin. Không dùng cờ hoặc extension vô hiệu hóa bảo mật trình duyệt.

### 6.4. Hợp đồng Header `Idempotency-Key` trên Admin API

Theo đặc tả trong `docs/client/07_ADMIN_API_CLIENT_CONTRACT.md` và mã nguồn `src/internal/httpserver/admin_mqtt_credential_request.go`:
- **Chỉ áp dụng cho thao tác thay đổi dữ liệu (Mutation Only):** Header `Idempotency-Key` chỉ bắt buộc đối với các yêu cầu thay đổi trạng thái (`POST` khởi tạo/xoay vòng, `DELETE` thu hồi). Yêu cầu đọc trạng thái (`GET /v1/admin/gateways/{id}/mqtt-credential`) **hoàn toàn không yêu cầu** header này.
- **Quy chuẩn định dạng:** Trình phân tích cú pháp của backend sử dụng `uuid.Parse(v)` và kiểm tra `key != uuid.Nil`. Hợp đồng chấp nhận **bất kỳ chuỗi UUID hợp lệ và khác nil nào (valid non-nil UUID)**, không ép buộc bắt buộc phải là v4 (Client có thể sử dụng UUIDv4 làm thuật toán sinh mã khuyến nghị).
- Go CORS đã cho phép `Idempotency-Key` cho origin hợp lệ. Mutation điều khiển Stage 5 cũng dùng header này nhưng quy tắc định dạng riêng; xem [REST contract](04_REST_API_CLIENT_CONTRACT.md#62-điều-khiển-sensor-và-tra-cứu-lệnh-stage-56).

---

## 7. Hiện trạng các Route và Chẩn đoán Lỗi Cấu hình (HTTP Status Diagnostics)

Bảng phân loại dưới đây tổng hợp các mã trạng thái HTTP chuẩn của hệ thống, giúp nhà phát triển nhanh chóng khoanh vùng nguyên nhân do cấu hình môi trường hay do logic nghiệp vụ:

### 7.1. Bảng chẩn đoán mã lỗi HTTP

| Mã HTTP | Tên chuẩn | Nguyên nhân kỹ thuật tại Backend | Hướng xử lý và Khắc phục trên Client |
|---|---|---|---|
| **`401`** | `Unauthorized` | JWT thiếu, hết hạn hoặc không khớp chữ ký/chế độ, issuer, audience của môi trường. | Kiểm tra phiên Supabase và refresh khi cần; WebSocket trên browser dùng subprotocol chứa JWT. |
| **`403`** | `Forbidden` | - **Từ chối quyền Quản trị Nền tảng (Platform Admin Privilege Denial):** Người dùng đã xác thực nhưng tài khoản không có bản ghi trong bảng `platform_admins` khi gọi các endpoint `/v1/admin/*`. | - Hiển thị màn hình từ chối quyền quản trị (Admin Access Denied).<br>- Không tự ý retry. Cần liên hệ quản trị viên hạ tầng cấp quyền platform admin qua công cụ quản trị tập trung. |
| **`404`** | `Not Found` | Route sai/đã thu hồi, tài nguyên ngoài phạm vi, WS qua Nginx mặc định, playback/cancel bị tắt hoặc signed video GET tới nhầm origin API. | Kiểm đúng method, path, origin và cờ môi trường; không suy ra tài nguyên ngoài phạm vi có tồn tại hay không. |
| **`405`** | `Method Not Allowed` | - Sử dụng sai HTTP method đối với endpoint đã đăng ký.<br>- **Khoảng trống CORS Web:** Trình duyệt gửi preflight `OPTIONS` vào các route `/v1/*`. | - Kiểm tra đúng method theo tài liệu API.<br>- Khi chạy Web, xem mục 6.3 để khắc phục bằng same-origin proxy. |
| **`501`** | `Not Implemented` | Go trực tiếp `/v1/ws` có JWT hợp lệ và WebSocket tắt. | Dùng Temporal REST cho lịch sử; tránh reconnect liên tục. |
| **`503`** | `Service Unavailable` | Readiness/phụ thuộc lỗi, Stage 5 tắt, hoặc credential API tắt (`credential_runtime_disabled`). | Xem contract của route; không suy diễn mutation đã thành công. |

> ℹ️ **LƯU Ý VỀ PHẢN HỒI DANH MỤC TRẠM (`GET /v1/gateways`):**
> Khi người dùng hợp lệ nhưng chưa được phân quyền trạm nào trong bảng `user_gateways`, endpoint `GET /v1/gateways` trả về mã **`200 OK` với danh sách rỗng `{"items": []}`**, hoàn toàn **KHÔNG PHẢI** là mã lỗi từ chối `403`.

### 7.2. Lưu ý đặc thù về Cờ tính năng Hạ tầng `MQTT_CREDENTIAL_API_ENABLED`

Trong tệp cấu hình `.env.example` của hệ thống:
```ini
MQTT_CREDENTIAL_API_ENABLED=false
```
Mặc định cờ này mang giá trị `false`. Khi cờ này tắt, sau khi đã vượt qua bước xác thực token hợp lệ và kiểm tra quyền platform admin, toàn bộ các yêu cầu quản trị chứng thực MQTT (`GET/POST/DELETE /v1/admin/gateways/{id}/mqtt-credential*`) sẽ nhận phản hồi an toàn:
```json
{
  "error": {
    "code": "credential_runtime_disabled",
    "message": "credential request failed",
    "request_id": "0195e18c-9fc1-7a42-9064-69ea49e63bf2"
  }
}
```
với mã trạng thái HTTP là **`503 Service Unavailable`**.

> 🔒 **NGUYÊN TẮC QUẢN TRỊ NỀN TẢNG (NO CLIENT TOGGLE):**
> 1. **Thứ tự thẩm tra an ninh:** Lỗi 503 `credential_runtime_disabled` **chỉ xảy ra sau khi** yêu cầu đã vượt qua xác thực Bearer JWT (`auth.AuthenticationMiddleware`) và xác minh quyền quản trị nền tảng (`auth.PlatformAdminMiddleware`). Yêu cầu chưa xác thực sẽ nhận `401`, yêu cầu không phải admin sẽ nhận `403`.
> 2. **Client không có quyền bật/tắt (NO TOGGLE):** Cờ này là biến môi trường máy chủ điều khiển quyền truy cập socket/tệp Mosquitto Dynamic Security. Không có bất kỳ tham số, header hay thao tác nào trên Client có thể kích hoạt tính năng này.
> 3. **Yêu cầu Nghiệm thu Triển khai (Rollout Qualification):** Việc kích hoạt cờ `MQTT_CREDENTIAL_API_ENABLED=true` không đơn thuần là sửa cờ và khởi động lại container; việc này đòi hỏi phải áp dụng cấu hình Mosquitto Lifecycle riêng biệt và vượt qua quy trình kiểm thử nghiệm thu cô lập.
> 4. **Phân định thẩm quyền:** Người dùng giữ vai trò `platform_admin` ở tầng nghiệp vụ **hoàn toàn không mặc định có quyền truy cập hạ tầng máy chủ (SSH / container operator)**. Client phải xử lý mã lỗi `503 credential_runtime_disabled` một cách mềm dẻo bằng cách thông báo tính năng quản trị chứng thực đang tạm khóa từ phía hạ tầng.

---

## 8. Hướng dẫn Chạy Thử nghiệm và Đóng gói (Run & Verification)

### 8.1. Chạy thử trên trình duyệt Web

1. Cấu hình tệp `assets/.env`:
   ```ini
   BACKEND_API_BASE_URL=http://localhost/v1
   SUPABASE_URL=http://localhost
   SUPABASE_ANON_KEY=<public_anon_key>
   ```
2. Thực thi lệnh chạy với cổng cố định:
   ```bash
   flutter run -d chrome --web-port=3000
   ```
3. Cho phép origin chính xác của client tại API/Auth hoặc dùng proxy dev cùng origin. Kiểm REST trước, rồi WS/Playback trên môi trường opt-in theo [tài liệu 08](08_API_INTEGRATION_AND_STATE_HANDLING.md#11-tích-hợp-websocket-và-trình-phát-video).

---

## 9. Bảng kiểm tra Hoàn tất Thiết lập (Setup Verification Checklist)

Trước khi tiến hành phát triển tính năng hoặc kiểm thử tích hợp, hãy kiểm tra danh mục sau:

- [ ] **Môi trường SDK:** `flutter doctor -v` xác nhận Chrome sẵn sàng.
- [ ] **Khởi tạo dự án:** Dự án Flutter được tạo và định hướng phát triển tối giản, có khả năng giải trình theo `AGENTS.md`.
- [ ] **Bảo mật Git:** Tệp `assets/.env` đã được thêm vào `.gitignore`, chỉ có `assets/.env.example` được đưa lên Git.
- [ ] **An toàn mã nguồn:** Đã kiểm tra lại toàn bộ mã nguồn Client, cam kết không chứa `service_role_key`, `JWT_SECRET`, database password, hay token hạ tầng.
- [ ] **Tính nhất quán của Base URL:** `BACKEND_API_BASE_URL` trỏ tới `/v1`, `SUPABASE_URL` trỏ tới gốc Gateway không kèm `/auth/v1` hay `/v1`. Ghép nối URI tương đối không gây lỗi lặp tiền tố `/v1/v1` hoặc mất path.
- [ ] **Tính năng opt-in:** Chỉ thử realtime hoặc playback trên môi trường đã bật; lịch sử dùng Temporal REST.
- [ ] **Kiểm tra kết nối công khai:** `GET http://localhost/v1/health` trả `200` với `status:"running"`.
- [ ] **Xác thực phiên:** Đăng nhập thành công qua Supabase Auth, nhận JWT hợp lệ và truyền đúng qua header `Authorization: Bearer <JWT>`.
- [ ] **Hiểu rõ mã trạng thái:** Đội ngũ phát triển nắm vững ý nghĩa các mã `401`, `403 (admin denial)`, `404 (unregistered route hoặc foreign gateway)`, `501 (stubs)`, và `503 (credential_runtime_disabled)` để hiển thị trạng thái giao diện chính xác.

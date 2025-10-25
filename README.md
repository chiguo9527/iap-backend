# Surflare IAP 后端验证服务

这是一个基于 Golang 的应用内购买（IAP）后端验证服务，支持 Google Play 和 App Store 的购买验证。

## 项目简介

本项目为 Flutter 应用提供服务端购买验证功能，确保应用内购买的安全性和可靠性。支持消耗性商品的验证、消费和记录管理。

### 主要功能

- ✅ Google Play 购买验证（API 验证 + 本地签名验证）
- ✅ App Store 购买验证（收据验证）
- ✅ 购买记录持久化存储
- ✅ 防重放攻击（检测重复购买）
- ✅ 自动确认购买（Google Play Acknowledge）
- ✅ 消耗性商品管理
- ✅ RESTful API 接口
- ✅ Docker 容器化部署

## 技术栈

- **框架**: Gin (高性能 HTTP 框架)
- **ORM**: GORM (数据库操作)
- **数据库**: MySQL 8.0
- **配置管理**: Viper
- **Google Play API**: google.golang.org/api/androidpublisher/v3
- **容器化**: Docker + Docker Compose

## 项目结构

```
surflare-iap-backend/
├── models/                  # 数据模型
│   └── purchase_record.go   # 购买记录模型
├── dto/                     # 数据传输对象
│   └── purchase.go          # 购买请求/响应 DTO
├── services/                # 业务逻辑层
│   ├── verification_service.go   # 验证服务主逻辑
│   ├── google_play_service.go    # Google Play 验证
│   └── appstore_service.go       # App Store 验证
├── handlers/                # HTTP 处理器
│   └── purchase_handler.go  # 购买相关接口
├── database/                # 数据库连接
│   └── db.go                # 数据库初始化
├── config/                  # 配置管理
│   └── config.go            # 配置加载
├── utils/                   # 工具函数
│   └── security.go          # 签名验证工具
├── keys/                    # 密钥文件目录（不提交到 Git）
│   └── .gitkeep
├── main.go                  # 主程序入口
├── config.yaml              # 配置文件
├── go.mod                   # Go 依赖管理
├── Dockerfile               # Docker 镜像构建
├── docker-compose.yml       # Docker Compose 编排
├── init.sql                 # 数据库初始化脚本
├── Makefile                 # 便捷命令
├── .gitignore              # Git 忽略文件
└── README.md               # 项目说明（本文件）
```

## 快速开始

### 环境要求

- Go 1.21 或更高版本
- MySQL 8.0
- Docker & Docker Compose（可选）

### 方式 1: 本地运行

#### 1. 安装依赖

```bash
cd /tmp/surflare-iap-backend
go mod download
```

#### 2. 配置文件

编辑 `config.yaml`，填入正确的配置：

```yaml
server:
  port: "8080"

database:
  host: "localhost"
  port: 3306
  user: "root"
  password: "your_password"
  dbname: "surflare"

google_play:
  service_account_key_path: "./keys/google-play-service-account.json"
  package_name: "com.surflare.app"
  public_key: "YOUR_GOOGLE_PLAY_PUBLIC_KEY_BASE64"

app_store:
  shared_secret: "your_shared_secret_from_app_store_connect"
  production_url: "https://buy.itunes.apple.com/verifyReceipt"
  sandbox_url: "https://sandbox.itunes.apple.com/verifyReceipt"
```

#### 3. 准备密钥文件

**Google Play**:
1. 在 Google Cloud Console 创建服务账号
2. 下载服务账号密钥 JSON 文件
3. 将文件放到 `keys/google-play-service-account.json`

**Google Play 公钥**:
1. 登录 Google Play Console
2. 进入 应用 -> 盈利设置 -> 许可
3. 复制 Base64 编码的公钥到 `config.yaml` 的 `google_play.public_key`

**App Store**:
1. 登录 App Store Connect
2. 进入 我的 App -> App 内购买项目
3. 复制共享密钥（Shared Secret）到 `config.yaml` 的 `app_store.shared_secret`

#### 4. 初始化数据库

```bash
mysql -u root -p < init.sql
```

#### 5. 运行服务

```bash
make run
# 或
go run main.go
```

服务将启动在 `http://localhost:8080`

### 方式 2: Docker 部署（推荐）

#### 1. 准备配置和密钥

同上方式 1 的步骤 2 和 3

#### 2. 构建并运行

```bash
# 使用 Docker Compose 一键启动（包含 MySQL）
make docker-run

# 或者
docker-compose up -d
```

#### 3. 查看日志

```bash
make docker-logs
# 或
docker-compose logs -f backend
```

#### 4. 停止服务

```bash
make docker-stop
# 或
docker-compose down
```

## API 接口文档

### 1. 验证购买

**接口**: `POST /api/purchase/verify`

**请求头**:
```
Content-Type: application/json
Authorization: Bearer <token>
X-User-ID: <user_id>  # 可选，用于测试
```

**请求体**:

```json
{
  "productId": "lite_1_month_suit",
  "purchaseId": "GPA.1234.5678.9012",
  "orderId": "order_abc123",
  "platform": "android",
  "transactionDate": "2024-01-15T10:30:00Z",
  "verificationData": {
    "source": "google_play",
    "serverVerificationData": "base64_encoded_receipt",
    "localVerificationData": "base64_encoded_signature"
  },
  "purchaseToken": "abc123def456",
  "packageName": "com.surflare.app",
  "signature": "signature_string",
  "originalJson": "{\"orderId\":\"GPA.1234\",\"packageName\":\"com.surflare.app\",...}"
}
```

**Android 字段说明**:
- `purchaseToken`: Google Play 购买令牌
- `packageName`: 应用包名
- `signature`: 购买数据签名
- `originalJson`: 购买数据原始 JSON

**iOS 字段说明**:
```json
{
  "productId": "lite_1_month_suit",
  "purchaseId": "1000000123456789",
  "orderId": "order_abc123",
  "platform": "ios",
  "transactionDate": "2024-01-15T10:30:00Z",
  "verificationData": {
    "source": "app_store",
    "serverVerificationData": "base64_encoded_receipt",
    "localVerificationData": ""
  },
  "transactionIdentifier": "1000000123456789"
}
```

**响应成功**:
```json
{
  "success": true,
  "message": "验证成功",
  "data": {
    "purchaseId": "GPA.1234.5678.9012",
    "productId": "lite_1_month_suit",
    "verified": true,
    "consumed": true
  }
}
```

**响应失败**:
```json
{
  "success": false,
  "message": "验证失败: 购买已验证过"
}
```

### 2. 获取购买记录

**接口**: `GET /api/purchase/:purchaseId`

**请求头**:
```
Authorization: Bearer <token>
```

**响应**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "purchase_id": "GPA.1234.5678.9012",
    "order_id": "order_abc123",
    "product_id": "lite_1_month_suit",
    "platform": "android",
    "user_id": 1,
    "verified": true,
    "consumed": true,
    "purchase_time": "2024-01-15T10:30:00Z",
    "verified_at": "2024-01-15T10:30:05Z",
    "created_at": "2024-01-15T10:30:05Z",
    "updated_at": "2024-01-15T10:30:05Z"
  }
}
```

### 3. 健康检查

**接口**: `GET /health`

**响应**:
```json
{
  "status": "ok"
}
```

## Flutter 前端集成

### 1. 修改 subscription_utils.dart

已经完善的工具类位于项目中的 `lib/surflare/account/subscription_utils.dart`

### 2. 应用初始化时注入验证接口

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:in_app_purchase/in_app_purchase.dart';

class _MyAppState extends State<MyApp> {
  final _subscriptionUtils = SubscriptionUtils();

  @override
  void initState() {
    super.initState();
    _initPurchase();
  }

  Future<void> _initPurchase() async {
    // 注入后端验证接口
    _subscriptionUtils.verifyPurchaseWithBackend = _verifyWithBackend;

    // 初始化 IAP
    await _subscriptionUtils.init();

    // 重试之前未完成的验证
    await _subscriptionUtils.retryPendingVerifications();
  }

  // 后端验证接口实现
  Future<bool> _verifyWithBackend(PurchaseDetails purchase) async {
    try {
      final purchaseData = _subscriptionUtils.extractPurchaseData(purchase);

      final response = await http.post(
        Uri.parse('https://your-api.com/api/purchase/verify'),
        headers: {
          'Content-Type': 'application/json',
          'Authorization': 'Bearer ${await getToken()}',
        },
        body: jsonEncode(purchaseData),
      );

      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        return data['success'] == true && data['data']?['verified'] == true;
      }
      return false;
    } catch (e) {
      debugPrint('后端验证失败: $e');
      return false;
    }
  }

  Future<String> getToken() async {
    // 获取用户认证 token
    return 'your_jwt_token';
  }
}
```

### 3. 发起购买

```dart
Future<void> _buyProduct(String productId) async {
  // 1. 调用后端创建订单
  final orderId = await createOrderOnBackend(productId);

  // 2. 发起购买
  await subscriptionUtils.buyProduct(
    productId,
    orderId,
    (success, message, purchase) {
      if (success) {
        // 购买并验证成功
        showSuccessDialog('购买成功');
        // 刷新用户会员状态
        refreshUserStatus();
      } else {
        // 失败
        showErrorDialog(message);
      }
    },
  );
}

Future<String> createOrderOnBackend(String productId) async {
  final response = await http.post(
    Uri.parse('https://your-api.com/api/order/create'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer ${await getToken()}',
    },
    body: jsonEncode({'productId': productId}),
  );

  final data = jsonDecode(response.body);
  return data['orderId'];
}
```

## 验证流程

```
┌─────────────┐
│   用户点击   │
│   购买按钮   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  调用后端   │
│  创建订单   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 发起 IAP 购买│
│  (Google/Apple)│
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 平台返回购买 │
│    结果     │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Flutter 提取 │
│  购买数据   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  发送到后端  │
│  验证接口   │
└──────┬──────┘
       │
       ▼
┌─────────────────────────┐
│ 后端验证（二选一）：     │
│ 1. Google Play API      │
│ 2. App Store verifyReceipt│
└──────┬──────────────────┘
       │
       ▼
┌─────────────┐
│  验证通过   │
│ 保存记录   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 标记为已消费 │
│ 发放商品    │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│completePurchase│
│  告知平台   │
└─────────────┘
```

## 安全最佳实践

### 1. 密钥管理

- ❌ **不要**将密钥文件提交到 Git
- ✅ 使用环境变量或配置文件管理密钥
- ✅ 生产环境使用密钥管理服务（如 AWS Secrets Manager）

### 2. 数据库安全

- ✅ 使用强密码
- ✅ 限制数据库访问权限
- ✅ 定期备份

### 3. API 安全

- ✅ 使用 HTTPS（生产环境必须）
- ✅ 实现 JWT 认证
- ✅ 添加请求频率限制
- ✅ 验证请求来源

### 4. 购买验证

- ✅ 所有验证都在服务端完成
- ✅ 检测并拒绝重复购买
- ✅ 记录所有购买请求便于审计
- ✅ 验证通过后再发放商品

## 常见问题

### Q1: Google Play API 验证失败？

**解决方案**:
1. 检查服务账号是否有正确的权限
2. 确认密钥文件路径正确
3. 验证包名是否匹配
4. 使用本地签名验证作为备用方案

### Q2: App Store 返回 status 21007？

**解决方案**:
这是正常的，表示这是沙盒收据。代码会自动重定向到沙盒环境验证。

### Q3: 购买验证成功但未发放商品？

**解决方案**:
1. 检查数据库中 `verified` 和 `consumed` 字段
2. 查看服务日志确认验证流程
3. 确认 `completePurchase` 被正确调用

### Q4: 如何测试？

**测试步骤**:
1. 使用 Google Play 和 App Store 的沙盒环境
2. 配置测试账号
3. 使用 Postman 测试 API 接口
4. 查看日志确认验证流程

## 开发调试

### 查看日志

```bash
# Docker 部署
docker-compose logs -f backend

# 本地运行
# 日志会输出到控制台
```

### 测试 API

使用 curl 测试：

```bash
# 健康检查
curl http://localhost:8080/health

# 验证购买（示例）
curl -X POST http://localhost:8080/api/purchase/verify \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test_token" \
  -H "X-User-ID: 1" \
  -d '{
    "productId": "lite_1_month_suit",
    "purchaseId": "test_purchase_001",
    "orderId": "order_001",
    "platform": "android",
    "verificationData": {
      "source": "google_play",
      "serverVerificationData": "test_receipt",
      "localVerificationData": "test_signature"
    },
    "purchaseToken": "test_token",
    "packageName": "com.surflare.app",
    "signature": "test_signature",
    "originalJson": "{}"
  }'
```

## 生产部署建议

### 1. 使用 HTTPS

配置 Nginx 反向代理：

```nginx
server {
    listen 443 ssl;
    server_name api.surflare.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 2. 环境变量

生产环境使用环境变量覆盖配置：

```bash
export DB_PASSWORD=your_secure_password
export GOOGLE_PLAY_SERVICE_KEY_PATH=/secure/path/to/key.json
export APP_STORE_SHARED_SECRET=your_shared_secret
```

### 3. 监控和告警

- 使用 Prometheus + Grafana 监控
- 配置日志聚合（如 ELK）
- 设置关键指标告警

### 4. 高可用部署

- 多实例负载均衡
- 数据库主从复制
- Redis 缓存热点数据

## 许可证

本项目仅供学习和参考使用。

## 支持

如有问题，请联系开发团队或提交 Issue。

---

**生成时间**: 2024-01-15
**版本**: 1.0.0
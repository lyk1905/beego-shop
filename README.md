# 南巷市集（beego-shop）

基于 **Go + Beego v2** 与 **Directus 11 Headless CMS** 构建的生产级独立电商网站与后台运营管理系统，提供服务端渲染（SSR）客户商城、管理后台（`/admin`）以及 `/api/v1/*` JSON REST API。

## 核心能力

- **客户商城前台**：首页精选与分类导航、关键词搜索、排序与分页、商品详情、Session 购物袋（支持渐进增强 AJAX）、结账核验库存与价格、订单确认与订单查询。
- **运营管理后台（`/admin`）**：
  - 管理员登录与安全退出（支持 bcrypt 哈希凭据 `ADMIN_PASSWORD_HASH` 或强密码 `ADMIN_PASSWORD`、防暴力破解速率限制、登录刷新 Session ID）。
  - 运营仪表盘：有效总销售额（GMV）、订单状态分布、商品在售/下架统计、低库存预警及快捷补货、最近订单列表。
  - 商品管理：关键词/分类/状态/低库存筛选、新增与编辑、快速上下架、库存调整、首页精选推荐开关、删除。
  - 分类管理：新增、编辑、排序权重调整与关联商品删除保护。
  - 订单管理：按状态（`pending` / `confirmed` / `paid` / `shipped` / `completed` / `cancelled`）筛选、搜索、明细查看与状态流转。
- **生产级安全与稳定性**：
  - 全站 CSRF 保护（覆盖所有前后台 POST 表单与 AJAX 写请求，JSON API 强制 `application/json`）。
  - 生产安全响应头（`X-Content-Type-Options`、`X-Frame-Options: DENY`、`Referrer-Policy`、`Permissions-Policy`、`Content-Security-Policy` 及 HTTPS 下 `HSTS`）。
  - Session Cookie 强制 `HttpOnly`、`SameSite=Lax`，并在 HTTPS / 反向代理 `X-Forwarded-Proto: https` 或 `SESSION_COOKIE_SECURE=true` 时自动启用 `Secure`。
  - 严格启动配置校验（生产模式默认 `prod`，缺少关键密钥、管理员凭据或 Directus 配置时快速失败，绝不静默回退弱默认密码或内存存储）。
  - 捕获 `SIGINT` / `SIGTERM` 信号执行优雅停机（15 秒在途请求排空）。
- **Directus 集成与容器化部署**：支持静态 API Token 及登录态自动续期，提供非 root 多阶段 `Dockerfile`（内置 `HEALTHCHECK`）、`docker-compose.yml`（Directus 11 + 可选 MySQL 8）与 GitHub Actions CI。

## 目录结构

```text
.
├── .github/workflows/ci.yml    # GitHub Actions CI（build / vet / race test）
├── conf/
│   └── app.conf                # Beego 运行配置与环境变量映射
├── controllers/
│   ├── security.go             # 安全响应头、CSRF 保护、Cookie 加固与登录限流器
│   ├── base.go                 # 公共布局、Session 购物车、Flash 消息与错误处理
│   ├── home.go                 # 首页
│   ├── product.go              # 商品列表（分类/搜索/排序/分页）与商品详情
│   ├── cart.go                 # 购物车页面及增删改清空操作（表单 + AJAX）
│   ├── checkout.go             # 结账页与下单提交流程
│   ├── order.go                # 订单列表与订单确认详情页
│   ├── api.go                  # /api/v1/* RESTful JSON 接口与精简健康检查
│   ├── admin_auth.go           # 管理员登录/退出、bcrypt 校验与 Session 保护中间件
│   ├── admin_dashboard.go      # 后台运营仪表盘（/admin）
│   ├── admin_product.go        # 后台商品增删改查、上下架、库存与精选管理
│   ├── admin_category.go       # 后台分类增删改与排序管理
│   └── admin_order.go          # 后台订单筛选、明细查看与状态流转
├── directus/
│   ├── bootstrap.sh            # Directus 集合与初始目录结构初始化脚本
│   └── schema.sql              # MySQL 兼容参考 DDL（categories/products/orders/order_items）
├── internal/
│   ├── config/config.go        # 环境变量加载与生产启动配置强校验
│   ├── directus/
│   │   ├── client.go           # Directus REST API 客户端（Token / 登录自动续期 + 全量 CRUD）
│   │   ├── types.go            # 兼容 Directus/MySQL 字段类型的结构定义
│   │   └── client_test.go      # Directus 客户端单元测试
│   ├── models/models.go        # 领域模型（Category/Product/Cart/Order/DashboardStats）
│   └── service/
│       ├── store.go            # Store 接口、运费/价格计算、输入校验与仪表盘统计
│       ├── directus_store.go   # Directus 后端适配器
│       ├── demo_store.go       # 单元测试及显式本地开发用内存存储
│       └── store_test.go       # 业务层单元测试
├── routers/
│   └── router.go               # Beego 路由注册、安全与鉴权中间件及模板函数
├── static/
│   ├── css/style.css           # 前台响应式样式
│   ├── css/admin.css           # 管理后台控制台样式
│   └── js/app.js               # 数量步进器、AJAX 购物袋与 CSRF 头注入
├── views/                      # Beego HTML 模板（含 views/admin/ 后台模板）
├── app_test.go                 # 全链路集成测试（前后台流程、CSRF、限流与 JSON API）
├── Dockerfile                  # 多阶段非 root Go 生产镜像与 HEALTHCHECK
├── docker-compose.yml          # Directus 11 + beego-shop（+ 可选 MySQL 8）编排
├── Makefile                    # 常用构建、测试与部署命令
├── .env.example                # 生产环境变量配置模板
├── go.mod / go.sum
└── main.go                     # 程序入口与优雅停机
```

## 环境要求

- 源码编译运行：Go `1.24+`
- 容器化部署：Docker `24+` 与 Docker Compose v2
- 初始化 Directus 集合：`curl`、`python3`、`bash`

## 生产上线必需环境变量

生产模式（默认 `BEEGO_RUNMODE=prod`）下，启动前会强制校验所有必需配置，缺失或使用弱密钥将直接退出并打印明确错误：

| 变量名 | 生产是否必填 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `BEEGO_RUNMODE` | 建议显式设置 | `prod` | 运行模式：`prod`（生产）或 `dev`（本地开发） |
| `BEEGO_HTTP_ADDR` | 否 | `0.0.0.0` | HTTP 监听地址 |
| `BEEGO_HTTP_PORT` | 否 | `8080` | HTTP 监听端口 |
| `SHOP_APP_NAME` | 否 | `南巷市集` | 站点名称 |
| `SHOP_DATA_SOURCE` | 是 | `directus` | 数据源：生产模式仅允许 `directus`；本地开发可显式设 `memory` |
| `DIRECTUS_URL` | 是 | 空 | Directus 内部 API 地址（容器内如 `http://directus:8055`） |
| `DIRECTUS_PUBLIC_URL` | 推荐 | 同 `DIRECTUS_URL` | 浏览器访问 Directus 图片资源（`/assets/<id>`）的公网域名 |
| `DIRECTUS_TOKEN` | 二选一 | 空 | Directus 静态 API Token（生产推荐） |
| `DIRECTUS_EMAIL` / `DIRECTUS_PASSWORD` | 二选一 | 空 | 未配置 Token 时使用的 Directus 登录凭据（自动续期） |
| `DIRECTUS_TIMEOUT` | 否 | `10s` | Directus 请求超时时间 |
| `SESSION_SECRET` | **是** | 空 | 会话安全密钥，生产环境要求不少于 32 位随机字符（`openssl rand -hex 32`） |
| `SESSION_COOKIE_SECURE` | HTTPS 时设 `true` | `false` | 强制 Session Cookie 携带 `Secure` 标志（反向代理透传 `X-Forwarded-Proto: https` 亦自动启用） |
| `ADMIN_USERNAME` | **是** | 空 | 管理后台（`/admin`）登录账号 |
| `ADMIN_PASSWORD_HASH` | **二选一（推荐）** | 空 | 管理员密码的 bcrypt 哈希值 |
| `ADMIN_PASSWORD` | 二选一 | 空 | 明文管理员密码（生产模式长度需 ≥ 12 位且禁止常见弱密码） |
| `ADMIN_LOGIN_RATE_LIMIT` | 否 | `5` | 单个 IP + 账号在时间窗口内允许的最大连续失败次数 |
| `ADMIN_LOGIN_RATE_WINDOW` | 否 | `15m` | 登录限流统计时间窗口 |

### 生成安全密钥与管理员密码哈希

```bash
# 1. 生成 64 位十六进制 SESSION_SECRET / DIRECTUS_SECRET
openssl rand -hex 32

# 2. 生成 ADMIN_PASSWORD_HASH（bcrypt）
htpasswd -nbBC 12 "" 'YourStrongAdminPassword!' | tr -d ':\n'
```

## 生产部署指南

### 方式一：Docker Compose 部署（Directus 11 + MySQL 8 + beego-shop）

```bash
cp .env.example .env
# 编辑 .env，填写真实的 SESSION_SECRET、DIRECTUS_SECRET、MYSQL 密码与管理员凭据

# 1. 启动 MySQL 与 Directus 11
docker compose --profile mysql up -d mysql directus

# 2. 等待 Directus 就绪后初始化商品/分类/订单集合
set -a && source .env && set +a
DIRECTUS_URL=http://127.0.0.1:8055 ./directus/bootstrap.sh

# 3. 构建并以非 root 用户启动 beego-shop
docker compose up -d --build beego-shop
```

若使用外部托管 MySQL / PostgreSQL，只需在 `.env` 中填写外部数据库连接信息并启动 `directus` 与 `beego-shop` 即可。

### 方式二：独立二进制 + 已有 Directus 部署

```bash
make build

# 部署时需确保二进制与 conf/、views/、static/ 位于同一工作目录
BEEGO_RUNMODE=prod \
BEEGO_HTTP_PORT=8080 \
SHOP_DATA_SOURCE=directus \
DIRECTUS_URL=https://cms.example.com \
DIRECTUS_PUBLIC_URL=https://cms.example.com \
DIRECTUS_TOKEN=your-production-token \
SESSION_SECRET="$(openssl rand -hex 32)" \
SESSION_COOKIE_SECURE=true \
ADMIN_USERNAME=opsadmin \
ADMIN_PASSWORD_HASH='$2a$12$...' \
./bin/beego-shop
```

### 反向代理与 HTTPS 建议

在 Nginx / Caddy / 云负载均衡后部署时，请透传以下请求头，使服务自动启用 `Secure` Cookie、`Strict-Transport-Security` 与真实客户端 IP 限流：

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

## Directus 集合映射

| Directus 集合 | 用途 | 关键字段 |
| --- | --- | --- |
| `categories` | 商品分类 | `id`, `name`, `slug`, `description`, `sort`, `status` |
| `products` | 商品与库存 | `id`, `name`, `slug`, `sku`, `category` (M2O), `price`, `compare_price`, `stock`, `summary`, `description`, `material`, `origin`, `image`, `image_url`, `featured`, `status`, `accent_tone` |
| `orders` | 订单主表 | `id`, `order_no`, `customer_name`, `customer_email`, `customer_phone`, `shipping_address`, `payment_method`, `note`, `status`, `subtotal`, `shipping_fee`, `total_amount`, `date_created` |
| `order_items` | 订单明细 | `id`, `order` (M2O), `product` (M2O), `product_slug`, `product_name`, `unit_price`, `quantity`, `subtotal` |

参考 DDL 位于 `directus/schema.sql`，集合初始化脚本位于 `directus/bootstrap.sh`。

## 路由与接口概览

### 前台商城页面
- `GET /`：商城首页
- `GET /products`：商品列表（支持 `?q=&category=&sort=price_asc|price_desc|newest&page=1`）
- `GET /categories/:slug`：分类商品页
- `GET /products/:slug`：商品详情页
- `GET /cart`、`POST /cart/add|update|remove|clear`：购物袋管理（CSRF 保护）
- `GET/POST /checkout`：结账与下单（CSRF 保护）
- `GET /orders`、`GET /orders/:order_no`：订单列表与订单详情

### 管理后台页面 (`/admin`)
- `GET/POST /admin/login`、`POST /admin/logout`：管理员登录与安全退出（CSRF 保护 + 登录限流）
- `GET /admin`：运营仪表盘
- `GET /admin/products`、`GET /admin/products/new`、`POST /admin/products`、`GET /admin/products/:id/edit`、`POST /admin/products/:id`
- `POST /admin/products/:id/status|stock|featured|delete`：商品快捷上下架、调库存、精选开关与删除
- `GET /admin/categories`、`GET /admin/categories/new`、`POST /admin/categories`、`GET /admin/categories/:id/edit`、`POST /admin/categories/:id`、`POST /admin/categories/:id/sort|delete`
- `GET /admin/orders`、`GET /admin/orders/:order_no`、`POST /admin/orders/:order_no/status`

### JSON API (`/api/v1`)
- `GET /api/v1/health`：精简探针接口，健康时返回 `200 {"status":"ok"}`，后端异常时返回 `503 {"status":"degraded"}`
- `GET /api/v1/categories`：分类列表
- `GET /api/v1/products`、`GET /api/v1/products/:slug`：商品查询与详情
- `GET /api/v1/cart`、`POST /api/v1/cart/items`、`PUT/DELETE /api/v1/cart/items/:product_id`：购物车 API
- `POST /api/v1/orders`、`GET /api/v1/orders/:order_no`：创建与查询订单

## 构建与测试

```bash
go build ./...
go vet ./...
go test -count=1 -v -race ./...
```

本地开发若需临时使用内存目录调试（仅限 `BEEGO_RUNMODE=dev`）：

```bash
BEEGO_RUNMODE=dev \
SHOP_DATA_SOURCE=memory \
ADMIN_USERNAME=opsadmin \
ADMIN_PASSWORD='DevOnly#StrongPass2026' \
go run .
```

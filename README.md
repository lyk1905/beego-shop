# 南巷市集（beego-shop）

基于 **Go + Beego v2** 构建的独立电商网站项目，集成 **Directus 11 Headless CMS REST API** 实现商品目录、分类、库存与订单管理，提供完整的服务端渲染（SSR）商店页面与 `/api/v1/*` JSON REST API。

## 核心特性

- **双模式运行**：配置 `DIRECTUS_URL` 后自动对接 Directus REST API；未配置 Directus 时默认启用内置演示数据模式，支持零外部依赖本地体验与测试。
- **完整电商链路**：首页精选、分类浏览、关键词搜索、排序分页、商品详情、Session 购物袋（表单与 AJAX）、结账核验库存与价格、订单确认与订单查询。
- **内置电商管理后台（`/admin`）**：支持 Directus 与演示模式双向同步；提供管理员登录鉴权（Session 保护中间件）、运营仪表盘（GMV、在售/下架统计、低库存预警与快捷补货、最近订单）、商品管理（增删改查、搜索筛选、快速上下架、库存调整、精选开关）、分类管理（增删改、排序权重、删除保护）与订单管理（状态筛选、明细查看、状态流转）。
- **Directus 认证与类型兼容**：支持静态 `DIRECTUS_TOKEN` 及账号密码登录自动续期（401 自动重登重试），内置兼容自增整数/UUID、MySQL `DECIMAL` 字符串数值、`0/1` 布尔值与展开/外键分类引用的解析器。
- **独立构建与容器部署**：提供多阶段 `Dockerfile`、`docker-compose.yml`（内置 Directus 11 与可选 MySQL 8 profile）、`Makefile` 与 GitHub Actions CI。

## 目录结构

```text
.
├── .github/workflows/ci.yml    # GitHub Actions CI（build / vet / race test）
├── conf/
│   └── app.conf                # Beego 运行配置与环境变量映射
├── controllers/
│   ├── base.go                 # 公共布局、Session 购物车、Flash 消息与错误处理
│   ├── home.go                 # 首页（分类、精选商品、最新上架、数据源状态）
│   ├── product.go              # 商品列表（分类/搜索/排序/分页）与商品详情
│   ├── cart.go                 # 购物车页面及增删改清空操作（表单 + AJAX）
│   ├── checkout.go             # 结账页与下单提交流程
│   ├── order.go                # 订单列表与订单确认详情页
│   ├── api.go                  # /api/v1/* RESTful JSON 接口
│   ├── admin_auth.go           # 管理员登录/退出、Session 保护中间件与后台基类
│   ├── admin_dashboard.go      # 后台运营仪表盘（/admin）
│   ├── admin_product.go        # 后台商品增删改查、上下架、库存与精选管理
│   ├── admin_category.go       # 后台分类增删改与排序管理
│   └── admin_order.go          # 后台订单筛选、明细查看与状态流转
├── directus/
│   ├── bootstrap.sh            # Directus 集合与示例商品初始化脚本
│   └── schema.sql              # MySQL 兼容参考 DDL（categories/products/orders/order_items）
├── internal/
│   ├── config/config.go        # 环境变量与 app.conf 配置加载
│   ├── directus/
│   │   ├── client.go           # Directus REST API 客户端（Token / 登录自动续期 + 全量 CRUD）
│   │   ├── types.go            # 兼容 Directus/MySQL 字段类型的结构定义
│   │   └── client_test.go      # Directus 客户端单元测试（httptest mock）
│   ├── models/models.go        # 领域模型（Category/Product/Cart/Order/DashboardStats）
│   └── service/
│       ├── store.go            # Store 接口、运费/价格计算、数据校验与仪表盘统计
│       ├── directus_store.go   # Directus 后端适配器
│       ├── demo_store.go       # 内置内存演示存储
│       └── store_test.go       # 业务层单元测试
├── routers/
│   └── router.go               # Beego 路由注册、后台鉴权中间件与模板函数
├── static/
│   ├── css/style.css           # 前台响应式样式
│   ├── css/admin.css           # 管理后台控制台样式
│   └── js/app.js               # 数量步进器、AJAX 加入购物袋与 Toast 提示
├── views/                      # Beego HTML 模板（含 views/admin/ 后台模板）
├── app_test.go                 # 全链路集成测试（前台 + 后台鉴权与 CRUD + JSON API）
├── Dockerfile                  # 多阶段 Go 应用镜像构建文件
├── docker-compose.yml          # Directus 11 + beego-shop（+ 可选 MySQL 8）编排
├── Makefile                    # 常用构建、测试与部署命令
├── .env.example                # 环境变量配置模板
├── go.mod / go.sum
└── main.go                     # 程序入口
```

## 环境要求

- 本地源码运行：Go `1.24+`
- 容器化部署：Docker `24+` 与 Docker Compose v2
- 执行 Directus 初始化脚本：`curl`、`python3`、`bash`

## 快速启动

### 方式一：本地直接运行（演示模式，无需 Directus）

```bash
go run .
```

或使用 `Makefile`：

```bash
make run
```

启动后访问：
- 前台商城：<http://127.0.0.1:8080>
- 管理后台：<http://127.0.0.1:8080/admin>（开发默认账号 `admin` / 密码 `admin123`）

### 方式二：连接已有的 Directus 实例

```bash
cp .env.example .env

# 1. 初始化 Directus 集合、外键关系与示例商品（已有集合可跳过）
DIRECTUS_URL=http://127.0.0.1:8055 \
DIRECTUS_EMAIL=admin@example.com \
DIRECTUS_PASSWORD=admin-password \
./directus/bootstrap.sh

# 2. 启动 Beego 电商服务并连接 Directus
DIRECTUS_URL=http://127.0.0.1:8055 \
DIRECTUS_TOKEN=your-static-token \
SHOP_DATA_SOURCE=directus \
go run .
```

### 方式三：使用 Docker Compose 一键部署（Directus + Beego）

```bash
cp .env.example .env
# 建议先修改 .env 中的 DIRECTUS_SECRET 与管理员密码

# 1. 启动 Directus 11（默认使用 SQLite，免额外数据库配置）
docker compose up -d directus

# 2. 等待 Directus 就绪后初始化集合与种子数据
./directus/bootstrap.sh

# 3. 构建并启动 beego-shop
docker compose up -d --build beego-shop
```

启动完成后：
- 电商站点：<http://localhost:8080>
- 健康检查：<http://localhost:8080/api/v1/health>
- Directus 后台：<http://localhost:8055>

#### 使用 MySQL 8 或外部 MySQL 兼容数据库

如需将 Directus 后端数据库从 SQLite 切换为 MySQL（或其他 MySQL 协议兼容数据库），在 `.env` 中配置：

```dotenv
DIRECTUS_DB_CLIENT=mysql
DIRECTUS_DB_HOST=mysql
DIRECTUS_DB_PORT=3306
DIRECTUS_DB_DATABASE=beego_shop
DIRECTUS_DB_USER=shop
DIRECTUS_DB_PASSWORD=shop-password
```

然后启用 `mysql` profile 启动：

```bash
docker compose --profile mysql up -d mysql directus
./directus/bootstrap.sh
docker compose up -d --build beego-shop
```

若使用外部数据库，直接填写对应的 `DIRECTUS_DB_HOST` / `DIRECTUS_DB_PORT` 与凭据，仅启动 `directus` 与 `beego-shop` 即可。

## 环境变量说明

所有核心运行项均可通过环境变量覆盖 `conf/app.conf` 默认值：

| 变量名 | 默认值 | 说明 |
| --- | --- | --- |
| `BEEGO_HTTP_ADDR` | `0.0.0.0` | HTTP 监听地址 |
| `BEEGO_HTTP_PORT` | `8080` | HTTP 监听端口 |
| `BEEGO_RUNMODE` | `dev` | Beego 运行模式（生产环境设为 `prod`） |
| `SHOP_APP_NAME` | `南巷市集` | 站点名称 |
| `SHOP_DATA_SOURCE` | `auto` | 数据源模式：`auto` / `directus` / `demo` |
| `DIRECTUS_URL` | 空 | Directus 内部 API 地址（容器内如 `http://directus:8055`） |
| `DIRECTUS_PUBLIC_URL` | 同 `DIRECTUS_URL` | 浏览器访问 Directus 资源（`/assets/<id>`）的公网地址 |
| `DIRECTUS_TOKEN` | 空 | Directus 静态 API Token（推荐生产使用） |
| `DIRECTUS_EMAIL` | 空 | Directus 登录邮箱（未配置 Token 时自动登录续期） |
| `DIRECTUS_PASSWORD` | 空 | Directus 登录密码 |
| `DIRECTUS_TIMEOUT` | `10s` | Directus 请求超时时间 |
| `ADMIN_USERNAME` | `admin` | 管理后台（`/admin`）登录账号（生产环境请务必修改） |
| `ADMIN_PASSWORD` | `admin123` | 管理后台（`/admin`）登录密码（生产环境请务必修改） |

## Directus 集合映射

| Directus 集合 | 用途 | 关键字段 |
| --- | --- | --- |
| `categories` | 商品分类 | `id`, `name`, `slug`, `description`, `sort`, `status` |
| `products` | 商品与库存 | `id`, `name`, `slug`, `sku`, `category` (M2O), `price`, `compare_price`, `stock`, `summary`, `description`, `material`, `origin`, `image`, `image_url`, `featured`, `status`, `accent_tone` |
| `orders` | 订单主表 | `id`, `order_no`, `customer_name`, `customer_email`, `customer_phone`, `shipping_address`, `payment_method`, `note`, `status`, `subtotal`, `shipping_fee`, `total_amount`, `date_created` |
| `order_items` | 订单明细 | `id`, `order` (M2O), `product` (M2O), `product_slug`, `product_name`, `unit_price`, `quantity`, `subtotal` |

- 静态资源解析：优先使用商品的 `image_url`；若绑定了 Directus 文件 `image`，自动拼接 `${DIRECTUS_PUBLIC_URL}/assets/<file_id>`。
- 参考表结构位于 `directus/schema.sql`，REST API 自动化初始化脚本位于 `directus/bootstrap.sh`。

## 路由与 JSON API

### Web 页面
- `GET /`：首页（精选推荐、分类入口、最新上架、数据源状态）
- `GET /products`：商品列表（支持 `?q=关键词&category=slug&sort=price_asc|price_desc|newest&page=1`）
- `GET /categories/:slug`：按分类浏览商品
- `GET /products/:slug`：商品详情与同分类推荐
- `GET /cart`、`POST /cart/add|update|remove|clear`：购物车管理
- `GET/POST /checkout`：填写收货信息、服务端核验库存与价格并下单
- `GET /orders`、`GET /orders/:order_no`：订单列表与订单确认页

### 管理后台页面 (`/admin`)
- `GET/POST /admin/login`、`POST /admin/logout`：管理员登录与安全退出（Session 保护中间件拦截所有未登录的 `/admin` 与 `/admin/*` 请求）
- `GET /admin`：运营仪表盘（有效总销售额 GMV、商品总数与在售/下架分布、低库存预警及一键补货、订单状态分布与最近订单）
- `GET /admin/products`：商品管理列表（支持关键词、分类、状态、低库存预警筛选与排序分页）
- `GET /admin/products/new`、`POST /admin/products`、`GET /admin/products/:id/edit`、`POST /admin/products/:id`：新增与编辑商品
- `POST /admin/products/:id/status|stock|featured|delete`：快速上下架、库存调整、精选推荐开关与删除商品
- `GET /admin/categories`、`GET/POST /admin/categories/new`、`GET/POST /admin/categories/:id/edit`、`POST /admin/categories/:id/sort|delete`：分类增删改与排序管理
- `GET /admin/orders`、`GET /admin/orders/:order_no`、`POST /admin/orders/:order_no/status`：订单按状态筛选、明细查看与状态流转（`pending` / `confirmed` / `paid` / `shipped` / `completed` / `cancelled`）

### JSON API (`/api/v1`)
- `GET /api/v1/health`：服务与 Directus 连通性检查
- `GET /api/v1/categories`：分类列表
- `GET /api/v1/products`、`GET /api/v1/products/:slug`：商品查询与详情
- `GET /api/v1/cart`、`POST /api/v1/cart/items`、`PUT/DELETE /api/v1/cart/items/:product_id`：购物车 API
- `POST /api/v1/orders`、`GET /api/v1/orders/:order_no`：创建与查询订单

## 构建、测试与生产部署

### 编译与测试

```bash
go build ./...
go vet ./...
go test -v -race ./...
```

### 独立二进制部署

```bash
make build
# 部署时需确保二进制与 conf/、views/、static/ 位于同一工作目录
BEEGO_RUNMODE=prod \
BEEGO_HTTP_PORT=8080 \
SHOP_DATA_SOURCE=directus \
DIRECTUS_URL=https://cms.example.com \
DIRECTUS_PUBLIC_URL=https://cms.example.com \
DIRECTUS_TOKEN=your-production-token \
./bin/beego-shop
```

### 独立 Docker 镜像构建与运行

```bash
docker build -t beego-shop:latest .
docker run -d --name beego-shop \
  -p 8080:8080 \
  -e BEEGO_RUNMODE=prod \
  -e SHOP_DATA_SOURCE=directus \
  -e DIRECTUS_URL=https://cms.example.com \
  -e DIRECTUS_PUBLIC_URL=https://cms.example.com \
  -e DIRECTUS_TOKEN=your-production-token \
  beego-shop:latest
```

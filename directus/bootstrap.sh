#!/usr/bin/env bash
set -euo pipefail

# Bootstrap Directus collections (categories, products, orders, order_items)
# and seed sample e-commerce data via the Directus REST API.

DIRECTUS_URL="${DIRECTUS_URL:-http://127.0.0.1:8055}"
DIRECTUS_URL="${DIRECTUS_URL%/}"
DIRECTUS_EMAIL="${DIRECTUS_EMAIL:-admin@example.com}"
DIRECTUS_PASSWORD="${DIRECTUS_PASSWORD:-admin-password}"
TOKEN="${DIRECTUS_TOKEN:-}"

if [ -z "$TOKEN" ]; then
  echo "Authenticating with Directus at ${DIRECTUS_URL}..."
  LOGIN_RESP="$(curl -sfS -X POST "${DIRECTUS_URL}/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\":\"${DIRECTUS_EMAIL}\",\"password\":\"${DIRECTUS_PASSWORD}\"}")"
  TOKEN="$(printf '%s' "$LOGIN_RESP" | python3 -c 'import json,sys; print(json.load(sys.stdin)["data"]["access_token"])')"
fi

api_post() {
  local path="$1"
  local payload="$2"
  curl -sS -o /dev/null -w "%{http_code}" -X POST "${DIRECTUS_URL}${path}" \
    -H "Authorization: Bearer ${TOKEN}" \
    -H "Content-Type: application/json" \
    -d "${payload}"
}

echo "Creating collections in Directus..."

# 1. categories
api_post "/collections" '{
  "collection": "categories",
  "schema": {},
  "meta": {"icon": "category", "note": "Product categories"},
  "fields": [
    {"field": "id", "type": "integer", "schema": {"is_primary_key": true, "has_auto_increment": true}},
    {"field": "name", "type": "string", "schema": {"is_nullable": false}},
    {"field": "slug", "type": "string", "schema": {"is_nullable": false, "is_unique": true}},
    {"field": "description", "type": "text"},
    {"field": "sort", "type": "integer", "schema": {"default_value": 0}},
    {"field": "status", "type": "string", "schema": {"default_value": "published"}},
    {"field": "date_created", "type": "timestamp", "meta": {"special": ["date-created"]}}
  ]
}' >/dev/null || true

# 2. products
api_post "/collections" '{
  "collection": "products",
  "schema": {},
  "meta": {"icon": "inventory_2", "note": "Storefront products"},
  "fields": [
    {"field": "id", "type": "integer", "schema": {"is_primary_key": true, "has_auto_increment": true}},
    {"field": "name", "type": "string", "schema": {"is_nullable": false}},
    {"field": "slug", "type": "string", "schema": {"is_nullable": false, "is_unique": true}},
    {"field": "sku", "type": "string", "schema": {"is_unique": true}},
    {"field": "category", "type": "integer"},
    {"field": "price", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2, "default_value": 0}},
    {"field": "compare_price", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}},
    {"field": "stock", "type": "integer", "schema": {"default_value": 0}},
    {"field": "summary", "type": "string"},
    {"field": "description", "type": "text"},
    {"field": "material", "type": "string"},
    {"field": "origin", "type": "string"},
    {"field": "image", "type": "uuid"},
    {"field": "image_url", "type": "string"},
    {"field": "featured", "type": "boolean", "schema": {"default_value": false}},
    {"field": "status", "type": "string", "schema": {"default_value": "published"}},
    {"field": "accent_tone", "type": "string", "schema": {"default_value": "stone"}},
    {"field": "date_created", "type": "timestamp", "meta": {"special": ["date-created"]}}
  ]
}' >/dev/null || true

# 3. orders
api_post "/collections" '{
  "collection": "orders",
  "schema": {},
  "meta": {"icon": "receipt_long", "note": "Customer orders"},
  "fields": [
    {"field": "id", "type": "integer", "schema": {"is_primary_key": true, "has_auto_increment": true}},
    {"field": "order_no", "type": "string", "schema": {"is_nullable": false, "is_unique": true}},
    {"field": "customer_name", "type": "string", "schema": {"is_nullable": false}},
    {"field": "customer_email", "type": "string"},
    {"field": "customer_phone", "type": "string", "schema": {"is_nullable": false}},
    {"field": "shipping_address", "type": "text", "schema": {"is_nullable": false}},
    {"field": "payment_method", "type": "string", "schema": {"default_value": "online"}},
    {"field": "note", "type": "string"},
    {"field": "status", "type": "string", "schema": {"default_value": "confirmed"}},
    {"field": "subtotal", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}},
    {"field": "shipping_fee", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}},
    {"field": "total_amount", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}},
    {"field": "date_created", "type": "timestamp", "meta": {"special": ["date-created"]}}
  ]
}' >/dev/null || true

# 4. order_items
api_post "/collections" '{
  "collection": "order_items",
  "schema": {},
  "meta": {"icon": "list_alt", "note": "Order line items"},
  "fields": [
    {"field": "id", "type": "integer", "schema": {"is_primary_key": true, "has_auto_increment": true}},
    {"field": "order", "type": "integer", "schema": {"is_nullable": false}},
    {"field": "product", "type": "integer"},
    {"field": "product_slug", "type": "string"},
    {"field": "product_name", "type": "string", "schema": {"is_nullable": false}},
    {"field": "unit_price", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}},
    {"field": "quantity", "type": "integer", "schema": {"default_value": 1}},
    {"field": "subtotal", "type": "decimal", "schema": {"numeric_precision": 10, "numeric_scale": 2}}
  ]
}' >/dev/null || true

# Relationships
api_post "/relations" '{"collection":"products","field":"category","related_collection":"categories"}' >/dev/null || true
api_post "/relations" '{"collection":"order_items","field":"order","related_collection":"orders"}' >/dev/null || true
api_post "/relations" '{"collection":"order_items","field":"product","related_collection":"products"}' >/dev/null || true

echo "Seeding categories..."
api_post "/items/categories" '[
  {"name":"茶器","slug":"tea-ware","description":"龙泉青瓷、景德镇白瓷与宜兴朱泥，日常泡茶的顺手器具。","sort":1,"status":"published"},
  {"name":"织物","slug":"textiles","description":"天然苎麻、亚麻与草木染织物，质感克制，愈洗愈软。","sort":2,"status":"published"},
  {"name":"香氛","slug":"incense","description":"天然线香、柏木香插与植物蜡烛，让室内安静下来。","sort":3,"status":"published"},
  {"name":"文具","slug":"stationery","description":"手工纸本、黄铜书签与案头器物，陪你伏案写作。","sort":4,"status":"published"}
]' >/dev/null || true

CAT_MAP="$(curl -sfS "${DIRECTUS_URL}/items/categories?fields=id,slug" -H "Authorization: Bearer ${TOKEN}")"
TEA_ID="$(printf '%s' "$CAT_MAP" | python3 -c 'import json,sys; d={c["slug"]:c["id"] for c in json.load(sys.stdin)["data"]}; print(d.get("tea-ware",1))')"
TEX_ID="$(printf '%s' "$CAT_MAP" | python3 -c 'import json,sys; d={c["slug"]:c["id"] for c in json.load(sys.stdin)["data"]}; print(d.get("textiles",2))')"
INC_ID="$(printf '%s' "$CAT_MAP" | python3 -c 'import json,sys; d={c["slug"]:c["id"] for c in json.load(sys.stdin)["data"]}; print(d.get("incense",3))')"
STA_ID="$(printf '%s' "$CAT_MAP" | python3 -c 'import json,sys; d={c["slug"]:c["id"] for c in json.load(sys.stdin)["data"]}; print(d.get("stationery",4))')"

echo "Seeding products..."
api_post "/items/products" "[
  {\"name\":\"青瓷盖碗\",\"slug\":\"celadon-gaiwan\",\"sku\":\"NX-TW-001\",\"category\":${TEA_ID},\"price\":268.00,\"compare_price\":318.00,\"stock\":12,\"summary\":\"龙泉影青薄胎盖碗，容量约 150ml，单手揭盖不烫手。\",\"description\":\"胎体轻薄透光，釉色温润如雨后湖面。盖沿留有一圈极窄无釉面，出汤稳且不滑手。\",\"material\":\"龙泉青瓷\",\"origin\":\"浙江龙泉\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"celadon\"},
  {\"name\":\"白瓷品茗杯（四只装）\",\"slug\":\"white-tea-cups\",\"sku\":\"NX-TW-002\",\"category\":${TEA_ID},\"price\":186.00,\"stock\":18,\"summary\":\"一组四只微收口品茗杯，聚香耐看，适合日常待客。\",\"description\":\"景德镇高白泥手工拉坯，杯口薄而圆润，微收的弧度能托住茶汤香气。\",\"material\":\"高白瓷\",\"origin\":\"江西景德镇\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"porcelain\"},
  {\"name\":\"朱泥一手小壶\",\"slug\":\"yixing-zhuni-pot\",\"sku\":\"NX-TW-003\",\"category\":${TEA_ID},\"price\":420.00,\"compare_price\":480.00,\"stock\":4,\"summary\":\"90ml 一手壶，直嘴断水利落，专注乌龙与岩茶。\",\"description\":\"原矿朱泥手工拍打成型，壶身线条克制无多余雕饰。\",\"material\":\"原矿朱泥\",\"origin\":\"江苏宜兴\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"clay\"},
  {\"name\":\"原色苎麻托特袋\",\"slug\":\"hemp-tote-bag\",\"sku\":\"NX-TX-001\",\"category\":${TEX_ID},\"price\":158.00,\"stock\":15,\"summary\":\"厚磅原色苎麻，袋身挺括能站立，轻松装下电脑与书本。\",\"description\":\"未经漂染的天然苎麻平纹布，纹理清晰有筋骨。肩带内加棉衬，背重物不勒肩。\",\"material\":\"100% 苎麻\",\"origin\":\"四川隆昌\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"linen\"},
  {\"name\":\"柿漆草木染围巾\",\"slug\":\"persimmon-dyed-scarf\",\"sku\":\"NX-TX-002\",\"category\":${TEX_ID},\"price\":236.00,\"compare_price\":279.00,\"stock\":7,\"summary\":\"柿漆与栀子叠染羊毛真丝围巾，色泽随日照渐暖。\",\"description\":\"精选细支羊毛与桑蚕丝混纺，轻盈保暖，传统草木手工浸染。\",\"material\":\"羊毛 70%、桑蚕丝 30%\",\"origin\":\"云南大理\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"amber\"},
  {\"name\":\"老山檀天然线香\",\"slug\":\"sandalwood-incense\",\"sku\":\"NX-IN-001\",\"category\":${INC_ID},\"price\":98.00,\"stock\":25,\"summary\":\"无化学粘合剂与香精，每管约 45 支，燃时 30 分钟。\",\"description\":\"选用陈化老山檀木粉配以天然楠木皮粘粉冷压成型，尾韵清凉沉静。\",\"material\":\"老山檀木、楠木皮\",\"origin\":\"福建永春\",\"featured\":true,\"status\":\"published\",\"accent_tone\":\"amber\"},
  {\"name\":\"竹浆线装空白笔记本\",\"slug\":\"bamboo-stitched-notebook\",\"sku\":\"NX-ST-001\",\"category\":${STA_ID},\"price\":68.00,\"stock\":30,\"summary\":\"A5 裸脊锁线可 180° 平摊，钢笔书写不洇墨。\",\"description\":\"内页采用 100g 自然米白竹浆纸，共 160 页，适合速写与读书摘录。\",\"material\":\"竹浆纸、棉纸封面\",\"origin\":\"安徽泾县\",\"featured\":false,\"status\":\"published\",\"accent_tone\":\"ink\"},
  {\"name\":\"实心黄铜折页书签\",\"slug\":\"solid-brass-bookmark\",\"sku\":\"NX-ST-002\",\"category\":${STA_ID},\"price\":54.00,\"stock\":22,\"summary\":\"1mm 精切拉丝黄铜，随指尖摩挲自然氧化出包浆。\",\"description\":\"极简几何折角夹页设计，不伤书脊与纸边。\",\"material\":\"H62 实心黄铜\",\"origin\":\"江苏苏州\",\"featured\":false,\"status\":\"published\",\"accent_tone\":\"ink\"}
]" >/dev/null || true

echo "Directus bootstrap complete!"

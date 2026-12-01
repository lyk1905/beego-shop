package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"beego-shop/internal/models"
)

// DemoStore provides an in-memory catalog and order store for local previews and tests
// when a live Directus server is not configured.
type DemoStore struct {
	mu         sync.RWMutex
	categories []models.Category
	products   []models.Product
	orders     []models.Order
	nextOrdID  int
}

// NewDemoStore creates a DemoStore seeded with curated sample goods.
func NewDemoStore() *DemoStore {
	baseTime := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)

	categories := []models.Category{
		{ID: "1", Name: "茶器", Slug: "tea-ware", Description: "龙泉青瓷、景德镇白瓷与宜兴朱泥，日常泡茶的顺手器具。", Sort: 1, Status: "published"},
		{ID: "2", Name: "织物", Slug: "textiles", Description: "天然苎麻、亚麻与草木染织物，质感克制，愈洗愈软。", Sort: 2, Status: "published"},
		{ID: "3", Name: "香氛", Slug: "incense", Description: "天然线香、柏木香插与植物蜡烛，让室内安静下来。", Sort: 3, Status: "published"},
		{ID: "4", Name: "文具", Slug: "stationery", Description: "手工纸本、黄铜书签与案头器物，陪你伏案写作。", Sort: 4, Status: "published"},
	}

	products := []models.Product{
		{
			ID: "101", Name: "青瓷盖碗", Slug: "celadon-gaiwan", SKU: "NX-TW-001",
			CategoryID: "1", CategoryName: "茶器", CategorySlug: "tea-ware",
			Price: 268.00, ComparePrice: 318.00, Stock: 12,
			Summary:     "龙泉影青薄胎盖碗，容量约 150ml，单手揭盖不烫手。",
			Description: "胎体轻薄透光，釉色温润如雨后湖面。盖沿留有一圈极窄无釉面，出汤稳且不滑手。适合岩茶、单丛及陈年熟普，三人围坐刚好。",
			Material:    "龙泉青瓷", Origin: "浙江龙泉", Featured: true, Status: "published", AccentTone: "celadon",
			CreatedAt: baseTime.Add(12 * time.Hour),
		},
		{
			ID: "102", Name: "白瓷品茗杯（四只装）", Slug: "white-tea-cups", SKU: "NX-TW-002",
			CategoryID: "1", CategoryName: "茶器", CategorySlug: "tea-ware",
			Price: 186.00, Stock: 18,
			Summary:     "一组四只微收口品茗杯，聚香耐看，适合日常待客。",
			Description: "景德镇高白泥手工拉坯，杯口薄而圆润，微收的弧度能托住茶汤香气。四只釉色统一，既可搭配青瓷盖碗，也能单独使用。",
			Material:    "高白瓷", Origin: "江西景德镇", Featured: true, Status: "published", AccentTone: "porcelain",
			CreatedAt: baseTime.Add(11 * time.Hour),
		},
		{
			ID: "103", Name: "朱泥一手小壶", Slug: "yixing-zhuni-pot", SKU: "NX-TW-003",
			CategoryID: "1", CategoryName: "茶器", CategorySlug: "tea-ware",
			Price: 420.00, ComparePrice: 480.00, Stock: 4,
			Summary:     "90ml 一手壶，直嘴断水利落，专注乌龙与岩茶。",
			Description: "原矿朱泥手工拍打成型，壶身线条克制无多余雕饰。短直壶嘴出水流利、收水干净，独饮或二人对坐都很趁手。",
			Material:    "原矿朱泥", Origin: "江苏宜兴", Featured: true, Status: "published", AccentTone: "clay",
			CreatedAt: baseTime.Add(10 * time.Hour),
		},
		{
			ID: "104", Name: "粗陶分茶公道杯", Slug: "stoneware-pitcher", SKU: "NX-TW-004",
			CategoryID: "1", CategoryName: "茶器", CategorySlug: "tea-ware",
			Price: 148.00, Stock: 9,
			Summary:     "柴烧灰釉公道杯，220ml 容量，握感沉稳。",
			Description: "保留粗陶颗粒触感，内壁施透明釉方便清洗且不吸味。鹰嘴流口设计，倒茶不挂水滴。",
			Material:    "柴烧粗陶", Origin: "福建德化", Featured: false, Status: "published", AccentTone: "stone",
			CreatedAt: baseTime.Add(9 * time.Hour),
		},
		{
			ID: "201", Name: "原色苎麻托特袋", Slug: "hemp-tote-bag", SKU: "NX-TX-001",
			CategoryID: "2", CategoryName: "织物", CategorySlug: "textiles",
			Price: 158.00, Stock: 15,
			Summary:     "厚磅原色苎麻，袋身挺括能站立，轻松装下电脑与书本。",
			Description: "未经漂染的天然苎麻平纹布，纹理清晰有筋骨。肩带内加棉衬，背重物不勒肩。尺寸约 38 × 32 × 11 厘米，附内置拉链口袋。",
			Material:    "100% 苎麻", Origin: "四川隆昌", Featured: true, Status: "published", AccentTone: "linen",
			CreatedAt: baseTime.Add(8 * time.Hour),
		},
		{
			ID: "202", Name: "柿漆草木染围巾", Slug: "persimmon-dyed-scarf", SKU: "NX-TX-002",
			CategoryID: "2", CategoryName: "织物", CategorySlug: "textiles",
			Price: 236.00, ComparePrice: 279.00, Stock: 7,
			Summary:     "柿漆与栀子叠染羊毛真丝围巾，色泽随日照渐暖。",
			Description: "精选细支羊毛与桑蚕丝混纺，轻盈保暖。采用传统草木手工浸染，每一条的色晕过渡都独一无二。",
			Material:    "羊毛 70%、桑蚕丝 30%", Origin: "云南大理", Featured: true, Status: "published", AccentTone: "amber",
			CreatedAt: baseTime.Add(7 * time.Hour),
		},
		{
			ID: "203", Name: "水洗亚麻长桌旗", Slug: "washed-linen-runner", SKU: "NX-TX-003",
			CategoryID: "2", CategoryName: "织物", CategorySlug: "textiles",
			Price: 128.00, Stock: 10,
			Summary:     "180cm 手工卷边亚麻桌旗，自然褶皱无需熨烫。",
			Description: "适合四至六人木质餐桌或茶席。经过酵素水洗软化处理，垂坠感自然，日常机洗即可。",
			Material:    "水洗亚麻", Origin: "浙江桐乡", Featured: false, Status: "published", AccentTone: "linen",
			CreatedAt: baseTime.Add(6 * time.Hour),
		},
		{
			ID: "301", Name: "老山檀天然线香", Slug: "sandalwood-incense", SKU: "NX-IN-001",
			CategoryID: "3", CategoryName: "香氛", CategorySlug: "incense",
			Price: 98.00, Stock: 25,
			Summary:     "无化学粘合剂与香精，每管约 45 支，燃时 30 分钟。",
			Description: "选用陈化老山檀木粉配以天然楠木皮粘粉冷压成型。初燃微甜，尾韵清凉沉静，适合阅读、泡茶或午后小憩。",
			Material:    "老山檀木、楠木皮", Origin: "福建永春", Featured: true, Status: "published", AccentTone: "amber",
			CreatedAt: baseTime.Add(5 * time.Hour),
		},
		{
			ID: "302", Name: "黑胡桃黄铜线香插", Slug: "walnut-incense-holder", SKU: "NX-IN-002",
			CategoryID: "3", CategoryName: "香氛", CategorySlug: "incense",
			Price: 118.00, Stock: 14,
			Summary:     "整块北美黑胡桃木挖槽，内置可拆洗黄铜插孔。",
			Description: "22 厘米加长接灰槽，香灰稳稳落入木槽不易飞散。表面涂覆天然木蜡油，保留温润木纹。",
			Material:    "黑胡桃木、实心黄铜", Origin: "广东中山", Featured: false, Status: "published", AccentTone: "clay",
			CreatedAt: baseTime.Add(4 * time.Hour),
		},
		{
			ID: "303", Name: "雨后雪松大豆香薰蜡烛", Slug: "cedar-soy-candle", SKU: "NX-IN-003",
			CategoryID: "3", CategoryName: "香氛", CategorySlug: "incense",
			Price: 168.00, Stock: 0,
			Summary:     "180g 手工浇注植物蜡，雪松、苔藓与柑橘冷木调。",
			Description: "采用天然大豆蜡与无铅棉芯，燃烧无黑烟，可持续扩香约 40 小时。磨砂玻璃杯燃尽后可作笔筒或水杯。",
			Material:    "天然大豆蜡、植物精油", Origin: "浙江杭州", Featured: false, Status: "published", AccentTone: "celadon",
			CreatedAt: baseTime.Add(3 * time.Hour),
		},
		{
			ID: "401", Name: "竹浆线装空白笔记本", Slug: "bamboo-stitched-notebook", SKU: "NX-ST-001",
			CategoryID: "4", CategoryName: "文具", CategorySlug: "stationery",
			Price: 68.00, Stock: 30,
			Summary:     "A5 裸脊锁线可 180° 平摊，钢笔书写不洇墨。",
			Description: "内页采用 100g 自然米白竹浆纸，共 160 页。封面为特种棉纸压纹，适合速写、手账与读书摘录。",
			Material:    "竹浆纸、棉纸封面", Origin: "安徽泾县", Featured: false, Status: "published", AccentTone: "ink",
			CreatedAt: baseTime.Add(2 * time.Hour),
		},
		{
			ID: "402", Name: "实心黄铜折页书签", Slug: "solid-brass-bookmark", SKU: "NX-ST-002",
			CategoryID: "4", CategoryName: "文具", CategorySlug: "stationery",
			Price: 54.00, Stock: 22,
			Summary:     "1mm 精切拉丝黄铜，随指尖摩挲自然氧化出包浆。",
			Description: "极简几何折角夹页设计，不伤书脊与纸边。随时间与空气接触逐渐沉淀出温润复古色调。",
			Material:    "H62 实心黄铜", Origin: "江苏苏州", Featured: false, Status: "published", AccentTone: "ink",
			CreatedAt: baseTime.Add(1 * time.Hour),
		},
	}

	return &DemoStore{
		categories: categories,
		products:   products,
		orders:     make([]models.Order, 0),
		nextOrdID:  1001,
	}
}

func (s *DemoStore) DataSource() string {
	return "demo"
}

func (s *DemoStore) Health(_ context.Context) models.HealthStatus {
	return models.HealthStatus{
		Status:        "ok",
		DataSource:    "demo",
		DirectusAlive: false,
		Message:       "当前运行在内置演示模式；配置 DIRECTUS_URL 后自动切换至 Directus REST API",
	}
}

func (s *DemoStore) ListCategories(_ context.Context) ([]models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Category, len(s.categories))
	copy(out, s.categories)
	return out, nil
}

func (s *DemoStore) GetCategoryBySlug(_ context.Context, slug string) (*models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.categories {
		if c.Slug == slug {
			cp := c
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) ListProducts(_ context.Context, filter models.ProductFilter) (*models.ProductListResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(filter.Search))
	matched := make([]models.Product, 0, len(s.products))
	for _, p := range s.products {
		if filter.CategorySlug != "" && p.CategorySlug != filter.CategorySlug {
			continue
		}
		if filter.FeaturedOnly && !p.Featured {
			continue
		}
		if q != "" {
			haystack := strings.ToLower(p.Name + " " + p.Summary + " " + p.Description + " " + p.CategoryName + " " + p.Material + " " + p.Origin)
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		matched = append(matched, p)
	}

	switch filter.Sort {
	case "price_asc":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].Price < matched[j].Price })
	case "price_desc":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].Price > matched[j].Price })
	case "newest":
		sort.SliceStable(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	default:
		sort.SliceStable(matched, func(i, j int) bool {
			if matched[i].Featured != matched[j].Featured {
				return matched[i].Featured
			}
			return matched[i].CreatedAt.After(matched[j].CreatedAt)
		})
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 12
	}

	total := len(matched)
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	start := (page - 1) * limit
	if start >= total {
		return &models.ProductListResult{
			Items:      []models.Product{},
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		}, nil
	}
	end := start + limit
	if end > total {
		end = total
	}

	pageItems := make([]models.Product, end-start)
	copy(pageItems, matched[start:end])

	return &models.ProductListResult{
		Items:      pageItems,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *DemoStore) GetProduct(_ context.Context, slugOrID string) (*models.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := strings.TrimSpace(slugOrID)
	for _, p := range s.products {
		if p.Slug == key || p.ID == key {
			cp := p
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) CreateOrder(_ context.Context, input models.CreateOrderInput) (*models.Order, error) {
	if err := ValidateOrderInput(input); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	type lineRef struct {
		idx      int
		quantity int
		subtotal float64
	}
	refs := make([]lineRef, 0, len(input.Items))
	var subtotal float64

	for _, item := range input.Items {
		foundIdx := -1
		for i := range s.products {
			if s.products[i].ID == item.ProductID || s.products[i].Slug == item.ProductID {
				foundIdx = i
				break
			}
		}
		if foundIdx == -1 {
			return nil, fmt.Errorf("product %q: %w", item.ProductID, ErrNotFound)
		}
		prod := s.products[foundIdx]
		if prod.Stock < item.Quantity {
			return nil, fmt.Errorf("%w: %s 当前仅剩 %d 件", ErrInsufficientStock, prod.Name, prod.Stock)
		}
		lineSub := RoundCurrency(prod.Price * float64(item.Quantity))
		subtotal += lineSub
		refs = append(refs, lineRef{idx: foundIdx, quantity: item.Quantity, subtotal: lineSub})
	}

	now := time.Now().UTC()
	orderID := strconv.Itoa(s.nextOrdID)
	s.nextOrdID++
	orderNo := GenerateOrderNo(now)

	orderItems := make([]models.OrderItem, 0, len(refs))
	for i, ref := range refs {
		s.products[ref.idx].Stock -= ref.quantity
		prod := s.products[ref.idx]
		orderItems = append(orderItems, models.OrderItem{
			ID:          fmt.Sprintf("%s-%d", orderID, i+1),
			OrderID:     orderID,
			ProductID:   prod.ID,
			ProductSlug: prod.Slug,
			ProductName: prod.Name,
			UnitPrice:   prod.Price,
			Quantity:    ref.quantity,
			Subtotal:    ref.subtotal,
		})
	}

	subtotal = RoundCurrency(subtotal)
	shipping := CalculateShipping(subtotal)
	order := models.Order{
		ID:              orderID,
		OrderNo:         orderNo,
		CustomerName:    strings.TrimSpace(input.CustomerName),
		CustomerEmail:   strings.TrimSpace(input.CustomerEmail),
		CustomerPhone:   strings.TrimSpace(input.CustomerPhone),
		ShippingAddress: strings.TrimSpace(input.ShippingAddress),
		PaymentMethod:   NormalizePaymentMethod(input.PaymentMethod),
		Note:            strings.TrimSpace(input.Note),
		Status:          "confirmed",
		Subtotal:        subtotal,
		ShippingFee:     shipping,
		TotalAmount:     RoundCurrency(subtotal + shipping),
		Items:           orderItems,
		CreatedAt:       now,
	}

	s.orders = append([]models.Order{order}, s.orders...)
	cp := order
	return &cp, nil
}

func (s *DemoStore) GetOrderByNumber(_ context.Context, orderNo string) (*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := strings.TrimSpace(orderNo)
	for _, o := range s.orders {
		if strings.EqualFold(o.OrderNo, key) {
			cp := o
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) ListOrders(_ context.Context, limit int) ([]models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.orders) {
		limit = len(s.orders)
	}
	out := make([]models.Order, limit)
	copy(out, s.orders[:limit])
	return out, nil
}

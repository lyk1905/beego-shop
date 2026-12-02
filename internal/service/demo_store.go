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
	nextCatID  int
	nextProdID int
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
		{
			ID: "403", Name: "老竹手工茶则（新品筹备）", Slug: "aged-bamboo-tea-scoop", SKU: "NX-TW-005",
			CategoryID: "1", CategoryName: "茶器", CategorySlug: "tea-ware",
			Price: 88.00, Stock: 3,
			Summary:     "五年陈化湘妃竹手工削制，新品筹备中。",
			Description: "保留竹节自然纹理与包浆，出茶量贴合 150ml 盖碗，待质检完成后上架。",
			Material:    "天然陈竹", Origin: "浙江安吉", Featured: false, Status: "draft", AccentTone: "linen",
			CreatedAt: baseTime,
		},
	}

	orders := []models.Order{
		{
			ID: "1003", OrderNo: "NX-20261201-F7A8B9",
			CustomerName: "陆知行", CustomerEmail: "lu@example.com", CustomerPhone: "13800138103",
			ShippingAddress: "上海市徐汇区安福路 168 号",
			PaymentMethod:   "wechat", Note: "周末送达为佳",
			Status: "pending", Subtotal: 366.00, ShippingFee: 0, TotalAmount: 366.00,
			Items: []models.OrderItem{
				{ID: "1003-1", OrderID: "1003", ProductID: "101", ProductSlug: "celadon-gaiwan", ProductName: "青瓷盖碗", UnitPrice: 268.00, Quantity: 1, Subtotal: 268.00},
				{ID: "1003-2", OrderID: "1003", ProductID: "301", ProductSlug: "sandalwood-incense", ProductName: "老山檀天然线香", UnitPrice: 98.00, Quantity: 1, Subtotal: 98.00},
			},
			CreatedAt: baseTime.Add(15 * 24 * time.Hour),
		},
		{
			ID: "1002", OrderNo: "NX-20261129-D4E5F6",
			CustomerName: "许清欢", CustomerEmail: "xu@example.com", CustomerPhone: "13900139102",
			ShippingAddress: "杭州市西湖区龙井路 52 号",
			PaymentMethod:   "alipay", Note: "",
			Status: "shipped", Subtotal: 420.00, ShippingFee: 0, TotalAmount: 420.00,
			Items: []models.OrderItem{
				{ID: "1002-1", OrderID: "1002", ProductID: "103", ProductSlug: "yixing-zhuni-pot", ProductName: "朱泥一手小壶", UnitPrice: 420.00, Quantity: 1, Subtotal: 420.00},
			},
			CreatedAt: baseTime.Add(14 * 24 * time.Hour),
		},
		{
			ID: "1001", OrderNo: "NX-20261126-A1B2C3",
			CustomerName: "顾云深", CustomerEmail: "gu@example.com", CustomerPhone: "13700137101",
			ShippingAddress: "苏州市姑苏区平江路 24 号",
			PaymentMethod:   "online", Note: "礼盒包装",
			Status: "completed", Subtotal: 122.00, ShippingFee: 12.00, TotalAmount: 134.00,
			Items: []models.OrderItem{
				{ID: "1001-1", OrderID: "1001", ProductID: "401", ProductSlug: "bamboo-stitched-notebook", ProductName: "竹浆线装空白笔记本", UnitPrice: 68.00, Quantity: 1, Subtotal: 68.00},
				{ID: "1001-2", OrderID: "1001", ProductID: "402", ProductSlug: "solid-brass-bookmark", ProductName: "实心黄铜折页书签", UnitPrice: 54.00, Quantity: 1, Subtotal: 54.00},
			},
			CreatedAt: baseTime.Add(11 * 24 * time.Hour),
		},
	}

	return &DemoStore{
		categories: categories,
		products:   products,
		orders:     orders,
		nextCatID:  5,
		nextProdID: 501,
		nextOrdID:  1004,
	}
}

// NewMemoryStore creates an in-memory Store for automated tests and explicit local development.
func NewMemoryStore() *DemoStore {
	return NewDemoStore()
}

func (s *DemoStore) DataSource() string {
	return "memory"
}

func (s *DemoStore) Health(_ context.Context) models.HealthStatus {
	return models.HealthStatus{
		Status:        "ok",
		DataSource:    "memory",
		DirectusAlive: false,
	}
}

func (s *DemoStore) ListCategories(_ context.Context) ([]models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Category, 0, len(s.categories))
	for _, c := range s.categories {
		if c.Status == "published" {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sort != out[j].Sort {
			return out[i].Sort < out[j].Sort
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (s *DemoStore) ListAllCategories(_ context.Context) ([]models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	counts := make(map[string]int, len(s.categories))
	for _, p := range s.products {
		counts[p.CategoryID]++
	}

	out := make([]models.Category, len(s.categories))
	for i, c := range s.categories {
		c.ProductCount = counts[c.ID]
		out[i] = c
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sort != out[j].Sort {
			return out[i].Sort < out[j].Sort
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (s *DemoStore) GetCategoryBySlug(_ context.Context, slug string) (*models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.categories {
		if c.Slug == slug && c.Status == "published" {
			cp := c
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) GetCategoryByID(_ context.Context, id string) (*models.Category, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := strings.TrimSpace(id)
	for _, c := range s.categories {
		if c.ID == key {
			cp := c
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) CreateCategory(_ context.Context, input models.CategoryInput) (*models.Category, error) {
	clean, err := ValidateCategoryInput(input)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.categories {
		if strings.EqualFold(existing.Slug, clean.Slug) {
			return nil, fmt.Errorf("%w: 分类标识（Slug）「%s」已存在", ErrConflict, clean.Slug)
		}
	}

	cat := models.Category{
		ID:          strconv.Itoa(s.nextCatID),
		Name:        clean.Name,
		Slug:        clean.Slug,
		Description: clean.Description,
		Sort:        clean.Sort,
		Status:      clean.Status,
	}
	s.nextCatID++
	s.categories = append(s.categories, cat)
	cp := cat
	return &cp, nil
}

func (s *DemoStore) UpdateCategory(_ context.Context, id string, input models.CategoryInput) (*models.Category, error) {
	clean, err := ValidateCategoryInput(input)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := strings.TrimSpace(id)
	idx := -1
	for i, c := range s.categories {
		if c.ID == key {
			idx = i
		} else if strings.EqualFold(c.Slug, clean.Slug) {
			return nil, fmt.Errorf("%w: 分类标识（Slug）「%s」已被其他分类占用", ErrConflict, clean.Slug)
		}
	}
	if idx == -1 {
		return nil, ErrNotFound
	}

	s.categories[idx].Name = clean.Name
	s.categories[idx].Slug = clean.Slug
	s.categories[idx].Description = clean.Description
	s.categories[idx].Sort = clean.Sort
	s.categories[idx].Status = clean.Status

	// Keep denormalized category fields on demo products in sync.
	for i := range s.products {
		if s.products[i].CategoryID == key {
			s.products[i].CategoryName = clean.Name
			s.products[i].CategorySlug = clean.Slug
		}
	}

	cp := s.categories[idx]
	return &cp, nil
}

func (s *DemoStore) UpdateCategorySort(_ context.Context, id string, sortOrder int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := strings.TrimSpace(id)
	for i := range s.categories {
		if s.categories[i].ID == key {
			s.categories[i].Sort = sortOrder
			return nil
		}
	}
	return ErrNotFound
}

func (s *DemoStore) DeleteCategory(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := strings.TrimSpace(id)
	idx := -1
	for i, c := range s.categories {
		if c.ID == key {
			idx = i
			break
		}
	}
	if idx == -1 {
		return ErrNotFound
	}

	inUse := 0
	for _, p := range s.products {
		if p.CategoryID == key {
			inUse++
		}
	}
	if inUse > 0 {
		return fmt.Errorf("%w: 该分类下仍有 %d 件商品，请先调整商品分类或删除相关商品", ErrCategoryInUse, inUse)
	}

	s.categories = append(s.categories[:idx], s.categories[idx+1:]...)
	return nil
}

func (s *DemoStore) ListProducts(_ context.Context, filter models.ProductFilter) (*models.ProductListResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(filter.Search))
	threshold := filter.LowStockThreshold
	if threshold <= 0 {
		threshold = LowStockThreshold
	}

	matched := make([]models.Product, 0, len(s.products))
	for _, p := range s.products {
		if !filter.IncludeAllStatuses {
			if p.Status != "published" {
				continue
			}
		} else if filter.Status != "" && p.Status != filter.Status {
			continue
		}
		if filter.CategorySlug != "" && p.CategorySlug != filter.CategorySlug {
			continue
		}
		if filter.FeaturedOnly && !p.Featured {
			continue
		}
		if filter.LowStockOnly && p.Stock > threshold {
			continue
		}
		if q != "" {
			haystack := strings.ToLower(p.Name + " " + p.Slug + " " + p.SKU + " " + p.Summary + " " + p.Description + " " + p.CategoryName + " " + p.Material + " " + p.Origin)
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
	case "stock_asc":
		sort.SliceStable(matched, func(i, j int) bool {
			if matched[i].Stock != matched[j].Stock {
				return matched[i].Stock < matched[j].Stock
			}
			return matched[i].ID < matched[j].ID
		})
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
		if (p.Slug == key || p.ID == key) && p.Status == "published" {
			cp := p
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) GetProductByID(_ context.Context, id string) (*models.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := strings.TrimSpace(id)
	for _, p := range s.products {
		if p.ID == key || p.Slug == key {
			cp := p
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) CreateProduct(_ context.Context, input models.ProductInput) (*models.Product, error) {
	clean, err := ValidateProductInput(input)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.products {
		if strings.EqualFold(existing.Slug, clean.Slug) {
			return nil, fmt.Errorf("%w: 商品标识（Slug）「%s」已存在", ErrConflict, clean.Slug)
		}
		if strings.EqualFold(existing.SKU, clean.SKU) {
			return nil, fmt.Errorf("%w: SKU「%s」已存在", ErrConflict, clean.SKU)
		}
	}

	var catName, catSlug string
	if clean.CategoryID != "" {
		foundCat := false
		for _, c := range s.categories {
			if c.ID == clean.CategoryID {
				catName = c.Name
				catSlug = c.Slug
				foundCat = true
				break
			}
		}
		if !foundCat {
			return nil, fmt.Errorf("%w: 所选分类不存在", ErrInvalidInput)
		}
	}

	prod := models.Product{
		ID:           strconv.Itoa(s.nextProdID),
		Name:         clean.Name,
		Slug:         clean.Slug,
		SKU:          clean.SKU,
		CategoryID:   clean.CategoryID,
		CategoryName: catName,
		CategorySlug: catSlug,
		Price:        clean.Price,
		ComparePrice: clean.ComparePrice,
		Stock:        clean.Stock,
		Summary:      clean.Summary,
		Description:  clean.Description,
		Material:     clean.Material,
		Origin:       clean.Origin,
		ImageURL:     clean.ImageURL,
		Featured:     clean.Featured,
		Status:       clean.Status,
		AccentTone:   clean.AccentTone,
		CreatedAt:    time.Now().UTC(),
	}
	s.nextProdID++
	s.products = append([]models.Product{prod}, s.products...)
	cp := prod
	return &cp, nil
}

func (s *DemoStore) UpdateProduct(_ context.Context, id string, input models.ProductInput) (*models.Product, error) {
	clean, err := ValidateProductInput(input)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := strings.TrimSpace(id)
	idx := -1
	for i, p := range s.products {
		if p.ID == key {
			idx = i
		} else {
			if strings.EqualFold(p.Slug, clean.Slug) {
				return nil, fmt.Errorf("%w: 商品标识（Slug）「%s」已被其他商品占用", ErrConflict, clean.Slug)
			}
			if strings.EqualFold(p.SKU, clean.SKU) {
				return nil, fmt.Errorf("%w: SKU「%s」已被其他商品占用", ErrConflict, clean.SKU)
			}
		}
	}
	if idx == -1 {
		return nil, ErrNotFound
	}

	var catName, catSlug string
	if clean.CategoryID != "" {
		foundCat := false
		for _, c := range s.categories {
			if c.ID == clean.CategoryID {
				catName = c.Name
				catSlug = c.Slug
				foundCat = true
				break
			}
		}
		if !foundCat {
			return nil, fmt.Errorf("%w: 所选分类不存在", ErrInvalidInput)
		}
	}

	p := &s.products[idx]
	p.Name = clean.Name
	p.Slug = clean.Slug
	p.SKU = clean.SKU
	p.CategoryID = clean.CategoryID
	p.CategoryName = catName
	p.CategorySlug = catSlug
	p.Price = clean.Price
	p.ComparePrice = clean.ComparePrice
	p.Stock = clean.Stock
	p.Summary = clean.Summary
	p.Description = clean.Description
	p.Material = clean.Material
	p.Origin = clean.Origin
	p.ImageURL = clean.ImageURL
	p.Featured = clean.Featured
	p.Status = clean.Status
	p.AccentTone = clean.AccentTone

	cp := *p
	return &cp, nil
}

func (s *DemoStore) UpdateProductStock(_ context.Context, id string, stock int) error {
	if stock < 0 || stock > MaxProductStock {
		return fmt.Errorf("%w: 库存必须在 0 至 %d 之间", ErrInvalidInput, MaxProductStock)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(id)
	for i := range s.products {
		if s.products[i].ID == key {
			s.products[i].Stock = stock
			return nil
		}
	}
	return ErrNotFound
}

func (s *DemoStore) UpdateProductStatus(_ context.Context, id string, status string) error {
	cleanStatus, err := NormalizeProductStatus(status)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(id)
	for i := range s.products {
		if s.products[i].ID == key {
			s.products[i].Status = cleanStatus
			return nil
		}
	}
	return ErrNotFound
}

func (s *DemoStore) SetProductFeatured(_ context.Context, id string, featured bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(id)
	for i := range s.products {
		if s.products[i].ID == key {
			s.products[i].Featured = featured
			return nil
		}
	}
	return ErrNotFound
}

func (s *DemoStore) DeleteProduct(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(id)
	for i := range s.products {
		if s.products[i].ID == key {
			s.products = append(s.products[:i], s.products[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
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
			if (s.products[i].ID == item.ProductID || s.products[i].Slug == item.ProductID) && s.products[i].Status == "published" {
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
	return s.ListOrdersFiltered(context.Background(), models.OrderFilter{Limit: limit})
}

func (s *DemoStore) ListOrdersFiltered(_ context.Context, filter models.OrderFilter) ([]models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	statusFilter := strings.ToLower(strings.TrimSpace(filter.Status))
	q := strings.ToLower(strings.TrimSpace(filter.Search))
	matched := make([]models.Order, 0, len(s.orders))
	for _, o := range s.orders {
		if statusFilter != "" && !strings.EqualFold(o.Status, statusFilter) {
			continue
		}
		if q != "" {
			haystack := strings.ToLower(o.OrderNo + " " + o.CustomerName + " " + o.CustomerPhone + " " + o.CustomerEmail + " " + o.ShippingAddress)
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		matched = append(matched, o)
	}

	limit := filter.Limit
	if limit > 0 && limit < len(matched) {
		matched = matched[:limit]
	}
	out := make([]models.Order, len(matched))
	copy(out, matched)
	return out, nil
}

func (s *DemoStore) UpdateOrderStatus(_ context.Context, orderNo string, status string) (*models.Order, error) {
	cleanStatus, err := NormalizeOrderStatus(status)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.TrimSpace(orderNo)
	for i := range s.orders {
		if strings.EqualFold(s.orders[i].OrderNo, key) || s.orders[i].ID == key {
			s.orders[i].Status = cleanStatus
			cp := s.orders[i]
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (s *DemoStore) GetDashboardStats(_ context.Context) (*models.DashboardStats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ComputeDashboardStats(s.categories, s.products, s.orders, LowStockThreshold), nil
}

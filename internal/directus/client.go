package directus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is returned when a requested Directus item does not exist.
var ErrNotFound = errors.New("directus item not found")

// Options configures a Directus REST API client.
type Options struct {
	BaseURL    string
	PublicURL  string
	Token      string
	Email      string
	Password   string
	Timeout    time.Duration
	HTTPClient *http.Client
}

// ProductQuery defines query parameters for listing products from Directus.
type ProductQuery struct {
	CategorySlug string
	Search       string
	Sort         string
	FeaturedOnly bool
	Page         int
	Limit        int
}

// CreateOrderPayload is sent to POST /items/orders.
type CreateOrderPayload struct {
	OrderNo         string  `json:"order_no"`
	CustomerName    string  `json:"customer_name"`
	CustomerEmail   string  `json:"customer_email"`
	CustomerPhone   string  `json:"customer_phone"`
	ShippingAddress string  `json:"shipping_address"`
	PaymentMethod   string  `json:"payment_method"`
	Note            string  `json:"note"`
	Status          string  `json:"status"`
	Subtotal        float64 `json:"subtotal"`
	ShippingFee     float64 `json:"shipping_fee"`
	TotalAmount     float64 `json:"total_amount"`
}

// CreateOrderItemPayload is sent to POST /items/order_items.
type CreateOrderItemPayload struct {
	Order       any     `json:"order"`
	Product     any     `json:"product,omitempty"`
	ProductSlug string  `json:"product_slug"`
	ProductName string  `json:"product_name"`
	UnitPrice   float64 `json:"unit_price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
}

// Client encapsulates communication with the Directus REST API.
type Client struct {
	baseURL    string
	publicURL  string
	email      string
	password   string
	httpClient *http.Client

	mu          sync.RWMutex
	staticToken string
	accessToken string
}

// NewClient constructs a Directus REST client.
func NewClient(opts Options) *Client {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	publicURL := strings.TrimRight(strings.TrimSpace(opts.PublicURL), "/")
	if publicURL == "" {
		publicURL = baseURL
	}
	return &Client{
		baseURL:     baseURL,
		publicURL:   publicURL,
		email:       strings.TrimSpace(opts.Email),
		password:    opts.Password,
		httpClient:  httpClient,
		staticToken: strings.TrimSpace(opts.Token),
	}
}

// BaseURL returns the configured Directus API base URL.
func (c *Client) BaseURL() string {
	return c.baseURL
}

// AssetURL resolves a Directus file ID or external URL into a browser-accessible image URL.
func (c *Client) AssetURL(fileIDOrURL string) string {
	v := strings.TrimSpace(fileIDOrURL)
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "/") {
		return v
	}
	if c.publicURL == "" {
		return ""
	}
	return c.publicURL + "/assets/" + url.PathEscape(v)
}

// Ping checks whether the Directus server is reachable via GET /server/ping.
func (c *Client) Ping(ctx context.Context) error {
	if c.baseURL == "" {
		return errors.New("directus base url is empty")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/server/ping", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return parseAPIError(resp)
}

// ListCategories fetches published categories ordered by sort and name.
func (c *Client) ListCategories(ctx context.Context) ([]RawCategory, error) {
	params := url.Values{}
	params.Set("filter[status][_eq]", "published")
	params.Set("sort", "sort,name")
	params.Set("fields", "id,name,slug,description,sort,status")

	var res ListResponse[RawCategory]
	if err := c.doJSON(ctx, http.MethodGet, "/items/categories", params, nil, &res); err != nil {
		return nil, err
	}
	return res.Data, nil
}

// GetCategoryBySlug fetches a single published category by slug.
func (c *Client) GetCategoryBySlug(ctx context.Context, slug string) (*RawCategory, error) {
	params := url.Values{}
	params.Set("filter[slug][_eq]", slug)
	params.Set("filter[status][_eq]", "published")
	params.Set("limit", "1")
	params.Set("fields", "id,name,slug,description,sort,status")

	var res ListResponse[RawCategory]
	if err := c.doJSON(ctx, http.MethodGet, "/items/categories", params, nil, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, ErrNotFound
	}
	return &res.Data[0], nil
}

// ListProducts queries published products with category filtering, search, sorting, and pagination.
func (c *Client) ListProducts(ctx context.Context, q ProductQuery) ([]RawProduct, int, error) {
	page := q.Page
	if page <= 0 {
		page = 1
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 12
	}

	params := url.Values{}
	params.Set("filter[status][_eq]", "published")
	params.Set("fields", "id,name,slug,sku,price,compare_price,stock,summary,description,material,origin,image,image_url,featured,status,accent_tone,date_created,category.id,category.name,category.slug")
	params.Set("meta", "filter_count,total_count")
	params.Set("page", strconv.Itoa(page))
	params.Set("limit", strconv.Itoa(limit))

	if q.CategorySlug != "" {
		params.Set("filter[category][slug][_eq]", q.CategorySlug)
	}
	if q.FeaturedOnly {
		params.Set("filter[featured][_eq]", "true")
	}
	if trimmed := strings.TrimSpace(q.Search); trimmed != "" {
		params.Set("search", trimmed)
	}

	switch q.Sort {
	case "price_asc":
		params.Set("sort", "price")
	case "price_desc":
		params.Set("sort", "-price")
	case "newest":
		params.Set("sort", "-date_created")
	default:
		params.Set("sort", "-featured,-date_created,id")
	}

	var res ListResponse[RawProduct]
	if err := c.doJSON(ctx, http.MethodGet, "/items/products", params, nil, &res); err != nil {
		return nil, 0, err
	}
	total := len(res.Data)
	if res.Meta != nil {
		if res.Meta.FilterCount > 0 || len(res.Data) == 0 {
			total = res.Meta.FilterCount
		} else if res.Meta.TotalCount > 0 {
			total = res.Meta.TotalCount
		}
	}
	return res.Data, total, nil
}

// GetProductBySlug fetches a single published product by its slug.
func (c *Client) GetProductBySlug(ctx context.Context, slug string) (*RawProduct, error) {
	params := url.Values{}
	params.Set("filter[slug][_eq]", slug)
	params.Set("filter[status][_eq]", "published")
	params.Set("limit", "1")
	params.Set("fields", "id,name,slug,sku,price,compare_price,stock,summary,description,material,origin,image,image_url,featured,status,accent_tone,date_created,category.id,category.name,category.slug")

	var res ListResponse[RawProduct]
	if err := c.doJSON(ctx, http.MethodGet, "/items/products", params, nil, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, ErrNotFound
	}
	return &res.Data[0], nil
}

// GetProductByID fetches a single product by its primary key.
func (c *Client) GetProductByID(ctx context.Context, id string) (*RawProduct, error) {
	params := url.Values{}
	params.Set("fields", "id,name,slug,sku,price,compare_price,stock,summary,description,material,origin,image,image_url,featured,status,accent_tone,date_created,category.id,category.name,category.slug")

	var res ItemResponse[RawProduct]
	err := c.doJSON(ctx, http.MethodGet, "/items/products/"+url.PathEscape(id), params, nil, &res)
	if err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && (apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusForbidden) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if res.Data.ID == "" {
		return nil, ErrNotFound
	}
	return &res.Data, nil
}

// UpdateProductStock updates the stock count for a product via PATCH /items/products/:id.
func (c *Client) UpdateProductStock(ctx context.Context, id string, newStock int) error {
	body := map[string]any{"stock": newStock}
	return c.doJSON(ctx, http.MethodPatch, "/items/products/"+url.PathEscape(id), nil, body, nil)
}

// CreateOrder inserts an order record into Directus `orders`.
func (c *Client) CreateOrder(ctx context.Context, payload CreateOrderPayload) (*RawOrder, error) {
	var res ItemResponse[RawOrder]
	if err := c.doJSON(ctx, http.MethodPost, "/items/orders", nil, payload, &res); err != nil {
		return nil, err
	}
	return &res.Data, nil
}

// CreateOrderItems inserts order line items into Directus `order_items`.
func (c *Client) CreateOrderItems(ctx context.Context, items []CreateOrderItemPayload) ([]RawOrderItem, error) {
	if len(items) == 0 {
		return nil, nil
	}
	var res ListResponse[RawOrderItem]
	if err := c.doJSON(ctx, http.MethodPost, "/items/order_items", nil, items, &res); err != nil {
		return nil, err
	}
	return res.Data, nil
}

// GetOrderByNumber fetches an order and its line items by `order_no`.
func (c *Client) GetOrderByNumber(ctx context.Context, orderNo string) (*RawOrder, error) {
	params := url.Values{}
	params.Set("filter[order_no][_eq]", orderNo)
	params.Set("limit", "1")
	params.Set("fields", "id,order_no,customer_name,customer_email,customer_phone,shipping_address,payment_method,note,status,subtotal,shipping_fee,total_amount,date_created")

	var res ListResponse[RawOrder]
	if err := c.doJSON(ctx, http.MethodGet, "/items/orders", params, nil, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, ErrNotFound
	}
	order := res.Data[0]
	items, err := c.ListOrderItems(ctx, string(order.ID))
	if err == nil {
		order.Items = items
	}
	return &order, nil
}

// ListOrderItems fetches line items belonging to an order ID.
func (c *Client) ListOrderItems(ctx context.Context, orderID string) ([]RawOrderItem, error) {
	params := url.Values{}
	params.Set("filter[order][_eq]", orderID)
	params.Set("fields", "id,order,product,product_slug,product_name,unit_price,quantity,subtotal")

	var res ListResponse[RawOrderItem]
	if err := c.doJSON(ctx, http.MethodGet, "/items/order_items", params, nil, &res); err != nil {
		return nil, err
	}
	return res.Data, nil
}

// ListOrders fetches recent orders ordered newest first.
func (c *Client) ListOrders(ctx context.Context, limit int) ([]RawOrder, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("sort", "-date_created,-id")
	params.Set("limit", strconv.Itoa(limit))
	params.Set("fields", "id,order_no,customer_name,customer_email,customer_phone,shipping_address,payment_method,note,status,subtotal,shipping_fee,total_amount,date_created")

	var res ListResponse[RawOrder]
	if err := c.doJSON(ctx, http.MethodGet, "/items/orders", params, nil, &res); err != nil {
		return nil, err
	}
	for i := range res.Data {
		items, err := c.ListOrderItems(ctx, string(res.Data[i].ID))
		if err == nil {
			res.Data[i].Items = items
		}
	}
	return res.Data, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	if c.baseURL == "" {
		return errors.New("directus base url is empty")
	}

	token, err := c.getToken(ctx, false)
	if err != nil {
		return err
	}

	status, respBody, err := c.execute(ctx, method, path, query, body, token)
	if err != nil {
		return err
	}

	// Retry once with a fresh login token if credentials are configured and the cached token expired.
	if status == http.StatusUnauthorized && c.canLogin() {
		refreshed, loginErr := c.getToken(ctx, true)
		if loginErr == nil && refreshed != "" {
			status, respBody, err = c.execute(ctx, method, path, query, body, refreshed)
			if err != nil {
				return err
			}
		}
	}

	if status < 200 || status >= 300 {
		return decodeAPIError(status, respBody)
	}

	if out == nil || len(bytes.TrimSpace(respBody)) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode directus response for %s %s: %w", method, path, err)
	}
	return nil
}

func (c *Client) execute(ctx context.Context, method, path string, query url.Values, body any, token string) (int, []byte, error) {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return 0, nil, fmt.Errorf("marshal request body: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, respBody, nil
}

func (c *Client) canLogin() bool {
	return c.staticToken == "" && c.email != "" && c.password != ""
}

func (c *Client) getToken(ctx context.Context, forceRefresh bool) (string, error) {
	c.mu.RLock()
	if c.staticToken != "" {
		token := c.staticToken
		c.mu.RUnlock()
		return token, nil
	}
	if !forceRefresh && c.accessToken != "" {
		token := c.accessToken
		c.mu.RUnlock()
		return token, nil
	}
	c.mu.RUnlock()

	if !c.canLogin() {
		return "", nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if !forceRefresh && c.accessToken != "" {
		return c.accessToken, nil
	}

	status, body, err := c.execute(ctx, http.MethodPost, "/auth/login", nil, map[string]string{
		"email":    c.email,
		"password": c.password,
	}, "")
	if err != nil {
		return "", fmt.Errorf("directus login request failed: %w", err)
	}
	if status < 200 || status >= 300 {
		return "", decodeAPIError(status, body)
	}

	var loginResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &loginResp); err != nil {
		return "", fmt.Errorf("decode directus login response: %w", err)
	}
	if loginResp.Data.AccessToken == "" {
		return "", errors.New("directus login returned empty access_token")
	}
	c.accessToken = loginResp.Data.AccessToken
	return c.accessToken, nil
}

func parseAPIError(resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return decodeAPIError(resp.StatusCode, body)
}

func decodeAPIError(status int, body []byte) error {
	var env directusErrorEnvelope
	if err := json.Unmarshal(body, &env); err == nil && len(env.Errors) > 0 {
		first := env.Errors[0]
		return &APIError{
			StatusCode: status,
			Code:       first.Extensions.Code,
			Message:    first.Message,
		}
	}
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		msg = http.StatusText(status)
	}
	return &APIError{
		StatusCode: status,
		Message:    msg,
	}
}

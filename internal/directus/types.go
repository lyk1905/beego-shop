package directus

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexID unmarshals JSON numbers or strings (integer PKs or UUIDs) into a string.
type FlexID string

func (id *FlexID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*id = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*id = FlexID(s)
		return nil
	}
	*id = FlexID(string(trimmed))
	return nil
}

// FlexFloat unmarshals JSON numbers or numeric strings (e.g. MySQL DECIMAL) into float64.
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = 0
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			*f = 0
			return nil
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return fmt.Errorf("invalid numeric string %q: %w", s, err)
		}
		*f = FlexFloat(v)
		return nil
	}
	var v float64
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	*f = FlexFloat(v)
	return nil
}

// FlexBool unmarshals JSON booleans or MySQL tinyint 0/1 values into bool.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*b = false
		return nil
	}
	switch string(trimmed) {
	case "true", "1", `"1"`, `"true"`:
		*b = true
		return nil
	case "false", "0", `"0"`, `"false"`, `""`:
		*b = false
		return nil
	default:
		var v bool
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return err
		}
		*b = FlexBool(v)
		return nil
	}
}

// CategoryRef handles Directus M2O category fields returned either as an ID or an expanded object.
type CategoryRef struct {
	ID   string
	Name string
	Slug string
}

func (c *CategoryRef) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*c = CategoryRef{}
		return nil
	}
	if trimmed[0] == '{' {
		var obj struct {
			ID   FlexID `json:"id"`
			Name string `json:"name"`
			Slug string `json:"slug"`
		}
		if err := json.Unmarshal(trimmed, &obj); err != nil {
			return err
		}
		*c = CategoryRef{
			ID:   string(obj.ID),
			Name: obj.Name,
			Slug: obj.Slug,
		}
		return nil
	}
	var id FlexID
	if err := json.Unmarshal(trimmed, &id); err != nil {
		return err
	}
	*c = CategoryRef{ID: string(id)}
	return nil
}

// RawCategory mirrors a Directus item in the `categories` collection.
type RawCategory struct {
	ID          FlexID `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Sort        int    `json:"sort"`
	Status      string `json:"status"`
}

// RawProduct mirrors a Directus item in the `products` collection.
type RawProduct struct {
	ID           FlexID      `json:"id"`
	Name         string      `json:"name"`
	Slug         string      `json:"slug"`
	SKU          string      `json:"sku"`
	Category     CategoryRef `json:"category"`
	Price        FlexFloat   `json:"price"`
	ComparePrice FlexFloat   `json:"compare_price"`
	Stock        int         `json:"stock"`
	Summary      string      `json:"summary"`
	Description  string      `json:"description"`
	Material     string      `json:"material"`
	Origin       string      `json:"origin"`
	Image        FlexID      `json:"image"`
	ImageURL     string      `json:"image_url"`
	Featured     FlexBool    `json:"featured"`
	Status       string      `json:"status"`
	AccentTone   string      `json:"accent_tone"`
	DateCreated  string      `json:"date_created"`
}

// RawOrderItem mirrors a Directus item in the `order_items` collection.
type RawOrderItem struct {
	ID          FlexID    `json:"id"`
	Order       FlexID    `json:"order"`
	Product     FlexID    `json:"product"`
	ProductSlug string    `json:"product_slug"`
	ProductName string    `json:"product_name"`
	UnitPrice   FlexFloat `json:"unit_price"`
	Quantity    int       `json:"quantity"`
	Subtotal    FlexFloat `json:"subtotal"`
}

// RawOrder mirrors a Directus item in the `orders` collection.
type RawOrder struct {
	ID              FlexID         `json:"id"`
	OrderNo         string         `json:"order_no"`
	CustomerName    string         `json:"customer_name"`
	CustomerEmail   string         `json:"customer_email"`
	CustomerPhone   string         `json:"customer_phone"`
	ShippingAddress string         `json:"shipping_address"`
	PaymentMethod   string         `json:"payment_method"`
	Note            string         `json:"note"`
	Status          string         `json:"status"`
	Subtotal        FlexFloat      `json:"subtotal"`
	ShippingFee     FlexFloat      `json:"shipping_fee"`
	TotalAmount     FlexFloat      `json:"total_amount"`
	Items           []RawOrderItem `json:"items"`
	DateCreated     string         `json:"date_created"`
}

// ResponseMeta carries Directus count metadata when requested with `meta=...`.
type ResponseMeta struct {
	TotalCount  int `json:"total_count"`
	FilterCount int `json:"filter_count"`
}

// ItemResponse wraps a single Directus item response.
type ItemResponse[T any] struct {
	Data T `json:"data"`
}

// ListResponse wraps a Directus collection list response.
type ListResponse[T any] struct {
	Data []T           `json:"data"`
	Meta *ResponseMeta `json:"meta,omitempty"`
}

// APIError represents an error returned by Directus REST endpoints.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("directus api error (status=%d, code=%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("directus api error (status=%d): %s", e.StatusCode, e.Message)
}

type directusErrorEnvelope struct {
	Errors []struct {
		Message    string `json:"message"`
		Extensions struct {
			Code string `json:"code"`
		} `json:"extensions"`
	} `json:"errors"`
}

// Package geocodingapi provides a zero-dependency Go client for the GeocodingAPI.dev
// REST v1 endpoints: forward geocoding, reverse geocoding, address autocomplete,
// places search, nearby places, and place categories.
//
// Documentation: https://www.geocodingapi.dev/docs
package geocodingapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production GeocodingAPI.dev v1 endpoint root.
const DefaultBaseURL = "https://api.geocodingapi.dev"

// MatchQuality indicates whether a result matched the requested precision
// ("primary") or fell back to an enclosing locality/postcode ("coarse_fallback").
type MatchQuality string

const (
	MatchQualityPrimary        MatchQuality = "primary"
	MatchQualityCoarseFallback MatchQuality = "coarse_fallback"
)

// Client communicates with the GeocodingAPI.dev v1 REST API.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// Option customizes a Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL (useful for testing or custom gateways).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
		if trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithHTTPClient provides a custom *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if strings.TrimSpace(ua) != "" {
			c.userAgent = strings.TrimSpace(ua)
		}
	}
}

// NewClient constructs a GeocodingAPI.dev client authenticated with a gapi_ API key.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:     strings.TrimSpace(apiKey),
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		userAgent:  "geocodingapi-go/0.1.0",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Components holds parsed postal and administrative address fields.
type Components struct {
	Name        string  `json:"name"`
	HouseNumber *string `json:"house_number"`
	Street      *string `json:"street"`
	City        *string `json:"city"`
	State       *string `json:"state"`
	Postcode    *string `json:"postcode"`
	Country     *string `json:"country"`
	CountryCode string  `json:"country_code"`
}

// Result represents a single geocoded or reverse-geocoded location.
type Result struct {
	Formatted    string       `json:"formatted"`
	Lat          float64      `json:"lat"`
	Lon          float64      `json:"lon"`
	Type         string       `json:"type"`
	Confidence   *float64     `json:"confidence"`
	MatchQuality MatchQuality `json:"match_quality"`
	Components   Components   `json:"components"`
}

// RateLimit captures X-RateLimit-* and caching response metadata.
type RateLimit struct {
	Limit     int
	Remaining int
	Cache     string
	RequestID string
}

// GeocodeResponse is returned by Geocode, Reverse, Autocomplete, SearchPlaces, and NearbyPlaces.
type GeocodeResponse struct {
	OK        bool      `json:"ok"`
	RequestID string    `json:"request_id"`
	Count     int       `json:"count"`
	Results   []Result  `json:"results"`
	Meta      RateLimit `json:"-"`
}

// GeocodeRequest configures a forward geocoding or autocomplete query.
type GeocodeRequest struct {
	Query   string
	Country string
	Limit   int
	Lang    string
	BiasLat *float64
	BiasLon *float64
	RadiusM *float64
	BBox    string
}

// ReverseRequest configures a reverse geocoding lookup.
type ReverseRequest struct {
	Lat   float64
	Lon   float64
	Limit int
	Lang  string
}

// NearbyRequest configures a category or radius POI search around a coordinate.
type NearbyRequest struct {
	Lat      float64
	Lon      float64
	RadiusM  float64
	Category string
	Limit    int
}

// PlaceCategory maps a normalized category slug to its underlying OpenStreetMap tag.
type PlaceCategory struct {
	Category string `json:"category"`
	OSMTag   string `json:"osm_tag"`
}

// CategoriesResponse lists supported POI categories from GET /v1/places/categories.
type CategoriesResponse struct {
	Count      int             `json:"count"`
	Source     string          `json:"source"`
	Categories []PlaceCategory `json:"categories"`
	Meta       RateLimit       `json:"-"`
}

// APIError represents a structured non-2xx error returned by GeocodingAPI.dev.
type APIError struct {
	StatusCode int
	Code       string `json:"error"`
	Message    string `json:"message"`
	RequestID  string
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("geocodingapi: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("geocodingapi: HTTP %d: %s", e.StatusCode, e.Message)
}

// Geocode converts a street address, postcode, locality, or POI into coordinates and structured components.
func (c *Client) Geocode(ctx context.Context, req GeocodeRequest) (*GeocodeResponse, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("geocodingapi: Query is required")
	}
	params := buildForwardParams(req)
	var out GeocodeResponse
	meta, err := c.doJSON(ctx, "/v1/geocode", params, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

// Autocomplete returns low-latency typeahead address and place suggestions.
func (c *Client) Autocomplete(ctx context.Context, req GeocodeRequest) (*GeocodeResponse, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("geocodingapi: Query is required")
	}
	params := buildForwardParams(req)
	var out GeocodeResponse
	meta, err := c.doJSON(ctx, "/v1/autocomplete", params, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

// Reverse converts WGS84 latitude/longitude coordinates into the nearest address or place.
func (c *Client) Reverse(ctx context.Context, req ReverseRequest) (*GeocodeResponse, error) {
	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(req.Lat, 'f', -1, 64))
	params.Set("lon", strconv.FormatFloat(req.Lon, 'f', -1, 64))
	if req.Limit > 0 {
		params.Set("limit", strconv.Itoa(req.Limit))
	}
	if req.Lang != "" {
		params.Set("lang", req.Lang)
	}
	var out GeocodeResponse
	meta, err := c.doJSON(ctx, "/v1/reverse", params, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

// SearchPlaces searches named points of interest with optional coordinate bias.
func (c *Client) SearchPlaces(ctx context.Context, req GeocodeRequest) (*GeocodeResponse, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("geocodingapi: Query is required")
	}
	params := buildForwardParams(req)
	var out GeocodeResponse
	meta, err := c.doJSON(ctx, "/v1/places/search", params, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

// NearbyPlaces finds points of interest around a coordinate filtered by radius and optional category.
func (c *Client) NearbyPlaces(ctx context.Context, req NearbyRequest) (*GeocodeResponse, error) {
	params := url.Values{}
	params.Set("lat", strconv.FormatFloat(req.Lat, 'f', -1, 64))
	params.Set("lon", strconv.FormatFloat(req.Lon, 'f', -1, 64))
	if req.RadiusM > 0 {
		params.Set("radius", strconv.FormatFloat(req.RadiusM, 'f', -1, 64))
	}
	if req.Category != "" {
		params.Set("category", req.Category)
	}
	if req.Limit > 0 {
		params.Set("limit", strconv.Itoa(req.Limit))
	}
	var out GeocodeResponse
	meta, err := c.doJSON(ctx, "/v1/places/nearby", params, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

// ListPlaceCategories returns the supported POI categories and their OpenStreetMap tag mappings.
func (c *Client) ListPlaceCategories(ctx context.Context) (*CategoriesResponse, error) {
	var out CategoriesResponse
	meta, err := c.doJSON(ctx, "/v1/places/categories", nil, &out)
	if err != nil {
		return nil, err
	}
	out.Meta = meta
	return &out, nil
}

func buildForwardParams(req GeocodeRequest) url.Values {
	params := url.Values{}
	params.Set("q", req.Query)
	if req.Country != "" {
		params.Set("country", req.Country)
	}
	if req.Limit > 0 {
		params.Set("limit", strconv.Itoa(req.Limit))
	}
	if req.Lang != "" {
		params.Set("lang", req.Lang)
	}
	if req.BiasLat != nil && req.BiasLon != nil {
		params.Set("lat", strconv.FormatFloat(*req.BiasLat, 'f', -1, 64))
		params.Set("lon", strconv.FormatFloat(*req.BiasLon, 'f', -1, 64))
	}
	if req.RadiusM != nil && *req.RadiusM > 0 {
		params.Set("radius", strconv.FormatFloat(*req.RadiusM, 'f', -1, 64))
	}
	if req.BBox != "" {
		params.Set("bbox", req.BBox)
	}
	return params
}

func (c *Client) doJSON(ctx context.Context, path string, params url.Values, dst any) (RateLimit, error) {
	var meta RateLimit
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return meta, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		httpReq.Header.Set("X-Api-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return meta, err
	}
	defer resp.Body.Close()

	meta.Cache = resp.Header.Get("X-Cache")
	meta.RequestID = resp.Header.Get("X-Request-Id")
	if v, err := strconv.Atoi(resp.Header.Get("X-RateLimit-Limit")); err == nil {
		meta.Limit = v
	}
	if v, err := strconv.Atoi(resp.Header.Get("X-RateLimit-Remaining")); err == nil {
		meta.Remaining = v
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return meta, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			RequestID:  meta.RequestID,
		}
		if err := json.Unmarshal(body, apiErr); err != nil || apiErr.Message == "" {
			apiErr.Message = strings.TrimSpace(string(body))
			if apiErr.Message == "" {
				apiErr.Message = http.StatusText(resp.StatusCode)
			}
		}
		return meta, apiErr
	}

	if dst != nil {
		if err := json.Unmarshal(body, dst); err != nil {
			return meta, fmt.Errorf("geocodingapi: decode response: %w", err)
		}
	}
	return meta, nil
}

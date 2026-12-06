package emsifa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the public EMSIFA Indonesia regional API base URL.
	DefaultBaseURL = "https://www.emsifa.com/api-wilayah-indonesia/api"
	// DefaultTimeout is the default HTTP client timeout for EMSIFA requests.
	DefaultTimeout = 5 * time.Second
)

var (
	// ErrProvinceNotFound indicates that the requested province ID does not exist in EMSIFA.
	ErrProvinceNotFound = errors.New("province not found")
	// ErrRegencyNotFound indicates that the requested regency ID does not exist under the given province.
	ErrRegencyNotFound = errors.New("regency not found")
	// ErrUpstreamUnavailable indicates an unexpected error or non-200 status from EMSIFA.
	ErrUpstreamUnavailable = errors.New("wilayah upstream service unavailable")
)

// Province represents a province entry returned by EMSIFA.
type Province struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Regency represents a city/regency entry returned by EMSIFA.
type Regency struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

// Client defines operations for querying Indonesian regional data from EMSIFA.
type Client interface {
	GetProvinces(ctx context.Context) ([]Province, error)
	GetRegencies(ctx context.Context, provinceID string) ([]Regency, error)
	ValidateProvinceAndRegency(ctx context.Context, provinceID, regencyID string) (provinceName string, regencyName string, err error)
}

// HTTPClient calls the EMSIFA REST API over HTTP with a 5-second default timeout.
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPClient creates an EMSIFA HTTPClient. If baseURL is empty, DefaultBaseURL is used.
// If httpClient is nil, a client with DefaultTimeout (5s) is created.
func NewHTTPClient(baseURL string, httpClient *http.Client) *HTTPClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")

	if httpClient == nil {
		httpClient = &http.Client{Timeout: DefaultTimeout}
	}

	return &HTTPClient{
		baseURL:    baseURL,
		httpClient: httpClient,
	}
}

// GetProvinces fetches all Indonesian provinces from EMSIFA.
func (c *HTTPClient) GetProvinces(ctx context.Context) ([]Province, error) {
	var provinces []Province
	if err := c.getJSON(ctx, c.baseURL+"/provinces.json", &provinces, false); err != nil {
		return nil, err
	}
	return provinces, nil
}

// GetRegencies fetches all regencies/cities belonging to the given province ID.
func (c *HTTPClient) GetRegencies(ctx context.Context, provinceID string) ([]Regency, error) {
	cleanID := strings.TrimSpace(provinceID)
	if !isSafeRegionID(cleanID) {
		return nil, ErrProvinceNotFound
	}

	endpoint := fmt.Sprintf("%s/regencies/%s.json", c.baseURL, url.PathEscape(cleanID))
	var regencies []Regency
	if err := c.getJSON(ctx, endpoint, &regencies, true); err != nil {
		return nil, err
	}
	return regencies, nil
}

// ValidateProvinceAndRegency verifies that provinceID and regencyID exist and match each other,
// returning their official names from EMSIFA.
func (c *HTTPClient) ValidateProvinceAndRegency(ctx context.Context, provinceID, regencyID string) (string, string, error) {
	cleanProvID := strings.TrimSpace(provinceID)
	cleanRegID := strings.TrimSpace(regencyID)
	if !isSafeRegionID(cleanProvID) {
		return "", "", ErrProvinceNotFound
	}
	if !isSafeRegionID(cleanRegID) {
		return "", "", ErrRegencyNotFound
	}

	provinces, err := c.GetProvinces(ctx)
	if err != nil {
		return "", "", err
	}

	var provinceName string
	for _, p := range provinces {
		if p.ID == cleanProvID {
			provinceName = p.Name
			break
		}
	}
	if provinceName == "" {
		return "", "", ErrProvinceNotFound
	}

	regencies, err := c.GetRegencies(ctx, cleanProvID)
	if err != nil {
		return "", "", err
	}

	for _, r := range regencies {
		if r.ID == cleanRegID {
			return provinceName, r.Name, nil
		}
	}

	return "", "", ErrRegencyNotFound
}

func (c *HTTPClient) getJSON(ctx context.Context, endpoint string, out any, map404ToProvinceNotFound bool) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrUpstreamUnavailable, err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound && map404ToProvinceNotFound {
		return ErrProvinceNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrUpstreamUnavailable, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%w: decode response: %v", ErrUpstreamUnavailable, err)
	}
	return nil
}

func isSafeRegionID(id string) bool {
	if id == "" || len(id) > 20 {
		return false
	}
	for i := 0; i < len(id); i++ {
		ch := id[i]
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') && ch != '-' && ch != '_' {
			return false
		}
	}
	return true
}

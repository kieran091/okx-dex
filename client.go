package okxdex

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://web3.okx.com"
	defaultUA      = "okxdex-go"
)

// Credentials contains the OKX Web3 developer portal API credentials.
type Credentials struct {
	APIKey     string
	SecretKey  string
	Passphrase string
	ProjectID  string
}

// Config controls the SDK client.
type Config struct {
	BaseURL     string
	HTTPClient  *http.Client
	Credentials Credentials
	UserAgent   string
	Clock       func() time.Time
}

// Option updates the SDK client configuration.
type Option func(*Config)

// WithBaseURL overrides the default OKX Web3 API base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}

// WithHTTPClient sets the HTTP client used by the SDK.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Config) {
		c.HTTPClient = httpClient
	}
}

// WithUserAgent sets the User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *Config) {
		c.UserAgent = userAgent
	}
}

// WithClock sets the clock used for request signatures. It is mainly useful in tests.
func WithClock(clock func() time.Time) Option {
	return func(c *Config) {
		c.Clock = clock
	}
}

// Client is an OKX DEX SDK client.
type Client struct {
	baseURL     *url.URL
	httpClient  *http.Client
	credentials Credentials
	userAgent   string
	clock       func() time.Time

	Wallet  *WalletService
	DEX     *DEXService
	Onchain *OnchainGatewayService
}

// NewClient creates an OKX DEX SDK client.
func NewClient(credentials Credentials, opts ...Option) (*Client, error) {
	cfg := Config{
		BaseURL:     DefaultBaseURL,
		HTTPClient:  http.DefaultClient,
		Credentials: credentials,
		UserAgent:   defaultUA,
		Clock:       time.Now,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = http.DefaultClient
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUA
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}

	baseURL, err := url.Parse(strings.TrimRight(cfg.BaseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}
	if baseURL.Scheme == "" || baseURL.Host == "" {
		return nil, fmt.Errorf("base url must include scheme and host: %q", cfg.BaseURL)
	}

	c := &Client{
		baseURL:     baseURL,
		httpClient:  cfg.HTTPClient,
		credentials: cfg.Credentials,
		userAgent:   cfg.UserAgent,
		clock:       cfg.Clock,
	}

	onchain := &OnchainGatewayService{client: c}
	c.Onchain = onchain
	c.Wallet = &WalletService{
		client:    c,
		Balance:   &BalanceService{client: c},
		Onchain:   onchain,
		TxHistory: &TxHistoryService{client: c},
	}
	c.DEX = &DEXService{client: c}

	return c, nil
}

// MustNewClient creates a client and panics if the configuration is invalid.
func MustNewClient(credentials Credentials, opts ...Option) *Client {
	c, err := NewClient(credentials, opts...)
	if err != nil {
		panic(err)
	}
	return c
}

// APIResponse is the standard OKX Web3 API envelope.
type APIResponse[T any] struct {
	Code       string
	Msg        string
	Data       T
	RawData    json.RawMessage
	HTTPStatus int
	Header     http.Header
}

// APIError reports an OKX API-level error, usually returned with HTTP 200.
type APIError struct {
	Code       string
	Msg        string
	HTTPStatus int
}

func (e *APIError) Error() string {
	if e.Msg == "" {
		return fmt.Sprintf("okx api error code=%s http_status=%d", e.Code, e.HTTPStatus)
	}
	return fmt.Sprintf("okx api error code=%s msg=%q http_status=%d", e.Code, e.Msg, e.HTTPStatus)
}

// HTTPError reports a non-2xx HTTP response.
type HTTPError struct {
	StatusCode int
	Status     string
	Body       []byte
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("okx http error status=%s body=%s", e.Status, strings.TrimSpace(string(e.Body)))
}

type apiEnvelope struct {
	Code string          `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// Get performs a signed GET request to an OKX API path and returns the raw data field.
func (c *Client) Get(ctx context.Context, path string, query any) (*APIResponse[json.RawMessage], error) {
	return doAPI[json.RawMessage](c, ctx, http.MethodGet, path, query, nil)
}

// Post performs a signed POST request to an OKX API path and returns the raw data field.
func (c *Client) Post(ctx context.Context, path string, body any) (*APIResponse[json.RawMessage], error) {
	return doAPI[json.RawMessage](c, ctx, http.MethodPost, path, nil, body)
}

func doAPI[T any](c *Client, ctx context.Context, method, path string, query any, body any) (*APIResponse[T], error) {
	return doAPIWithDataDecoder[T](c, ctx, method, path, query, body, decodeData[T])
}

func doAPISingle[T any](c *Client, ctx context.Context, method, path string, query any, body any) (*APIResponse[T], error) {
	return doAPIWithDataDecoder[T](c, ctx, method, path, query, body, decodeSingleData[T])
}

func doAPIWithDataDecoder[T any](
	c *Client,
	ctx context.Context,
	method string,
	path string,
	query any,
	body any,
	decode func(json.RawMessage) (T, error),
) (*APIResponse[T], error) {
	envelope, status, header, err := c.do(ctx, method, path, query, body)
	var zero T
	if err != nil {
		return nil, err
	}

	resp := &APIResponse[T]{
		Code:       envelope.Code,
		Msg:        envelope.Msg,
		Data:       zero,
		RawData:    envelope.Data,
		HTTPStatus: status,
		Header:     header,
	}
	if envelope.Code != "" && envelope.Code != "0" {
		return resp, &APIError{Code: envelope.Code, Msg: envelope.Msg, HTTPStatus: status}
	}

	data, decodeErr := decode(envelope.Data)
	resp.Data = data
	if decodeErr != nil {
		resp.Data = zero
		return resp, decodeErr
	}
	return resp, nil
}

func (c *Client) do(ctx context.Context, method, path string, query any, body any) (*apiEnvelope, int, http.Header, error) {
	if c == nil {
		return nil, 0, nil, errors.New("okxdex: nil client")
	}

	path = normalizePath(path)
	queryString, err := encodeQuery(query)
	if err != nil {
		return nil, 0, nil, err
	}

	var bodyBytes []byte
	if body != nil {
		bodyBytes, err = marshalBody(body)
		if err != nil {
			return nil, 0, nil, err
		}
	}

	requestURL := *c.baseURL
	requestURL.Path = strings.TrimRight(requestURL.Path, "/") + path
	requestURL.RawQuery = queryString

	var reader io.Reader
	if bodyBytes != nil {
		reader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), reader)
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	if err := c.sign(req, method, path, queryString, bodyBytes); err != nil {
		return nil, 0, nil, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, res.StatusCode, res.Header.Clone(), err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, res.StatusCode, res.Header.Clone(), &HTTPError{
			StatusCode: res.StatusCode,
			Status:     res.Status,
			Body:       resBody,
		}
	}

	var envelope apiEnvelope
	if err := decodeJSON(resBody, &envelope); err != nil {
		return nil, res.StatusCode, res.Header.Clone(), fmt.Errorf("decode okx response: %w", err)
	}
	return &envelope, res.StatusCode, res.Header.Clone(), nil
}

func (c *Client) sign(req *http.Request, method, path, queryString string, body []byte) error {
	creds := c.credentials
	if creds.APIKey == "" && creds.SecretKey == "" && creds.Passphrase == "" && creds.ProjectID == "" {
		return nil
	}
	if creds.APIKey == "" || creds.SecretKey == "" || creds.Passphrase == "" {
		return errors.New("okxdex: api key, secret key, and passphrase are required for signed requests")
	}

	timestamp := c.clock().UTC().Format("2006-01-02T15:04:05.000Z")
	signPath := path
	if queryString != "" {
		signPath += "?" + queryString
	}
	prehash := timestamp + strings.ToUpper(method) + signPath
	if len(body) > 0 {
		prehash += string(body)
	}

	req.Header.Set("OK-ACCESS-KEY", creds.APIKey)
	req.Header.Set("OK-ACCESS-SIGN", signMessage(prehash, creds.SecretKey))
	req.Header.Set("OK-ACCESS-TIMESTAMP", timestamp)
	req.Header.Set("OK-ACCESS-PASSPHRASE", creds.Passphrase)
	if creds.ProjectID != "" {
		req.Header.Set("OK-ACCESS-PROJECT", creds.ProjectID)
	}
	return nil
}

func signMessage(message, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func marshalBody(body any) ([]byte, error) {
	switch v := body.(type) {
	case nil:
		return nil, nil
	case []byte:
		return v, nil
	case json.RawMessage:
		return []byte(v), nil
	case string:
		return []byte(v), nil
	default:
		return json.Marshal(v)
	}
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}

func decodeJSON(data []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode(v)
}

func decodeData[T any](raw json.RawMessage) (T, error) {
	var out T
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return out, nil
	}
	if _, ok := any(out).(json.RawMessage); ok {
		return any(raw).(T), nil
	}
	if err := decodeJSON(raw, &out); err != nil {
		return out, fmt.Errorf("decode okx data: %w", err)
	}
	return out, nil
}

func decodeSingleData[T any](raw json.RawMessage) (T, error) {
	var out T
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return out, nil
	}
	if len(raw) > 0 && raw[0] == '[' {
		var items []T
		if err := decodeJSON(raw, &items); err != nil {
			return out, fmt.Errorf("decode okx data array: %w", err)
		}
		if len(items) == 0 {
			return out, nil
		}
		return items[0], nil
	}
	if err := decodeJSON(raw, &out); err != nil {
		return out, fmt.Errorf("decode okx data object: %w", err)
	}
	return out, nil
}

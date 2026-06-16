package okxdex

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const ProductionURL = "https://web3.okx.com"

type Credentials struct {
	APIKey     string
	SecretKey  string
	Passphrase string
	ProjectID  string
}

type AuthOption func(*authConfig)

type authConfig struct {
	clock func() time.Time
}

// WithClock overrides the timestamp source used by OKXAuthEditor.
func WithClock(clock func() time.Time) AuthOption {
	return func(c *authConfig) {
		c.clock = clock
	}
}

func CredentialsFromEnv() Credentials {
	return Credentials{
		APIKey:     os.Getenv("OKX_API_KEY"),
		SecretKey:  os.Getenv("OKX_SECRET_KEY"),
		Passphrase: os.Getenv("OKX_API_PASSPHRASE"),
		ProjectID:  os.Getenv("OKX_PROJECT_ID"),
	}
}

func NewClientWithCredentials(baseURL string, credentials Credentials, opts ...ClientOption) (*ClientWithResponses, error) {
	opts = append(opts, WithRequestEditorFn(OKXAuthEditor(credentials)))
	return NewClientWithResponses(baseURL, opts...)
}

func NewClientWithEnv(baseURL string, opts ...ClientOption) (*ClientWithResponses, error) {
	return NewClientWithCredentials(baseURL, CredentialsFromEnv(), opts...)
}

// OKXAuthEditor signs generated client requests with OKX API credentials.
func OKXAuthEditor(credentials Credentials, opts ...AuthOption) RequestEditorFn {
	cfg := authConfig{clock: time.Now}
	for _, opt := range opts {
		opt(&cfg)
	}

	return func(ctx context.Context, req *http.Request) error {
		if credentials.APIKey == "" || credentials.SecretKey == "" || credentials.Passphrase == "" {
			return errors.New("okxdex: APIKey, SecretKey and Passphrase are required")
		}

		var body []byte
		if req.Body != nil {
			var err error
			body, err = io.ReadAll(req.Body)
			if err != nil {
				return err
			}
			if err := req.Body.Close(); err != nil {
				return err
			}
			req.Body = io.NopCloser(bytes.NewReader(body))
			req.ContentLength = int64(len(body))
			req.GetBody = func() (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader(body)), nil
			}
		}

		timestamp := cfg.clock().UTC().Format("2006-01-02T15:04:05.000Z")
		prehash := timestamp + strings.ToUpper(req.Method) + req.URL.RequestURI() + string(body)
		mac := hmac.New(sha256.New, []byte(credentials.SecretKey))
		_, _ = mac.Write([]byte(prehash))
		signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

		req.Header.Set("OK-ACCESS-KEY", credentials.APIKey)
		req.Header.Set("OK-ACCESS-SIGN", signature)
		req.Header.Set("OK-ACCESS-TIMESTAMP", timestamp)
		req.Header.Set("OK-ACCESS-PASSPHRASE", credentials.Passphrase)
		if credentials.ProjectID != "" {
			req.Header.Set("OK-ACCESS-PROJECT", credentials.ProjectID)
		}

		return nil
	}
}

func UserAgentEditor(userAgent string) RequestEditorFn {
	return func(ctx context.Context, req *http.Request) error {
		req.Header.Set("User-Agent", userAgent)
		return nil
	}
}

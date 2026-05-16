package okxdex

import "os"

// NewClientFromEnv creates a client using OKX_API_KEY, OKX_SECRET_KEY,
// OKX_API_PASSPHRASE, and optional OKX_PROJECT_ID.
func NewClientFromEnv(opts ...Option) (*Client, error) {
	return NewClient(Credentials{
		APIKey:     os.Getenv("OKX_API_KEY"),
		SecretKey:  os.Getenv("OKX_SECRET_KEY"),
		Passphrase: os.Getenv("OKX_API_PASSPHRASE"),
		ProjectID:  os.Getenv("OKX_PROJECT_ID"),
	}, opts...)
}

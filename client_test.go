package okxdex

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newJSONResponse(statusCode int, body any) *http.Response {
	pr, pw := io.Pipe()
	go func() {
		_ = json.NewEncoder(pw).Encode(body)
		_ = pw.Close()
	}()
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       pr,
	}
}

func expectedSignature(secret, timestamp, method, requestURI, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + method + requestURI + body))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestGetDexQuoteBuildsAndSignsRequest(t *testing.T) {
	t.Parallel()

	credentials := Credentials{
		APIKey:     "test-key",
		SecretKey:  "test-secret",
		Passphrase: "test-passphrase",
		ProjectID:  "test-project",
	}
	timestamp := "2026-06-16T01:02:03.000Z"
	clock := func() time.Time {
		return time.Date(2026, 6, 16, 1, 2, 3, 0, time.UTC)
	}

	var sawRequest bool
	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		sawRequest = true
		if r.Method != http.MethodGet {
			t.Fatalf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != "/api/v6/dex/aggregator/quote" {
			t.Fatalf("path = %q", r.URL.Path)
		}

		query := r.URL.Query()
		if got := query.Get("chainIndex"); got != "1" {
			t.Fatalf("chainIndex = %q", got)
		}
		if got := query.Get("amount"); got != "1000000000000000000" {
			t.Fatalf("amount = %q", got)
		}
		if got := query.Get("fromTokenAddress"); got != "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee" {
			t.Fatalf("fromTokenAddress = %q", got)
		}
		if got := query.Get("toTokenAddress"); got != "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48" {
			t.Fatalf("toTokenAddress = %q", got)
		}
		if got := query.Get("swapMode"); got != "exactIn" {
			t.Fatalf("swapMode = %q", got)
		}

		if got := r.Header.Get("OK-ACCESS-KEY"); got != credentials.APIKey {
			t.Fatalf("OK-ACCESS-KEY = %q", got)
		}
		if got := r.Header.Get("OK-ACCESS-TIMESTAMP"); got != timestamp {
			t.Fatalf("OK-ACCESS-TIMESTAMP = %q", got)
		}
		if got := r.Header.Get("OK-ACCESS-PASSPHRASE"); got != credentials.Passphrase {
			t.Fatalf("OK-ACCESS-PASSPHRASE = %q", got)
		}
		if got := r.Header.Get("OK-ACCESS-PROJECT"); got != credentials.ProjectID {
			t.Fatalf("OK-ACCESS-PROJECT = %q", got)
		}

		wantSign := expectedSignature(credentials.SecretKey, timestamp, http.MethodGet, r.URL.RequestURI(), "")
		if got := r.Header.Get("OK-ACCESS-SIGN"); got != wantSign {
			t.Fatalf("OK-ACCESS-SIGN = %q, want %q", got, wantSign)
		}

		return newJSONResponse(http.StatusOK, map[string]any{
			"code": "0",
			"msg":  "",
			"data": []map[string]any{{"routerResult": map[string]any{}}},
		}), nil
	})}

	client, err := NewClientWithResponses(
		"https://example.test",
		WithHTTPClient(httpClient),
		WithRequestEditorFn(OKXAuthEditor(credentials, WithClock(clock))),
	)
	if err != nil {
		t.Fatal(err)
	}

	swapMode := GetDexQuoteParamsSwapModeExactIn
	out, err := client.GetDexQuoteWithResponse(context.Background(), &GetDexQuoteParams{
		ChainIndex:       "1",
		Amount:           "1000000000000000000",
		FromTokenAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		ToTokenAddress:   "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
		SwapMode:         &swapMode,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !sawRequest {
		t.Fatal("client did not send request")
	}
	if out.JSON200 == nil || out.JSON200.Code != "0" {
		t.Fatalf("response = %#v", out.JSON200)
	}
}

func TestPostBodyIsIncludedInSignature(t *testing.T) {
	t.Parallel()

	credentials := Credentials{
		APIKey:     "test-key",
		SecretKey:  "test-secret",
		Passphrase: "test-passphrase",
	}
	timestamp := "2026-06-16T01:02:03.000Z"
	clock := func() time.Time {
		return time.Date(2026, 6, 16, 1, 2, 3, 0, time.UTC)
	}

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/api/v6/dex/pre-transaction/gas-limit" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Fatalf("content-type = %q", got)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		bodyText := string(body)
		if !strings.Contains(bodyText, `"chainIndex":"1"`) {
			t.Fatalf("body = %q", bodyText)
		}

		wantSign := expectedSignature(credentials.SecretKey, timestamp, http.MethodPost, r.URL.RequestURI(), bodyText)
		if got := r.Header.Get("OK-ACCESS-SIGN"); got != wantSign {
			t.Fatalf("OK-ACCESS-SIGN = %q, want %q", got, wantSign)
		}

		return newJSONResponse(http.StatusOK, map[string]any{
			"code": "0",
			"msg":  "",
			"data": []map[string]string{{"gasLimit": "21000"}},
		}), nil
	})}

	client, err := NewClientWithResponses(
		"https://example.test",
		WithHTTPClient(httpClient),
		WithRequestEditorFn(OKXAuthEditor(credentials, WithClock(clock))),
	)
	if err != nil {
		t.Fatal(err)
	}

	txAmount := "0"
	out, err := client.GetGasLimitWithResponse(context.Background(), GasLimitRequest{
		ChainIndex:  "1",
		FromAddress: "0x0000000000000000000000000000000000000001",
		ToAddress:   "0x0000000000000000000000000000000000000002",
		TXAmount:    &txAmount,
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.JSON200 == nil || out.JSON200.Code != "0" {
		t.Fatalf("response = %#v", out.JSON200)
	}
}

func TestOKXAuthEditorRejectsMissingCredentials(t *testing.T) {
	t.Parallel()

	client, err := NewClientWithResponses(
		"https://example.test",
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			t.Fatal("request should not be sent")
			return nil, nil
		})}),
		WithRequestEditorFn(OKXAuthEditor(Credentials{})),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetBalanceSupportedChainsWithResponse(context.Background())
	if err == nil || !strings.Contains(err.Error(), "APIKey") {
		t.Fatalf("err = %v", err)
	}
}

func TestNon2xxResponseIsReturned(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return newJSONResponse(http.StatusBadRequest, map[string]string{"msg": "invalid request"}), nil
	})}

	client, err := NewClientWithResponses("https://example.test", WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.GetBalanceSupportedChainsWithResponse(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode() != http.StatusBadRequest {
		t.Fatalf("status = %d", resp.StatusCode())
	}
	if !strings.Contains(string(resp.Body), "invalid request") {
		t.Fatalf("body = %q", resp.Body)
	}
}

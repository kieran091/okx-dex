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

func TestDEXQuoteSignsGETWithQuery(t *testing.T) {
	fixed := time.Date(2026, 5, 16, 1, 2, 3, 456000000, time.UTC)
	var gotPath string
	var gotSign string
	var gotProject string

	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotPath = r.URL.RequestURI()
		gotSign = r.Header.Get("OK-ACCESS-SIGN")
		gotProject = r.Header.Get("OK-ACCESS-PROJECT")
		if r.Header.Get("OK-ACCESS-KEY") != "key" {
			t.Fatalf("missing api key header")
		}
		if r.Header.Get("OK-ACCESS-PASSPHRASE") != "pass" {
			t.Fatalf("missing passphrase header")
		}
		if r.Header.Get("OK-ACCESS-TIMESTAMP") != "2026-05-16T01:02:03.456Z" {
			t.Fatalf("unexpected timestamp %q", r.Header.Get("OK-ACCESS-TIMESTAMP"))
		}
		return jsonResponse(`{"code":"0","msg":"","data":[{"chainIndex":"1","fromTokenAmount":"100","toTokenAmount":"99"}]}`), nil
	})

	client := mustTestClient(t, fixed, transport)
	resp, err := client.DEX.Quote(context.Background(), QuoteRequest{
		ChainIndex:       "1",
		Amount:           "100",
		SwapMode:         "exactIn",
		FromTokenAddress: "0xeeee",
		ToTokenAddress:   "0xa0b8",
		DirectRoute:      Bool(false),
	})
	if err != nil {
		t.Fatalf("Quote returned error: %v", err)
	}
	if resp.Data.ToTokenAmount != "99" {
		t.Fatalf("unexpected parsed quote: %+v", resp.Data)
	}
	wantPath := "/api/v6/dex/aggregator/quote?amount=100&chainIndex=1&directRoute=false&fromTokenAddress=0xeeee&swapMode=exactIn&toTokenAddress=0xa0b8"
	if gotPath != wantPath {
		t.Fatalf("path mismatch\nwant %s\ngot  %s", wantPath, gotPath)
	}
	wantSign := testSign("2026-05-16T01:02:03.456ZGET"+wantPath, "secret")
	if gotSign != wantSign {
		t.Fatalf("signature mismatch\nwant %s\ngot  %s", wantSign, gotSign)
	}
	if gotProject != "project" {
		t.Fatalf("project header mismatch: %q", gotProject)
	}
}

func TestOnchainGasLimitSignsPOSTWithRawBody(t *testing.T) {
	fixed := time.Date(2026, 5, 16, 1, 2, 3, 456000000, time.UTC)
	var gotBody []byte
	var gotSign string

	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var err error
		gotBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		gotSign = r.Header.Get("OK-ACCESS-SIGN")
		return jsonResponse(`{"code":"0","msg":"","data":[{"gasLimit":"652683"}]}`), nil
	})

	client := mustTestClient(t, fixed, transport)
	resp, err := client.Onchain.GasLimit(context.Background(), GasLimitRequest{
		ChainIndex:  "1",
		FromAddress: "0xfrom",
		ToAddress:   "0xto",
		TxAmount:    "0",
		ExtJSON: map[string]any{
			"inputData": "0xabc",
		},
	})
	if err != nil {
		t.Fatalf("GasLimit returned error: %v", err)
	}
	if resp.Data.GasLimit != "652683" {
		t.Fatalf("unexpected gas limit: %+v", resp.Data)
	}
	wantBody := `{"chainIndex":"1","fromAddress":"0xfrom","toAddress":"0xto","txAmount":"0","extJson":{"inputData":"0xabc"}}`
	if string(gotBody) != wantBody {
		t.Fatalf("body mismatch\nwant %s\ngot  %s", wantBody, string(gotBody))
	}
	wantSign := testSign("2026-05-16T01:02:03.456ZPOST/api/v6/dex/pre-transaction/gas-limit"+wantBody, "secret")
	if gotSign != wantSign {
		t.Fatalf("signature mismatch\nwant %s\ngot  %s", wantSign, gotSign)
	}
}

func TestAPIErrorSkipsSuccessfulDecode(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(`{"code":"81001","msg":"Incorrect parameter","data":{}}`), nil
	})

	client := mustTestClient(t, time.Now(), transport)
	resp, err := client.DEX.Tokens(context.Background(), TokensRequest{ChainIndex: "1"})
	if err == nil {
		t.Fatal("expected API error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected APIError, got %T", err)
	}
	if apiErr.Code != "81001" || apiErr.Msg != "Incorrect parameter" {
		t.Fatalf("unexpected api error: %+v", apiErr)
	}
	if resp == nil || resp.Code != "81001" {
		t.Fatalf("expected response envelope, got %+v", resp)
	}
}

func TestFlexibleUnmarshal(t *testing.T) {
	var gas GasPrice
	if err := json.Unmarshal([]byte(`{"eip1599Protocol":{"baseFee":"1"}}`), &gas); err != nil {
		t.Fatal(err)
	}
	if gas.EIP1559Protocol.BaseFee != "1" {
		t.Fatalf("expected eip1599Protocol fallback, got %+v", gas)
	}

	var status SwapTransactionStatus
	if err := json.Unmarshal([]byte(`{"fromTokenDetails":{"symbol":"USDC"},"toTokenDetails":[{"symbol":"ETH"}],"referalAmount":"1"}`), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.FromTokenDetails) != 1 || status.FromTokenDetails[0].Symbol != "USDC" {
		t.Fatalf("unexpected from token details: %+v", status.FromTokenDetails)
	}
	if len(status.ToTokenDetails) != 1 || status.ToTokenDetails[0].Symbol != "ETH" {
		t.Fatalf("unexpected to token details: %+v", status.ToTokenDetails)
	}
	if status.ReferralAmount != "1" {
		t.Fatalf("unexpected referral amount: %q", status.ReferralAmount)
	}
}

func mustTestClient(t *testing.T, fixed time.Time, transport http.RoundTripper) *Client {
	t.Helper()
	client, err := NewClient(Credentials{
		APIKey:     "key",
		SecretKey:  "secret",
		Passphrase: "pass",
		ProjectID:  "project",
	}, WithBaseURL("https://example.test"), WithHTTPClient(&http.Client{Transport: transport}), WithClock(func() time.Time { return fixed }))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testSign(message, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

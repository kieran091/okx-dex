# OKX DEX Go SDK

Go SDK generated from the local `openapi.yaml` for OKX OnchainOS REST APIs. WebSocket APIs are intentionally excluded.

Included API groups:

- Wallet API
- Trade API
- Market API

## Install

```bash
go get github.com/kieran091/okxdex
```

## Authentication

Use `NewClientWithCredentials` to create an `oapi-codegen` response client with OKX signing enabled:

```go
client, err := okxdex.NewClientWithCredentials(
	okxdex.ProductionURL,
	okxdex.Credentials{
		APIKey:     "your-api-key",
		SecretKey:  "your-secret-key",
		Passphrase: "your-passphrase",
		ProjectID:  "your-project-id",
	},
)
```

Or load credentials from environment variables:

```go
client, err := okxdex.NewClientWithEnv(okxdex.ProductionURL)
```

Environment variables:

- `OKX_API_KEY`
- `OKX_SECRET_KEY`
- `OKX_API_PASSPHRASE`
- `OKX_PROJECT_ID` optional

## Examples

```go
ctx := context.Background()

swapMode := okxdex.GetDexQuoteParamsSwapModeExactIn
quote, err := client.GetDexQuoteWithResponse(ctx, &okxdex.GetDexQuoteParams{
	ChainIndex:       "1",
	Amount:           "1000000000000000000",
	FromTokenAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	ToTokenAddress:   "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
	SwapMode:         &swapMode,
})
if err != nil {
	// handle transport or request-building error
}
if quote.JSON200 == nil || quote.JSON200.Code != "0" {
	// inspect quote.StatusCode() and quote.Body
}
fmt.Println(quote.JSON200.Data)
```

```go
txAmount := "0"
inputData := "0x..."
gasLimit, err := client.GetGasLimitWithResponse(ctx, okxdex.GasLimitRequest{
	ChainIndex:  "1",
	FromAddress: "0xYourWallet",
	ToAddress:   "0xRouterOrToken",
	TXAmount:    &txAmount,
	ExtJSON: &okxdex.GasLimitRequest_ExtJSON{
		InputData: &inputData,
	},
})
```

```go
balances, err := client.GetAllTokenBalancesByAddressWithResponse(ctx, &okxdex.GetAllTokenBalancesByAddressParams{
	Address: "0xYourWallet",
	Chains:  "1,56",
})
```

## Regenerate

```bash
go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
go test ./...
```

`options.go` contains the small handwritten layer for OKX authentication and convenience constructors. `client.gen.go` is generated and should not be edited manually.

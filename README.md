# OKX DEX Go SDK

Go SDK for the OKX OnchainOS DEX APIs documented in `llms.md` and `llm-full.txt`.

Implemented API groups:

- Wallet API: balance, onchain gateway, transaction history
- Trade DEX API: supported chains, tokens, liquidity, approve transaction, quote, Solana swap instructions, swap, transaction status
- Trade Onchain Gateway API: supported chains, gas price, gas limit, simulate, broadcast, orders

## Install

```bash
go get github.com/kieran091/okxdex
```

## Authentication

The client signs requests with:

- `OK-ACCESS-KEY`
- `OK-ACCESS-SIGN`
- `OK-ACCESS-TIMESTAMP`
- `OK-ACCESS-PASSPHRASE`
- `OK-ACCESS-PROJECT` when `ProjectID` is configured

```go
client, err := okxdex.NewClient(okxdex.Credentials{
	APIKey:     "your-api-key",
	SecretKey:  "your-secret-key",
	Passphrase: "your-passphrase",
	ProjectID:  "your-project-id",
})
```

Or from environment variables:

```go
client, err := okxdex.NewClientFromEnv()
```

Environment variables:

- `OKX_API_KEY`
- `OKX_SECRET_KEY`
- `OKX_API_PASSPHRASE`
- `OKX_PROJECT_ID` optional

## Examples

```go
ctx := context.Background()

quote, err := client.DEX.Quote(ctx, okxdex.QuoteRequest{
	ChainIndex:       "1",
	Amount:           "1000000000000000000",
	SwapMode:         "exactIn",
	FromTokenAddress: "0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	ToTokenAddress:   "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
})
if err != nil {
	// handle *okxdex.APIError or *okxdex.HTTPError
}
fmt.Println(quote.Data.ToTokenAmount)
```

```go
gasLimit, err := client.Onchain.GasLimit(ctx, okxdex.GasLimitRequest{
	ChainIndex:  "1",
	FromAddress: "0xYourWallet",
	ToAddress:   "0xRouterOrToken",
	TxAmount:    "0",
	ExtJSON: map[string]any{
		"inputData": "0x...",
	},
})
```

```go
balances, err := client.Wallet.Balance.AllTokenBalances(ctx, okxdex.AllTokenBalancesRequest{
	Address: "0xYourWallet",
	Chains:  "1,56",
})
```

## Notes

Some examples in the source documentation have minor inconsistencies. This SDK follows the v6 request URLs from the API parameter sections, for example `POST /api/v6/dex/balance/token-balances-by-address`.


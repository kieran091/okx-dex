package okxdex

const (
	endpointBalanceSupportedChains = "/api/v6/dex/balance/supported/chain"
	endpointBalanceTotalValue      = "/api/v6/dex/balance/total-value-by-address"
	endpointBalanceAllTokens       = "/api/v6/dex/balance/all-token-balances-by-address"
	endpointBalanceTokenBalances   = "/api/v6/dex/balance/token-balances-by-address"

	endpointPreTransactionSupportedChains = "/api/v6/dex/pre-transaction/supported/chain"
	endpointPreTransactionGasPrice        = "/api/v6/dex/pre-transaction/gas-price"
	endpointPreTransactionGasLimit        = "/api/v6/dex/pre-transaction/gas-limit"
	endpointPreTransactionSimulate        = "/api/v6/dex/pre-transaction/simulate"
	endpointPreTransactionBroadcast       = "/api/v6/dex/pre-transaction/broadcast-transaction"
	endpointPostTransactionOrders         = "/api/v6/dex/post-transaction/orders"

	endpointTransactionsByAddress = "/api/v6/dex/post-transaction/transactions-by-address"
	endpointTransactionDetail     = "/api/v6/dex/post-transaction/transaction-detail-by-txhash"

	endpointDEXSupportedChains   = "/api/v6/dex/aggregator/supported/chain"
	endpointDEXAllTokens         = "/api/v6/dex/aggregator/all-tokens"
	endpointDEXLiquidity         = "/api/v6/dex/aggregator/get-liquidity"
	endpointDEXApprove           = "/api/v6/dex/aggregator/approve-transaction"
	endpointDEXQuote             = "/api/v6/dex/aggregator/quote"
	endpointDEXSwapInstruction   = "/api/v6/dex/aggregator/swap-instruction"
	endpointDEXSwap              = "/api/v6/dex/aggregator/swap"
	endpointDEXTransactionStatus = "/api/v6/dex/aggregator/history"
)

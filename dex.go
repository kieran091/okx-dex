package okxdex

import "context"

// DEXService implements the OKX DEX swap API.
type DEXService struct {
	client *Client
}

type SupportedChainsRequest struct {
	ChainIndex string `url:"chainIndex,omitempty"`
}

type TokensRequest struct {
	ChainIndex string `url:"chainIndex"`
}

type LiquidityRequest struct {
	ChainIndex string `url:"chainIndex"`
}

type ApproveTransactionRequest struct {
	ChainIndex           string `url:"chainIndex"`
	TokenContractAddress string `url:"tokenContractAddress"`
	ApproveAmount        string `url:"approveAmount"`
}

type QuoteRequest struct {
	ChainIndex                   string `url:"chainIndex"`
	Amount                       string `url:"amount"`
	SwapMode                     string `url:"swapMode,omitempty"`
	FromTokenAddress             string `url:"fromTokenAddress"`
	ToTokenAddress               string `url:"toTokenAddress"`
	DEXIDs                       string `url:"dexIds,omitempty"`
	DirectRoute                  *bool  `url:"directRoute,omitempty"`
	SingleRouteOnly              *bool  `url:"singleRouteOnly,omitempty"`
	SinglePoolPerHop             *bool  `url:"singlePoolPerHop,omitempty"`
	PriceImpactProtectionPercent string `url:"priceImpactProtectionPercent,omitempty"`
	FeePercent                   string `url:"feePercent,omitempty"`
}

type SwapInstructionRequest struct {
	ChainIndex                     string `url:"chainIndex"`
	Amount                         string `url:"amount"`
	FromTokenAddress               string `url:"fromTokenAddress"`
	ToTokenAddress                 string `url:"toTokenAddress"`
	UserWalletAddress              string `url:"userWalletAddress"`
	SlippagePercent                string `url:"slippagePercent"`
	AutoSlippage                   *bool  `url:"autoSlippage,omitempty"`
	MaxAutoSlippagePercent         string `url:"maxAutoSlippagePercent,omitempty"`
	SwapReceiverAddress            string `url:"swapReceiverAddress,omitempty"`
	FeePercent                     string `url:"feePercent,omitempty"`
	FromTokenReferrerWalletAddress string `url:"fromTokenReferrerWalletAddress,omitempty"`
	ToTokenReferrerWalletAddress   string `url:"toTokenReferrerWalletAddress,omitempty"`
	PositiveSlippagePercent        string `url:"positiveSlippagePercent,omitempty"`
	PositiveSlippageFeeAddress     string `url:"positiveSlippageFeeAddress,omitempty"`
	DEXIDs                         string `url:"dexIds,omitempty"`
	ExcludeDEXIDs                  string `url:"excludeDexIds,omitempty"`
	DisableRFQ                     *bool  `url:"disableRFQ,omitempty"`
	DirectRoute                    *bool  `url:"directRoute,omitempty"`
	SingleRouteOnly                *bool  `url:"singleRouteOnly,omitempty"`
	SinglePoolPerHop               *bool  `url:"singlePoolPerHop,omitempty"`
	PriceImpactProtectionPercent   string `url:"priceImpactProtectionPercent,omitempty"`
	UseTokenLedger                 *bool  `url:"useTokenLedger,omitempty"`
	ComputeUnitPrice               string `url:"computeUnitPrice,omitempty"`
	ComputeUnitLimit               string `url:"computeUnitLimit,omitempty"`
}

type SwapRequest struct {
	ChainIndex                     string `url:"chainIndex,omitempty"`
	Amount                         string `url:"amount"`
	SwapMode                       string `url:"swapMode,omitempty"`
	FromTokenAddress               string `url:"fromTokenAddress"`
	ToTokenAddress                 string `url:"toTokenAddress"`
	SlippagePercent                string `url:"slippagePercent"`
	UserWalletAddress              string `url:"userWalletAddress"`
	ApproveTransaction             *bool  `url:"approveTransaction,omitempty"`
	ApproveAmount                  string `url:"approveAmount,omitempty"`
	SwapReceiverAddress            string `url:"swapReceiverAddress,omitempty"`
	FeePercent                     string `url:"feePercent,omitempty"`
	FromTokenReferrerWalletAddress string `url:"fromTokenReferrerWalletAddress,omitempty"`
	ToTokenReferrerWalletAddress   string `url:"toTokenReferrerWalletAddress,omitempty"`
	PositiveSlippagePercent        string `url:"positiveSlippagePercent,omitempty"`
	PositiveSlippageFeeAddress     string `url:"positiveSlippageFeeAddress,omitempty"`
	GasLimit                       string `url:"gasLimit,omitempty"`
	GasLevel                       string `url:"gasLevel,omitempty"`
	ComputeUnitPrice               string `url:"computeUnitPrice,omitempty"`
	ComputeUnitLimit               string `url:"computeUnitLimit,omitempty"`
	Tips                           string `url:"tips,omitempty"`
	DEXIDs                         string `url:"dexIds,omitempty"`
	ExcludeDEXIDs                  string `url:"excludeDexIds,omitempty"`
	DisableRFQ                     *bool  `url:"disableRFQ,omitempty"`
	DirectRoute                    *bool  `url:"directRoute,omitempty"`
	SingleRouteOnly                *bool  `url:"singleRouteOnly,omitempty"`
	SinglePoolPerHop               *bool  `url:"singlePoolPerHop,omitempty"`
	PriceImpactProtectionPercent   string `url:"priceImpactProtectionPercent,omitempty"`
	CallDataMemo                   string `url:"callDataMemo,omitempty"`
	AutoSlippage                   *bool  `url:"autoSlippage,omitempty"`
	MaxAutoSlippagePercent         string `url:"maxAutoSlippagePercent,omitempty"`
}

type SwapStatusRequest struct {
	ChainIndex      string `url:"chainIndex"`
	TxHash          string `url:"txHash"`
	IsFromMyProject *bool  `url:"isFromMyProject,omitempty"`
}

func (s *DEXService) SupportedChains(ctx context.Context, req SupportedChainsRequest) (*APIResponse[[]DEXChain], error) {
	return doAPI[[]DEXChain](s.client, ctx, "GET", endpointDEXSupportedChains, req, nil)
}

func (s *DEXService) Tokens(ctx context.Context, req TokensRequest) (*APIResponse[[]TokenInfo], error) {
	return doAPI[[]TokenInfo](s.client, ctx, "GET", endpointDEXAllTokens, req, nil)
}

func (s *DEXService) Liquidity(ctx context.Context, req LiquidityRequest) (*APIResponse[[]LiquiditySource], error) {
	return doAPI[[]LiquiditySource](s.client, ctx, "GET", endpointDEXLiquidity, req, nil)
}

func (s *DEXService) ApproveTransaction(ctx context.Context, req ApproveTransactionRequest) (*APIResponse[ApproveTransaction], error) {
	return doAPISingle[ApproveTransaction](s.client, ctx, "GET", endpointDEXApprove, req, nil)
}

func (s *DEXService) Quote(ctx context.Context, req QuoteRequest) (*APIResponse[Quote], error) {
	return doAPISingle[Quote](s.client, ctx, "GET", endpointDEXQuote, req, nil)
}

func (s *DEXService) SolanaSwapInstructions(ctx context.Context, req SwapInstructionRequest) (*APIResponse[SolanaSwapInstructions], error) {
	return doAPISingle[SolanaSwapInstructions](s.client, ctx, "GET", endpointDEXSwapInstruction, req, nil)
}

func (s *DEXService) Swap(ctx context.Context, req SwapRequest) (*APIResponse[SwapResult], error) {
	return doAPISingle[SwapResult](s.client, ctx, "GET", endpointDEXSwap, req, nil)
}

func (s *DEXService) TransactionStatus(ctx context.Context, req SwapStatusRequest) (*APIResponse[SwapTransactionStatus], error) {
	return doAPISingle[SwapTransactionStatus](s.client, ctx, "GET", endpointDEXTransactionStatus, req, nil)
}

package okxdex

import "context"

// WalletService groups Wallet API modules.
type WalletService struct {
	client *Client

	Balance   *BalanceService
	Onchain   *OnchainGatewayService
	TxHistory *TxHistoryService
}

// BalanceService implements the Wallet Check Balance API.
type BalanceService struct {
	client *Client
}

type TotalValueRequest struct {
	Address          string `url:"address"`
	Chains           string `url:"chains"`
	AssetType        string `url:"assetType,omitempty"`
	ExcludeRiskToken *bool  `url:"excludeRiskToken,omitempty"`
}

type AllTokenBalancesRequest struct {
	Address          string `url:"address"`
	Chains           string `url:"chains"`
	ExcludeRiskToken string `url:"excludeRiskToken,omitempty"`
}

type TokenBalanceRequest struct {
	Address                string                 `json:"address"`
	TokenContractAddresses []TokenContractAddress `json:"tokenContractAddresses"`
	ExcludeRiskToken       string                 `json:"excludeRiskToken,omitempty"`
}

type TokenContractAddress struct {
	ChainIndex           string `json:"chainIndex"`
	TokenContractAddress string `json:"tokenContractAddress"`
}

func (s *BalanceService) SupportedChains(ctx context.Context) (*APIResponse[[]Chain], error) {
	return doAPI[[]Chain](s.client, ctx, "GET", endpointBalanceSupportedChains, nil, nil)
}

func (s *BalanceService) TotalValue(ctx context.Context, req TotalValueRequest) (*APIResponse[TotalValue], error) {
	return doAPISingle[TotalValue](s.client, ctx, "GET", endpointBalanceTotalValue, req, nil)
}

func (s *BalanceService) AllTokenBalances(ctx context.Context, req AllTokenBalancesRequest) (*APIResponse[TokenBalances], error) {
	return doAPISingle[TokenBalances](s.client, ctx, "GET", endpointBalanceAllTokens, req, nil)
}

func (s *BalanceService) TokenBalances(ctx context.Context, req TokenBalanceRequest) (*APIResponse[TokenBalances], error) {
	return doAPISingle[TokenBalances](s.client, ctx, "POST", endpointBalanceTokenBalances, nil, req)
}

// TxHistoryService implements the Wallet Transaction History API.
type TxHistoryService struct {
	client *Client
}

type TransactionHistoryRequest struct {
	Address              string `url:"address"`
	Chains               string `url:"chains,omitempty"`
	TokenContractAddress string `url:"tokenContractAddress,omitempty"`
	Begin                string `url:"begin,omitempty"`
	End                  string `url:"end,omitempty"`
	Cursor               string `url:"cursor,omitempty"`
	Limit                string `url:"limit,omitempty"`
}

type TransactionDetailRequest struct {
	ChainIndex string `url:"chainIndex"`
	TxHash     string `url:"txHash"`
	IType      string `url:"itype,omitempty"`
}

func (s *TxHistoryService) SupportedChains(ctx context.Context) (*APIResponse[[]Chain], error) {
	return doAPI[[]Chain](s.client, ctx, "GET", endpointBalanceSupportedChains, nil, nil)
}

func (s *TxHistoryService) HistoryByAddress(ctx context.Context, req TransactionHistoryRequest) (*APIResponse[TransactionHistoryPage], error) {
	return doAPISingle[TransactionHistoryPage](s.client, ctx, "GET", endpointTransactionsByAddress, req, nil)
}

func (s *TxHistoryService) TransactionDetail(ctx context.Context, req TransactionDetailRequest) (*APIResponse[TransactionDetail], error) {
	return doAPISingle[TransactionDetail](s.client, ctx, "GET", endpointTransactionDetail, req, nil)
}

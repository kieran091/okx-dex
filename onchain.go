package okxdex

import "context"

// OnchainGatewayService implements the Transaction/Onchain Gateway API.
type OnchainGatewayService struct {
	client *Client
}

type GasPriceRequest struct {
	ChainIndex string `url:"chainIndex"`
}

type GasLimitRequest struct {
	ChainIndex  string         `json:"chainIndex"`
	FromAddress string         `json:"fromAddress"`
	ToAddress   string         `json:"toAddress"`
	TxAmount    string         `json:"txAmount,omitempty"`
	ExtJSON     map[string]any `json:"extJson,omitempty"`
}

type SimulateRequest struct {
	FromAddress string         `json:"fromAddress"`
	ToAddress   string         `json:"toAddress"`
	ChainIndex  string         `json:"chainIndex"`
	TxAmount    string         `json:"txAmount,omitempty"`
	ExtJSON     map[string]any `json:"extJson"`
	PriorityFee string         `json:"priorityFee,omitempty"`
	GasPrice    string         `json:"gasPrice,omitempty"`
}

type BroadcastTransactionRequest struct {
	SignedTx   string `json:"signedTx"`
	ChainIndex string `json:"chainIndex"`
	Address    string `json:"address"`
	ExtraData  string `json:"extraData,omitempty"`
}

type OrdersRequest struct {
	Address    string `url:"address"`
	ChainIndex string `url:"chainIndex"`
	TxStatus   string `url:"txStatus,omitempty"`
	OrderID    string `url:"orderId,omitempty"`
	Cursor     string `url:"cursor,omitempty"`
	Limit      string `url:"limit,omitempty"`
}

func (s *OnchainGatewayService) SupportedChains(ctx context.Context) (*APIResponse[[]Chain], error) {
	return doAPI[[]Chain](s.client, ctx, "GET", endpointPreTransactionSupportedChains, nil, nil)
}

func (s *OnchainGatewayService) GasPrice(ctx context.Context, req GasPriceRequest) (*APIResponse[GasPrice], error) {
	return doAPISingle[GasPrice](s.client, ctx, "GET", endpointPreTransactionGasPrice, req, nil)
}

func (s *OnchainGatewayService) GasLimit(ctx context.Context, req GasLimitRequest) (*APIResponse[GasLimit], error) {
	return doAPISingle[GasLimit](s.client, ctx, "POST", endpointPreTransactionGasLimit, nil, req)
}

func (s *OnchainGatewayService) Simulate(ctx context.Context, req SimulateRequest) (*APIResponse[Simulation], error) {
	return doAPISingle[Simulation](s.client, ctx, "POST", endpointPreTransactionSimulate, nil, req)
}

func (s *OnchainGatewayService) BroadcastTransaction(ctx context.Context, req BroadcastTransactionRequest) (*APIResponse[BroadcastResult], error) {
	return doAPISingle[BroadcastResult](s.client, ctx, "POST", endpointPreTransactionBroadcast, nil, req)
}

func (s *OnchainGatewayService) Orders(ctx context.Context, req OrdersRequest) (*APIResponse[OrderPage], error) {
	return doAPISingle[OrderPage](s.client, ctx, "GET", endpointPostTransactionOrders, req, nil)
}

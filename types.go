package okxdex

import "encoding/json"

type Chain struct {
	Name       string `json:"name,omitempty"`
	LogoURL    string `json:"logoUrl,omitempty"`
	ShortName  string `json:"shortName,omitempty"`
	ChainIndex string `json:"chainIndex,omitempty"`
}

type DEXChain struct {
	ChainIndex             string `json:"chainIndex,omitempty"`
	ChainName              string `json:"chainName,omitempty"`
	DEXTokenApproveAddress string `json:"dexTokenApproveAddress,omitempty"`
}

type TokenInfo struct {
	Decimals             string `json:"decimals,omitempty"`
	TokenContractAddress string `json:"tokenContractAddress,omitempty"`
	TokenLogoURL         string `json:"tokenLogoUrl,omitempty"`
	TokenName            string `json:"tokenName,omitempty"`
	TokenSymbol          string `json:"tokenSymbol,omitempty"`
}

type LiquiditySource struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Logo string `json:"logo,omitempty"`
}

type TokenAsset struct {
	ChainIndex           string `json:"chainIndex,omitempty"`
	TokenContractAddress string `json:"tokenContractAddress,omitempty"`
	Address              string `json:"address,omitempty"`
	Symbol               string `json:"symbol,omitempty"`
	Balance              string `json:"balance,omitempty"`
	RawBalance           string `json:"rawBalance,omitempty"`
	TokenPrice           string `json:"tokenPrice,omitempty"`
	IsRiskToken          bool   `json:"isRiskToken,omitempty"`
}

type TokenBalances struct {
	TokenAssets []TokenAsset `json:"tokenAssets,omitempty"`
}

type TotalValue struct {
	TotalValue string `json:"totalValue,omitempty"`
}

type GasPrice struct {
	Normal          string          `json:"normal,omitempty"`
	Min             string          `json:"min,omitempty"`
	Max             string          `json:"max,omitempty"`
	SupportEIP1559  bool            `json:"supportEip1559,omitempty"`
	EIP1559Protocol EIP1559         `json:"eip1559Protocol,omitempty"`
	EIP1599Protocol EIP1559         `json:"eip1599Protocol,omitempty"`
	PriorityFee     PriorityFees    `json:"priorityFee,omitempty"`
	Raw             json.RawMessage `json:"-"`
}

func (g *GasPrice) UnmarshalJSON(data []byte) error {
	type alias GasPrice
	var out alias
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	if out.EIP1559Protocol == (EIP1559{}) {
		out.EIP1559Protocol = out.EIP1599Protocol
	}
	out.Raw = append(out.Raw[:0], data...)
	*g = GasPrice(out)
	return nil
}

type EIP1559 struct {
	SuggestBaseFee     string `json:"suggestBaseFee,omitempty"`
	BaseFee            string `json:"baseFee,omitempty"`
	ProposePriorityFee string `json:"proposePriorityFee,omitempty"`
	SafePriorityFee    string `json:"safePriorityFee,omitempty"`
	FastPriorityFee    string `json:"fastPriorityFee,omitempty"`
}

type PriorityFees struct {
	ProposePriorityFee string `json:"proposePriorityFee,omitempty"`
	SafePriorityFee    string `json:"safePriorityFee,omitempty"`
	FastPriorityFee    string `json:"fastPriorityFee,omitempty"`
	ExtremePriorityFee string `json:"extremePriorityFee,omitempty"`
}

type GasLimit struct {
	GasLimit string `json:"gasLimit,omitempty"`
}

type BroadcastResult struct {
	OrderID string `json:"orderId,omitempty"`
	TxHash  string `json:"txHash,omitempty"`
}

type OrderPage struct {
	Cursor string  `json:"cursor,omitempty"`
	Orders []Order `json:"orders,omitempty"`
}

type Order struct {
	ChainIndex  string `json:"chainIndex,omitempty"`
	Address     string `json:"address,omitempty"`
	OrderID     string `json:"orderId,omitempty"`
	TxStatus    string `json:"txStatus,omitempty"`
	TxStatusAlt string `json:"txstatus,omitempty"`
	FailReason  string `json:"failReason,omitempty"`
	TxHash      string `json:"txHash,omitempty"`
}

func (o *Order) UnmarshalJSON(data []byte) error {
	type alias Order
	var out alias
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	if out.TxStatus == "" {
		out.TxStatus = out.TxStatusAlt
	}
	*o = Order(out)
	return nil
}

type Simulation struct {
	Intention   string        `json:"intention,omitempty"`
	AssetChange []AssetChange `json:"assetChange,omitempty"`
	GasUsed     string        `json:"gasUsed,omitempty"`
	FailReason  string        `json:"failReason,omitempty"`
	Risks       []Risk        `json:"risks,omitempty"`
}

type AssetChange struct {
	AssetType string      `json:"assetType,omitempty"`
	Name      string      `json:"name,omitempty"`
	Symbol    string      `json:"symbol,omitempty"`
	Decimals  json.Number `json:"decimals,omitempty"`
	Address   string      `json:"address,omitempty"`
	ImageURL  string      `json:"imageUrl,omitempty"`
	RawValue  string      `json:"rawValue,omitempty"`
}

type Risk struct {
	Address     string `json:"address,omitempty"`
	AddressType string `json:"addressType,omitempty"`
}

type ApproveTransaction struct {
	Data               string `json:"data,omitempty"`
	DEXContractAddress string `json:"dexContractAddress,omitempty"`
	GasLimit           string `json:"gasLimit,omitempty"`
	GasPrice           string `json:"gasPrice,omitempty"`
}

type DEXToken struct {
	TokenContractAddress string `json:"tokenContractAddress,omitempty"`
	TokenSymbol          string `json:"tokenSymbol,omitempty"`
	TokenUnitPrice       string `json:"tokenUnitPrice,omitempty"`
	Decimal              string `json:"decimal,omitempty"`
	IsHoneyPot           bool   `json:"isHoneyPot,omitempty"`
	TaxRate              string `json:"taxRate,omitempty"`
}

type DEXProtocol struct {
	DEXName string `json:"dexName,omitempty"`
	Percent string `json:"percent,omitempty"`
}

type DEXRouter struct {
	Router         string      `json:"router,omitempty"`
	DEXProtocol    DEXProtocol `json:"dexProtocol,omitempty"`
	FromTokenIndex string      `json:"fromTokenIndex,omitempty"`
	FromToken      DEXToken    `json:"fromToken,omitempty"`
	ToTokenIndex   string      `json:"toTokenIndex,omitempty"`
	ToToken        DEXToken    `json:"toToken,omitempty"`
	DEXName        string      `json:"dexName,omitempty"`
	DEXLogo        string      `json:"dexLogo,omitempty"`
	TradeFee       string      `json:"tradeFee,omitempty"`
	AmountOut      string      `json:"amountOut,omitempty"`
}

type RouterResult struct {
	ChainIndex         string      `json:"chainIndex,omitempty"`
	ContextSlot        json.Number `json:"contextSlot,omitempty"`
	SwapMode           string      `json:"swapMode,omitempty"`
	DEXRouterList      []DEXRouter `json:"dexRouterList,omitempty"`
	FromTokenAmount    string      `json:"fromTokenAmount,omitempty"`
	ToTokenAmount      string      `json:"toTokenAmount,omitempty"`
	TradeFee           string      `json:"tradeFee,omitempty"`
	EstimateGasFee     string      `json:"estimateGasFee,omitempty"`
	Router             string      `json:"router,omitempty"`
	FromToken          DEXToken    `json:"fromToken,omitempty"`
	ToToken            DEXToken    `json:"toToken,omitempty"`
	PriceImpactPercent string      `json:"priceImpactPercent,omitempty"`
}

type Quote = RouterResult

type SwapTransaction struct {
	Data                 string          `json:"data,omitempty"`
	From                 string          `json:"from,omitempty"`
	To                   string          `json:"to,omitempty"`
	Gas                  string          `json:"gas,omitempty"`
	GasPrice             string          `json:"gasPrice,omitempty"`
	MaxPriorityFeePerGas string          `json:"maxPriorityFeePerGas,omitempty"`
	Value                string          `json:"value,omitempty"`
	MaxSpendAmount       string          `json:"maxSpendAmount,omitempty"`
	MinReceiveAmount     string          `json:"minReceiveAmount,omitempty"`
	SlippagePercent      string          `json:"slippagePercent,omitempty"`
	SignatureData        json.RawMessage `json:"signatureData,omitempty"`
}

type SwapResult struct {
	RouterResult RouterResult    `json:"routerResult,omitempty"`
	Tx           SwapTransaction `json:"tx,omitempty"`
}

type SolanaSwapInstructions struct {
	AddressLookupTableAccount []string            `json:"addressLookupTableAccount,omitempty"`
	CreateTokenAccountList    []string            `json:"createTokenAccountList,omitempty"`
	InstructionLists          []SolanaInstruction `json:"instructionLists,omitempty"`
	RouterResult              RouterResult        `json:"routerResult,omitempty"`
	Tx                        SwapTransaction     `json:"tx,omitempty"`
	WSOLRentFee               json.Number         `json:"wsolRentFee,omitempty"`
	Raw                       json.RawMessage     `json:"-"`
}

func (s *SolanaSwapInstructions) UnmarshalJSON(data []byte) error {
	type alias SolanaSwapInstructions
	var out alias
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	out.Raw = append(out.Raw[:0], data...)
	*s = SolanaSwapInstructions(out)
	return nil
}

type SolanaInstruction struct {
	Data      string          `json:"data,omitempty"`
	Accounts  []SolanaAccount `json:"accounts,omitempty"`
	ProgramID string          `json:"programId,omitempty"`
}

type SolanaAccount struct {
	IsSigner   bool   `json:"isSigner,omitempty"`
	IsWritable bool   `json:"isWritable,omitempty"`
	Pubkey     string `json:"pubkey,omitempty"`
}

type SwapTransactionStatus struct {
	ChainIndex       string               `json:"chainIndex,omitempty"`
	TxHash           string               `json:"txHash,omitempty"`
	Height           string               `json:"height,omitempty"`
	TxTime           string               `json:"txTime,omitempty"`
	Status           string               `json:"status,omitempty"`
	TxType           string               `json:"txType,omitempty"`
	FromAddress      string               `json:"fromAddress,omitempty"`
	DEXRouter        string               `json:"dexRouter,omitempty"`
	ToAddress        string               `json:"toAddress,omitempty"`
	FromTokenDetails SwapTokenDetailsList `json:"fromTokenDetails,omitempty"`
	ToTokenDetails   SwapTokenDetailsList `json:"toTokenDetails,omitempty"`
	ReferralAmount   string               `json:"referralAmount,omitempty"`
	ReferalAmount    string               `json:"referalAmount,omitempty"`
	ErrorMsg         string               `json:"errorMsg,omitempty"`
	GasLimit         string               `json:"gasLimit,omitempty"`
	GasUsed          string               `json:"gasUsed,omitempty"`
	GasPrice         string               `json:"gasPrice,omitempty"`
	TxFee            string               `json:"txFee,omitempty"`
}

func (s *SwapTransactionStatus) UnmarshalJSON(data []byte) error {
	type alias SwapTransactionStatus
	var out alias
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	if out.ReferralAmount == "" {
		out.ReferralAmount = out.ReferalAmount
	}
	*s = SwapTransactionStatus(out)
	return nil
}

type SwapTokenDetails struct {
	Symbol       string `json:"symbol,omitempty"`
	Amount       string `json:"amount,omitempty"`
	TokenAddress string `json:"tokenAddress,omitempty"`
}

type SwapTokenDetailsList []SwapTokenDetails

func (l *SwapTokenDetailsList) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*l = nil
		return nil
	}
	if data[0] == '[' {
		var out []SwapTokenDetails
		if err := json.Unmarshal(data, &out); err != nil {
			return err
		}
		*l = out
		return nil
	}
	var one SwapTokenDetails
	if err := json.Unmarshal(data, &one); err != nil {
		return err
	}
	*l = []SwapTokenDetails{one}
	return nil
}

type TransactionHistoryPage struct {
	Cursor          string        `json:"cursor,omitempty"`
	TransactionList []Transaction `json:"transactionList,omitempty"`
	Transactions    []Transaction `json:"transactions,omitempty"`
}

func (p *TransactionHistoryPage) UnmarshalJSON(data []byte) error {
	type alias TransactionHistoryPage
	var out alias
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	if len(out.Transactions) == 0 && len(out.TransactionList) > 0 {
		out.Transactions = out.TransactionList
	}
	if len(out.TransactionList) == 0 && len(out.Transactions) > 0 {
		out.TransactionList = out.Transactions
	}
	*p = TransactionHistoryPage(out)
	return nil
}

type Transaction struct {
	ChainIndex           string             `json:"chainIndex,omitempty"`
	TxHash               string             `json:"txHash,omitempty"`
	IType                string             `json:"itype,omitempty"`
	MethodID             string             `json:"methodId,omitempty"`
	Nonce                string             `json:"nonce,omitempty"`
	TxTime               string             `json:"txTime,omitempty"`
	From                 []TransactionParty `json:"from,omitempty"`
	To                   []TransactionParty `json:"to,omitempty"`
	TokenContractAddress string             `json:"tokenContractAddress,omitempty"`
	Amount               string             `json:"amount,omitempty"`
	Symbol               string             `json:"symbol,omitempty"`
	TxFee                string             `json:"txFee,omitempty"`
	TxStatus             string             `json:"txStatus,omitempty"`
	HitBlacklist         bool               `json:"hitBlacklist,omitempty"`
}

type TransactionParty struct {
	Address string `json:"address,omitempty"`
	Amount  string `json:"amount,omitempty"`
}

type TransactionDetail struct {
	ChainIndex                 string                      `json:"chainIndex,omitempty"`
	Height                     string                      `json:"height,omitempty"`
	TxTime                     string                      `json:"txTime,omitempty"`
	TxHash                     string                      `json:"txhash,omitempty"`
	TxStatus                   string                      `json:"txStatus,omitempty"`
	GasLimit                   string                      `json:"gasLimit,omitempty"`
	GasUsed                    string                      `json:"gasUsed,omitempty"`
	GasPrice                   string                      `json:"gasPrice,omitempty"`
	TxFee                      string                      `json:"txFee,omitempty"`
	Nonce                      string                      `json:"nonce,omitempty"`
	Amount                     string                      `json:"amount,omitempty"`
	Symbol                     string                      `json:"symbol,omitempty"`
	MethodID                   string                      `json:"methodId,omitempty"`
	FromDetails                []TransactionInputDetail    `json:"fromDetails,omitempty"`
	ToDetails                  []TransactionOutputDetail   `json:"toDetails,omitempty"`
	InternalTransactionDetails []InternalTransactionDetail `json:"internalTransactionDetails,omitempty"`
	TokenTransferDetails       []TokenTransferDetail       `json:"tokenTransferDetails,omitempty"`
	L1OriginHash               string                      `json:"l1OriginHash,omitempty"`
}

type TransactionInputDetail struct {
	Address      string `json:"address,omitempty"`
	VinIndex     string `json:"vinIndex,omitempty"`
	PreVoutIndex string `json:"preVoutIndex,omitempty"`
	TxHash       string `json:"txhash,omitempty"`
	IsContract   bool   `json:"isContract,omitempty"`
	Amount       string `json:"amount,omitempty"`
}

type TransactionOutputDetail struct {
	Address    string `json:"address,omitempty"`
	VoutIndex  string `json:"voutIndex,omitempty"`
	IsContract bool   `json:"isContract,omitempty"`
	Amount     string `json:"amount,omitempty"`
}

type InternalTransactionDetail struct {
	From           string `json:"from,omitempty"`
	To             string `json:"to,omitempty"`
	IsFromContract bool   `json:"isFromContract,omitempty"`
	IsToContract   bool   `json:"isToContract,omitempty"`
	Amount         string `json:"amount,omitempty"`
	TxStatus       string `json:"txStatus,omitempty"`
}

type TokenTransferDetail struct {
	From                 string `json:"from,omitempty"`
	To                   string `json:"to,omitempty"`
	IsFromContract       bool   `json:"isFromContract,omitempty"`
	IsToContract         bool   `json:"isToContract,omitempty"`
	TokenContractAddress string `json:"tokenContractAddress,omitempty"`
	Symbol               string `json:"symbol,omitempty"`
	Amount               string `json:"amount,omitempty"`
}

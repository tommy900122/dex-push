package model

import (
	"encoding"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/shopspring/decimal"
)

//
//type ChangeToken struct {
//	TokenMetaInfo *TokenInfo `json:"tokenMetaInfo"`
//	TokenAddress  string     `json:"tokenAddress"`
//	Amount        string     `json:"amount"`
//}

type SolanaAltInfo struct {
	ConfigId         string `json:"configId,omitempty"`
	ObservationState string `json:"observationState,omitempty"`
	ExBitmap         string `json:"exBitmap,omitempty"`
}

type PoolReserve struct {
	ChainIndex        string             `json:"chainIndex"`
	ProjectName       string             `json:"projectName"`
	FactoryAddress    string             `json:"factoryAddress"`
	ProjectId         string             `json:"projectId"`
	PoolAddress       string             `json:"poolAddress"`
	BlockHeight       uint64             `json:"blockHeight"`
	LatestBlockNumber uint64             `json:"latestBlockNumber"`
	TokenList         []DexTokenInfo     `json:"tokenList"`
	Fee               decimal.Decimal    `json:"fee,omitempty"`
	PoolStateSnapshot *PoolStateSnapshot `json:"poolStateSnapshot,omitempty"`
	TickDataList      []*TickData        `json:"tickDataList,omitempty"`
	Meta              any                `json:"meta,omitempty"` // only raydium cpmm (应该改到extension 才好呢)
	SolanaAltInfo     *SolanaAltInfo     `json:"solanaAltInfo,omitempty"`
	Extension         string             `json:"extension,omitempty"`
	Closed            bool               `json:"closed"` //
}

func (msg *PoolReserve) JsonStringBytes() ([]byte, error) {
	bytes, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pool reserve: %s", err.Error())
	}
	return bytes, nil
}

type DexTokenInfo struct {
	TokenMetaInfo *TokenInfo `json:"tokenMetaInfo,omitempty"`
	TokenAddress  string     `json:"tokenAddress"`
	TokenIndex    int        `json:"tokenIndex"`
	Reserve       string     `json:"reserve"`
	TakePNL       string     `json:"takePNL,omitempty"`      // sol reydium totalPcWithoutTakePnl,totalCoinWithoutTakePnl
	TokenAccount  string     `json:"tokenAccount,omitempty"` // only solana
}

type PoolStateSnapshot struct {
	SqrtPriceX96 *BigInt `json:"sqrtPriceX96"`
	Tick         *BigInt `json:"tick"`
	Liquidity    *BigInt `json:"liquidity"`
}

type TickData struct {
	Tick         *BigInt `json:"tick"`
	Initialized  bool    `json:"initialized"`
	LiquidityNet *BigInt `json:"liquidityNet"`
}

type TokenInfo struct {
	TokenAddress    string          `json:"tokenAddress"`
	Name            string          `json:"name"`
	Symbol          string          `json:"symbol"`
	Decimal         uint8           `json:"decimal"`
	TotalSupply     decimal.Decimal `json:"totalSupply,omitempty"`
	Progress        float64         `json:"progress,omitempty"`
	PublishTime     uint64          `json:"publishTime,omitempty"`
	LaunchOnPancake bool            `json:"launchOnPancake,omitempty"`

	TakePNL      string `json:"takePNL,omitempty"`      // sol reydium totalPcWithoutTakePnl,totalCoinWithoutTakePnl
	TokenAccount string `json:"tokenAccount,omitempty"` // only solana
}

var _ (encoding.TextMarshaler) = (*BigInt)(nil)

type BigInt big.Int

func (b *BigInt) MarshalText() ([]byte, error) {
	return []byte((*big.Int)(b).String()), nil
}

func (b *BigInt) UnmarshalText(text []byte) error {
	i := new(big.Int)
	if _, ok := i.SetString(string(text), 10); !ok {
		return fmt.Errorf("failed to parse BigInt from text: %s", string(text))
	}
	*b = BigInt(*i)
	return nil
}

func (b *BigInt) Cmp(c *big.Int) int {
	return (*big.Int)(b).Cmp(c)
}
func (b *BigInt) String() string {
	return (*big.Int)(b).String()
}

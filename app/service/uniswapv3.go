package service

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/tommy/dex-push/app/model"
	"math/big"
)

func (c *syncingImpl) getUniswapV3(bn uint64) []byte {
	sqrtPriceX96, _ := new(big.Int).SetString("1342817546140145634629231735828", 10)
	tick, _ := new(big.Int).SetString("56606", 10)
	liquidity, _ := new(big.Int).SetString("697688883520760", 10)
	bytes, _ := json.Marshal(model.PoolReserve{
		ChainIndex:        "845300",
		ProjectName:       "Uniswap V3",
		FactoryAddress:    "0x33128a8fc17869897dce68ed026d694621f6fdfd",
		ProjectId:         "6",
		PoolAddress:       "0x5af0b5f238c72428a3a84f9073c0a74f74d4db16",
		BlockHeight:       bn,
		LatestBlockNumber: bn,
		TokenList: []model.DexTokenInfo{
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "0xadf93eb8949246387d674c6c91f4675429255fcd",
					Name:         "LARAVEL github.com/laravel/LARAVEL",
					Symbol:       "LARAVEL",
					Decimal:      6,
					TotalSupply:  decimal.RequireFromString("1000000000000000"),
				},
				TokenAddress: "0xadf93eb8949246387d674c6c91f4675429255fcd",
				TokenIndex:   0,
				Reserve:      "41768890467341",
			},
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "0xb20a4bd059f5914a2f8b9c18881c637f79efb7df",
					Name:         "Adshares",
					Symbol:       "ADS",
					Decimal:      11,
					TotalSupply:  decimal.RequireFromString("200456827481200000"),
				},
				TokenAddress: "0xb20a4bd059f5914a2f8b9c18881c637f79efb7df",
				TokenIndex:   1,
				Reserve:      "11712498135977498",
			},
		},
		Fee: decimal.NewFromUint64(3000),
		PoolStateSnapshot: &model.PoolStateSnapshot{
			SqrtPriceX96: (*model.BigInt)(sqrtPriceX96),
			Tick:         (*model.BigInt)(tick),
			Liquidity:    (*model.BigInt)(liquidity),
		},
		TickDataList: []*model.TickData{
			{
				Tick:         (*model.BigInt)(big.NewInt(-7200)),
				Initialized:  true,
				LiquidityNet: (*model.BigInt)(big.NewInt(697688883520760)),
			}, {
				Tick:         (*model.BigInt)(big.NewInt(887220)),
				Initialized:  true,
				LiquidityNet: (*model.BigInt)(big.NewInt(-697688883520760)),
			},
		},
	})

	return bytes
}

/*
{
	"chainIndex": "845300",
	"projectName": "Uniswap V3",
	"factoryAddress": "0x33128a8fc17869897dce68ed026d694621f6fdfd",
	"projectId": "6",
	"poolAddress": "0x5af0b5f238c72428a3a84f9073c0a74f74d4db16",
	"blockHeight": 35345486,
	"latestBlockNumber": 35345488,
	"tokenList": [
		{
			"tokenMetaInfo": {
				"tokenAddress": "0xadf93eb8949246387d674c6c91f4675429255fcd",
				"name": "LARAVEL github.com/laravel/LARAVEL",
				"symbol": "LARAVEL",
				"decimal": 6,
				"totalSupply": "1000000000000000"
			},
			"tokenAddress": "0xadf93eb8949246387d674c6c91f4675429255fcd",
			"tokenIndex": 0,
			"reserve": "41768890467341"
		},
		{
			"tokenMetaInfo": {
				"tokenAddress": "0xb20a4bd059f5914a2f8b9c18881c637f79efb7df",
				"name": "Adshares",
				"symbol": "ADS",
				"decimal": 11,
				"totalSupply": "200456827481200000"
			},
			"tokenAddress": "0xb20a4bd059f5914a2f8b9c18881c637f79efb7df",
			"tokenIndex": 1,
			"reserve": "11712498135977498"
		}
	],
	"fee": "3000",
	"poolStateSnapshot": {
		"sqrtPriceX96": "1342817546140145634629231735828",
		"tick": "56606",
		"liquidity": "697688883520760"
	},
	"tickDataList": [
		{
			"tick": "-7200",
			"initialized": true,
			"liquidityNet": "697688883520760"
		},
		{
			"tick": "887220",
			"initialized": true,
			"liquidityNet": "-697688883520760"
		},
	],
	"closed": false
}
*/

package service

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/tommy/dex-push/app/model"
)

func (c *syncingImpl) getPumpfun(bn uint64) []byte {

	extensionByte, _ := json.Marshal(model.PumpFunExtension{
		AssociatedBondingCurve: "FZFPoQ8YyMVNKiwdQVaHNHnWHx42vHenpoSinTPRUjHZ",
		FeeRecipient:           "FWsW1xNtWscwNmKv6wVsU1iTzRN6wmmk3MjxRP5tT7hz",
		CreatorVault:           "HrBs3P1kAYKy2qMkz26YHpM64CSHGGE9tTHccRV2d99S",
		RealSolReserves:        11121707161,
		RealTokenReserves:      502898240905044,
	})
	bytes, _ := json.Marshal(model.PoolReserve{
		ChainIndex:        "50100",
		ProjectName:       "Pumpfun",
		FactoryAddress:    "6EF8rrecthR5Dkzon8Nwu78hRvfCKubJ14M5uBEwF6P",
		ProjectId:         "27",
		PoolAddress:       "A2AUFhduru7oqkpBzB2qAjWX9KSgCsVEx1cJd3ppf1Qv",
		BlockHeight:       bn,
		LatestBlockNumber: bn,
		TokenList: []model.DexTokenInfo{
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "So11111111111111111111111111111111111111111",
					Name:         "SOL",
					Symbol:       "SOL",
					Decimal:      9,
				},
				TokenAddress: "So11111111111111111111111111111111111111111",
				TokenIndex:   0,
				Reserve:      "41121707161",
			},
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "GPKSRaVRLqxdVeuLiEeX29kgnE2KXmdDkcWzuqDLpump",
					Name:         "",
					Symbol:       "",
					Decimal:      6,
					TotalSupply:  decimal.RequireFromString("1000000000000000"),
				},
				TokenAddress: "GPKSRaVRLqxdVeuLiEeX29kgnE2KXmdDkcWzuqDLpump",
				TokenIndex:   1,
				Reserve:      "782798240905044",
				TokenAccount: "FZFPoQ8YyMVNKiwdQVaHNHnWHx42vHenpoSinTPRUjHZ",
			},
		},
		Fee:       decimal.NewFromUint64(125),
		Extension: string(extensionByte),
	})
	return bytes
}

/*
{
	"chainIndex": "50100",
	"projectName": "Pumpfun",
	"factoryAddress": "6EF8rrecthR5Dkzon8Nwu78hRvfCKubJ14M5uBEwF6P",
	"projectId": "27",
	"poolAddress": "A2AUFhduru7oqkpBzB2qAjWX9KSgCsVEx1cJd3ppf1Qv",
	"blockHeight": 367365406,
	"latestBlockNumber": 367365406,
	"tokenList": [
		{
			"tokenMetaInfo": {
				"tokenAddress": "So11111111111111111111111111111111111111111",
				"name": "SOL",
				"symbol": "SOL",
				"decimal": 9,
				"totalSupply": "0"
			},
			"tokenAddress": "So11111111111111111111111111111111111111111",
			"tokenIndex": 0,
			"reserve": "41121707161"
		},
		{
			"tokenMetaInfo": {
				"tokenAddress": "GPKSRaVRLqxdVeuLiEeX29kgnE2KXmdDkcWzuqDLpump",
				"name": "",
				"symbol": "",
				"decimal": 6,
				"totalSupply": "1000000000000000"
			},
			"tokenAddress": "GPKSRaVRLqxdVeuLiEeX29kgnE2KXmdDkcWzuqDLpump",
			"tokenIndex": 1,
			"reserve": "782798240905044",
			"tokenAccount": "FZFPoQ8YyMVNKiwdQVaHNHnWHx42vHenpoSinTPRUjHZ"
		}
	],
	"fee": "125",
	"extension": "{\"associated_bonding_curve\":\"FZFPoQ8YyMVNKiwdQVaHNHnWHx42vHenpoSinTPRUjHZ\",\"feeRecipient\":\"FWsW1xNtWscwNmKv6wVsU1iTzRN6wmmk3MjxRP5tT7hz\",\"creatorVault\":\"HrBs3P1kAYKy2qMkz26YHpM64CSHGGE9tTHccRV2d99S\",\"realSolReserves\":11121707161,\"realTokenReserves\":502898240905044}",
	"closed": false
}
*/

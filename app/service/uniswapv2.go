package service

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/tommy/dex-push/app/model"
)

func (c *syncingImpl) getUniswapV2(bn uint64) []byte {
	bytes, _ := json.Marshal(model.PoolReserve{
		ChainIndex:        "845300",
		ProjectName:       "Uniswap V2",
		ProjectId:         "3",
		FactoryAddress:    "0x8909dc15e40173ff4699343b6eb8132c65e18ec6",
		PoolAddress:       "0x929401b2f3e9ad2c84eeee0a9f34486c53310d4c",
		BlockHeight:       bn,
		LatestBlockNumber: bn,
		TokenList: []model.DexTokenInfo{
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "0x0b3e328455c4059eeb9e3f84b5543f74e24e7e1b",
					Name:         "Virtual Protocol",
					Symbol:       "VIRTUAL",
					Decimal:      18,
					TotalSupply:  decimal.RequireFromString("498194278759778871227536093"),
				},
				TokenAddress: "0x0b3e328455c4059eeb9e3f84b5543f74e24e7e1b",
				TokenIndex:   0,
				Reserve:      "110708639286923627423711",
			},
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "0x3b313f5615bbd6b200c71f84ec2f677b94df8674",
					Name:         "Gloria by Virtuals",
					Symbol:       "GLORIA",
					Decimal:      18,
					TotalSupply:  decimal.RequireFromString("1000000000000000000000000000"),
				},
				TokenAddress: "0x3b313f5615bbd6b200c71f84ec2f677b94df8674",
				TokenIndex:   1,
				Reserve:      "60959011569690468793146391",
			},
		},
		Fee: decimal.NewFromFloat(0.003),
	})
	return bytes
}

/*
{
	"chainIndex": "845300",
	"projectName": "Uniswap V2",
	"factoryAddress": "0x8909dc15e40173ff4699343b6eb8132c65e18ec6",
	"projectId": "3",
	"poolAddress": "0x929401b2f3e9ad2c84eeee0a9f34486c53310d4c",
	"blockHeight": 35345488,
	"latestBlockNumber": 35345488,
	"tokenList": [
		{
			"tokenMetaInfo": {
				"tokenAddress": "0x0b3e328455c4059eeb9e3f84b5543f74e24e7e1b",
				"name": "Virtual Protocol",
				"symbol": "VIRTUAL",
				"decimal": 18,
				"totalSupply": "498194278759778871227536093"
			},
			"tokenAddress": "0x0b3e328455c4059eeb9e3f84b5543f74e24e7e1b",
			"tokenIndex": 0,
			"reserve": "110708639286923627423711"
		},
		{
			"tokenMetaInfo": {
				"tokenAddress": "0x3b313f5615bbd6b200c71f84ec2f677b94df8674",
				"name": "Gloria by Virtuals",
				"symbol": "GLORIA",
				"decimal": 18,
				"totalSupply": "1000000000000000000000000000"
			},
			"tokenAddress": "0x3b313f5615bbd6b200c71f84ec2f677b94df8674",
			"tokenIndex": 1,
			"reserve": "60959011569690468793146391"
		}
	],
	"fee": "0.003",
	"closed": false
}
*/

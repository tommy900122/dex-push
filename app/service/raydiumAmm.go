package service

import (
	"encoding/json"
	"github.com/shopspring/decimal"
	"github.com/tommy/dex-push/app/model"
)

func (c *syncingImpl) getRadiumAmm(bn uint64) []byte {
	bytes, _ := json.Marshal(model.PoolReserve{
		ChainIndex:        "50100",
		ProjectName:       "Raydium",
		FactoryAddress:    "675kPX9MHTjS2zt1qfr1NYHuzeLXfQM9H24wFSUt1Mp8",
		ProjectId:         "5",
		PoolAddress:       "36SCpUg8AAeg9xLky1AGaGAE7wrfUujBT9fNWc5t5o6Z",
		BlockHeight:       bn,
		LatestBlockNumber: bn,
		TokenList: []model.DexTokenInfo{
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "So11111111111111111111111111111111111111112",
					Name:         "Wrapped SOL",
					Symbol:       "SOL",
					Decimal:      9,
				},
				TokenAddress: "So11111111111111111111111111111111111111112",
				TokenIndex:   0,
				Reserve:      "17215174435",
				TakePNL:      "0",
				TokenAccount: "Abdmq11ojRMmpvs37TZXMhK6kZmnfdfGE5b2BS7FVVao",
			},
			{
				TokenMetaInfo: &model.TokenInfo{
					TokenAddress: "385HAwjPPvJQP1sWvPpovS7WpYrLtJXCaiNtRQf9pump",
					Name:         "brookie | reel nigga tete",
					Symbol:       "$brookie",
					Decimal:      6,
					TotalSupply:  decimal.RequireFromString("999351601427027"),
				},
				TokenAddress: "385HAwjPPvJQP1sWvPpovS7WpYrLtJXCaiNtRQf9pump",
				TokenIndex:   1,
				Reserve:      "983561225568050",
				TakePNL:      "0",
				TokenAccount: "4RMBWPTVAGa4rAuQ5xDUiqyctBC7eio1foXLEoPcyEv5",
			},
		},
	})
	return bytes
}

/*
{
	"chainIndex": "50100",
	"projectName": "Raydium",
	"factoryAddress": "675kPX9MHTjS2zt1qfr1NYHuzeLXfQM9H24wFSUt1Mp8",
	"projectId": "5",
	"poolAddress": "36SCpUg8AAeg9xLky1AGaGAE7wrfUujBT9fNWc5t5o6Z",
	"blockHeight": 367366792,
	"latestBlockNumber": 367366792,
	"tokenList": [
		{
			"tokenMetaInfo": {
				"tokenAddress": "So11111111111111111111111111111111111111112",
				"name": "Wrapped SOL",
				"symbol": "SOL",
				"decimal": 9,
				"totalSupply": "0"
			},
			"tokenAddress": "So11111111111111111111111111111111111111112",
			"tokenIndex": 0,
			"reserve": "17215174435",
			"takePNL": "0",
			"tokenAccount": "Abdmq11ojRMmpvs37TZXMhK6kZmnfdfGE5b2BS7FVVao"
		},
		{
			"tokenMetaInfo": {
				"tokenAddress": "385HAwjPPvJQP1sWvPpovS7WpYrLtJXCaiNtRQf9pump",
				"name": "brookie | reel nigga tete",
				"symbol": "$brookie",
				"decimal": 6,
				"totalSupply": "999351601427027"
			},
			"tokenAddress": "385HAwjPPvJQP1sWvPpovS7WpYrLtJXCaiNtRQf9pump",
			"tokenIndex": 1,
			"reserve": "983561225568050",
			"takePNL": "0",
			"tokenAccount": "4RMBWPTVAGa4rAuQ5xDUiqyctBC7eio1foXLEoPcyEv5"
		}
	],
	"fee": "0.0025",
	"closed": false
}
*/

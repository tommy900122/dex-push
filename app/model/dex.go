package model

type PumpFunExtension struct {
	AssociatedBondingCurve string `json:"associated_bonding_curve"`
	FeeRecipient           string `json:"feeRecipient"`
	CreatorVault           string `json:"creatorVault,omitempty"`
	RealSolReserves        uint64 `json:"realSolReserves"`
	RealTokenReserves      uint64 `json:"realTokenReserves"`
}

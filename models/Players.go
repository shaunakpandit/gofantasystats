package models

type Player struct {
	PlayerName string `json:"PlayerName"`
	PlayerId   string `json:"PlayerId"`
	Pos        string `json:"Pos"`
	Team       string `json:"Team"`

	PassingYDS *float64 `json:"PassingYDS"`
	PassingTD  *float64 `json:"PassingTD"`
	PassingInt *float64 `json:"PassingInt"`
	RushingYDS *float64 `json:"RushingYDS"`

	RushingTD    *int64   `json:"RushingTD"`
	ReceivingRec *int64   `json:"ReceivingRec"`
	ReceivingYDS *float64 `json:"ReceivingYDS"`
	ReceivingTD  *int64   `json:"ReceivingTD"`
	RetTD        *int64   `json:"RetTD"`
	FumTD        *int64   `json:"FumTD"`
	TwoPT        *int64   `json:"TwoPT"`
	Fum          *int64   `json:"Fum"`

	FanPtsAgainstPts *float64 `json:"FanPtsAgainstPts"`

	TouchCarries        *int64   `json:"TouchCarries"`
	TouchReceptions     *int64   `json:"TouchReceptions"`
	Touches             *int64   `json:"Touches"`
	TargetsReceptions   *int64   `json:"TargetsReceptions"`
	Targets             *int64   `json:"Targets"`
	ReceptionPercentage *float64 `json:"ReceptionPercentage"`

	RzTarget *int64 `json:"RzTarget"`
	RzTouch  *int64 `json:"RzTouch"`
	RzG2G    *int64 `json:"RzG2G"`
	Rank     *int64 `json:"Rank"`

	TotalPoints *float64 `json:"TotalPoints"`
}

type TopWRs struct {
	PlayerName   string
	ReceivingYDS float32
}

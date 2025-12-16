package model

type Auth struct {
	StoreId int    `json:"store_id"`
	CliId   int    `json:"cli_id"`
	Ak      string `json:"ak"`
	Sk      string `json:"sk"`
}

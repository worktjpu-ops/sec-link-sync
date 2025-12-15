package model

type Auth struct {
	StoreId int    `json:"store_id"`
	Ak      string `json:"ak"`
	Sk      string `json:"sk"`
}

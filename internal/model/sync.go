package model

type Units struct {
	SId       int    `json:"s_id"                orm:"s_ID"             ` //
	SFullid   string `json:"s_full_id"           orm:"s_FullID"         ` //
	SParentid string `json:"s_parent_id"         orm:"s_ParentID"       ` //
	SLayer    int    `json:"s_layer"             orm:"s_Layer"          ` //
	UCode     string `json:"u_code"              orm:"u_Code"           ` //
	UName     string `json:"u_name"              orm:"u_Name"           ` //
	Unitclass string `json:"unit_class"          orm:"UnitClass"        ` //
	Linkman   string `json:"link_man"            orm:"LinkMan"          ` //
	Linktel   string `json:"link_tel"            orm:"LinkTel"          ` //
}

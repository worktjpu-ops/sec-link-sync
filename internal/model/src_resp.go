package model

// Customer 客户
type Customer struct {
	SId       int    `json:"s_id"                orm:"s_ID"             ` //
	SFullid   string `json:"f_id"                orm:"s_FullID"         ` //
	SParentid string `json:"p_id"                orm:"s_ParentID"       ` //
	UCode     string `json:"code"                orm:"u_Code"           ` //
	UName     string `json:"name"                orm:"u_Name"           ` //
	Unitclass string `json:"unit_class"          orm:"UnitClass"        ` //
	Linkman   string `json:"link_man"            orm:"LinkMan"          ` //
	Linktel   string `json:"link_tel"            orm:"LinkTel"          ` //
}

// Warehouse 仓库
type Warehouse struct {
	SId       int    `json:"s_id"                orm:"s_ID"             ` //
	SFullid   string `json:"f_id"                orm:"s_FullID"         ` //
	SParentid string `json:"p_id"                orm:"s_ParentID"       ` //
	UCode     string `json:"code"                orm:"u_Code"           ` //
	UName     string `json:"name"                orm:"u_Name"           ` //
}

// Employee 员工
type Employee struct {
	SId       int    `json:"s_id"                orm:"s_ID"             ` //
	SFullid   string `json:"f_id"                orm:"s_FullID"         ` //
	SParentid string `json:"p_id"                orm:"s_ParentID"       ` //
	UCode     string `json:"code"                orm:"u_Code"           ` //
	UName     string `json:"name"                orm:"u_Name"           ` //
}
type Product struct {
	SId       int     `json:"s_id"                orm:"s_ID"             `    //
	SFullid   string  `json:"f_id"                orm:"s_FullID"         `    //
	SParentid string  `json:"p_id"                orm:"s_ParentID"       `    //
	UCode     string  `json:"code"                orm:"u_Code"           `    //
	UName     string  `json:"name"                orm:"u_Name"           `    //
	Spec      string  `json:"spec"                orm:"ProdSpec"            ` //
	Units     []*Unit `json:"units"               orm:"-"                `    //
}

// Unit 单位
type Unit struct {
	SId    int    `json:"s_id"                orm:"s_ID"             ` //
	UnitId int    `json:"unit_id"             orm:"ProdDW"           ` //
	Ratio  int    `json:"ratio"               orm:"Ratio"            ` //
	Name   string `json:"name"                orm:"ProddwName"       ` //
	Serial int    `json:"serial"              orm:"SerialNum"        ` //
}

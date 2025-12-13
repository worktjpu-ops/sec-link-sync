// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Product is the golang structure for table Product.
type Product struct {
	SId               int         `json:"s_id"                orm:"s_ID"                ` //
	SFullid           string      `json:"s_full_id"           orm:"s_FullID"            ` //
	SParentid         string      `json:"s_parent_id"         orm:"s_ParentID"          ` //
	SLayer            int         `json:"s_layer"             orm:"s_Layer"             ` //
	SSoncount         int         `json:"s_son_count"         orm:"s_SonCount"          ` //
	SSonall           int         `json:"s_son_all"           orm:"s_SonAll"            ` //
	SSyb              int         `json:"s_syb"               orm:"s_Syb"               ` //
	UCode             string      `json:"u_code"              orm:"u_Code"              ` //
	UName             string      `json:"u_name"              orm:"u_Name"              ` //
	UAlias            string      `json:"u_alias"             orm:"u_Alias"             ` //
	UFastcode         string      `json:"u_fast_code"         orm:"u_FastCode"          ` //
	URemark           string      `json:"u_remark"            orm:"u_Remark"            ` //
	Proddw            string      `json:"prod_dw"             orm:"ProdDW"              ` //
	Prodspec          string      `json:"prod_spec"           orm:"ProdSpec"            ` //
	Prodtype          string      `json:"prod_type"           orm:"ProdType"            ` //
	Prodarea          string      `json:"prod_area"           orm:"ProdArea"            ` //
	Barcode           string      `json:"bar_code"            orm:"BarCode"             ` //
	Barcodestyle      int         `json:"bar_code_style"      orm:"BarCodeStyle"        ` //
	Photo             string      `json:"photo"               orm:"Photo"               ` //
	ProdclassId       int         `json:"prod_class_id"       orm:"ProdClass_ID"        ` //
	ColorSize         int         `json:"color_size"          orm:"Color_Size"          ` //
	ColorgroupId      int         `json:"color_group_id"      orm:"ColorGroup_ID"       ` //
	SizegroupId       int         `json:"size_group_id"       orm:"SizeGroup_ID"        ` //
	Costmethod        int         `json:"cost_method"         orm:"CostMethod"          ` //
	Preprice1         float64     `json:"pre_price_1"         orm:"PrePrice1"           ` //
	Preprice2         float64     `json:"pre_price_2"         orm:"PrePrice2"           ` //
	Preprice3         float64     `json:"pre_price_3"         orm:"PrePrice3"           ` //
	Preprice4         float64     `json:"pre_price_4"         orm:"PrePrice4"           ` //
	Preprice5         float64     `json:"pre_price_5"         orm:"PrePrice5"           ` //
	Preprice6         float64     `json:"pre_price_6"         orm:"PrePrice6"           ` //
	Rectinprice       float64     `json:"rect_in_price"       orm:"RectInPrice"         ` //
	Rectoutprice      float64     `json:"rect_out_price"      orm:"RectOutPrice"        ` //
	Deducttype        int         `json:"deduct_type"         orm:"DeductType"          ` //
	Deduct            float64     `json:"deduct"              orm:"Deduct"              ` //
	Fulllifedate      float64     `json:"full_life_date"      orm:"FullLifeDate"        ` //
	Advday            float64     `json:"adv_day"             orm:"AdvDay"              ` //
	Prodstop          bool        `json:"prodstop"            orm:"Prodstop"            ` //
	Lowprice          float64     `json:"low_price"           orm:"LowPrice"            ` //
	BrandId           int         `json:"brand_id"            orm:"Brand_ID"            ` //
	SeasonId          int         `json:"season_id"           orm:"Season_ID"           ` //
	ChangSyb          bool        `json:"chang_syb"           orm:"Chang_Syb"           ` //
	Assitunit1Id      int         `json:"assit_unit_1_id"     orm:"AssitUnit1ID"        ` //
	Assitunit1Rate    float64     `json:"assit_unit_1_rate"   orm:"AssitUnit1Rate"      ` //
	Assitunit1Name    string      `json:"assitunit_1_name"    orm:"Assitunit1Name"      ` //
	Assitunit2Id      int         `json:"assit_unit_2_id"     orm:"AssitUnit2ID"        ` //
	Assitunit2Rate    float64     `json:"assit_unit_2_rate"   orm:"AssitUnit2Rate"      ` //
	Assitunit2Name    string      `json:"assitunit_2_name"    orm:"Assitunit2Name"      ` //
	Back1             int         `json:"back_1"              orm:"Back1"               ` //
	Back2             int         `json:"back_2"              orm:"Back2"               ` //
	Back3             int         `json:"back_3"              orm:"Back3"               ` //
	Otheruse          string      `json:"other_use"           orm:"OtherUse"            ` //
	Addprod           bool        `json:"add_prod"            orm:"AddProd"             ` //
	BackupId          string      `json:"backup_id"           orm:"Backup_ID"           ` //
	Insteadprodid     int         `json:"instead_prod_id"     orm:"InsteadProdID"       ` //
	CBizhubIsmodified bool        `json:"c_bizhub_ismodified" orm:"C_BIZHUB_ISMODIFIED" ` //
	Sccs              string      `json:"sccs"                orm:"SCCS"                ` //
	Yyzz              string      `json:"yyzz"                orm:"YYZZ"                ` //
	Swdjz             string      `json:"swdjz"               orm:"SWDJZ"               ` //
	Wsykz             string      `json:"wsykz"               orm:"WSYKZ"               ` //
	Zjbgh             string      `json:"zjbgh"               orm:"ZJBGH"               ` //
	Scxkz             string      `json:"scxkz"               orm:"SCXKZ"               ` //
	Pzwh              string      `json:"pzwh"                orm:"PZWH"                ` //
	Gsbah             string      `json:"gsbah"               orm:"GSBAH"               ` //
	Neturl            string      `json:"net_url"             orm:"NetURL"              ` //
	Fulllifestr       string      `json:"full_life_str"       orm:"FullLifeStr"         ` //
	Sfzjxs            string      `json:"sf_zjxs"             orm:"SfZjxs"              ` //
	ExportFlg         bool        `json:"export_flg"          orm:"Export_Flg"          ` //
	Forceser          bool        `json:"force_ser"           orm:"ForceSer"            ` //
	Prodclass         string      `json:"prod_class"          orm:"ProdClass"           ` //
	Gsyyzzyxq         string      `json:"gsyyzzyxq"           orm:"GSYYZZYXQ"           ` //
	Wsxkyxq           string      `json:"wsxkyxq"             orm:"WSXKYXQ"             ` //
	Scxkyxq           string      `json:"scxkyxq"             orm:"SCXKYXQ"             ` //
	Zjbgyxq           string      `json:"zjbgyxq"             orm:"ZJBGYXQ"             ` //
	SnSyb             bool        `json:"sn_syb"              orm:"SN_Syb"              ` //
	Ifba              int         `json:"if_ba"               orm:"IfBA"                ` //
	Sccsdd            string      `json:"sccsdd"              orm:"SCCSDD"              ` //
	Sccslxfs          string      `json:"sccslxfs"            orm:"SCCSLXFS"            ` //
	FxtCode           string      `json:"fxt_code"            orm:"Fxt_code"            ` //
	FxtName           string      `json:"fxt_name"            orm:"Fxt_name"            ` //
	FxtIsadd          int         `json:"fxt_is_add"          orm:"Fxt_isAdd"           ` //
	FxtProdtype       int         `json:"fxt_prod_type"       orm:"FXT_prodType"        ` //
	Seconddw          string      `json:"second_dw"           orm:"SecondDW"            ` //
	Secondrate        float64     `json:"second_rate"         orm:"SecondRate"          ` //
	SuppunitId        int         `json:"supp_unit_id"        orm:"SuppUnit_ID"         ` //
	Back4             string      `json:"back_4"              orm:"Back4"               ` //
	Back5             string      `json:"back_5"              orm:"Back5"               ` //
	Back6             string      `json:"back_6"              orm:"Back6"               ` //
	Back7             string      `json:"back_7"              orm:"Back7"               ` //
	Back8             string      `json:"back_8"              orm:"Back8"               ` //
	Back9             string      `json:"back_9"              orm:"Back9"               ` //
	Back10            string      `json:"back_10"             orm:"Back10"              ` //
	Vipprice          float64     `json:"vip_price"           orm:"VipPrice"            ` //
	Minimumorder      float64     `json:"minimum_order"       orm:"MinimumOrder"        ` //
	Prodstatus        int         `json:"prod_status"         orm:"ProdStatus"          ` //
	Ifintegral        bool        `json:"if_integral"         orm:"IfIntegral"          ` //
	Integral          float64     `json:"integral"            orm:"Integral"            ` //
	Preprice7         float64     `json:"pre_price_7"         orm:"PrePrice7"           ` //
	Preprice8         float64     `json:"pre_price_8"         orm:"PrePrice8"           ` //
	Preprice9         float64     `json:"pre_price_9"         orm:"PrePrice9"           ` //
	Preprice10        float64     `json:"pre_price_10"        orm:"PrePrice10"          ` //
	Preprice11        float64     `json:"pre_price_11"        orm:"PrePrice11"          ` //
	Goodtypeid        int         `json:"good_type_id"        orm:"GoodTypeID"          ` //
	SCheckedit        *gtime.Time `json:"s_check_edit"        orm:"s_checkEdit"         ` //
	Additionalpicfile string      `json:"additional_pic_file" orm:"additionalPicFile"   ` //
	Additionalsrcfile string      `json:"additional_src_file" orm:"additionalSrcFile"   ` //
	Gtype             int         `json:"gtype"               orm:"Gtype"               ` //
	Ismall            int         `json:"is_mall"             orm:"isMall"              ` //
	Createddate       string      `json:"created_date"        orm:"CreatedDate"         ` //
	ProdZs            bool        `json:"prod_zs"             orm:"Prod_ZS"             ` //
	Delivery          int         `json:"delivery"            orm:"Delivery"            ` //
	Qc                int         `json:"qc"                  orm:"QC"                  ` //
}

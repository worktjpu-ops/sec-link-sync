// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Units is the golang structure for table Units.
type Units struct {
	SId              int         `json:"s_id"                orm:"s_ID"             ` //
	SFullid          string      `json:"s_full_id"           orm:"s_FullID"         ` //
	SParentid        string      `json:"s_parent_id"         orm:"s_ParentID"       ` //
	SLayer           int         `json:"s_layer"             orm:"s_Layer"          ` //
	SSoncount        int         `json:"s_son_count"         orm:"s_SonCount"       ` //
	SSonall          int         `json:"s_son_all"           orm:"s_SonAll"         ` //
	SSyb             int         `json:"s_syb"               orm:"s_Syb"            ` //
	UCode            string      `json:"u_code"              orm:"u_Code"           ` //
	UName            string      `json:"u_name"              orm:"u_Name"           ` //
	UAlias           string      `json:"u_alias"             orm:"u_Alias"          ` //
	UFastcode        string      `json:"u_fast_code"         orm:"u_FastCode"       ` //
	URemark          string      `json:"u_remark"            orm:"u_Remark"         ` //
	AreaId           int         `json:"area_id"             orm:"Area_ID"          ` //
	Unitclass        string      `json:"unit_class"          orm:"UnitClass"        ` //
	Linkman          string      `json:"link_man"            orm:"LinkMan"          ` //
	Linktel          string      `json:"link_tel"            orm:"LinkTel"          ` //
	Fax              string      `json:"fax"                 orm:"Fax"              ` //
	Mobiletel        string      `json:"mobile_tel"          orm:"MobileTel"        ` //
	Email            string      `json:"e_mail"              orm:"EMail"            ` //
	Address          string      `json:"address"             orm:"Address"          ` //
	Postcode         string      `json:"postcode"            orm:"Postcode"         ` //
	Bankno           string      `json:"bank_no"             orm:"BankNO"           ` //
	Taxno            string      `json:"tax_no"              orm:"TaxNO"            ` //
	Assuremoney      float64     `json:"assure_money"        orm:"AssureMoney"      ` //
	Creditlimit      float64     `json:"credit_limit"        orm:"CreditLimit"      ` //
	Swaplimit        int         `json:"swap_limit"          orm:"SwapLimit"        ` //
	Swapratio        float64     `json:"swap_ratio"          orm:"SwapRatio"        ` //
	Areceive0        float64     `json:"a_receive_0"         orm:"AReceive_0"       ` //
	Apaydue0         float64     `json:"a_pay_due_0"         orm:"APayDue_0"        ` //
	Areceive         float64     `json:"a_receive"           orm:"AReceive"         ` //
	Apaydue          float64     `json:"a_pay_due"           orm:"APayDue"          ` //
	Ayus0            float64     `json:"a_yu_s_0"            orm:"AYuS_0"           ` //
	Ayuf0            float64     `json:"a_yu_f_0"            orm:"AYuF_0"           ` //
	Ayus             float64     `json:"a_yu_s"              orm:"AYuS"             ` //
	Ayuf             float64     `json:"a_yu_f"              orm:"AYuF"             ` //
	Recpaydate       int         `json:"rec_pay_date"        orm:"RecPayDate"       ` //
	Prepricein       int         `json:"pre_price_in"        orm:"PrePriceIn"       ` //
	Prepriceratioin  float64     `json:"pre_price_ratio_in"  orm:"PrePriceRatioIn"  ` //
	Interface        string      `json:"interface"           orm:"Interface"        ` //
	Prepriceout      int         `json:"pre_price_out"       orm:"PrePriceOut"      ` //
	Prepriceratioout float64     `json:"pre_price_ratio_out" orm:"PrePriceRatioOut" ` //
	BackupId         string      `json:"backup_id"           orm:"Backup_ID"        ` //
	BackupName       string      `json:"backup_name"         orm:"Backup_Name"      ` //
	BackupId1        string      `json:"backup_id_1"         orm:"Backup_ID1"       ` //
	BackupName1      string      `json:"backup_name_1"       orm:"Backup_Name1"     ` //
	Uuno             string      `json:"uu_no"               orm:"UUNo"             ` //
	Birthday         string      `json:"birthday"            orm:"Birthday"         ` //
	Certificateno    string      `json:"certificate_no"      orm:"CertificateNO"    ` //
	Healthno         string      `json:"health_no"           orm:"HealthNO"         ` //
	Credentialsno    string      `json:"credentials_no"      orm:"CredentialsNO"    ` //
	Gsbah            string      `json:"gsbah"               orm:"GSBAH"            ` //
	Delegate         string      `json:"delegate"            orm:"Delegate"         ` //
	Yyzzyxq          string      `json:"yyzzyxq"             orm:"YYZZYXQ"          ` //
	Wsxkzyxq         string      `json:"wsxkzyxq"            orm:"WSXKZYXQ"         ` //
	Ltxkz            string      `json:"ltxkz"               orm:"LTXKZ"            ` //
	Ltxkzxq          string      `json:"ltxkzxq"             orm:"LTXKZXQ"          ` //
	Website          string      `json:"website"             orm:"Website"          ` //
	Editdatetime     *gtime.Time `json:"edit_date_time"      orm:"EditDateTime"     ` //
	Unitstatus       int         `json:"unit_status"         orm:"UnitStatus"       ` //
	SalesmanId       int         `json:"sales_man_id"        orm:"SalesMan_ID"      ` //
	Jzdate           string      `json:"jz_date"             orm:"JZDate"           ` //
	SCheckedit       *gtime.Time `json:"s_check_edit"        orm:"s_checkEdit"      ` //
	Busilicendate    string      `json:"busi_licen_date"     orm:"BusiLicenDate"    ` //
	Prodregcertdate  string      `json:"prod_reg_cert_date"  orm:"ProdRegCertDate"  ` //
	Createdate       *gtime.Time `json:"create_date"         orm:"CreateDate"       ` //
	Mappoint         string      `json:"map_point"           orm:"MapPoint"         ` //
	UTax             float64     `json:"u_tax"               orm:"U_Tax"            ` //
}

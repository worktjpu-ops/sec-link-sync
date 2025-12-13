// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Productprice is the golang structure for table ProductPrice.
type Productprice struct {
	ProdpriceId        int         `json:"prod_price_id"         orm:"ProdPrice_ID"       ` //
	ProdId             int         `json:"prod_id"               orm:"Prod_ID"            ` //
	ProdDw             int         `json:"prod_dw"               orm:"Prod_DW"            ` //
	Acourseofeexchange float64     `json:"a_course_of_eexchange" orm:"ACourseOfEexchange" ` //
	Preprice1          float64     `json:"pre_price_1"           orm:"PrePrice1"          ` //
	Preprice2          float64     `json:"pre_price_2"           orm:"PrePrice2"          ` //
	Preprice3          float64     `json:"pre_price_3"           orm:"PrePrice3"          ` //
	Preprice4          float64     `json:"pre_price_4"           orm:"PrePrice4"          ` //
	Preprice5          float64     `json:"pre_price_5"           orm:"PrePrice5"          ` //
	Preprice6          float64     `json:"pre_price_6"           orm:"PrePrice6"          ` //
	Rectinprice        float64     `json:"rect_in_price"         orm:"RectInPrice"        ` //
	Rectoutprice       float64     `json:"rect_out_price"        orm:"RectOutPrice"       ` //
	Deducttype         int         `json:"deduct_type"           orm:"DeductType"         ` //
	Deduct             float64     `json:"deduct"                orm:"Deduct"             ` //
	Serialnum          int         `json:"serial_num"            orm:"SerialNum"          ` //
	Lowprice           float64     `json:"low_price"             orm:"LowPrice"           ` //
	Defautin           bool        `json:"defaut_in"             orm:"DefautIN"           ` //
	Defautout          bool        `json:"defaut_out"            orm:"DefautOut"          ` //
	Barcode            string      `json:"bar_code"              orm:"BarCode"            ` //
	Vipprice           float64     `json:"vip_price"             orm:"VipPrice"           ` //
	Editdatetime       *gtime.Time `json:"edit_date_time"        orm:"EditDateTime"       ` //
	Preprice7          float64     `json:"pre_price_7"           orm:"PrePrice7"          ` //
	Preprice8          float64     `json:"pre_price_8"           orm:"PrePrice8"          ` //
	Preprice9          float64     `json:"pre_price_9"           orm:"PrePrice9"          ` //
	Preprice10         float64     `json:"pre_price_10"          orm:"PrePrice10"         ` //
	Preprice11         float64     `json:"pre_price_11"          orm:"PrePrice11"         ` //
	SCheckedit         *gtime.Time `json:"s_check_edit"          orm:"s_checkEdit"        ` //
}

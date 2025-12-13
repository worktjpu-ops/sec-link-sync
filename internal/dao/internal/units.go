// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UnitsDao is the data access object for table Units.
type UnitsDao struct {
	table   string       // table is the underlying table name of the DAO.
	group   string       // group is the database configuration group name of current DAO.
	columns UnitsColumns // columns contains all the column names of Table for convenient usage.
}

// UnitsColumns defines and stores column names for table Units.
type UnitsColumns struct {
	SId              string //
	SFullid          string //
	SParentid        string //
	SLayer           string //
	SSoncount        string //
	SSonall          string //
	SSyb             string //
	UCode            string //
	UName            string //
	UAlias           string //
	UFastcode        string //
	URemark          string //
	AreaId           string //
	Unitclass        string //
	Linkman          string //
	Linktel          string //
	Fax              string //
	Mobiletel        string //
	Email            string //
	Address          string //
	Postcode         string //
	Bankno           string //
	Taxno            string //
	Assuremoney      string //
	Creditlimit      string //
	Swaplimit        string //
	Swapratio        string //
	Areceive0        string //
	Apaydue0         string //
	Areceive         string //
	Apaydue          string //
	Ayus0            string //
	Ayuf0            string //
	Ayus             string //
	Ayuf             string //
	Recpaydate       string //
	Prepricein       string //
	Prepriceratioin  string //
	Interface        string //
	Prepriceout      string //
	Prepriceratioout string //
	BackupId         string //
	BackupName       string //
	BackupId1        string //
	BackupName1      string //
	Uuno             string //
	Birthday         string //
	Certificateno    string //
	Healthno         string //
	Credentialsno    string //
	Gsbah            string //
	Delegate         string //
	Yyzzyxq          string //
	Wsxkzyxq         string //
	Ltxkz            string //
	Ltxkzxq          string //
	Website          string //
	Editdatetime     string //
	Unitstatus       string //
	SalesmanId       string //
	Jzdate           string //
	SCheckedit       string //
	Busilicendate    string //
	Prodregcertdate  string //
	Createdate       string //
	Mappoint         string //
	UTax             string //
}

// unitsColumns holds the columns for table Units.
var unitsColumns = UnitsColumns{
	SId:              "s_ID",
	SFullid:          "s_FullID",
	SParentid:        "s_ParentID",
	SLayer:           "s_Layer",
	SSoncount:        "s_SonCount",
	SSonall:          "s_SonAll",
	SSyb:             "s_Syb",
	UCode:            "u_Code",
	UName:            "u_Name",
	UAlias:           "u_Alias",
	UFastcode:        "u_FastCode",
	URemark:          "u_Remark",
	AreaId:           "Area_ID",
	Unitclass:        "UnitClass",
	Linkman:          "LinkMan",
	Linktel:          "LinkTel",
	Fax:              "Fax",
	Mobiletel:        "MobileTel",
	Email:            "EMail",
	Address:          "Address",
	Postcode:         "Postcode",
	Bankno:           "BankNO",
	Taxno:            "TaxNO",
	Assuremoney:      "AssureMoney",
	Creditlimit:      "CreditLimit",
	Swaplimit:        "SwapLimit",
	Swapratio:        "SwapRatio",
	Areceive0:        "AReceive_0",
	Apaydue0:         "APayDue_0",
	Areceive:         "AReceive",
	Apaydue:          "APayDue",
	Ayus0:            "AYuS_0",
	Ayuf0:            "AYuF_0",
	Ayus:             "AYuS",
	Ayuf:             "AYuF",
	Recpaydate:       "RecPayDate",
	Prepricein:       "PrePriceIn",
	Prepriceratioin:  "PrePriceRatioIn",
	Interface:        "Interface",
	Prepriceout:      "PrePriceOut",
	Prepriceratioout: "PrePriceRatioOut",
	BackupId:         "Backup_ID",
	BackupName:       "Backup_Name",
	BackupId1:        "Backup_ID1",
	BackupName1:      "Backup_Name1",
	Uuno:             "UUNo",
	Birthday:         "Birthday",
	Certificateno:    "CertificateNO",
	Healthno:         "HealthNO",
	Credentialsno:    "CredentialsNO",
	Gsbah:            "GSBAH",
	Delegate:         "Delegate",
	Yyzzyxq:          "YYZZYXQ",
	Wsxkzyxq:         "WSXKZYXQ",
	Ltxkz:            "LTXKZ",
	Ltxkzxq:          "LTXKZXQ",
	Website:          "Website",
	Editdatetime:     "EditDateTime",
	Unitstatus:       "UnitStatus",
	SalesmanId:       "SalesMan_ID",
	Jzdate:           "JZDate",
	SCheckedit:       "s_checkEdit",
	Busilicendate:    "BusiLicenDate",
	Prodregcertdate:  "ProdRegCertDate",
	Createdate:       "CreateDate",
	Mappoint:         "MapPoint",
	UTax:             "U_Tax",
}

// NewUnitsDao creates and returns a new DAO object for table data access.
func NewUnitsDao() *UnitsDao {
	return &UnitsDao{
		group:   "default",
		table:   "Units",
		columns: unitsColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UnitsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *UnitsDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UnitsDao) Columns() UnitsColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UnitsDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UnitsDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UnitsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

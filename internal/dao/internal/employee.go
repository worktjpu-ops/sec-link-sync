// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EmployeeDao is the data access object for table Employee.
type EmployeeDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns EmployeeColumns // columns contains all the column names of Table for convenient usage.
}

// EmployeeColumns defines and stores column names for table Employee.
type EmployeeColumns struct {
	SId            string //
	SFullid        string //
	SParentid      string //
	SLayer         string //
	SSoncount      string //
	SSonall        string //
	SSyb           string //
	UCode          string //
	UName          string //
	UAlias         string //
	UFastcode      string //
	URemark        string //
	DeptId         string //
	Sex            string //
	Birthday       string //
	Idtcard        string //
	Photo          string //
	Photo1         string //
	Education      string //
	Linktel        string //
	Mobiletel      string //
	Email          string //
	Address        string //
	Postcode       string //
	Indate         string //
	Duty           string //
	Deduct         string //
	Limithigh      string //
	Limitlow       string //
	BackupId       string //
	BackupName     string //
	Areceive0      string //
	Apaydue0       string //
	Uuno           string //
	Editdatetime   string //
	Empstatus      string //
	SCheckedit     string //
	Leavedate      string //
	Leavingreasons string //
}

// employeeColumns holds the columns for table Employee.
var employeeColumns = EmployeeColumns{
	SId:            "s_ID",
	SFullid:        "s_FullID",
	SParentid:      "s_ParentID",
	SLayer:         "s_Layer",
	SSoncount:      "s_SonCount",
	SSonall:        "s_SonAll",
	SSyb:           "s_Syb",
	UCode:          "u_Code",
	UName:          "u_Name",
	UAlias:         "u_Alias",
	UFastcode:      "u_FastCode",
	URemark:        "u_Remark",
	DeptId:         "Dept_ID",
	Sex:            "Sex",
	Birthday:       "Birthday",
	Idtcard:        "IDTCard",
	Photo:          "Photo",
	Photo1:         "Photo1",
	Education:      "Education",
	Linktel:        "LinkTel",
	Mobiletel:      "MobileTel",
	Email:          "EMail",
	Address:        "Address",
	Postcode:       "Postcode",
	Indate:         "InDate",
	Duty:           "Duty",
	Deduct:         "Deduct",
	Limithigh:      "LimitHigh",
	Limitlow:       "LimitLow",
	BackupId:       "Backup_ID",
	BackupName:     "Backup_Name",
	Areceive0:      "AReceive_0",
	Apaydue0:       "APayDue_0",
	Uuno:           "UUNo",
	Editdatetime:   "EditDateTime",
	Empstatus:      "EmpStatus",
	SCheckedit:     "s_checkEdit",
	Leavedate:      "LeaveDate",
	Leavingreasons: "LeavingReasons",
}

// NewEmployeeDao creates and returns a new DAO object for table data access.
func NewEmployeeDao() *EmployeeDao {
	return &EmployeeDao{
		group:   "default",
		table:   "Employee",
		columns: employeeColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EmployeeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EmployeeDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EmployeeDao) Columns() EmployeeColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EmployeeDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EmployeeDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EmployeeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

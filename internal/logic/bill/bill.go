package business

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/model/do"
	"defu.com/tunnel/internal/model/entity"
	"defu.com/tunnel/internal/service"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/shopspring/decimal"
)

type sBill struct {
	mp map[consts.Action]service.ISrvReqHandler
}

func init() {
	service.RegisterBill(NewBill())
}

func NewBill() *sBill {
	return &sBill{
		mp: make(map[consts.Action]service.ISrvReqHandler),
	}
}
func (s *sBill) GetBillSN2(ctx context.Context, billType int, billDate string, empID int) (string, error) {
	// 1. 获取 GF 数据库实例
	db := g.DB()

	res, err := db.Query(ctx, `
		DECLARE @o_BillSN VARCHAR(100);
		EXEC P_GetBillSN
			@i_MacMark=?,
			@i_BillType=?,
			@i_BillDate=?,
			@i_OperID=?,
			@i_DftOper=?,
			@i_isGetBillSNByRecordMove=?,
			@i_BillSN=?,
			@o_BillSN=@o_BillSN OUTPUT;
		SELECT @o_BillSN as billSN;
	`, "", billType, billDate, empID, -1, 0, "")
	if err != nil {
		return "", err
	}
	if res.IsEmpty() {
		return "", gerror.New("billSN is empty")
	}

	// 6. 返回输出的单据编号
	return res[0]["billSN"].String(), nil
}
func (s *sBill) GetBillSN(ctx context.Context, billType int, billDate string, empID int) (string, error) {
	sn := ""
	var billTypeEntity *entity.Billtype
	err := dao.Billtype.Ctx(ctx).Where(dao.Billtype.Columns().Billtype, billType).Scan(&billTypeEntity)
	if err != nil {
		return sn, err
	}
	if billTypeEntity == nil {
		return sn, gerror.Newf("billtype not found, billtype: %v", billType)
	}
	var billSnDayEntity *entity.Billsnday
	err = dao.Billsnday.Ctx(ctx).
		Where(dao.Billsnday.Columns().Billtype, billType).
		Where(dao.Billsnday.Columns().Billdate, billDate).
		Scan(&billSnDayEntity)
	if err != nil {
		return sn, err
	}
	if billSnDayEntity == nil {
		_, err = dao.Billsnday.Ctx(ctx).Data(do.Billsnday{Counttype: 0, Billtype: billType, Billdate: billDate, Billcount: 2}).Insert()
		if err != nil {
			return sn, err
		}
		sn = fmt.Sprintf("%s-%s-%05d", billTypeEntity.Sign1, billDate, 1)
	} else {
		_, err = dao.Billsnday.Ctx(ctx).
			Where(dao.Billsnday.Columns().Billtype, billType).
			Where(dao.Billsnday.Columns().Billdate, billDate).
			Increment(dao.Billsnday.Columns().Billcount, 1)
		if err != nil {
			return sn, err
		}
		sn = fmt.Sprintf("%s-%s-%05d", billTypeEntity.Sign1, billDate, billSnDayEntity.Billcount+1)
	}
	return sn, nil
}
func (s *sBill) GetUser(ctx context.Context, empID int) (*entity.Users, error) {
	var userEntity *entity.Users
	err := dao.Users.Ctx(ctx).Where(dao.Users.Columns().EmpId, empID).Scan(&userEntity)
	if err != nil {
		return nil, err
	}
	if userEntity == nil {
		return nil, gerror.Newf("user not found, empID: %v", empID)
	}
	return userEntity, nil
}
func (s *sBill) ModBillXSDdftMaster(ctx context.Context, in *do.Masterbilldft) (*model.ModBillXSDdftMasterOutput, error) {
	// 1. 获取用户信息
	userEntity, err := s.GetUser(ctx, gvar.New(in.EmpId).Int())
	if err != nil {
		return nil, err
	}
	var out *model.ModBillXSDdftMasterOutput
	res, err := g.DB().Query(ctx, `
		declare @O_BillID int,@O_Re int,@O_Mess varchar(500);
		EXEC Mod_Bill_XSDdft_Master
			@s_ID=?,
			@BillSN=?,
			@S_syb=?,
			@BillType=?,
			@BillDate=?,
			@BillTime=?,
			@BillDatetime=?,
			@OperDate=?,
			@BillState=?,

			@yh_Discount=?,
			@Yh_Money=?,
			@Unit_ID=?,
			@sIn_ID=?,
			@Emp_ID=?,
			@Remark=?,
			@Abst=?,
			@SumMoney=?,
			@SumDisMoney=?,
			@SumTaxMoney=?,
			@SumNumber=?,
			
			@Act_ID=?,
			@Act_Money=?,
			@Audit_ID=?,
			@Track=?,
			@UnitsYSYF=?,
			@UnitAYuS=?,
			@VIP_ID=?,
			@MutilVipCard=?,
			@MutilHolder=?,
			@VIP_integral=?,
			@VIP_UseMoney=?,
			@VIP_MoneyAll=?,
			@VIP_SwapIntegral=?,
			@VIP_SwapIntegralm=?,
			@Card_Money=?,
			@IntegralAll=?,

			@UserID=?,
			@TeamNo=?,
			@DZSign=?,
			@GUID=?,

			@mobileFlag=?,
			@MobileListCout=?,
			@MobileActCout=?,
			@OffsetMoney=?,
			@OffsetIntegral=?,
			@address=?,
			@sendMan=?,
			@MutilVipName=?,
			@DateLimit=?,
			@AppIMacMark=?,
			@Item1=?,
			@Item2=?,
			@Item3=?,

			@Thirdpayment=?,
			@ThirdPaymentMoney=?,
			@ItemBillNO=?,

			@BillID=@O_BillID OUTPUT,
			@Re=@O_Re OUTPUT,
			@Mess=@O_Mess OUTPUT ;
		SELECT @O_BillID as BillID,@O_Re as Re,@O_Mess as Mess;
	`, in.SId, in.Billsn, in.SSyb, in.Billtype, in.Billdate, in.Billtime, in.Billdatetime, in.Operdate, in.Billstate,
		in.YhDiscount, in.YhMoney, in.UnitId, in.SinId, in.EmpId, in.Remark, in.Abst, in.Summoney, in.Sumdismoney, in.Sumtaxmoney, in.Sumnumber,
		nil, 0, nil, 0, 0, 0, nil, nil, nil, 0, nil, nil, nil, 0, 0, 0,
		userEntity.SId, -1, 0, in.Guid,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil,
	)
	if err != nil {
		return out, err
	}
	g.Log().Infof(ctx, "ModBillXSDdftMaster: %+v", res)
	if res.IsEmpty() {
		return out, gerror.New("ModBillXSDdftMaster result is empty")
	}

	out = &model.ModBillXSDdftMasterOutput{
		BillID: res[0]["BillID"].Int(),
		Re:     res[0]["Re"].Int(),
		Mess:   res[0]["Mess"].String(),
	}
	return out, nil
}
func (s *sBill) ModBillXSDdftList1(ctx context.Context, in *do.Listsaledft) (*model.ModBillXSDdftList1Output, error) {
	var out *model.ModBillXSDdftList1Output
	res, err := g.DB().Query(ctx, `
		declare @O_Re int,@O_Mess varchar(500);
		EXEC Mod_Bill_XSDdft_List1
			@List_id=?,  
			@Bill_ID=?,  
			@Stor_Id=?,  
			@Prod_ID=?,  
			@Prod_ProdDw=?,  
			@SerNumber=?,  
			@OutFactoryDate=?,  
			@Prod_Number=?,  
			@Prod_Price=?,  

			@Prod_Money=?,  
			@pDW_Ratio=?,  
			@pDW_num=?,  
			@Discount=?,  
			@DisPrice=?,  
			@DisMoney=?,  
			@DisMoney0=?,  

			@Tax=?,  
			@TaxPrice=?,  
			@TaxMoney=?,  
			@TaxMoney0=?,  

			@Zs_Syb=?,  
			@Remark=?,  
			@CostPrice=?,  
			@EndFulllifeDate=?,  
			@Promotion=?,  
			@Prod_DDID=?,  
			@Prod_DDBillID=?,  
			@Remark1=?,  

			@Prod_Number2=?,  
			--最后返回单据ID
			@Re=@O_Re OUTPUT,
			@Mess=@O_Mess OUTPUT ;
		SELECT @O_Re as Re,@O_Mess as Mess;
	`, in.ListId, in.BillId, in.StorId, in.ProdId, in.ProdProddw, in.Sernumber, in.Outfactorydate, in.ProdNumber, in.ProdPrice,
		in.ProdMoney, in.PdwRatio, in.PdwNum, in.Discount, in.Disprice, in.Dismoney, in.Dismoney0,
		in.Tax, in.Taxprice, in.Taxmoney, in.Taxmoney0,
		0, in.Remark, in.Costprice, nil, nil, -1, -1, "",
		nil,
	)
	if err != nil {
		return out, err
	}
	g.Log().Infof(ctx, "ModBillXSDdftList1: %+v", res)
	if res.IsEmpty() {
		return out, gerror.New("ModBillXSDdftList1 result is empty")
	}

	out = &model.ModBillXSDdftList1Output{
		Re:   res[0]["Re"].Int(),
		Mess: res[0]["Mess"].String(),
	}
	return out, nil
}

// GetBaseUnitRate 获取基础单位换算率
func (s *sBill) GetBaseUnitRate(ctx context.Context, in *model.XsdDftSaleItem) (*model.BaseUnitRate, error) {
	var out *model.BaseUnitRate
	err := g.Model("a_vw_ProdDwPrice").As("vw").Ctx(ctx).Safe().
		InnerJoin("Storage", "s", "s.Prod_ID = vw.s_id").
		Where("vw.s_id", in.ProdID).
		Where("vw.ProdDw", in.ProdDw).
		Fields("vw.Ratio,s.CostPrice").
		Scan(&out)
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, gerror.New("base unit rate not found")
	}
	out.PdwNum = decimal.NewFromFloat(in.ProdNumber).Mul(decimal.NewFromInt(int64(out.Ratio))).InexactFloat64()
	out.Costmoney = decimal.NewFromFloat(out.PdwNum).Mul(decimal.NewFromFloat(out.Costprice)).InexactFloat64()

	return out, nil
}

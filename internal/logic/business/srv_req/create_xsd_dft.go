package srv_req

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/dao"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/model/do"
	"defu.com/tunnel/internal/service"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/shopspring/decimal"
)

type CreateXsdDftHandler struct{}

func NewCreateXsdDftHandler() *CreateXsdDftHandler {
	return &CreateXsdDftHandler{}
}

func (t *CreateXsdDftHandler) Handle(ctx context.Context, req *model.BusinessRequest, auth *model.Auth) (*model.BusinessResponse, error) {
	resp := &model.BusinessResponse{
		UUID:   req.UUID,
		Action: req.Action,
		Status: consts.TaskStatusFailed,
	}
	taskData := model.CreateXsdDftTaskData{}
	err := gvar.New(req.Data).Scan(&taskData)
	if err != nil {
		resp.Message = err.Error()
		return nil, err
	}
	billType := 1 // 销售单
	billSN := taskData.BillSN

	sumMoney := decimal.NewFromFloat(0)
	sumNumber := decimal.NewFromFloat(0)

	for _, item := range taskData.Items {
		sumNumber = sumNumber.Add(decimal.NewFromFloat(item.ProdNumber))
		sumMoney = sumMoney.Add(decimal.NewFromFloat(item.ProdMoney))
	}
	masterBillDft := &do.Masterbilldft{
		SId:          0,
		StorSyb:      0,
		SSyb:         0,
		Billtype:     billType,
		Billsn:       billSN,
		Guid:         taskData.GUID,
		Billdate:     taskData.BillDate,
		Billtime:     taskData.BillTime,
		Billdatetime: gtime.New(fmt.Sprintf("%s %s", taskData.BillDate, taskData.BillTime)),
		Operdate:     taskData.BillDate,
		Billstate:    1,
		YhDiscount:   100,
		YhMoney:      0,
		UnitId:       taskData.UnitID,
		EmpId:        taskData.EmpID,
		SinId:        taskData.StoreID,
		Remark:       taskData.Remark,
		Abst:         taskData.Abst,
		Userordersn:  taskData.OrderID,
		Summoney:     sumMoney.InexactFloat64(),
		Sumdismoney:  sumMoney.InexactFloat64(),
		Sumtaxmoney:  sumMoney.InexactFloat64(),
		Sumnumber:    sumNumber.InexactFloat64(),
	}
	xsdDftMasterOutput, err := service.Bill().ModBillXSDdftMaster(ctx, masterBillDft)
	if err != nil {
		resp.Message = err.Error()
		return nil, err
	}
	billId := xsdDftMasterOutput.BillID
	if g.IsEmpty(billId) {
		resp.Message = "BillID is empty"
		return nil, gerror.New(resp.Message)
	}
	if !g.IsEmpty(taskData.BillID) {
		_, err = dao.Masterbilldft.Ctx(ctx).
			Where(dao.Masterbilldft.Columns().SId, billId).
			Data(&do.Masterbilldft{Userordersn: taskData.BillID}).Update()
		if err != nil {
			resp.Message = err.Error()
			return nil, gerror.Wrap(err, "update user_order_sn")
		}
	}
	g.Log().Infof(ctx, "ModBillXSDdftMaster: %+v", xsdDftMasterOutput)
	for _, item := range taskData.Items {
		rate, err := service.Bill().GetBaseUnitRate(ctx, item)
		if err != nil {
			resp.Message = err.Error()
			return nil, err
		}
		listSaleDft := &do.Listsaledft{
			ListId:         0,
			BillId:         billId,
			StorId:         taskData.StoreID,
			ProdId:         item.ProdID,
			ProdProddw:     item.ProdDw,
			Sernumber:      nil,
			Outfactorydate: nil,

			ProdNumber: item.ProdNumber,
			ProdPrice:  item.ProdPrice,
			ProdMoney:  item.ProdMoney,

			PdwRatio:  rate.Ratio,
			PdwNum:    rate.PdwNum,
			Costprice: rate.Costprice,

			Discount:  100,
			Disprice:  item.ProdPrice,
			Dismoney:  item.ProdMoney,
			Dismoney0: 0,

			Tax:       0,
			Taxprice:  item.ProdPrice,
			Taxmoney:  item.ProdMoney,
			Taxmoney0: 0,
		}
		xsdDftListOutput, err := service.Bill().ModBillXSDdftList1(ctx, listSaleDft)
		if err != nil {
			resp.Message = err.Error()
			return nil, err
		}
		g.Log().Infof(ctx, "ModBillXSDdftList1: %+v", xsdDftListOutput)
	}
	resp.Data = g.Map{
		"billSN": billSN,
	}
	resp.Status = consts.TaskStatusProcessed
	resp.Message = "success"
	return resp, nil
}

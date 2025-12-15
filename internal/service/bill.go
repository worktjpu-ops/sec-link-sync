package service

import (
	"context"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/model/do"
)

type (
	IBill interface {
		GetBillSN(ctx context.Context, billType int, billDate string, empID int) (string, error)
		ModBillXSDdftMaster(ctx context.Context, in *do.Masterbilldft) (*model.ModBillXSDdftMasterOutput, error)
		ModBillXSDdftList1(ctx context.Context, in *do.Listsaledft) (*model.ModBillXSDdftList1Output, error)
		GetBaseUnitRate(ctx context.Context, in *model.XsdDftSaleItem) (*model.BaseUnitRate, error)
	}
)

var (
	localBill IBill
)

func Bill() IBill {
	if localBill == nil {
		panic("implement not found for interface IBill, forgot register?")
	}
	return localBill
}

func RegisterBill(i IBill) {
	localBill = i
}

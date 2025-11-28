package business

import (
	"context"
	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/internal/service"
	"github.com/gogf/gf/v2/frame/g"
)

type sCallback struct {
}

func init() {
	service.RegisterCallback(NewCallback())
}

func NewCallback() *sCallback {
	return &sCallback{}
}

func (s *sCallback) HandleBusiness(ctx context.Context, req *model.BusinessRequest) (*model.BusinessResponse, error) {
	out := &model.BusinessResponse{
		UUID:    req.UUID,
		Action:  req.Action,
		Status:  consts.TaskStatusProcessed,
		Message: "success",
		Data:    req.Data,
	}
	return out, nil
}
func (s *sCallback) HandleBusinessResponse(ctx context.Context, req *model.BusinessResponse) error {
	// 处理业务响应
	if req.Status == consts.TaskStatusProcessed {
		// 处理成功响应
		g.Log().Infof(ctx, "BusinessResponse: %+v", req)
	} else {
		// 处理失败响应
		g.Log().Errorf(ctx, "BusinessResponse: %+v", req)
	}
	return nil
}

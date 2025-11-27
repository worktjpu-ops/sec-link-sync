package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"net"
	"time"

	"defu.com/tunnel/internal/consts"
	"defu.com/tunnel/internal/model"
	"defu.com/tunnel/utils/crypto"
)

// ClientHandler 协议处理器
type ClientHandler struct {
	ctx    context.Context
	signer crypto.Signer

	ak          string
	sk          string
	storeId     string
	signTimeout int64
}

// NewHandler 创建新的协议处理器
func NewHandler(ctx context.Context, signer crypto.Signer) *ClientHandler {
	return &ClientHandler{
		ctx:         ctx,
		signer:      signer,
		ak:          g.Cfg().MustGet(ctx, "server.auth.ak").String(),
		sk:          g.Cfg().MustGet(ctx, "server.auth.sk").String(),
		storeId:     g.Cfg().MustGet(ctx, "server.auth.store_id").String(),
		signTimeout: g.Cfg().MustGet(ctx, "server.signature.timeout", 100).Int64(),
	}
}

// SendMessage 发送消息
func (h *ClientHandler) SendMessage(conn net.Conn, msgType consts.MessageType, body interface{}) error {
	msg, err := h.NewMessage(h.ak, msgType, body)
	if err != nil {
		return gerror.Wrap(err, "failed to create message")
	}

	// 生成签名
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)
	msg.Signature = h.signer.Sign(signatureData, h.sk)

	// 序列化消息
	data, err := json.Marshal(msg)
	if err != nil {
		return gerror.Wrap(err, "failed to marshal message")
	}

	// 发送消息
	writer := bufio.NewWriter(conn)
	_, err = writer.WriteString(string(data) + "\n")
	if err != nil {
		return gerror.Wrap(err, "failed to send message")
	}
	return writer.Flush()
}

// ReceiveMessage 接收消息
func (h *ClientHandler) ReceiveMessage(conn net.Conn) (*model.Message, error) {
	reader := bufio.NewReader(conn)
	data, err := reader.ReadString('\n')
	if err != nil {
		return nil, gerror.Wrap(err, "failed to read message")
	}

	var msg model.Message
	if err := json.Unmarshal([]byte(data), &msg); err != nil {
		return nil, gerror.Wrap(err, "failed to unmarshal message")
	}

	return &msg, nil
}

// VerifyMessage 验证消息
func (h *ClientHandler) VerifyMessage(msg *model.Message, secretKey string) error {
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)

	if !h.signer.Verify(signatureData, msg.Signature, secretKey) {
		return gerror.New("invalid signature")
	}

	// 检查时间戳是否过期（5分钟）
	if time.Now().Unix()-msg.Timestamp > h.signTimeout {
		return gerror.New("message expired")
	}

	return nil
}

// NewMessage 创建新消息
func (h *ClientHandler) NewMessage(ak string, msgType consts.MessageType, body interface{}) (*model.Message, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	return &model.Message{
		AK:        ak,
		Timestamp: time.Now().Unix(),
		Nonce:     uuid.New().String(),
		Type:      msgType,
		Body:      bodyBytes,
	}, nil
}

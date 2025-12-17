package client

import (
	"bytes"
	"context"
	"encoding/binary"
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
	ctx         context.Context
	signer      crypto.Signer
	auth        *model.Auth
	signTimeout int64
}

// NewHandler 创建新的协议处理器
func NewHandler(ctx context.Context, signer crypto.Signer, auth *model.Auth) *ClientHandler {
	return &ClientHandler{
		ctx:         ctx,
		signer:      signer,
		auth:        auth,
		signTimeout: g.Cfg().MustGet(ctx, "server.signature.timeout", 100).Int64(),
	}
}

func (h *ClientHandler) write(conn net.Conn, data []byte) error {
	g.Log().Infof(h.ctx, "[Handler] Server send message: %d %s", len(data), string(data))
	//  生成长度前缀（4 字节，大端）
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(len(data)))

	// 发送消息

	b := bytes.Buffer{}
	b.Write(lenBuf)
	b.Write(data)

	_, err := conn.Write(b.Bytes())
	if err != nil {
		return gerror.Wrap(err, "failed to send message")
	}
	return nil
}

func (h *ClientHandler) read(conn net.Conn) ([]byte, error) {
	lenBuf := make([]byte, 4)
	n, err := conn.Read(lenBuf) // 必须读满 4 字节，否则报错
	if err != nil {
		return nil, gerror.Wrap(err, "read length prefix failed")
	}
	if n != 4 {
		return nil, gerror.Newf("invalid length prefix: read %d bytes, expect 4", n)
	}
	dataLen := binary.BigEndian.Uint32(lenBuf)
	if dataLen == 0 || dataLen > 1024*1024 { // 限制最大 1MB，防止恶意攻击
		return nil, gerror.Newf("invalid data length: %d", dataLen)
	}
	dataBuf := make([]byte, dataLen)
	n, err = conn.Read(dataBuf)
	if err != nil {
		return nil, gerror.Wrap(err, "read json data failed")
	}
	if n != int(dataLen) {
		return nil, gerror.Newf("incomplete data: read %d bytes, expect %d", n, dataLen)
	}

	return dataBuf, nil
}

// SendMessage 发送消息
func (h *ClientHandler) SendMessage(conn net.Conn, msgType consts.MessageType, body interface{}) error {
	msg, err := h.NewMessage(h.auth.Ak, msgType, body)
	if err != nil {
		return gerror.Wrap(err, "failed to create message")
	}

	// 生成签名
	signatureData := crypto.GenerateSignatureData(msg.Timestamp, msg.Nonce, msg.Body)
	msg.Signature = h.signer.Sign(signatureData, h.auth.Sk)

	// 序列化消息
	data, err := json.Marshal(msg)
	if err != nil {
		return gerror.Wrap(err, "failed to marshal message")
	}

	return h.write(conn, data)
}

// ReceiveMessage 接收消息
func (h *ClientHandler) ReceiveMessage(conn net.Conn) (*model.Message, error) {
	data, err := h.read(conn)
	if err != nil {
		return nil, gerror.Wrap(err, "failed to read message")
	}

	var msg model.Message
	if err := json.Unmarshal(data, &msg); err != nil {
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

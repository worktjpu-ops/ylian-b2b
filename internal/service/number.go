package service

import (
	"context"

	"yinglianai.com/internal/model"
)

//go:generate mockgen -source=number.go -package=service -destination=mock_number.go
type (
	INumberSeq interface {
		GetNextSeqString(ctx context.Context, prefix string) (out string, err error)
		GetNextSeqInt(ctx context.Context, prefix string) (out uint64, err error)

		// GenSeqNo 生成一个序列号
		GenSeqNo(ctx context.Context, idType model.SeqTypeEnum) string
		// GetSeqType 得到一个序列号类型
		GetSeqType(ctx context.Context, no string) model.SeqTypeEnum
	}
)

var (
	localNumberSeq INumberSeq
)

func NumberSeq() INumberSeq {
	if localNumberSeq == nil {
		panic("implement not found for interface INumberSeq, forgot register?")
	}
	return localNumberSeq
}

func RegisterNumberSeq(i INumberSeq) {
	localNumberSeq = i
}

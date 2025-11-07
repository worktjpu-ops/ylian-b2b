package number

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/util/grand"
	"yinglianai.com/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

type sNumberSeq struct{}

var (
	m sync.Mutex
)

func init() {
	service.RegisterNumberSeq(NewType())
}

func NewType() *sNumberSeq {
	return &sNumberSeq{}
}

// 12409210940195076698
// 1 + 240921094019 + 50766 + 98
// 类型（1）+ 时间（12）+微秒（5）+随机数（2）
// genId 生成一个唯一ID
func (s *sNumberSeq) genId(idType model.SeqTypeEnum) string {
	m.Lock()
	defer m.Unlock()
	<-time.After(time.Microsecond * 20)
	b := strings.Builder{}

	n := time.Now()
	b.WriteString(fmt.Sprintf("%d", idType))
	b.WriteString(n.Format("060102150405"))
	b.WriteString(fmt.Sprintf("%05d", n.UnixMicro()%n.Unix()/10))
	b.WriteString(grand.Digits(2))

	return b.String()
}

// GenSeqNo 生成一个序列号
func (s *sNumberSeq) GenSeqNo(ctx context.Context, idType model.SeqTypeEnum) string {

	return s.genId(idType)
}

// GetSeqType 得到一个序列号类型
func (s *sNumberSeq) GetSeqType(ctx context.Context, no string) model.SeqTypeEnum {
	if len(no) == 20 {
		return model.SeqTypeEnum(g.NewVar(no[0:1]).Int())
	}
	if len(no) == 21 {
		return model.SeqTypeEnum(g.NewVar(no[0:2]).Int())
	}
	return 0
}

// GetNextSeqString 得到下一个编号
func (s *sNumberSeq) GetNextSeqString(ctx context.Context, prefix string) (out string, err error) {
	no, err := s.GetNextSeqInt(ctx, prefix)

	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("%s%d", prefix, no)

	return str, err
}

// GetNextSeqInt 得到下一个编号
func (s *sNumberSeq) GetNextSeqInt(ctx context.Context, prefix string) (out uint64, err error) {
	one, err := dao.NumberSeq.Get(ctx, prefix)

	if err != nil {
		return 0, err
	}

	var number uint64 = 0

	if g.IsEmpty(one) {
		_, err := dao.NumberSeq.Add(ctx, &do.NumberSeq{Prefix: prefix, Number: 0})

		if err != nil {
			return 0, err
		}
	} else {
		number = one.Number
	}

	_, err1 := dao.NumberSeq.Increment(ctx, prefix, dao.NumberSeq.Columns().Number, 1)

	if err1 != nil {
		return 0, err1
	}

	return number + 1, err1
}

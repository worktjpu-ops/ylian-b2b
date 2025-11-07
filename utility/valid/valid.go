package valid

import (
	"context"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/util/gvalid"
)

var (
	searchReg       = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_\s\.*+/]{1,30}$`)
	productNameReg  = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_()（）:：%\.\s【】*+/\[\]~|]{1,30}$`)
	storeNameReg    = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_()（）:：【】\[\]]{1,20}$`)
	tplNameReg      = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_()（）:：【】\[\]]{1,20}$`)
	tagNameReg      = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9]{1,10}$`)
	groupNameReg    = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_/]{1,20}$`)
	categoryNameReg = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,20}$`)
	activityNameReg = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,20}$`)
	comStringReg    = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_()（）:：【】\[\]\s]+$`)
	payPwdReg       = regexp.MustCompile(`^[0-9]{6}$`)

	SpecKeyReg = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,20}$`)
	SpecValReg = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_()（）\.【】*+/\[\]]{1,100}$`)

	SkuNumberReg  = regexp.MustCompile(`^[a-zA-Z0-9-_]{1,30}$`)
	SkuBarcodeReg = regexp.MustCompile(`^[a-zA-Z0-9-_]{1,30}$`)
	UnitNameReg   = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9-_]{1,10}$`)
)

func RuleSearch(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 100 {
		return gerror.New("搜索内容超长")
	}
	if searchReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("搜索内容不合法")
}
func RuleProductName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 30 {
		return gerror.New("商品名称不能超过30个字符")
	}
	if productNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("商品名称不合法")
}
func RuleSkuShort(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 30 {
		return gerror.New("商品简称不能超过30个字符")
	}
	if productNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("商品简称不合法")
}
func RuleSkuNumber(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 30 {
		return gerror.New("商品编码不能超过30个字符")
	}
	if SkuNumberReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("商品编码不合法")
}
func RuleSkuBarcode(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 30 {
		return gerror.New("条形码不能超过30个字符")
	}
	if SkuBarcodeReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("条形码不合法")
}
func RuleUnitName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 10 {
		return gerror.New("单位名称不能超过10个字符")
	}
	if UnitNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("单位名称不合法")
}
func RuleStoreName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}

	length := utf8.RuneCountInString(in.Value.String())
	if length > 20 {
		return gerror.New("店铺名称不能超过20个字符")
	}
	if storeNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("店铺名称不合法")
}
func RuleTplName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	if tplNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("模板名称不合法")
}

func RuleGroupName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 20 {
		return gerror.New("商品分组不能超过20个字符")
	}
	if groupNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("商品分组名称不合法")
}

func RuleCategoryName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 20 {
		return gerror.New("商品分类不能超过20个字符")
	}
	if categoryNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("商品分类名称不合法")
}

func RuleActivityName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	if activityNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("权益卡名称不合法")
}

func RuleComString(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	if comStringReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("内容不合法")
}

func RulePWDString(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	if gregex.IsMatchString(`^\w{8,16}$`, in.Value.String()) &&
		gregex.IsMatchString(`[0-9]+`, in.Value.String()) &&
		gregex.IsMatchString(`[a-zA-Z]+`, in.Value.String()) {
		return nil
	}
	return gerror.New("密码不合法")
}

func RulePayPwd(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	if payPwdReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("支付密码不合法")
}

func MaxLen(ctx context.Context, in gvalid.RuleFuncInput) error {
	rules := strings.Split(in.Rule, ":")
	if len(rules) != 2 || g.NewVar(rules[1]).Int() <= 0 {
		return gerror.Newf("%s规则设置不合法: %s", in.Field, in.Rule)
	}

	switch in.ValueType.Kind() {
	case reflect.Slice:
		if len(in.Value.Slice()) > g.NewVar(rules[1]).Int() {
			return gerror.Newf("列表长度不能超过%v", g.NewVar(rules[1]).Int())
		}
	case reflect.String:
		if len(in.Value.String()) > g.NewVar(rules[1]).Int() {
			return gerror.Newf("长度不能超过%v", g.NewVar(rules[1]).Int())
		}
	default:
		return gerror.Newf("%s类型不支持%s规则", in.ValueType.Kind(), rules[0])
	}
	return nil
}

func RuleCustomerName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 20 {
		return gerror.New("客户名称不能超过20个字符")
	}
	if storeNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("客户名称不合法")
}

func RuleTagName(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 10 {
		return gerror.New("标签名称不能超过10个字符")
	}
	if tagNameReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("标签名称不合法")
}

func RuleSpecKey(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 20 {
		return gerror.New("规格名不能超过20个字符")
	}
	if SpecKeyReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("规格名不合法")
}
func RuleSpecVal(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 100 {
		return gerror.New("规格值不能超过100个字符")
	}
	if SpecValReg.Match(in.Value.Bytes()) {
		return nil
	}
	return gerror.New("规格值不合法")
}
func RuleRemark(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 300 {
		return gerror.New("备注长度不能超过300")
	}

	return nil
}
func RuleMessage(ctx context.Context, in gvalid.RuleFuncInput) error {
	if in.Value.IsEmpty() {
		return nil
	}
	length := utf8.RuneCountInString(in.Value.String())
	if length > 300 {
		return gerror.New("留言长度不能超过300")
	}

	return nil
}

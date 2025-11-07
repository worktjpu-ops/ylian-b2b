package activity

import "github.com/gogf/gf/v2/errors/gerror"

/*
*

	{
		"max_day":100
		"start_at":"2024-08-20 17:18:58",
		"end_at":"2024-08-20 17:18:58"
	}
*/

const FieldDiscount = "discount"

func (t *ActRuleIVo) GetDiscount() (int, error) {
	res := Get(t.Rule, FieldDiscount)
	if res.IsNil() {
		return 0, gerror.New("discount is empty")
	}
	return res.Int(), nil
}

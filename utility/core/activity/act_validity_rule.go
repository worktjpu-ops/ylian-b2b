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

const FieldMaxDay = "max_day"
const FieldStartAt = "start_at"
const FieldEndAt = "end_at"

func (t *ActValidityRuleVo) GetMaxDay() (int, error) {
	res := Get(t.Rule, FieldMaxDay)
	if res.IsNil() {
		return 0, gerror.New("max_day is empty")
	}
	return res.Int(), nil
}

func (t *ActValidityRuleVo) GetStartAt() (string, error) {
	res := Get(t.Rule, FieldStartAt)
	if res.IsNil() {
		return "", gerror.New("start_at is empty")

	}
	return res.String(), nil
}

func (t *ActValidityRuleVo) GetEndAt() (string, error) {
	res := Get(t.Rule, FieldEndAt)
	if res.IsNil() {
		return "", gerror.New("start_at is empty")

	}
	return res.String(), nil
}

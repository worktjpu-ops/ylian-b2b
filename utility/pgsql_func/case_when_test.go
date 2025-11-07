package pgsql_func

import "testing"

func TestCaseWhen(t *testing.T) {
	type args struct {
		conditions    []CaseWhenCond
		alias         string
		defaultResult string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"one", args{[]CaseWhenCond{{"a = b", "one"}}, "", ""}, "CASE WHEN a = b THEN 'one' END"},
		{"one def", args{[]CaseWhenCond{{"a = b", "one"}}, "", "def"}, "CASE WHEN a = b THEN 'one' ELSE 'def' END"},
		{"one ali", args{[]CaseWhenCond{{"a = b", "one"}}, "ali", ""}, "CASE WHEN a = b THEN 'one' END AS ali"},
		{"tow", args{[]CaseWhenCond{{"a = b", "one"}, {"c = d", "tow"}}, "", ""}, "CASE WHEN a = b THEN 'one' WHEN c = d THEN 'tow' END"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CaseWhen(tt.args.conditions, tt.args.alias, tt.args.defaultResult); got != tt.want {
				t.Errorf("CaseWhen() = %v, want %v", got, tt.want)
			}
		})
	}
}

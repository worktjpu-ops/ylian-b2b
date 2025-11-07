package desensitize

import "testing"

func TestChineseName(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"case 0", args{name: ""}, ""},
		{"case 1", args{name: "张三"}, "张*"},
		{"case 2", args{name: "李四维"}, "李**"},
		{"case 3", args{name: "赛博丁真"}, "赛***"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ChineseName(tt.args.name); got != tt.want {
				t.Errorf("ChineseName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankCard(t *testing.T) {
	type args struct {
		card string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"Visa", args{card: "4987 6543 2109 8765"}, "4987****8765"},
		{"MasterCard", args{card: "2720 9876 5432 1001"}, "2720****1001"},
		{"American Express", args{card: "3400 123456 78901"}, "3400****8901"},
		{"借记卡", args{card: "6225 8801 3770 6509"}, "6225****6509"},
		{"信用卡", args{card: "6217 8600 1234 5678 901"}, "6217****8901"},
		{"对公银行账户", args{card: "11010400000112345678"}, "1101****5678"},
		{"单位结算卡", args{card: "6225880177709999"}, "6225****9999"},
		{"存折", args{card: "10411000123ABCD56789"}, "1041****6789"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BankCard(tt.args.card); got != tt.want {
				t.Errorf("BankCard() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMobile(t *testing.T) {
	type args struct {
		mobile string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{"case 0", args{mobile: "13812345678"}, "138****5678"},
		{"case 1", args{mobile: "139 1234 5678"}, "139****5678"},
		{"case 1", args{mobile: "+8615512345678"}, "861********78"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mobile(tt.args.mobile); got != tt.want {
				t.Errorf("Mobile() = %v, want %v", got, tt.want)
			}
		})
	}
}

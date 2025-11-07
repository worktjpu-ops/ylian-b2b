package notify

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAesECBDecrypt(t *testing.T) {
	encrypt, _ := base64.StdEncoding.DecodeString("Lj9wW/Ek9QYGFX4OX2zLwA==")
	type args struct {
		ciphertext []byte
		key        []byte
	}
	tests := []struct {
		name    string
		args    args
		want    []byte
		wantErr assert.ErrorAssertionFunc
	}{
		{"test", args{encrypt, []byte("thisisa128bitkey")}, []byte("originData"), assert.NoError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AesECBDecrypt(tt.args.ciphertext, tt.args.key)
			if !tt.wantErr(t, err, fmt.Sprintf("AesECBDecrypt(%v, %v)", tt.args.ciphertext, tt.args.key)) {
				return
			}
			assert.Equalf(t, tt.want, got, "AesECBDecrypt(%v, %v)", tt.args.ciphertext, tt.args.key)
		})
	}
}

package verifiers

import (
	"context"
	"crypto/rsa"
	"testing"
)

const (
	testPubKeyID = "YOP-SHA256-RSA2048"
	testPubKey   = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAvna1LZdfyPHc5kofZIb+hloVmATBm/fiQIJZFkbsvCG3VrV7c8N+sP3LZ6FNbGJhIk9woMk793HF9A3aLvGJjsNoOCnVRQ2GYvZtARnGiUC2ZfSikWldOd4od8ePI3XtDtNBjeeeGKhOEx3T7AIVPJK6MHWM35ODG0J5vgmCZVwslRSvqCYQO+XCdo/576CGllbIQij5JEIAZ2rXT4bBHKx2DpxYpxjhoY3q8IZe953OAs4x2Y8hIwL+OVfH1VXT4qiENsglMUbsr4QV20zWYi7B13YeSCNk3yVOwJvnDgs29154tdUKCu6jTewQcz1+GNRECZBJ7W2erz7UJMJDCQIDAQAB"
)

var (
	pubKey *rsa.PublicKey
)

func init() {
	var err error
	pubKey, err = parsePubKey(testPubKey)
	if err != nil {
		panic(err)
	}
}

func TestWechatPayPubKeyVerifier(t *testing.T) {
	type args struct {
		ctx          context.Context
		serialNumber string
		message      string
		signature    string
	}
	tests := []struct {
		name    string
		fields  *rsa.PublicKey
		args    args
		wantErr bool
	}{
		{
			name:   "verify success",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: testPubKeyID,
				signature:    testExpectedSignature,
				message:      "1234567890_-",
			},
			wantErr: false,
		},
		{
			name:   "verify failed",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: testPubKeyID,
				signature:    testExpectedSignature,
				message:      "wrong source",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with null context",
			fields: pubKey,
			args: args{
				ctx:          nil,
				serialNumber: testPubKeyID,
				signature:    testExpectedSignature,
				message:      "source",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with empty keyId",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: "",
				signature:    testExpectedSignature,
				message:      "source",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with empty message",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: testPubKeyID,
				signature:    testExpectedSignature,
				message:      "",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with empty signature",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: testPubKeyID,
				signature:    "",
				message:      "source",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with non-base64 signature",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: testPubKeyID,
				signature:    "invalid base64 signature",
				message:      "source",
			},
			wantErr: true,
		},
		{
			name:   "verify failed with no corresponding pubkey",
			fields: pubKey,
			args: args{
				ctx:          context.Background(),
				serialNumber: "invalid serial number",
				signature:    testExpectedSignature,
				message:      "source",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var verifier = NewSHA256WithRSAPubkeyVerifier(testPubKeyID, *tt.fields)
			if err := verifier.Verify(tt.args.ctx, tt.args.serialNumber, tt.args.message,
				tt.args.signature); (err != nil) != tt.wantErr {
				t.Errorf("Verify() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

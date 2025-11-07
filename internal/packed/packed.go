package packed

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	_ "embed"
)

var authLoginRSA []byte

func LoginRSA() *rsa.PrivateKey {
	key, _ := x509.ParsePKCS1PrivateKey(authLoginRSA)
	return key
}

var extPriRSA []byte

func ExternalRSA() []byte {
	return extPriRSA
}

//go:embed swagger/index.html
var swaggerUI string

func Swagger() string {
	return swaggerUI
}

func init() {
	if key, err := rsa.GenerateKey(rand.Reader, 2048); err == nil {
		authLoginRSA = x509.MarshalPKCS1PrivateKey(key)
	}
}

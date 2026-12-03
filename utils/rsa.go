package utils

import (
	"crypto/rand"
	"crypto/rsa"
)

func GenerateRSAKey() (*rsa.PrivateKey, error) {

	return rsa.GenerateKey(
		rand.Reader,
		2048,
	)
}

func EncryptRSA(
	data []byte,
	publicKey *rsa.PublicKey,
) ([]byte, error) {

	return rsa.EncryptPKCS1v15(
		rand.Reader,
		publicKey,
		data,
	)
}

func DecryptRSA(
	data []byte,
	privateKey *rsa.PrivateKey,
) ([]byte, error) {

	return rsa.DecryptPKCS1v15(
		rand.Reader,
		privateKey,
		data,
	)
}
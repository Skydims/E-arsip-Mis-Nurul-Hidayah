package utils

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
)

func LoadPublicKey() (*rsa.PublicKey, error) {

	data, err := os.ReadFile(
		StoragePath("keys", "public.pem"),
	)

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)

	if block == nil {
		return nil, errors.New(
			"gagal membaca public key",
		)
	}

	return x509.ParsePKCS1PublicKey(
		block.Bytes,
	)
}

func LoadPrivateKey() (*rsa.PrivateKey, error) {

	data, err := os.ReadFile(
		StoragePath("keys", "private.pem"),
	)

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)

	if block == nil {
		return nil, errors.New(
			"gagal membaca private key",
		)
	}

	return x509.ParsePKCS1PrivateKey(
		block.Bytes,
	)
}

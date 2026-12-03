package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
)

func GenerateAndSaveKeys() error {

	if err := os.MkdirAll(StoragePath("keys"), 0755); err != nil {
		return err
	}

	privateKey, err := rsa.GenerateKey(
		rand.Reader,
		2048,
	)

	if err != nil {
		return err
	}

	privateFile, err := os.Create(
		StoragePath("keys", "private.pem"),
	)

	if err != nil {
		return err
	}

	defer privateFile.Close()

	privateBytes :=
		x509.MarshalPKCS1PrivateKey(
			privateKey,
		)

	pem.Encode(
		privateFile,
		&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: privateBytes,
		},
	)

	publicBytes :=
		x509.MarshalPKCS1PublicKey(
			&privateKey.PublicKey,
		)

	publicFile, err := os.Create(
		StoragePath("keys", "public.pem"),
	)

	if err != nil {
		return err
	}

	defer publicFile.Close()

	pem.Encode(
		publicFile,
		&pem.Block{
			Type:  "RSA PUBLIC KEY",
			Bytes: publicBytes,
		},
	)

	return nil
}

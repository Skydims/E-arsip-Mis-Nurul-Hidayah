package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
)

func EncryptAES(
	plainData []byte,
	key []byte,
) ([]byte, error) {

	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	cipherText := make(
		[]byte,
		aes.BlockSize+len(plainData),
	)

	iv := cipherText[:aes.BlockSize]

	if _, err := io.ReadFull(
		rand.Reader,
		iv,
	); err != nil {
		return nil, err
	}

	stream := cipher.NewCFBEncrypter(
		block,
		iv,
	)

	stream.XORKeyStream(
		cipherText[aes.BlockSize:],
		plainData,
	)

	return cipherText, nil
}

func DecryptAES(
	cipherText []byte,
	key []byte,
) ([]byte, error) {

	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	iv := cipherText[:aes.BlockSize]

	cipherText = cipherText[aes.BlockSize:]

	stream := cipher.NewCFBDecrypter(
		block,
		iv,
	)

	stream.XORKeyStream(
		cipherText,
		cipherText,
	)

	return cipherText, nil
}

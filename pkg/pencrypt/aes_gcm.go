package pencrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

func (p *AesEncryptor) EncryptGCM(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(p.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

func (p *AesEncryptor) DecryptGCM(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(p.key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

func (p *AesEncryptor) EncryptGCMToBase64(plaintext string) (string, error) {
	ciphertext, err := p.EncryptGCM([]byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (p *AesEncryptor) DecryptGCMFromBase64(ciphertext string) (string, error) {
	text, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	plaintext, err := p.DecryptGCM(text)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func (p *AesEncryptor) EncryptGCMToBase64Url(plaintext string) (string, error) {
	ciphertext, err := p.EncryptGCM([]byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (p *AesEncryptor) DecryptGCMFromBase64Url(ciphertext string) (string, error) {
	text, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	plaintext, err := p.DecryptGCM(text)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

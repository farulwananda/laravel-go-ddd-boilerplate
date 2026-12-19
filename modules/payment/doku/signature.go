package doku

import (
	"bytes"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"os"
	"strings"
)

// AccessTokenSignature is the X-SIGNATURE of the B2B access token request: SHA256withRSA over
// "clientId|timestamp", base64.
//
// See https://developers.doku.com/get-started-with-doku-api/signature-component/snap/asymmetric-signature
func AccessTokenSignature(clientID, timestamp string, key *rsa.PrivateKey) (string, error) {
	digest := sha256.Sum256([]byte(clientID + "|" + timestamp))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// TransactionSignature is the X-SIGNATURE of transactions and notifications: HMAC-SHA512 with the client secret
// over "METHOD:path:accessToken:lowercase(hex(sha256(minifiedBody))):timestamp", base64.
//
// See https://developers.doku.com/get-started-with-doku-api/signature-component/snap/symmetric-signature
func TransactionSignature(method, path, accessToken string, minifiedBody []byte, timestamp, clientSecret string) string {
	bodyHash := sha256.Sum256(minifiedBody)
	stringToSign := strings.Join([]string{
		strings.ToUpper(method), path, accessToken, strings.ToLower(hex.EncodeToString(bodyHash[:])), timestamp,
	}, ":")
	mac := hmac.New(sha512.New, []byte(clientSecret))
	mac.Write([]byte(stringToSign))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Minify encodes body the same way for sending and for signing: compact, with slashes and HTML characters as they
// are.
func Minify(body any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(body); err != nil {
		return nil, err
	}

	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// parsePrivateKey reads a PEM RSA key, or the file it names. An encrypted key needs passphrase and must use the
// legacy PEM encryption (Proc-Type: 4,ENCRYPTED); convert a PKCS#8 encrypted key with openssl first.
func parsePrivateKey(keyOrPath, passphrase string) (*rsa.PrivateKey, error) {
	data := []byte(keyOrPath)
	if !strings.Contains(keyOrPath, "-----BEGIN") {
		read, err := os.ReadFile(keyOrPath)
		if err != nil {
			return nil, errors.New("the DOKU private key cannot be read")
		}
		data = read
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("the DOKU private key is not PEM")
	}
	der := block.Bytes
	//lint:ignore SA1019 DOKU keys are often legacy-encrypted PEM; this is the standard library's only reader for it.
	if x509.IsEncryptedPEMBlock(block) { //nolint:staticcheck
		decrypted, err := x509.DecryptPEMBlock(block, []byte(passphrase)) //nolint:staticcheck
		if err != nil {
			return nil, errors.New("the DOKU private key passphrase is wrong")
		}
		der = decrypted
	}

	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, errors.New("the DOKU private key cannot be parsed")
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("the DOKU private key is not an RSA key")
	}

	return key, nil
}

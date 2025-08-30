package cult

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

func encryptDeviceId(deviceId string) string {
	// PEM formatted public key
	pemKey := `-----BEGIN PUBLIC KEY-----
MIICIjANBgkqhkiG9w0BAQEFAAOCAg8AMIICCgKCAgEAlFNJVFjLY+Gm+SazaKDH
KV0geHSVDMIKL+Aw2lwqx3pk9sk1VRGrWHJDJfXhNmemOxanoTq+tUvrxN1z9AIm
cf8ze7WoPR0CIiP3LBzsd6o7f3IUPLpzGmiBouEHfpdcJASv6tll1U/qQJ5PoG5m
Lv1CrOOthkFOlVABl7C/7Ly4cK8qCWLIH9ka8G9jtsBdmIzREcrEftFnGSiyOTS/
P3BewrhhCf0DgaiMbkdReSMzNUlxgnBTZM8qcdUX5Z+bk9GiWUS3wdkTkvUk8sxK
eOx++CE9adoBMjMltV1/BRr5fZSdq4BZE1cMjIk/4jpU/dyk3YFdicm5/oh31JnH
Kz4O5DVrOOzRKmRTGmJXQpcC9HTbFOJ1uJiy2JqTwQ8xhmSufNf7eaLa0PBIx9um
0wsXoKBGw1g+QZos35hi/iWO4QEzR8nBKE0wZ4xcK54Gs/Tgrx4dbDgLmlRRFIms
LWN6JtsQy/yiKo2Qe9ZnGDN1ln/3PwtsGQIIybWLS1wHVrOqaFfMlrCCovyJfCOn
ZMA/zlzj7wLJEOXXRNOd+5dIgGbe6lj46slgCbEkNFGbSl+fyJCL62PkJufkIE3Y
YgOXDyiYkXBGM76OiajO6Pd+s2VV1zetNX1Z4IQcayCgCjq9yUghDGVksQy8Qqkv
+BNz4Ti7Q4+IRFDvLD8F1UMCAwEAAQ==
-----END PUBLIC KEY-----`

	// Decode PEM block
	block, _ := pem.Decode([]byte(pemKey))
	if block == nil || block.Type != "PUBLIC KEY" {
		panic("failed to decode PEM block containing public key")
	}

	// Parse DER bytes
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		panic(err)
	}

	// Cast to RSA public key
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		panic("not RSA public key")
	}

	// Encrypt
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPub, []byte(deviceId))
	if err != nil {
		panic(err)
	}

	// return b64encode
	return base64.StdEncoding.EncodeToString(ciphertext)
}

func genRandomDeviceId() string {
	b := make([]byte, 8)

	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func getDefaultHeaders(c *Cult) *http.Header {
	defaultHeaders := map[string]string{
		"Appsource":         "flutter",
		"User-Agent":        "okhttp/4.9.3",
		"X-Tenant-Id":       "curefit",
		"X-Request-Id":      uuidv4(),
		"Timezone":          "IST",
		"Microappversion":   "4.0.0",
		"Clientversion":     "11.23",
		"Osname":            "android",
		"Deviceid":          c.DeviceId,
		"Accept":            "application/json",
		"At":                "CFAPP:" + uuidv4(),
		"Encrypteddeviceid": c.EncryptedDeviceId,
		"Devicemodel":       "cult.go",
		"Devicebrand":       "Bruv",
		"Content-Type":      "application/json; charset=utf-8",
	}

	ret := http.Header{}
	for k, v := range defaultHeaders {
		ret.Add(k, v)
	}
	return &ret
}

func uuidv4() string {
	return uuid.New().String()
}

func unmarshalResToStruct(res *http.Response, toStruct any) error {
	var body []byte = []byte("")
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if err := json.Unmarshal(body, toStruct); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return nil
}

func raiseErrorCodeNotFound(res *http.Response, okCodes []int) error {
	if slices.Contains(okCodes, res.StatusCode) {
		return nil
	}

	var body []byte
	body, err := io.ReadAll(res.Body)
	if err != nil {
		body = []byte("")
	}

	defer func() {
		res.Body.Close()
		if len(body) > 0 {
			res.Body = io.NopCloser(bytes.NewReader(body))
		}
	}()

	return fmt.Errorf("don't know status code %d for req \"%s\". Body: %s", res.StatusCode, res.Request.URL.String(), body)
}

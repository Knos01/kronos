package googlecalendar

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// scope allows events only, and only in calendars shared with the account.
	scope = "https://www.googleapis.com/auth/calendar.events"
	// loginLifetime is the longest that Google accepts.
	loginLifetime = time.Hour
	// renewBefore renews the token before it expires.
	renewBefore = 5 * time.Minute
)

// account is a Google service account.
type account struct {
	email string
	keyID string
	key   *rsa.PrivateKey // secret
}

// parseKey reads the JSON key file of a service account. Its errors never
// quote the file.
func parseKey(file []byte) (account, error) {
	var content struct {
		Email string `json:"client_email"`
		KeyID string `json:"private_key_id"`
		Key   string `json:"private_key"`
	}
	if err := json.Unmarshal(file, &content); err != nil {
		return account{}, errors.New("the Google key file is not JSON")
	}
	block, _ := pem.Decode([]byte(content.Key))
	if content.Email == "" || block == nil {
		return account{}, errors.New("the Google key file is not the key of a service account")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return account{}, errors.New("the Google key file has an unreadable key")
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return account{}, errors.New("the Google key file has no RSA key")
	}
	return account{email: content.Email, keyID: content.KeyID, key: key}, nil
}

// login gets a token, unless there is one that is still valid.
func (c *Client) login(ctx context.Context) error {
	if c.token != "" && c.now().Before(c.tokenExpires.Add(-renewBefore)) {
		return nil
	}
	assertion, err := c.account.assertion(c.now())
	if err != nil {
		return err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("Google login: invalid request")
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	status, content, err := send(request)
	if err != nil {
		return fmt.Errorf("Google login: %w", err)
	}
	var answer struct {
		Token   string `json:"access_token"`
		Seconds int    `json:"expires_in"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(content, &answer); err != nil {
		return fmt.Errorf("Google login: unreadable answer with status %d", status)
	}
	if status != http.StatusOK || answer.Token == "" {
		return fmt.Errorf("Google login: status %d %s", status, word(answer.Error))
	}
	c.token = answer.Token
	c.tokenExpires = c.now().Add(time.Duration(answer.Seconds) * time.Second)
	return nil
}

// assertion is the signed statement that Google exchanges for a token: a JSON
// Web Token (RFC 7523).
func (a account) assertion(now time.Time) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": a.keyID})
	if err != nil {
		return "", fmt.Errorf("Google login: %w", err)
	}
	claims, err := json.Marshal(map[string]any{
		"iss": a.email, "scope": scope, "aud": defaultTokenURL,
		"iat": now.Unix(), "exp": now.Add(loginLifetime).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("Google login: %w", err)
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", errors.New("Google login: the request cannot be signed")
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

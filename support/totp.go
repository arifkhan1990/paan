package support

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// GenerateTOTPSecret returns a 160-bit base32 secret suitable for RFC 6238
// authenticator apps.
func GenerateTOTPSecret() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw), nil
}

func ProvisioningURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)

	return fmt.Sprintf(
		"otpauth://totp/%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		label, secret, url.QueryEscape(issuer),
	)
}

// VerifyTOTP accepts the current 30-second window and one step either side to
// tolerate device clock drift.
func VerifyTOTP(secret, code string, at time.Time) bool {
	_, ok := VerifyTOTPStep(secret, code, at)

	return ok
}

// VerifyTOTPStep also reports the accepted time-step so callers can reject a
// code already used in the same window (authentication.md §5 — replay
// defence). A negative offset is possible when the device clock runs ahead;
// the caller stores the accepted step, not the server's current step.
func VerifyTOTPStep(secret, code string, at time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return 0, false
	}
	expected, err := strconv.Atoi(code)
	if err != nil {
		return 0, false
	}

	key, err := decodeSecret(secret)
	if err != nil {
		return 0, false
	}

	counter := at.Unix() / 30
	for offset := int64(-1); offset <= 1; offset++ {
		if totp(key, uint64(counter+offset)) == expected {
			return counter + offset, true
		}
	}

	return 0, false
}

// GenerateRecoveryCodes returns human-readable one-time codes and their
// SHA-256 hashes. Only the hashes are persisted.
func GenerateRecoveryCodes(count int) ([]string, []string, error) {
	codes := make([]string, 0, count)
	hashes := make([]string, 0, count)
	for range count {
		raw := make([]byte, 5)
		if _, err := rand.Read(raw); err != nil {
			return nil, nil, err
		}
		code := strings.ToUpper(hex.EncodeToString(raw))
		code = code[0:5] + "-" + code[5:10]
		codes = append(codes, code)
		hashes = append(hashes, RecoveryCodeHash(code))
	}

	return codes, hashes, nil
}

func RecoveryCodeHash(code string) string {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	sum := sha256.Sum256([]byte(normalized))

	return hex.EncodeToString(sum[:])
}

// TOTPCode returns the six-digit code for a secret at a point in time. It is
// exported for tests and operational tooling; never log the result.
func TOTPCode(secret string, at time.Time) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", totp(key, uint64(at.Unix()/30))), nil
}

func decodeSecret(secret string) ([]byte, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	normalized = strings.TrimRight(normalized, "=")

	return base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(normalized)
}

func totp(key []byte, counter uint64) int {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binaryCode := (uint32(sum[offset])&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])

	return int(binaryCode % 1_000_000)
}

package support

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// ChallengePurpose keeps a login challenge from being spent on enrolment or
// the other way round.
type ChallengePurpose string

const (
	ChallengeLogin    ChallengePurpose = "login"
	ChallengeEnroll   ChallengePurpose = "enroll"
	challengeLifetime                  = 5 * time.Minute
	challengeMaxFails                  = 10
)

type challengeClaims struct {
	UserID  int64            `json:"uid"`
	Session string           `json:"sid"`
	Purpose ChallengePurpose `json:"purpose"`
	Nonce   string           `json:"nonce"`
	Expires int64            `json:"exp"`
}

// ChallengeState is the server half of a second-factor challenge. The signed
// token carries no permissions: the handler reads only this state and the
// cache enforces single-use (authentication.md §5).
type ChallengeState struct {
	UserID   int64            `json:"user_id"`
	Session  string           `json:"session"`
	Purpose  ChallengePurpose `json:"purpose"`
	Failures int              `json:"failures"`
}

// IssueChallenge creates a signed, short-lived token bound to the user and
// the pre-authentication session, plus the cache row that makes it single-use.
func IssueChallenge(r *web.Request, userID int64, purpose ChallengePurpose) (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	claims := challengeClaims{
		UserID:  userID,
		Session: r.Session().ID(),
		Purpose: purpose,
		Nonce:   hex.EncodeToString(nonce),
		Expires: time.Now().Add(challengeLifetime).Unix(),
	}
	token, err := signChallenge(r, claims)
	if err != nil {
		return "", err
	}

	state := ChallengeState{UserID: userID, Session: claims.Session, Purpose: purpose}
	if err := cache.Put(r, challengeKey(claims.Nonce), state, challengeLifetime); err != nil {
		return "", err
	}

	return token, nil
}

// ReadChallenge verifies the signature and lifetime, matches the token to the
// current pre-authentication session, and returns the cache state and key.
func ReadChallenge(r *web.Request, token string, purpose ChallengePurpose) (*ChallengeState, string, error) {
	claims, err := parseChallenge(r, token)
	if err != nil {
		return nil, "", err
	}
	if claims.Session != r.Session().ID() || claims.Purpose != purpose {
		return nil, "", errors.New("This challenge is not valid for this sign-in.")
	}

	key := challengeKey(claims.Nonce)
	state, ok, err := cache.Get[ChallengeState](r, key)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "", errors.New("This challenge has already been used or has expired.")
	}

	return &state, key, nil
}

// FailChallenge records a rejected code. After the configured failure count
// the caller must invalidate the challenge and force re-authentication.
func FailChallenge(r *web.Request, key string, state *ChallengeState) error {
	state.Failures++

	return cache.Put(r, key, *state, challengeLifetime)
}

func ChallengeLocked(state *ChallengeState) bool {
	return state.Failures >= challengeMaxFails
}

// ConsumeChallenge burns a token after a successful second factor.
func ConsumeChallenge(r *web.Request, key string) error {
	return cache.Forget(r, key)
}

// StoreEnrollmentCodes keeps the plaintext recovery codes just long enough
// for the confirm call to show them once; the database holds only hashes.
func StoreEnrollmentCodes(r *web.Request, userID int64, codes []string) error {
	return cache.Put(r, enrollmentKey(r, userID), codes, challengeLifetime)
}

// TakeEnrollmentCodes returns the codes and removes them from the cache.
func TakeEnrollmentCodes(r *web.Request, userID int64) ([]string, error) {
	key := enrollmentKey(r, userID)
	codes, ok, err := cache.Get[[]string](r, key)
	if err != nil || !ok {
		return nil, err
	}
	if err := cache.Forget(r, key); err != nil {
		return nil, err
	}

	return codes, nil
}

func enrollmentKey(r *web.Request, userID int64) string {
	return "mfa:enroll:" + strconv.FormatInt(userID, 10) + ":" + r.Session().ID()
}

func challengeKey(nonce string) string {
	return "mfa:challenge:" + nonce
}

func signChallenge(r *web.Request, claims challengeClaims) (string, error) {
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(config.From(r).App.Key))
	mac.Write([]byte(encoded))

	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func parseChallenge(r *web.Request, token string) (challengeClaims, error) {
	var claims challengeClaims
	parts := splitToken(token)
	if len(parts) != 2 {
		return claims, errors.New("That authentication challenge is invalid.")
	}

	mac := hmac.New(sha256.New, []byte(config.From(r).App.Key))
	mac.Write([]byte(parts[0]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(mac.Sum(nil), signature) {
		return claims, errors.New("That authentication challenge is invalid.")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || json.Unmarshal(payload, &claims) != nil {
		return claims, errors.New("That authentication challenge is invalid.")
	}
	if claims.Expires < time.Now().Unix() {
		return claims, errors.New("That authentication challenge has expired.")
	}

	return claims, nil
}

func splitToken(token string) []string {
	for i := len(token) - 1; i >= 0; i-- {
		if token[i] == '.' {
			return []string{token[:i], token[i+1:]}
		}
	}

	return nil
}

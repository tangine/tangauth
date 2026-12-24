//ff:func feature=auth type=util control=sequence
//ff:what tokenExpiry — 최초 세션 만료 시각을 갱신 시에도 유지하고 토큰 만료 시각을 제한한다
package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func tokenExpiry(now time.Time, ttl, sessionTTL time.Duration, claims jwt.MapClaims) (time.Time, error) {
	exp := now.Add(ttl)
	if sessionTTL <= 0 {
		return exp, nil
	}
	limit := now.Add(sessionTTL)
	if prior, ok := claims["session_until"]; ok {
		sec, err := strconv.ParseInt(fmt.Sprint(prior), 10, 64)
		if err != nil {
			return time.Time{}, fmt.Errorf("auth: invalid session deadline")
		}
		if prev := time.Unix(sec, 0); prev.Before(limit) {
			limit = prev
		}
	}
	if limit.Unix() <= now.Unix() {
		return time.Time{}, fmt.Errorf("auth: session expired")
	}
	claims["session_until"] = limit.Unix()
	if exp.After(limit) {
		return limit, nil
	}
	return exp, nil
}

//ff:func feature=auth type=util control=iteration dimension=1
//ff:what TestSessionClaims — 세션 시작 시각으로 갱신 전후 토큰 만료 시각을 제한하고, 잘못된 시작 시각과 발급자·대상은 거부한다
package auth

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestSessionClaims(t *testing.T) {
	useJWTConfig(t)
	cfg := currentConfig()
	cfg.Issuer, cfg.Audience, cfg.SessionTTL = "issuer", "audience", 24*time.Hour
	Configure(cfg)
	ctx := tangine.NewContext()
	input := tangine.Backing{
		tangine.InSpec{Name: "session-start", Path: []string{"start"}},
		tangine.OutSpec{Name: "refresh-token", Path: []string{"original"}},
	}
	if err := RefreshToken(ctx, input); err == nil {
		t.Fatal("missing session start reset the deadline")
	}
	ctx.Set("start", time.Now().Add(-2*cfg.SessionTTL).Format(time.RFC3339Nano))
	if err := RefreshToken(ctx, input); err == nil {
		t.Fatal("issued a token for an expired session")
	}
	end := time.Now().Add(45 * time.Second)
	ctx.Set("start", end.Add(-cfg.SessionTTL).Format(time.RFC3339Nano))
	if err := RefreshToken(ctx, input); err != nil {
		t.Fatal(err)
	}
	err := RefreshRotate(ctx, tangine.Backing{
		tangine.InSpec{Name: "refresh-token", Path: []string{"original"}},
		tangine.OutSpec{Name: "refresh-token", Path: []string{"refresh"}},
		tangine.OutSpec{Name: "access-token", Path: []string{"access"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := json.Number(strconv.FormatInt(end.Unix(), 10))
	for _, key := range []string{"original", "refresh", "access"} {
		raw, _ := ctx.Get(key)
		got, err := parseToken(raw.(string))
		if err != nil || got["session_until"] != want || got["exp"] != want {
			t.Fatalf("%s deadline = %v, expiry = %v, want %v, error = %v", key, got["session_until"], got["exp"], want, err)
		}
	}
	token, _ := ctx.Get("access")
	cfg.Issuer = "other"
	Configure(cfg)
	if _, err := parseToken(token.(string)); err == nil {
		t.Fatal("accepted another issuer")
	}
	cfg.Issuer, cfg.Audience = "issuer", "other"
	Configure(cfg)
	if _, err := parseToken(token.(string)); err == nil {
		t.Fatal("accepted another audience")
	}
}

//ff:func feature=crypto type=util control=iteration dimension=1
//ff:what TestGenerateOTP — writes a base32 secret and otpauth URL; input, generate and Set errors are returned
package crypto

import (
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestGenerateOTP(t *testing.T) {
	ctx := tangine.NewContext()
	issuer := tangine.InSpec{Name: "issuer", Value: "ACME"}
	account := tangine.InSpec{Name: "account-name", Value: "user@example.com"}
	err := GenerateOTP(ctx, tangine.Backing{issuer, account,
		tangine.OutSpec{Name: "secret", Path: []string{"s"}},
		tangine.OutSpec{Name: "url", Path: []string{"u"}},
	})
	s, _ := ctx.Get("s")
	u, _ := ctx.Get("u")
	if err != nil || s == "" || !strings.HasPrefix(u.(string), "otpauth://totp/") {
		t.Fatalf("generate: %v %v %v", err, s, u)
	}
	bad := []tangine.Backing{
		{},
		{issuer},
		{tangine.InSpec{Name: "issuer", Value: ""}, account},
		{issuer, account, tangine.OutSpec{Name: "secret"}},
	}
	for i, sp := range bad {
		if err := GenerateOTP(ctx, sp); err == nil {
			t.Fatalf("case %d: want error", i)
		}
	}
}

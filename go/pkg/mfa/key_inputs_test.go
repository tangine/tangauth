//ff:func feature=mfa type=util control=iteration dimension=1
//ff:what TestKeyInputs — key-env·domain을 읽고, 하나라도 빠지면 오류
package mfa

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestKeyInputs covers every branch of keyInputs.
func TestKeyInputs(t *testing.T) {
	cases := []struct {
		name        string
		backing     tangine.Backing
		keyEnv, dom string
		wantErr     bool
	}{
		{"missing key-env", tangine.Backing{in("domain", "nisabit")}, "", "", true},
		{"missing domain", tangine.Backing{in("key-env", testKeyEnv)}, "", "", true},
		{"both", keyBacking(), testKeyEnv, "nisabit", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			keyEnv, dom, err := keyInputs(tangine.NewContext(), c.backing)
			if (err != nil) != c.wantErr || keyEnv != c.keyEnv || dom != c.dom {
				t.Errorf("keyInputs = (%q, %q, %v), want (%q, %q, wantErr %v)", keyEnv, dom, err, c.keyEnv, c.dom, c.wantErr)
			}
		})
	}
}

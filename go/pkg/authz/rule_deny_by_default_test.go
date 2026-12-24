//ff:func feature=authz type=rule control=sequence
//ff:what TestDenyByDefault — 일반 규칙은 언제나 +1(근거 없음)
package authz

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestDenyByDefault covers denyByDefault's single branch.
func TestDenyByDefault(t *testing.T) {
	if got, ev := denyByDefault(tangine.NewContext(), nil); got != 1 || ev != nil {
		t.Errorf("denyByDefault = (%v, %v), want (1, nil)", got, ev)
	}
}

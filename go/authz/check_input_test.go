//ff:func feature=authz type=util control=iteration dimension=1
//ff:what TestCheckInput — 필수 항목 누락과 입력 타입 오류 확인
package authz

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestCheckInput covers missing and mistyped inputs.
func TestCheckInput(t *testing.T) {
	in := func(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }
	base := tangine.Backing{in("action", "Read"), in("resource", "gig")}
	errCases := []struct {
		name    string
		backing tangine.Backing
	}{
		{"missing action", tangine.Backing{}},
		{"missing resource", tangine.Backing{in("action", "Read")}},
		{"mistyped resource-id", append(append(tangine.Backing{}, base...), in("resource-id", int64(9)))},
		{"mistyped owners", append(append(tangine.Backing{}, base...), in("owners", map[string]any{}))},
	}
	for _, c := range errCases {
		t.Run(c.name, func(t *testing.T) {
			err := checkInput(tangine.NewContext(), c.backing)
			if err == nil {
				t.Fatal("expected input error")
			}
		})
	}

	if err := checkInput(tangine.NewContext(), base); err != nil {
		t.Fatal(err)
	}
}

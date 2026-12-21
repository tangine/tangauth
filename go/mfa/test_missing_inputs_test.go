//ff:func feature=mfa type=util control=iteration dimension=1
//ff:what missingInputs — 시험 도우미: 입력을 하나씩 빼고 부르면 fn 이 모두 오류인지 확인한다
package mfa

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func missingInputs(t *testing.T, fn func(tangine.Context, tangine.Backing) error, all tangine.Backing) {
	t.Helper()
	for i := range all {
		if err := fn(tangine.NewContext(), append(append(tangine.Backing{}, all[:i]...), all[i+1:]...)); err == nil {
			t.Fatalf("expected error without %s", all[i].(tangine.InSpec).Name)
		}
	}
}

//ff:func feature=crypto type=util control=sequence
//ff:what TestHashToken — SHA-256 hex 를 hash 로 내고, 입력 누락은 오류
package crypto

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestHashToken(t *testing.T) {
	ctx := tangine.NewContext()
	backing := tangine.Backing{tangine.InSpec{Name: "token", Value: "abc"}, tangine.OutSpec{Name: "hash", Path: []string{"h"}}}
	if err := HashToken(ctx, backing); err != nil {
		t.Fatal(err)
	}
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if v, _ := ctx.Get("h"); v != want {
		t.Fatalf("got %v", v)
	}
	if err := HashToken(ctx, tangine.Backing{}); err == nil {
		t.Fatal("expected missing token error")
	}
}

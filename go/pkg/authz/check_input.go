//ff:func feature=authz type=util control=sequence
//ff:what checkInput — 필수 입력과 선택 입력의 타입을 검증한다
package authz

import "github.com/tangine/tangine/go/pkg/tangine"

func checkInput(ctx tangine.Context, backing tangine.Backing) error {
	if _, err := tangine.Arg[string](ctx, backing, "action"); err != nil {
		return err
	}
	if _, err := tangine.Arg[string](ctx, backing, "resource"); err != nil {
		return err
	}
	if _, err := tangine.OptArg[string](ctx, backing, "resource-id"); err != nil {
		return err
	}
	_, err := tangine.OptArg[map[string]map[string]any](ctx, backing, "owners")
	return err
}

//ff:func feature=authz type=rule control=sequence
//ff:what policyAllows — 호스트 판정이 명시적으로 허용할 때만 기본 거부를 반박한다
package authz

import (
	"errors"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func policyAllows(ctx tangine.Context, _ tangine.Backing) (float64, any) {
	raw, _ := ctx.Get("policy")
	policy, _ := raw.(func(tangine.Context, tangine.Backing) (float64, any))
	if policy == nil {
		return -1, errors.New("authz not initialized")
	}
	if v, _ := ctx.Get("input-error"); v != nil {
		return -1, v
	}
	original, _ := ctx.Get("ctx")
	args, _ := ctx.Get("backing")
	verdict, evidence := policy(original.(tangine.Context), args.(tangine.Backing))
	if err, ok := evidence.(error); ok {
		return -1, err
	}
	if verdict != 1 {
		return -1, errors.New("forbidden")
	}
	return 1, nil
}

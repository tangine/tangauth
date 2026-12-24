//ff:func feature=mfa type=util control=sequence
//ff:what keyBacking — 시험 도우미: key-env·domain 입력 뒤에 나머지 backing 를 붙인다
package mfa

import "github.com/tangine/tangine/go/pkg/tangine"

func keyBacking(rest ...tangine.Spec) tangine.Backing {
	return append(tangine.Backing{in("key-env", testKeyEnv), in("domain", "nisabit")}, rest...)
}

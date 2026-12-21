//ff:func feature=mfa type=util control=sequence
//ff:what in — 시험 도우미: 값 입력 InSpec
package mfa

import "github.com/tangine/tangine/go/pkg/tangine"

func in(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }

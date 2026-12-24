//ff:func feature=mfa type=util control=sequence
//ff:what out — 시험 도우미: 이름과 같은 맥락 키로 쓰는 OutSpec
package mfa

import "github.com/tangine/tangine/go/pkg/tangine"

func out(name string) tangine.OutSpec { return tangine.OutSpec{Name: name, Path: []string{name}} }

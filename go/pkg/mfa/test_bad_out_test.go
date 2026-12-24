//ff:func feature=mfa type=util control=sequence
//ff:what badOut — 시험 도우미: 경로가 없어 Backing.Set 이 실패하는 OutSpec
package mfa

import "github.com/tangine/tangine/go/pkg/tangine"

func badOut(name string) tangine.OutSpec { return tangine.OutSpec{Name: name} }

//ff:func feature=mfa type=util control=sequence
//ff:what keyInputs — 입력 key-env(마스터 키 환경 변수 이름)·domain(키 분리 이름)을 읽는다
package mfa

import "github.com/tangine/tangine/go/pkg/tangine"

// keyInputs reads the inputs every mfa function shares: key-env, the NAME of
// the environment variable holding the 64-hex master key, and domain, the
// label that separates this application's derived keys and AAD from others.
func keyInputs(ctx tangine.Context, backing tangine.Backing) (keyEnv, domain string, err error) {
	keyEnv, err = tangine.Arg[string](ctx, backing, "key-env")
	if err != nil {
		return "", "", err
	}
	domain, err = tangine.Arg[string](ctx, backing, "domain")
	if err != nil {
		return "", "", err
	}
	return keyEnv, domain, nil
}

//ff:func feature=auth type=util control=sequence
//ff:what HashPassword — do: 평문 비밀번호를 bcrypt 해시로 바꿔 hashed-password 로 낸다
package auth

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"golang.org/x/crypto/bcrypt"
)

// @func hashPassword
// @description 평문 비밀번호를 bcrypt 해시로 변환한다

// HashPassword is a do: it hashes the input password with bcrypt
// (cost = bcrypt.DefaultCost) and writes the hash to the output
// hashed-password. A bcrypt failure (e.g. a password over 72 bytes) is
// returned as is.
func HashPassword(ctx tangine.Context, backing tangine.Backing) error {
	password, err := tangine.Arg[string](ctx, backing, "password")
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return backing.Set(ctx, "hashed-password", string(hash))
}

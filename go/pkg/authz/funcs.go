//ff:type feature=authz type=model
//ff:what Funcs — the authz package's TANGDOWN-callable functions (Check)
package authz

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"Check": {Fn: Check, Usage: `
in:
  action: string
  resource: string
  resource-id: string
  claim: any
  owners: map[string]map[string]any
`},
}

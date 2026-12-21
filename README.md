# tangoauth

Authentication and authorization building blocks for Go applications using TANGO. The host loads users and ownership data. The library evaluates the supplied facts.

## Document access example

[Access.tango.md](tango/authdemo/Access.tango.md) checks a verified claim before evaluating permission to read a document. The host calls [authz.Init](go/authz/init.go) with a trusted rule before serving requests and handles initialization errors. Each request supplies `claim` and a string `id`. The workflow returns a 401 response for a failed login check and a 403 response for a denied read.

[authz.Check](go/authz/check.go) defaults to denial. Only a full positive verdict without an error grants permission. **Leave `DISABLE_AUTHZ` unset in production.** Setting it to `1` bypasses the authorization check.

| Go package | Responsibility |
| --- | --- |
| [auth](go/auth/) | JWT, cookies and password checks |
| [authz](go/authz/) | Host policy and ownership checks |
| [crypto](go/crypto/) | Cryptographic helpers including OTP verification |
| [mfa](go/mfa/) | Multi-factor authentication checks |
| [redact](go/redact/) | Masking sensitive values |

The demo also uses the policy package from tangobiz and errors from tangostd. The TANGO resolver maps logical imports such as `tangostd/authz` to their Go implementations.

## Run the Go tests

Use Go 1.27.4 and Git. Start in an empty directory. The [module](go/go.mod) resolves Toulmin through a local replacement, so keep the two repositories side by side.

```sh
git clone https://github.com/toulminhq/toulmin.git
git clone https://github.com/toulminhq/tangoauth.git
cd tangoauth/go
GOWORK=off go test ./...
```

When importing `github.com/toulminhq/tangoauth/go` from another module, include both Go modules in your workspace. Dependency modules' local replacements do not propagate to the importing module.

## Check the TANGO examples

Install the [TANGO CLI](https://github.com/toulminhq/tango) and ensure `tango` is on PATH. Continue from the previous directory. The following commands create a shared workspace in the checkout parent. For an existing workspace, use `go work use` instead of `go work init` and add only missing modules.

```sh
cd ../..
for lib in tangostd tangobiz tangoweb tangocore; do
  git clone "https://github.com/toulminhq/$lib.git"
done
go work init ./toulmin/go ./tangoauth/go ./tangostd/go ./tangobiz/go ./tangoweb/go ./tangocore/go
cd tangoauth/go
GOWORK=auto tango check md ../tango/authdemo
```

## Contributors

[Park Jun Woo](https://github.com/park-jun-woo) leads design and development. [OpenAI Codex](https://github.com/codex) contributed to the implementation and documentation.

## License

[MIT](LICENSE). See [NOTICE](NOTICE) for dependency attribution.

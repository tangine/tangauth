# tangauth

[![version](https://img.shields.io/badge/version-v1.0.2-blue)](https://github.com/tangine/tangauth/releases)

TANGDOWN 기반 Go 앱의 인증과 권한 검사를 지원합니다. 호스트가 사용자와 소유권 정보를 불러오면 라이브러리가 그 근거를 평가합니다.

## 문서 접근 예제

[Access.tangdown.md](tangdown/authdemo/Access.tangdown.md)는 검증된 클레임을 확인한 뒤 문서 열람 권한을 판단합니다. 요청을 받기 전에 신뢰하는 규칙으로 [authz.Init](go/pkg/authz/init.go)을 호출하고 초기화 오류를 처리합니다. 요청마다 `claim`과 문자열 `id`를 전달합니다. 로그인 확인 실패 시 401, 열람 거부 시 403을 반환합니다.

[authz.Check](go/pkg/authz/check.go)는 기본적으로 접근을 거부합니다. 오류 없이 완전한 긍정 판정이 나와야 허용합니다. **운영 환경에서는 `DISABLE_AUTHZ`를 설정하지 마세요.** 값이 `1`이면 권한 검사를 건너뜁니다.

| Go 패키지 | 역할 |
| --- | --- |
| [auth](go/pkg/auth/) | JWT·쿠키·비밀번호 검사 |
| [authz](go/pkg/authz/) | 호스트 정책 및 소유권 확인 |
| [crypto](go/pkg/crypto/) | OTP 검증 등 암호화 관련 도구 |
| [mfa](go/pkg/mfa/) | 다중 요소 인증 검사 |
| [redact](go/pkg/redact/) | 민감한 값 마스킹 |

예제는 tangbiz의 policy와 tangstd의 errors 패키지도 사용합니다. TANGDOWN는 `tangstd/authz` 같은 논리 경로를 해당 Go 구현에 연결합니다.

## Go 테스트

Go 1.27.5와 Git을 준비하고 빈 디렉터리에서 시작합니다. [모듈](go/go.mod)이 로컬 경로로 Tangine을 참조하므로 두 저장소를 나란히 둡니다.

```sh
git clone https://github.com/tangine/tangine.git
git clone https://github.com/tangine/tangauth.git
cd tangauth/go
GOWORK=off go test ./...
```

다른 모듈에서 `github.com/tangine/tangauth/go`를 가져올 때는 두 Go 모듈을 모두 워크스페이스에 포함하세요. 의존 모듈의 로컬 replace 설정은 상위 모듈에 전파되지 않습니다.

## TANGDOWN 예제 검사

[TANGDOWN CLI](https://github.com/tangine/tangdown)를 설치하고 `tangdown`를 PATH에 추가합니다. 앞서 사용한 디렉터리에서 아래 명령으로 저장소들의 상위 폴더에 공유 워크스페이스를 만듭니다. 기존 워크스페이스라면 `go work init` 대신 `go work use`로 빠진 모듈만 추가합니다.

```sh
cd ../..
for lib in tangstd tangbiz tangweb tangcore; do
  git clone "https://github.com/tangine/$lib.git"
done
go work init ./tangine/go ./tangauth/go ./tangstd/go ./tangbiz/go ./tangweb/go ./tangcore/go
cd tangauth/go
GOWORK=auto tangdown check md ../tangdown/authdemo
```

## 기여자

[박준우](https://github.com/park-jun-woo)가 설계와 개발을 이끌고 [OpenAI Codex](https://github.com/codex)가 구현과 문서 작성에 참여했습니다.

## 라이선스

[MIT](LICENSE). 의존성 관련 고지는 [NOTICE](NOTICE)를 참조하세요.

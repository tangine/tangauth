# 문서 열람

호스트가 검증한 claim과 문서 식별자를 받는다. 호스트는 먼저 authz.Init으로 정책을 등록한다. 운영 환경에서는 DISABLE_AUTHZ를 설정하지 않는다. 인가를 끄면 두 번째 사안이 항상 통과한다.

## tangdown:주제
- 이 문서는 `authdemo` 의 `Access` 이다

## tangdown:참조
- `authz` 는 `tangstd/authz` 에서 참조한다
- `policy` 는 `tangstd/policy` 에서 참조한다
- `errors` 는 `tangstd/errors` 에서 참조한다

## tangdown:규칙
- `사용자확인` 은 {user: 맥락["claim"]} 을 기준으로 하는 `policy`.`IsAuthenticated` 쓰는 규칙이다
- `열람허가` 는 {action: "read", resource: "document", resource-id: 맥락["id"], claim: 맥락["claim"]} 을 기준으로 하는 `authz`.`Check` 쓰는 규칙이다

## tangdown:사안
- `로그인` 의 경우에
  1. `사용자확인` 은 일반 규칙이다
- `열람가능` 의 경우에
  1. `열람허가` 는 일반 규칙이다

## tangdown:업무
- `AuthorizeRead` 을 한다면
  1. `로그인` 이 아니면 {code: 401, message: "login_required"} 로 `errors`.`Response` 한다
  2. `id` 는 필수다
  3. `열람가능` 이 아니면 {code: 403, message: "forbidden"} 로 `errors`.`Response` 한다

# authz

요청을 받기 전에 `Init(policy, ownerships)`로 신뢰하는 앱 규칙을 등록합니다.
규칙은 원래 Toulmin 맥락과 backing을 받아 TANGDOWN 사안을 평가할 수 있습니다.
`Check`에는 문자열 `action`과 `resource`가 필요합니다. 선택 입력은 문자열 `resource-id`,
임의 타입의 `claim`, 자원·ID별 소유자 맵 `owners`입니다. 소유권 자료는 호스트가 불러옵니다.

기본값은 거부이며 오류 없이 +1을 받은 경우에만 허용합니다. 규칙 누락, 잘못된 입력,
부분 판정은 모두 거부합니다. `Init(nil, ...)`은 이전 규칙을 해제합니다.
`DISABLE_AUTHZ=1` 설정은 권한 검사를 건너뜁니다.

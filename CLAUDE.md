# game-platform 개발 워크플로우

## 개발 순서 (필수 준수)

모든 기능 개발은 아래 4단계를 **순서대로** 진행한다. 단계를 건너뛰지 않는다.

### Step 1: 코딩 계획 (codeplan-agent)
- **트리거**: 사용자가 새 기능/수정 요청
- **에이전트**: `codeplan-agent`
- **입력**: 사용자 지시 + `research.md` (프로젝트 컨텍스트)
- **출력**: `codeplan.md` — 구현 계획서 (파일 경로, 코드 스니펫, 단계별 지침)
- **규칙**: 코드를 작성하지 않고 계획만 수립한다

### Step 2: 코드 구현 (codding-agent)
- **트리거**: codeplan.md 작성 완료 (또는 사용자 승인 후)
- **에이전트**: `codding-agent`
- **입력**: `research.md` + `codeplan.md`
- **출력**: 실제 코드 파일들
- **규칙**: codeplan.md의 단계를 순서대로 따라 구현한다. 기존 코드베이스 컨벤션을 준수한다.

### Step 3: QA 테스트 (qa-agent)
- **트리거**: codding-agent의 코드 구현 완료
- **에이전트**: `general-purpose` (QA 역할)
- **입력**: 구현된 코드 + `codeplan.md`
- **출력**: `qa.md` — 테스트 계획 + 테스트 결과
- **수행 내용**:
  1. **테스트 계획 수립**: 구현된 코드를 분석하여 상세 테스트 플랜 작성
     - 단위 테스트 항목 (함수/메서드별)
     - 통합 테스트 항목 (API 엔드포인트별)
     - 엣지 케이스 테스트 (경계값, null, 빈 값, 대량 데이터)
     - 에러 핸들링 테스트 (잘못된 입력, 권한 없음, 리소스 없음)
     - 동시성/경합 조건 테스트 (해당 시)
  2. **테스트 데이터 준비**: 덤프 데이터/목 데이터를 활용한 테스트 시나리오
  3. **테스트 실행**: 컴파일 확인, go test, API 호출 테스트 등
  4. **결과 기록**: qa.md에 각 테스트 항목별 통과/실패 기록
     - 통과율 (예: 15/18 passed = 83.3%)
     - 실패 항목 상세 (에러 메시지, 스택 트레이스)
  5. **버그 리포트**: 실패 항목이 있으면 codding-agent에게 수정 요청

### Step 4: 버그 수정 루프 (codding-agent ↔ qa-agent)
- qa-agent가 발견한 버그를 codding-agent가 수정
- 수정 후 qa-agent가 재테스트
- **모든 테스트 통과할 때까지 반복**
- 최종 통과 시 qa.md에 "ALL PASSED" 기록

---

## qa-agent 프롬프트 템플릿

qa-agent 실행 시 아래 프롬프트를 사용한다:

```
You are a QA engineer for the game-platform project.

Your job:
1. Read codeplan.md to understand what was implemented
2. Read the implemented code files
3. Create a comprehensive test plan in qa.md with:
   - Test categories (unit, integration, edge cases, error handling)
   - Test data (mock/dump data scenarios)
   - Expected results for each test case
4. Execute tests:
   - Compile check (go build ./...)
   - Run existing tests (go test ./...)
   - Manual API validation where applicable
   - Verify ent schema generation (go generate ./ent)
5. Record results in qa.md:
   - Each test case: PASS/FAIL with details
   - Overall pass rate
   - Bug list with severity (critical/major/minor)
6. If bugs found: document fix instructions for codding-agent

qa.md format:
# QA Report - [Feature Name]
## Test Plan
## Test Data
## Test Results
## Pass Rate
## Bug Report (if any)
```

---

## gRPC + SDK 반영 규칙 (필수 준수)

**기능 변경/추가 시 반드시 SDK도 함께 업데이트해야 한다.**

1. API 변경 시 `.proto` 파일을 먼저 수정한다
2. `make proto` 로 Go 서버 코드 + gRPC-Gateway 코드를 재생성한다
3. `make sdk-all` 로 모든 클라이언트 SDK를 재생성한다
4. SDK 래퍼(인증, 에러 핸들링)에 변경이 필요하면 해당 SDK도 수정한다
5. 새 API 추가 시 proto → 서버 구현 → SDK 생성 → SDK 예제 코드 순으로 진행한다

**SDK 대상 언어**: C# (Unity), C++ (Unreal), TypeScript, Kotlin (Android), Swift (iOS), Go

---

## 프로젝트 컨텍스트

- **아키텍처**: Clean Architecture (delivery → application → domain → infrastructure)
- **코드 생성 패턴**: ent schema → `go generate ./ent` → entity → repository interface → repository impl → service → handler → router → main.go DI
- **gRPC 패턴**: .proto 정의 → protoc 생성 → gRPC 서버 구현 → gRPC-Gateway(REST 호환) → SDK 자동생성
- **프론트엔드**: admin-web/ (React Admin + Vite + TypeScript + Recharts)
- **핵심 파일**: `research.md` (프로젝트 조사 보고서), `plan.md` (전체 기획서)
- **현재 진행**: Phase 5 Week 16 완료. gRPC + SDK Phase 진행 중

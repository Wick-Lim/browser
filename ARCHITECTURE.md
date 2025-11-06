# Architecture

## 시스템 개요

Agent-Powered Browser는 3개의 주요 레이어로 구성되어 있습니다:

1. **Browser Engine Layer** - Chromium 기반 브라우저 엔진
2. **Agent Layer** - 59개 스킬을 가진 AI 에이전트 시스템
3. **API Layer** - REST API 서버

## 컴포넌트 다이어그램

```
┌──────────────────────────────────────────────────────────┐
│                     API Server (Gin)                      │
│  ┌────────────┐  ┌────────────┐  ┌──────────────────┐   │
│  │  Browser   │  │   Agent    │  │    System        │   │
│  │  Endpoints │  │  Endpoints │  │    Endpoints     │   │
│  └─────┬──────┘  └─────┬──────┘  └────────┬─────────┘   │
└────────┼───────────────┼──────────────────┼──────────────┘
         │               │                  │
┌────────▼───────────────▼──────────────────▼──────────────┐
│                   Browser Instance                        │
│  ┌──────────────────────────────────────────────────┐    │
│  │              Browser Engine                       │    │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │    │
│  │  │ Navigate │  │   Click  │  │  Screenshot  │  │    │
│  │  └──────────┘  └──────────┘  └──────────────┘  │    │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │    │
│  │  │  Input   │  │  Extract │  │   Execute    │  │    │
│  │  └──────────┘  └──────────┘  └──────────────┘  │    │
│  └──────────────────┬───────────────────────────────┘    │
│                     │                                     │
│  ┌──────────────────▼───────────────────────────────┐    │
│  │             Agent Manager                         │    │
│  │  ┌──────────────────────────────────────────┐    │    │
│  │  │         Skill Loader                     │    │    │
│  │  │  - Scans .claude/skills directory        │    │    │
│  │  │  - Parses markdown definitions           │    │    │
│  │  │  - Registers skill handlers              │    │    │
│  │  └──────────────────────────────────────────┘    │    │
│  │  ┌──────────────────────────────────────────┐    │    │
│  │  │       Skill Categories (59 skills)       │    │    │
│  │  │  Browser (15) │ Project (5)    │ ...     │    │    │
│  │  │  Testing (6)  │ CI/CD (6)      │ ...     │    │    │
│  │  │  Security (4) │ Performance(4) │ ...     │    │    │
│  │  └──────────────────────────────────────────┘    │    │
│  │  ┌──────────────────────────────────────────┐    │    │
│  │  │      Execution Manager                   │    │    │
│  │  │  - Concurrent execution (max 5)          │    │    │
│  │  │  - Timeout management (300s)             │    │    │
│  │  │  - Error handling & retry                │    │    │
│  │  └──────────────────────────────────────────┘    │    │
│  └──────────────────────────────────────────────────┘    │
└───────────────────────────┬───────────────────────────────┘
                            │
┌───────────────────────────▼───────────────────────────────┐
│               Chromium Browser Process                     │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐   │
│  │  Rendering  │  │  JavaScript │  │   DevTools      │   │
│  │   Engine    │  │   Engine    │  │   Protocol      │   │
│  └─────────────┘  └─────────────┘  └─────────────────┘   │
└────────────────────────────────────────────────────────────┘
```

## 데이터 흐름

### 1. 브라우저 스킬 실행 흐름

```
User/API Request
    │
    ▼
┌─────────────────────┐
│  API Handler        │
│  POST /skills/:name │
└──────────┬──────────┘
           │ params
           ▼
┌─────────────────────┐
│  Agent Manager      │
│  - Validate skill   │
│  - Acquire semaphore│
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  Skill Handler      │
│  - Parse params     │
│  - Call engine      │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  Browser Engine     │
│  - chromedp action  │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  Chromium Process   │
│  - Execute action   │
└──────────┬──────────┘
           │ result
           ▼
Return result chain
```

### 2. 스킬 로딩 프로세스

```
Application Start
    │
    ▼
┌──────────────────────────┐
│  Config Load             │
│  - skills_path           │
│  - max_concurrent        │
│  - auto_load_skills      │
└───────────┬──────────────┘
            │
            ▼
┌──────────────────────────┐
│  Agent Manager Init      │
│  - Create semaphore      │
│  - Init skill map        │
└───────────┬──────────────┘
            │
            ▼
┌──────────────────────────┐
│  Scan .claude/skills/    │
│  - Walk directory tree   │
│  - Find *.md files       │
└───────────┬──────────────┘
            │
            ▼
        For each file
┌──────────────────────────┐
│  Parse Skill Definition  │
│  - Extract name          │
│  - Determine category    │
│  - Load description      │
└───────────┬──────────────┘
            │
            ▼
┌──────────────────────────┐
│  Register Handler        │
│  - Map to implementation │
│  - Store in skill map    │
└───────────┬──────────────┘
            │
            ▼
┌──────────────────────────┐
│  Skills Ready            │
│  59 skills registered    │
└──────────────────────────┘
```

## 주요 컴포넌트

### Browser Engine

**책임:**
- Chromium 프로세스 관리
- 페이지 네비게이션
- DOM 조작
- JavaScript 실행
- 스크린샷 캡처

**구현:**
```go
type Engine struct {
    ctx    context.Context
    config *config.Config
}

// Core methods
Navigate(url string) error
Click(selector string) error
Input(selector, text string, clearFirst bool) error
ExtractText(selector string) (string, error)
ExecuteScript(script string) (interface{}, error)
Screenshot(selector string, fullPage bool) ([]byte, error)
```

### Agent Manager

**책임:**
- 스킬 로딩 및 등록
- 스킬 실행 관리
- 동시성 제어
- 타임아웃 관리

**구현:**
```go
type Manager struct {
    config      config.AgentConfig
    skills      map[string]*Skill
    engine      EngineInterface
    mu          sync.RWMutex
    semaphore   chan struct{}
}

// Core methods
LoadSkills() error
RegisterSkill(skill *Skill)
ExecuteSkill(ctx, name, params) (interface{}, error)
ListSkills() []*Skill
```

### API Server

**책임:**
- HTTP 요청 처리
- 인증/인가 (선택)
- CORS 관리
- 에러 핸들링

**엔드포인트:**
```
GET  /health
GET  /api/v1/url
POST /api/v1/navigate
GET  /api/v1/info
POST /api/v1/screenshot
GET  /api/v1/skills
GET  /api/v1/skills/:name
POST /api/v1/skills/:name/execute
GET  /api/v1/status
```

## 스킬 카테고리 구조

### 1. Browser Skills (15)
위치: `.claude/skills/*.md` (루트)

핸들러: `handlers.go` → `getBrowserSkillHandler()`

실행: Engine 메서드 직접 호출

### 2. Development Skills (44)
위치: `.claude/skills/{category}/*.md`

카테고리:
- project (5)
- code-quality (6)
- testing (6)
- cicd (6)
- monitoring (6)
- documentation (6)
- security (4)
- performance (4)

핸들러: 카테고리별 placeholder 구현

확장 포인트: 각 카테고리별 실제 구현 추가

## 동시성 모델

### Semaphore 기반 제한

```go
// 최대 5개 스킬 동시 실행
semaphore := make(chan struct{}, 5)

// 실행 시
select {
case semaphore <- struct{}{}:
    defer func() { <-semaphore }()
    // execute skill
case <-ctx.Done():
    return ctx.Err()
}
```

### Context 기반 타임아웃

```go
// 300초 타임아웃
ctx, cancel := context.WithTimeout(ctx, 300*time.Second)
defer cancel()

result, err := skill.Handler(ctx, engine, params)
```

## 설정 시스템

### 계층적 설정

1. **기본값** - `config.DefaultConfig()`
2. **파일** - `config.json`
3. **CLI 플래그** - 최종 우선순위

```go
cfg := config.DefaultConfig()      // 1. Default
cfg, _ = config.Load("config.json") // 2. File
if *headless {                      // 3. CLI
    cfg.Browser.Headless = true
}
```

## 에러 처리

### 계층별 에러 처리

```
API Layer:
  ├─ HTTP Status Code (400, 500)
  └─ JSON Error Response

Agent Layer:
  ├─ Skill Not Found
  ├─ Validation Error
  └─ Execution Error

Engine Layer:
  ├─ Navigation Timeout
  ├─ Element Not Found
  └─ JavaScript Error
```

## 확장성

### 새 스킬 추가

1. `.claude/skills/` 에 `new-skill.md` 추가
2. `handlers.go` 에 핸들러 구현
3. 카테고리 매핑 추가
4. 재시작하면 자동 로드

### 새 카테고리 추가

1. `.claude/skills/new-category/` 디렉토리 생성
2. 스킬 정의 파일 추가
3. `getSkillHandler()` 에 분기 추가
4. 핸들러 함수 구현

## 성능 고려사항

- **동시 실행 제한**: 5개 (설정 가능)
- **타임아웃**: 300초 (설정 가능)
- **메모리**: Chromium 프로세스 (~100-200MB)
- **응답 시간**: 스킬 종류에 따라 다름
  - 네비게이션: 1-5초
  - DOM 조작: <100ms
  - 스크린샷: 500ms-2초

## 보안

- **입력 검증**: 모든 파라미터 타입 체크
- **셀렉터 주입 방지**: 파라미터화된 쿼리
- **CORS**: 설정 가능
- **인증**: 선택적 활성화
- **Rate Limiting**: TODO

## 모니터링

- **헬스 체크**: `/health`
- **상태 확인**: `/api/v1/status`
- **로깅**: 구조화된 로그 (TODO: 로그 레벨)
- **메트릭**: TODO

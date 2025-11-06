# Go Browser Engine

🌐 **순수 Go로 만든 웹 브라우저 엔진** + 🤖 **Claude Code 자동 개발 시스템**

## ✨ 특징

### 브라우저 엔진 (Phase 1 완료 ✅)
- 📄 **HTML Parser** - golang.org/x/net/html 기반 DOM 트리 생성
- 📐 **Layout Engine** - 블록 레이아웃 알고리즘
- 🎨 **Render Engine** - Gio UI 프레임워크로 텍스트 렌더링
- 🌍 **Network** - HTTP/HTTPS 페이지 다운로드

### 자동 개발 시스템 (🆕)
- 🔄 **무한 개발 루프** - Push할 때마다 자동으로 다음 작업 진행
- 🤖 **Claude Code 통합** - AI가 코드 작성, 테스트, 커밋
- 📊 **진행 상황 추적** - GitHub Actions에서 실시간 모니터링

## 🚀 빠른 시작

### 브라우저 실행

```bash
# 의존성 설치
go mod tidy

# 빌드
make build

# 실행
./bin/browser --url "https://example.com"
```

### 자동 개발 시작

```bash
# 1. GitHub Secrets에 ANTHROPIC_API_KEY 등록
# 2. Actions 권한 설정 (Read and write)
# 3. Push하면 자동 시작!

git add .
git commit -m "Start infinite development"
git push
# → Claude가 자동으로 다음 작업 진행 및 커밋
```

**자세한 설정**: [INFINITE_LOOP.md](INFINITE_LOOP.md)

## 📋 개발 로드맵

### ✅ Phase 1: HTML Parser + Basic Rendering (완료)
- [x] HTTP/HTTPS 페이지 다운로드
- [x] HTML → DOM 트리 파싱
- [x] 블록 레이아웃 계산
- [x] 텍스트 렌더링
- [x] GUI 윈도우

### 🚧 Phase 2: CSS Styling & Box Model (진행 중)
- [ ] CSS 파서 (tdewolff/parse)
- [ ] 셀렉터 매칭
- [ ] Computed styles
- [ ] Box model (margin, padding, border)
- [ ] 색상 & 배경

### 📅 Phase 3: Images & Inline Layout
- [ ] 이미지 디코더 (PNG, JPEG, WebP)
- [ ] `<img>` 태그 지원
- [ ] 인라인 레이아웃 (텍스트 줄바꿈)
- [ ] `<span>`, `<a>` 등

### 📅 Phase 4: JavaScript Integration
- [ ] goja JavaScript 엔진
- [ ] DOM API 바인딩
- [ ] `document.querySelector()`
- [ ] Event handling

**전체 로드맵**: [ARCHITECTURE.md](ARCHITECTURE.md)

## 🎮 사용법

### 수동 개발
```bash
# 직접 코드 작성
make build
make test
```

### 자동 개발
```bash
# GitHub Actions → Infinite Development Loop → Run workflow
# 또는 그냥 push (자동 실행됨)
```

## 📁 프로젝트 구조

```
/Users/wick/Documents/workspaces/browser/
├── cmd/browser/          # 메인 엔트리포인트
├── pkg/
│   ├── dom/             # HTML 파서 & DOM 트리
│   ├── layout/          # 레이아웃 엔진
│   ├── render/          # 렌더링 엔진
│   ├── network/         # HTTP 클라이언트
│   └── browser/         # 브라우저 통합
├── .github/workflows/   # GitHub Actions
│   ├── infinite-development.yml  # 🔄 무한 루프
│   ├── auto-development.yml      # 수동 트리거
│   └── claude-pr.yml            # PR 생성
├── ARCHITECTURE.md      # 상세 설계
├── INFINITE_LOOP.md     # 자동화 가이드
└── go.mod
```

## 🤖 자동 개발 시스템

### 작동 방식
```
Push → Claude 실행 → 코드 작성 → Commit → Push → Claude 실행 → ...
```

### 3가지 모드

**1. Infinite Loop** (무한 반복)
```bash
# 자동으로 계속 진행
# 멈출 때: 변경사항 없음 or 수동 중지
```

**2. Manual** (수동 실행)
```bash
# Actions 탭에서 "Run workflow" 클릭
# Task 입력: "Implement CSS parser"
```

**3. PR Mode** (안전)
```bash
# PR 생성 → 검토 후 merge
# 자동 커밋 안 됨
```

**자세한 내용**: [AUTOMATION.md](AUTOMATION.md)

## 🛠️ 개발

### 빌드
```bash
make build
```

### 테스트
```bash
make test
```

### 클린
```bash
make clean
```

## 📊 현재 상태

**Phase 1**: ✅ 100% 완료
- HTML 파싱 ✅
- 레이아웃 계산 ✅
- 텍스트 렌더링 ✅
- 네트워킹 ✅

**Phase 2**: 🚧 0% (Claude가 작업 중)

**자동 개발**: 🟢 활성화 (push 시 자동 실행)

## 💰 비용

- **브라우저 사용**: 무료
- **자동 개발**: Claude API 사용량에 따라 (iteration당 ~$0.10)

**비용 제한**: Anthropic Console에서 월간 한도 설정 가능

## 🛑 자동 개발 중지

```bash
# 방법 1: Workflow 비활성화
Actions → Infinite Development Loop → Disable

# 방법 2: 파일 삭제
rm .github/workflows/infinite-development.yml
```

## 📝 문서

- [ARCHITECTURE.md](ARCHITECTURE.md) - 전체 설계 및 계획
- [INFINITE_LOOP.md](INFINITE_LOOP.md) - 무한 루프 가이드
- [AUTOMATION.md](AUTOMATION.md) - 자동화 상세 설명
- [GITHUB_ACTIONS_SETUP.md](GITHUB_ACTIONS_SETUP.md) - Actions 설정

## 🤝 기여

이 프로젝트는 **Claude Code가 자동으로** 개발합니다!

수동 기여도 환영:
1. Fork
2. Feature branch 생성
3. Commit
4. Pull Request

## 📜 라이센스

MIT License

## 🙏 Credits

- **Go**: 프로그래밍 언어
- **Gio**: GUI 프레임워크
- **golang.org/x/net/html**: HTML 파서
- **Claude Code**: 자동 개발 시스템
- **GitHub Actions**: CI/CD

---

**🚀 Push하면 자동으로 개발이 계속됩니다!**

마지막 업데이트: Phase 1 완료 (2025-11-05)
다음 작업: Phase 2 CSS 구현 (Claude가 자동 진행)

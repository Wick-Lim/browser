# GitHub Actions Auto-Development Setup

이 프로젝트는 Claude Code를 사용하여 자동으로 개발을 진행하는 GitHub Actions를 포함하고 있습니다.

## 🔧 설정 방법

### 1. Anthropic API Key 설정

1. [Anthropic Console](https://console.anthropic.com/)에서 API 키 발급
2. GitHub Repository → Settings → Secrets and variables → Actions
3. **New repository secret** 클릭
4. Name: `ANTHROPIC_API_KEY`
5. Value: 발급받은 API 키 입력
6. **Add secret** 클릭

### 2. GitHub Actions 권한 설정

1. Repository → Settings → Actions → General
2. **Workflow permissions** 섹션에서:
   - ✅ "Read and write permissions" 선택
   - ✅ "Allow GitHub Actions to create and approve pull requests" 체크
3. **Save** 클릭

## 📋 사용 가능한 Workflows

### 1. **Manual Development** (수동 실행)
`.github/workflows/auto-development.yml`

**사용법:**
1. GitHub Repository → Actions 탭
2. "Auto Development with Claude" 선택
3. "Run workflow" 클릭
4. Task 입력 (예: "Implement Phase 2: CSS Styling")
5. "Run workflow" 클릭

**특징:**
- 수동으로 트리거
- 직접 main 브랜치에 커밋
- ⚠️ 주의: 검토 없이 바로 커밋됨

### 2. **PR Creation** (권장)
`.github/workflows/claude-pr.yml`

**사용법:**
1. Actions → "Claude Auto PR" 선택
2. "Run workflow" 클릭
3. Task 입력
4. PR이 자동으로 생성됨
5. 검토 후 직접 merge

**특징:**
- 새 브랜치 생성
- Pull Request로 변경사항 제출
- ✅ 안전: 검토 후 merge 가능

### 3. **Daily Development** (자동 실행)
`.github/workflows/daily-development.yml`

**사용법:**
- 매일 UTC 09:00에 자동 실행
- 또는 수동으로 "Run workflow"

**특징:**
- Claude가 스스로 다음 작업 결정
- 매일 새로운 PR 생성
- ARCHITECTURE.md 기반으로 우선순위 결정

## 🎯 사용 예시

### 예시 1: Phase 2 구현 요청
```
Task: Implement Phase 2: CSS Styling & Box Model
- Parse CSS with tdewolff/parse
- Implement selector matching
- Add computed styles
- Render colors and borders
```

### 예시 2: 버그 수정
```
Task: Fix the layout issue where text overflows the container
```

### 예시 3: 테스트 추가
```
Task: Add unit tests for the HTML parser in pkg/dom/parser_test.go
```

## ⚠️ 주의사항

### 비용 관리
- Claude API 호출은 **유료**입니다
- Daily workflow는 매일 실행됩니다 (비용 발생)
- 필요 없으면 workflow 파일 삭제 또는 비활성화

### 무한 루프 방지
현재 설정된 안전장치:
- ✅ Daily workflow는 하루 1회만
- ✅ PR 방식은 자동 merge 안 됨
- ✅ 수동 workflow는 명시적 실행만

### 자동 커밋 방지하려면
`auto-development.yml`에서 push 트리거 주석 처리됨:
```yaml
# push:
#   branches:
#     - main
```

주석 해제하면 **매 push마다 실행** (위험!)

## 🔒 보안

### API Key 보호
- ✅ GitHub Secrets 사용 (암호화됨)
- ❌ 코드에 직접 입력하지 마세요

### 권한 제한
현재 Claude가 사용 가능한 도구:
- Read, Write, Edit (파일 작업)
- Bash (명령 실행)
- Glob, Grep (검색)

필요시 `--allowed-tools` 옵션 수정

## 🚀 고급 설정

### 특정 파일만 수정하도록 제한
```yaml
--allowed-tools "Edit(pkg/**/*.go) Write(test/**/*.go)"
```

### 모델 변경
```yaml
claude --print --model opus "complex task"
```

### 더 많은 컨텍스트 제공
```yaml
--add-dir /path/to/docs
```

## 📊 모니터링

### Workflow 실행 확인
1. Repository → Actions 탭
2. 각 workflow 실행 내역 확인
3. "Summary" 탭에서 Claude 출력 확인

### 비용 추적
- Anthropic Console에서 API 사용량 확인
- GitHub Actions 실행 시간 확인 (분당 과금)

## 🛑 비활성화 방법

### Workflow 비활성화
1. Actions 탭 → 해당 workflow 선택
2. 우측 상단 "..." → "Disable workflow"

### 완전 제거
```bash
rm .github/workflows/auto-development.yml
rm .github/workflows/claude-pr.yml
rm .github/workflows/daily-development.yml
```

## 📝 커스터마이징

### Task 템플릿 수정
`daily-development.yml`의 prompt 수정:
```yaml
"Review the current state...
Focus on: [your priority]"
```

### 실행 시간 변경
```yaml
schedule:
  - cron: '0 9 * * *'  # UTC 09:00
  # - cron: '0 1 * * *'  # UTC 01:00 (KST 10:00)
```

## 🤝 기여

이 자동화 시스템 개선 아이디어:
1. Issue 생성
2. 또는 직접 PR 제출

---

**만든이**: Claude Code를 활용한 자동 개발 시스템
**라이센스**: MIT

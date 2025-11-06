# 🤖 자동 개발 시스템

Push할 때마다 Claude Code가 자동으로 다음 작업을 이어서 진행합니다.

## 빠른 시작

### 1. API Key 설정
```bash
# GitHub Repository Settings → Secrets and variables → Actions
# New repository secret:
Name: ANTHROPIC_API_KEY
Value: sk-ant-xxxxx
```

### 2. Actions 권한 설정
```bash
# Settings → Actions → General → Workflow permissions
✅ Read and write permissions
✅ Allow GitHub Actions to create and approve pull requests
```

### 3. Push하면 자동 실행!
```bash
git add .
git commit -m "Add new feature"
git push
# → Claude가 자동으로 다음 작업 진행 및 커밋
```

## 🎮 사용 가능한 Workflows

### 1. **Continue Development** (자동)
- **트리거**: main 브랜치에 push할 때마다
- **동작**:
  1. 마지막 커밋 확인
  2. ARCHITECTURE.md 참고
  3. 다음 작업 자동 실행
  4. 변경사항 자동 커밋
- **무한 루프 방지**: 봇 커밋은 재실행 안 함

### 2. **Auto Development** (수동)
- **트리거**: Actions 탭에서 수동 실행
- **사용법**:
  ```
  Actions → Auto Development → Run workflow
  Task 입력: "Implement CSS parser"
  ```

### 3. **Claude Auto PR** (권장)
- **트리거**: Actions 탭에서 수동 실행
- **동작**: PR 생성 (검토 후 merge)
- **사용법**:
  ```
  Actions → Claude Auto PR → Run workflow
  Task 입력: "Add image support"
  → PR 자동 생성
  ```

## ⚙️ 설정 옵션

모든 workflow는 다음 옵션을 사용합니다:

```yaml
claude --print \
  --dangerously-skip-permissions \    # 자동 승인
  --allowed-tools "Read Write Edit Bash Glob Grep" \  # 허용 도구
  --output-format text \              # 출력 형식
  "task description"
```

### 권한 설정

**현재 설정**: `--dangerously-skip-permissions`
- ✅ 파일 읽기/쓰기 자동 승인
- ✅ 명령 실행 자동 승인
- ⚠️ CI 환경에서만 안전

**변경하려면**: `.github/workflows/*.yml` 파일 수정

### 허용 도구 제한

현재 허용된 도구:
- `Read` - 파일 읽기
- `Write` - 파일 생성
- `Edit` - 파일 수정
- `Bash` - 명령 실행
- `Glob` - 파일 검색
- `Grep` - 내용 검색

특정 파일만 허용하려면:
```yaml
--allowed-tools "Edit(pkg/**/*.go) Write(test/**/*.go)"
```

## 🛡️ 안전 장치

### 무한 루프 방지
```yaml
# 봇이 만든 커밋은 재실행 안 함
if: "!contains(github.event.head_commit.message, '🤖')"
```

### Workflow 파일 변경 시 실행 안 함
```yaml
paths-ignore:
  - '.github/**'
```

### 수동 중지
```bash
# Actions 탭 → 실행 중인 workflow → Cancel
```

## 💰 비용 관리

### API 호출 횟수
- Push 1회 = Claude API 호출 1회
- 예상 비용: 커밋당 $0.01~0.10 (작업 크기에 따라)

### 비용 절감 팁
1. **큰 작업은 수동으로**:
   - Phase 전환은 수동 workflow 사용
   - 자동은 작은 개선/버그 수정만

2. **불필요한 push 줄이기**:
   - 여러 커밋을 모아서 한 번에 push
   - Draft PR 사용

3. **일시 비활성화**:
   ```bash
   # .github/workflows/continue-development.yml
   on:
     push:
       branches:
         - main  # ← 주석 처리하면 비활성화
   ```

## 📝 커스터마이징

### 작업 우선순위 변경

`continue-development.yml` 수정:
```yaml
"Last commit was: '$LAST_COMMIT'

Priority:
1. Complete current Phase  # ← 변경
2. Fix bugs
3. Add tests

Check ARCHITECTURE.md for roadmap."
```

### 다른 브랜치에서도 실행

```yaml
on:
  push:
    branches:
      - main
      - develop  # ← 추가
```

### PR 자동 생성으로 변경

`continue-development.yml` 대신 `claude-pr.yml` 사용:
- 안전: 검토 후 merge
- 느림: 수동 merge 필요

## 🐛 문제 해결

### Workflow가 실행 안 됨
1. API Key 확인: Settings → Secrets
2. 권한 확인: Settings → Actions → Workflow permissions
3. 봇 커밋인지 확인: `git log -1` (🤖 있으면 재실행 안 됨)

### 무한 루프 발생
1. Actions 탭 → 실행 중인 workflow → Cancel
2. 커밋 메시지에 🤖 추가:
   ```bash
   git commit --amend -m "🤖 $(git log -1 --pretty=%B)"
   git push --force
   ```

### API 비용 너무 높음
1. Workflow 비활성화:
   ```bash
   Actions → Continue Development → ⋮ → Disable workflow
   ```
2. 또는 파일 삭제:
   ```bash
   rm .github/workflows/continue-development.yml
   ```

## 📊 모니터링

### 진행 상황 확인
```bash
# Actions 탭
- 각 실행 클릭
- "Run Claude for next task" 단계 확인
- Claude 출력 읽기
```

### 비용 추적
```bash
# Anthropic Console
https://console.anthropic.com/
→ Usage 탭
→ API 호출 횟수 및 비용 확인
```

## 🎯 예시

### 시나리오 1: 정상 작동
```bash
You: git commit -m "Add HTML parser"
     git push

Claude: ✅ HTML parser added
        → Next: Implement layout engine
        → Created layout/block.go
        → Committed and pushed

You: (아무것도 안 해도 자동 진행)

Claude: ✅ Layout engine added
        → Next: Implement renderer
        → ...
```

### 시나리오 2: 수동 개입
```bash
You: git commit -m "🤖 Manual fix" # ← 봇 이모지
     git push

Claude: (실행 안 됨 - 봇 커밋)

You: (수동으로 다음 작업)
     git commit -m "Add feature X"
     git push

Claude: ✅ Feature X added
        → Next: ...
```

## 🔒 보안

### API Key 보호
- ✅ GitHub Secrets 사용 (암호화됨)
- ✅ 외부에 노출 안 됨
- ❌ 절대 코드에 하드코딩하지 마세요

### 권한 제한
- `--dangerously-skip-permissions`: CI 환경에서만 사용
- 로컬에서는 절대 사용하지 마세요
- 신뢰할 수 있는 코드베이스에서만 사용

## 🚀 고급 기능

### 특정 조건에서만 실행
```yaml
if: |
  !contains(github.event.head_commit.message, '🤖') &&
  !contains(github.event.head_commit.message, '[skip ci]') &&
  github.event.pusher.name != 'dependabot[bot]'
```

### 다른 모델 사용
```yaml
claude --print --model opus \
  --dangerously-skip-permissions \
  "complex task"
```

### 병렬 작업
```yaml
# 여러 agent 동시 실행
claude --print --agents '{"reviewer": {...}, "tester": {...}}'
```

---

**문의**: GitHub Issues
**업데이트**: 이 파일은 자동으로 유지됩니다 (Claude가 업데이트 할 수도 있음!)

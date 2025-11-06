# 🔄 무한 개발 루프

**경고**: 이 설정은 Claude가 프로젝트를 완성할 때까지 **계속해서** 개발을 진행합니다!

## 작동 방식

```
Push → Claude 실행 → 코드 작성 → Commit → Push → Claude 실행 → ...
```

**멈추는 조건**:
1. Claude가 더 이상 변경할 게 없다고 판단할 때
2. 수동으로 중지할 때
3. API 한도 도달 시
4. 빌드 실패가 계속될 때

## ⚙️ 설정

### 1. API Key 등록
```bash
GitHub Settings → Secrets → ANTHROPIC_API_KEY
```

### 2. Actions 권한
```bash
Settings → Actions → General
✅ Read and write permissions
✅ Allow GitHub Actions to create and approve pull requests
```

### 3. 첫 Push로 시작
```bash
git add .
git commit -m "Start infinite development"
git push
# → 무한 루프 시작!
```

## 🎮 제어

### 시작
```bash
git push  # 아무 커밋이나 push하면 시작
```

### 중지
```bash
# 방법 1: Actions 탭에서 Cancel
Actions → Infinite Development Loop → Cancel workflow

# 방법 2: Workflow 비활성화
Actions → Infinite Development Loop → ⋮ → Disable workflow

# 방법 3: 파일 삭제
rm .github/workflows/infinite-development.yml
git commit -m "Stop infinite loop"
git push
```

### 일시 정지
```bash
# Workflow 파일에서 브랜치 변경
branches:
  - main-disabled  # ← main을 다른 이름으로
```

## 📊 모니터링

### 실시간 진행 상황
```bash
# Actions 탭
- 각 실행 = 1 iteration
- Run number = 총 실행 횟수
- Summary 탭 = Claude가 무엇을 했는지
```

### 커밋 히스토리
```bash
git log --oneline --author="Claude Bot"
# 봇이 만든 모든 커밋 확인
```

### 비용 추적
```bash
# Anthropic Console
https://console.anthropic.com/
- 실행 횟수 × 평균 비용
- 예상: iteration당 $0.01~0.10
```

## 💰 비용 관리

### 예상 비용
- **작은 작업**: $0.01~0.05 per iteration
- **큰 작업**: $0.05~0.20 per iteration
- **평균**: ~$0.10 per iteration

**예시**:
- Phase 2 완성 (CSS): ~20 iterations = $2
- Phase 3 완성 (Images): ~15 iterations = $1.5
- 전체 프로젝트: ~100 iterations = $10~20

### 비용 제한 설정

**Anthropic Console**에서:
```
Settings → Billing → Usage limits
월간 한도 설정: $50
```

**GitHub Actions**에서:
```yaml
# infinite-development.yml
jobs:
  auto-loop:
    # 최대 100번만 실행
    if: github.run_number < 100
```

## 🛡️ 안전장치

### 현재 설정된 안전장치:

**1. 자연스러운 중지**
```yaml
# 변경사항이 없으면 멈춤
if: steps.changes.outputs.has_changes == 'false'
```

**2. 빌드 확인**
```yaml
# 빌드는 시도하지만 실패해도 계속
make build || echo "Build failed, but continuing..."
```

### 추가 안전장치 옵션:

**A. 최대 반복 횟수**
```yaml
if: github.run_number < 50  # 50번만
```

**B. 시간 제한**
```yaml
# 특정 시간대에만 실행
if: |
  startsWith(github.event.head_commit.timestamp, '2025-11-05') ||
  startsWith(github.event.head_commit.timestamp, '2025-11-06')
```

**C. 승인 필요**
```yaml
environment:
  name: production
  # Settings → Environments에서 승인자 설정
```

## 🎯 최적화

### Claude에게 더 나은 지시
현재 프롬프트를 수정하여:

```yaml
"IMPORTANT:
- Focus on Phase 2 ONLY until complete  # ← 집중
- Each iteration should add ONE feature  # ← 작게
- Write tests for new code              # ← 품질
- Update docs as you go                 # ← 유지보수

Current task: Implement CSS parser
Next task will be: Implement selector matching
..."
```

### 병렬 작업 방지
```yaml
concurrency:
  group: infinite-dev
  cancel-in-progress: true  # 이전 실행 취소
```

## 📝 모범 사례

### DO ✅
- 명확한 ARCHITECTURE.md 유지
- 각 Phase별로 명확한 목표 설정
- 정기적으로 진행 상황 확인
- 비용 한도 설정

### DON'T ❌
- API 키 노출
- 무제한 실행 방치
- 테스트 없이 진행
- 중요한 프로덕션 브랜치에 직접 적용

## 🔍 문제 해결

### 무한 루프가 너무 빨라요
```yaml
# sleep 추가
- name: Rate limit
  run: sleep 60  # 1분 대기
```

### 같은 작업을 반복해요
```yaml
# Phase 완료 조건 명확히
"If Phase 2 is 100% complete:
  - Move to Phase 3
  - Update ARCHITECTURE.md
Else:
  - Continue Phase 2"
```

### 빌드가 계속 실패해요
```yaml
# 빌드 실패 시 중지
make build || exit 1  # 실패하면 멈춤
```

### API 비용이 너무 높아요
```bash
# 루프 중지
Actions → Disable workflow

# 또는 조건 추가
if: github.run_number < 10  # 10번만
```

## 🚀 고급 설정

### 여러 Phase 병렬 실행
```yaml
strategy:
  matrix:
    phase: [css, images, javascript]
# 각 Phase를 별도 브랜치에서
```

### 결과를 Slack으로 알림
```yaml
- name: Notify
  uses: 8398a7/action-slack@v3
  with:
    status: ${{ job.status }}
    text: 'Iteration ${{ github.run_number }} complete!'
```

### 자동 릴리즈
```yaml
# Phase 완성 시 자동으로 Release
if: contains(github.event.head_commit.message, 'Phase X complete')
  gh release create v${{ github.run_number }}
```

## 📈 성공 지표

### 프로젝트가 잘 진행되는 신호:
- ✅ 각 커밋이 의미 있는 변경사항 포함
- ✅ 빌드가 계속 성공
- ✅ 테스트가 추가되고 통과
- ✅ ARCHITECTURE.md 목표에 가까워짐
- ✅ 코드 품질 유지

### 문제가 있는 신호:
- ❌ 같은 작업 반복
- ❌ 빌드 계속 실패
- ❌ 무의미한 변경
- ❌ 에러만 추가
- ❌ 비용만 증가

## 🎓 예상 시나리오

### 성공 케이스
```
Iteration 1: ✅ Add CSS parser
Iteration 2: ✅ Implement selector matching
Iteration 3: ✅ Add style computation
Iteration 4: ✅ Render colors
Iteration 5: ✅ Add borders
...
Iteration 20: ✅ Phase 2 complete!
Iteration 21: ✅ Start Phase 3 - Image decoder
```

### 실패 케이스
```
Iteration 1: ✅ Add CSS parser
Iteration 2: ❌ Syntax error in parser
Iteration 3: ❌ Trying to fix...
Iteration 4: ❌ Still broken...
Iteration 5: ❌ Different error now...
→ 수동 개입 필요!
```

## 🛠️ 디버깅

### Workflow 로그 확인
```bash
# Actions 탭
→ Infinite Development Loop
→ 실패한 실행 클릭
→ "Run Claude Continuously" 확인
→ claude-output.txt 읽기
```

### 로컬에서 재현
```bash
# 같은 명령 로컬 실행
claude --print --dangerously-skip-permissions \
  "Continue development..."
```

## ⚠️ 최종 경고

이 시스템은:
- **실험적입니다** - 예상치 못한 동작 가능
- **비용이 발생합니다** - API 사용량 모니터링 필수
- **코드 품질 보장 안 됨** - 정기 검토 필요
- **보안 위험** - 신뢰할 수 있는 repo만 사용

**권장사항**:
1. 테스트 repo에서 먼저 시도
2. 비용 한도 설정
3. 정기적으로 진행 상황 확인
4. 문제 발생 시 즉시 중지

---

**준비되셨나요?**
```bash
git push  # 무한 루프 시작! 🚀
```

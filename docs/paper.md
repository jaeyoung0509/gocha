
# Trae Agent 논문 정리

> Trae Research Team, **“Trae Agent: An LLM-based Agent for Software Engineering with Test-time Scaling”**, arXiv:2507.23370, 2025.

이 문서는 Trae Agent 논문 내용을 **gocha 설계에 바로 쓸 수 있게** 정리한 메모다. 
(용어는 SWE-bench, ensemble reasoning, patch, agent 등을 그대로 사용.)

---

## 1. 문제 정의와 배경

### 1.1 문제 설정: Repository-level Issue Resolution

- 입력
  - 실제 오픈소스 레포 전체 (multi-file, multi-module)
  - 자연어로 쓰인 GitHub 이슈 (bug fix 또는 feature request)
- 출력
  - 이 이슈를 해결하는 **candidate patch**들 중, 모든 골든 테스트를 통과하는 "정답 patch" 하나.
- 평가지표
  - **Pass@1**: 생성한 patch들 중, 첫 번째 선택 patch가 모든 테스트를 통과할 비율.
  - 벤치마크: **SWE-bench / SWE-bench Verified** (Python 오픈소스 프로젝트 레포 + 실제 이슈).

### 1.2 기존 LLM + Ensemble 방식의 한계

이전 연구들은 주로 "한 이슈에 대해 여러 patch 생성 → LLM으로 평가 → 제일 좋아 보이는 것 선택" 같은 **prompting 기반 엔삼블**을 사용했다 (Augment, DeiBase 등). citeturn0search2turn0search11

하지만 두 가지 한계가 있다고 주장한다:

1. **Large Ensemble Space 문제**
   - 엔삼블 크기가 커질수록 candidate patch 수가 폭발.
   - 하나의 LLM 프롬프트로 "가장 좋은 patch"를 고르려 하면, 미묘한 차이를 잘 못 구분하고 성능이 오히려 깨질 수 있음. citeturn0search2turn0search12

2. **Repository-level 이해 부족**
   - 버그/기능이 여러 파일, 모듈, 의존성을 가로질러 있는 경우가 많음.
   - 단발성 prompt + 제한된 context window로는 레포 전체를 충분히 이해하기 어려움.
   - 툴 연동(테스트 실행, 코드 탐색 등)과 지속적인 상태 관리가 필요하지만, 기존 방식은 거의 "stateless one-shot"에 가까움. citeturn0search2turn0search12

이 문제를 해결하기 위해 Trae Agent는 **"엔삼블 + 에이전트 + 툴 연동"**을 결합한 구조를 제안한다.

---

## 2. Trae Agent의 핵심 아이디어

### 2.1 Optimal Solution Search로 보는 관점

- 문제를 "**최적 patch를 찾는 탐색 문제**"로 공식화한다. citeturn0search2turn0search12
- 탐색 공간:
  - 서로 다른 LLM들 (Gemini 2.5 Pro, Claude 3.7 Sonnet, GPT-4.1 등)
  - 각 모델의 다양한 sampling 설정 (temperature, system prompt 등)
  - 각기 다른 patch 전략 (minimal fix, refactor 포함 fix 등)
- 목표:
  - 이 거대한 조합 공간에서 **효율적으로 탐색 + 필터링 + 선택**을 수행.

### 2.2 모듈형 에이전트 구조 (Generation / Pruning / Selection)

Trae Agent는 세 가지 주요 컴포넌트로 구성된다: citeturn0search2turn0search12

1. **Patch Generation Component (Coder Agent)**
2. **Patch Pruning Component**
3. **Patch Selection Component (Selector Agent)**

각 컴포넌트는 독립적인 에이전트(또는 서브 파이프라인)로 동작하며, 툴과 상태를 활용해 repository-level reasoning을 수행한다.

---

## 3. Patch Generation: Coder Agent로 다양한 후보 생성

### 3.1 Coder Agent의 역할

- 입력: 이슈 설명, 관련 파일/코드 context, 테스트 정보 등.
- 출력: **여러 개의 candidate patch** (보통 diff 또는 수정된 코드 조각).
- 방법:
  - 여러 LLM을 병렬로 사용하거나, 하나의 LLM에 서로 다른 프롬프트/샘플링 설정을 줘서 다양성 확보.

### 3.2 Diverse Ensemble을 위한 설계 포인트

- 다양한 모델 조합: 
  - 예: Gemini 2.5 Pro, Claude 3.7 Sonnet, GPT-4.1을 혼합해 사용. citeturn0search2turn0search11
- 다양한 전략 프롬프트:
  - minimal patch, broader refactor patch, 테스트 추가 중심 patch 등 역할을 분리.
- 목적:
  - 단일 LLM이 한 번에 놓칠 수 있는 솔루션을 **엔삼블 차원에서 커버**.

---

## 4. Patch Pruning: 계층적 필터링으로 Ensemble Space 축소

### 4.1 Pruning의 필요성

- Coder Agent가 뿜어낸 patch 수가 많을수록, 그 중 상당수는
  - 컴파일이 안 되거나,
  - 테스트를 바로 깨거나,
  - 서로 거의 동일한 중복 패치일 수 있다.
- 이걸 그대로 Selection에 넘기면, LLM이 미묘한 차이를 구분 못 하고 성능이 떨어질 수 있음.

### 4.2 Hierarchical Pruning 전략

논문은 **계층적(hierarchical) pruning**을 사용한다: citeturn0search2turn0search11

1. **Patch Deduplication**
   - AST나 diff 유사도를 기반으로 거의 같은 patch들을 하나의 그룹으로 묶고 대표만 남김.

2. **Regression Testing**
   - 자동으로 테스트를 실행하여, 바로 실패하는 candidate는 제거.
   - 이 단계에서 ensemble space를 크게 줄여서, 이후 selection 단계가 다루기 쉬운 크기로 만듦.

3. (실험에서) Ablation 결과
   - dedup, 테스트, pruning을 제거하면 Pass@1이 일관되게 떨어짐 → 각 요소가 다 기여한다는 것을 보여줌. citeturn0search2turn0search11

---

## 5. Patch Selection: Selector Agent와 Repository-level 이해

### 5.1 Selector Agent의 목표

- Pruning 이후 남은 후보들 중에서 **최종 patch**를 고르는 역할.
- 단순히 "테스트 통과했는가"만 보는 것이 아니라,
  - 코드를 statically 읽고,
  - 실행 로그/트레이스를 보고,
  - 이슈 설명과의 semantics alignment까지 고려.

### 5.2 "프로그램 이해 과정"을 모사하는 에이전트

논문에서는 Selector Agent가 실제 개발자가 코드를 읽을 때처럼, 

1. **Static Review**
   - 이슈에 언급된 파일, patch가 수정한 파일, 의존 관계가 있는 파일들을 점차적으로 수집.
   - 관련 코드 스니펫을 요약하고, 각 candidate patch가 어떤 의미를 가지는지 비교.

2. **Dynamic Verification**
   - 자동 생성된 테스트나 기존 테스트를 실행해, 각 patch 적용 후의 동작을 관찰.
   - 실패한 테스트의 로그, 스택 트레이스 등을 분석.

이렇게 정적/동적 정보를 합쳐서 **repository-level understanding**을 구축한다고 설명한다. citeturn0search2turn0search12

### 5.3 Majority Voting + Selector Agent

- Selector Agent는 여러 후보에 대해
  - 각 patch의 타당성 평가,
  - 이슈와의 적합도,
  - side-effect 위험 등을 분석.
- 그 위에 **majority voting** 전략을 얹어, 가장 설득력 있는 patch를 최종 선택.
- Ablation 결과:
  - selector agent를 제거하거나
  - majority voting을 빼면
  - 평균 Pass@1이 약 4%p 정도씩 떨어진다고 보고한다. citeturn0search2turn0search11

---

## 6. 실험 설계와 결과

### 6.1 실험 설정

- 벤치마크: **SWE-bench / SWE-bench Verified**. citeturn0search0turn0search2
- 사용 LLM
  - **Gemini 2.5 Pro (Google DeepMind)**
  - **Claude 3.7 Sonnet (Anthropic)**
  - **GPT-4.1 (OpenAI)**
- 비교 대상 (prompting 기반 ensemble)
  - Augment
  - Augment w/ Pruning
  - DeiBase
  - DeiBase w/ Pruning citeturn0search2turn0search12

### 6.2 주요 정량 결과

- Trae Agent는 세 모델 전반에서
  - **Pass@1이 5.83% ~ 14.60%p**까지 향상.
  - 평균적으로 약 **10%p 정도** 기존 SOTA ensemble을 이김. citeturn0search2turn0search11
- SWE-bench Verified 리더보드
  - Trae Agent 시스템 기반으로 **Pass@1 75.2%**까지 달성, 1위 기록. citeturn0search0turn0search12

추가로 Trae 제품 블로그/케이스 스터디에서는 
- Claude 3.7, Gemini 2.5 Pro, OpenAI o4-mini 등을 조합한 실제 프로덕션 파이프라인에서 
- SWE-bench Verified **70.6%** 성능을 보고하기도 한다. citeturn0search1turn0search3turn0search7

### 6.3 Ablation Study

논문은 Trae Agent의 변형들을 만들어 각 요소 기여도를 분석했다 (예: pruning 제거, dedup 제거, selector 제거, majority voting 제거 등). 결과:

- 어떤 요소를 빼도 성능이 떨어지며,
- 특히 **selector agent와 majority voting**이 중요한 역할을 한다고 보고.
- 이는 "단순히 여러 patch를 생성하는 것"보다, 
  **생성 → 필터링 → 선택** 전체 파이프라인 설계가 핵심이라는 것을 뒷받침한다. citeturn0search2turn0search11

---

## 7. 오픈소스 구현과 툴 생태계

### 7.1 GitHub: bytedance/trae-agent

- Trae Agent는 **오픈소스 레포**로 공개되어 있으며, 
  - file edit, bash 실행, structured thinking, task completion 등 다양한 툴을 포함한다. citeturn0search5turn0search10
- `trae-cli run "..."` 명령으로 이슈를 실행하고,
  - trajectory 파일(json)을 자동으로 남겨 디버깅/분석에 활용.

### 7.2 연구/실전 겸용 플랫폼

- Trae Agent는 단순 "코딩 어시스턴트"를 넘어서, 
  - **연구자가 실험하기 좋은 모듈형 프레임워크**를 지향.
- 각 컴포넌트(Generation/Pruning/Selection)에 대해 
  - 다른 모델/전략을 쉽게 교체/실험할 수 있도록 설계. citeturn0search10turn0search14

---

## 8. 한계와 미래 연구 방향 (논문 관점)

논문에서 언급하는 향후 과제들: citeturn0search2turn0search11

1. **더 복잡한 SE 작업으로 확장**
   - 현재는 issue resolution에 초점을 맞추지만,
   - 앞으로는 대규모 리팩토링, API migration, 성능 튜닝 등으로 확장 가능.

2. **추가적인 툴 통합**
   - 정적 분석기, 포멀 메서드, fuzzing, 커버리지 분석 등과 결합해서 안정성을 더 높일 수 있음.

3. **비용/지연 최적화**
   - 큰 ensemble과 많은 테스트 실행은 비용이 큼.
   - 더 효율적인 search / pruning 전략이 필요.

---

## 9. gocha 설계에 바로 가져올 수 있는 포인트

gocha(내 CLI 코딩 에이전트)에서 Trae Agent 논문에서 가져올 수 있는 핵심 인사이트는:

1. **엔삼블 = "모델 여러 개"가 아니라 "파이프라인"**
   - 단순히 고성능/저렴 모델을 섞는 게 아니라,
   - **Generation → Pruning → Selection** 단계별로 역할을 나누고,
   - 각 단계에 맞는 모델/툴을 배치해야 한다.

2. **고성능 모델은 Planner/Selector에, 저렴한 모델은 Coder에**
   - PRD/설계/리뷰 같이 reasoning이 어려운 영역에는 비싼 모델.
   - 코드 생성/수정은 저렴한 코드 특화 모델 여러 개를 병렬로 돌려서 커버.

3. **테스트와 pruning을 1등 시민으로 취급**
   - "좋은 생각"보다 **실제로 테스트가 통과하는 patch**를 중심으로 파이프라인을 설계.
   - 테스트/빌드 실패 패치는 early drop.

4. **Selector Agent를 진짜 시니어 리뷰어처럼 설계**
   - 단순히 "confidence score"만 뽑는 게 아니라,
   - diff, 테스트 결과, 로그를 모두 보고 최종 patch를 고르는 구조.

5. **모듈형 구조로 실험하기 쉽게 만들기**
   - Trae Agent처럼, gocha도
     - planner / coder / pruner / selector를 인터페이스로 정의하고,
     - 각 자리에 다양한 모델/전략을 꽂아 넣어 볼 수 있게 만드는 게 좋다.

이 문서를 기반으로, `todo.md`의 gocha 로드맵(v0.1~v0.5)에서 각 단계가 Trae Agent의 어떤 부분을 가져온 것인지 매핑해 가면서 구현을 진행하면 될 듯하다.

---

(필요하면 이후에 Section별로 prompt 예시 / pseudo-code도 추가 예정)
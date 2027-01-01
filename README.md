# mygo-translator — Windows 11용 오프라인 번역기 (mygo + Tencent Hy-MT3)

mygo(Go 네이티브 UI 라이브러리)로 만든 데스크톱 번역기입니다. 추론은 Tencent의 최신 번역 모델 계열인 **Hy-MT3**(1.8B / 7B / 30B-A3B)와 이전 세대 **Hy-MT2**를 llama.cpp로 로컬에서 실행하며, 인터넷 연결 없이 동작합니다. 네트워크는 모델 파일을 한 번 내려받을 때만 사용합니다.

```
┌─ mygo-translator ───────────────────────────────────────────────┐
│  번역 | 모델 | 설정 | 히스토리                                     │
│  ● Hy-MT3-1.8B-Q4_K_M 준비됨                                       │
│  언어 [한국어 ▾] ⇄ [영어 ▾]                    A− 14 px  A+         │
│  ┌ 원문 ─────────────┐  ┌──────────── 번역 ───────┐                 │
│  │ Hello, world.     │  │ 안녕하세요.             │                 │
│  └──────────────────┘  └─────────────────────────┘                 │
│                                                        [번역]      │
└────────────────────────────────────────────────────────────────────┘
```

## 주요 기능

- **번역 히스토리**: 기본은 꺼짐입니다. 설정에서 활성화하고 보관 기간을 최근 7일(기본), 최근 30일, 무제한 중 선택한 뒤 **설정 저장**을 누르세요. 성공한 번역의 원문과 결과만 로컬 `history.json`에 저장합니다. 히스토리 탭에서 기록을 다시 열거나 확인을 거쳐 전체 삭제할 수 있습니다. 저장을 꺼도 기존 기록은 유지되며, 보관 기간이 지난 기록은 앱 실행, 히스토리 조회, 저장 시 삭제됩니다. 앱이 종료된 동안에는 삭제하지 않습니다.

- **완전 오프라인 추론**: 모델 서버는 `127.0.0.1`에만 바인딩되며 외부로 나가는 요청이 없습니다.
- **스트리밍 번역**: 토큰이 생성되는 즉시 화면에 표시되고, 중단할 수 있습니다.
- **단축키 선택 번역**: 다른 앱에서 텍스트를 선택한 상태로 단축키를 누르면 창이 열리면서 바로 번역합니다. 조합 단축키(기본 `Ctrl+Shift+C`)는 설정 탭에서 바꿀 수 있습니다. 기본은 꺼져 있고, 설정 탭에서 켤 수 있습니다. 선택 텍스트는 현재 선택된 언어 쌍으로 번역합니다.
- **번역 작업 화면**: 원문과 번역을 나란히 보고, 원문 패널에서 **붙여넣기**·**지우기**, 번역 패널에서 **결과 복사**를 사용할 수 있습니다. **번역하기** 또는 `Ctrl+Enter`로 번역하고 두 언어 사이의 **⇄** 버튼으로 방향을 바꿉니다. 번역 중에는 **중지**로 취소할 수 있습니다.
- **이미지 번역**: 원문 패널에서 화면 캡처를 `Ctrl+V`로 붙여넣거나, 이미지 파일(PNG·JPEG·WebP·BMP·GIF)을 끌어다 놓거나, **이미지 열기**로 고르면 글자를 읽어 원문에 넣고 바로 번역합니다. 잘못 읽은 글자는 원문에서 고친 뒤 다시 번역할 수 있습니다. 이미지는 이 컴퓨터 안에서만 처리하며 파일이나 히스토리로 저장하지 않습니다. 글자를 읽는 방법은 [이미지 글자 인식](#이미지-글자-인식)을 참고하세요.
- **말투와 상황**: 번역 화면에서 **말투**(자연스럽게·격식체·구어체·기술 문서)를 고르면 바로 저장됩니다. **상황 추가**에 받는 사람이나 의도를 500자까지 적으면 배경 정보로 함께 전달합니다. 상황은 저장하지 않으며, 단축키로 새 텍스트를 가져오면 비웁니다. 공식 프롬프트는 한 번에 하나만 적용되므로 상황 → 구분자 보존 → 용어집 → 말투 순서로 우선합니다.
- **번역 설명 코멘트**: 설정의 번역 지시문에서 **번역 후 번역 설명 코멘트 추가**를 켜면, 번역이 끝난 뒤 주요 표현을 왜 그렇게 옮겼는지 한국어 코멘트 2~4개를 번역 패널 아래 **번역 설명**에 보여 줍니다. **펼치기**·**접기**로 본문을 표시하거나 숨길 수 있고, 접어도 설명 생성은 계속됩니다. 공식 번역 프롬프트는 그대로 두고 완성된 번역문에 대해 생성을 한 번 더 하므로 시간이 더 걸리며, 2,000자를 넘는 원문은 건너뜁니다. 기본은 꺼짐이고 히스토리에는 저장하지 않습니다.
- **Hy-MT2 공식 프롬프트 4종**: 기본 번역, **용어집(terminology intervention)**, **스타일 지정**, **구분자 보존**. 지시문 언어(자동/영어/중국어)도 선택할 수 있습니다.
- **102개 언어**: 언어 선택 목록은 [Hy-MT3 모델 카드](https://huggingface.co/tencent/Hy-MT3-1.8B-GGUF#supported-languages)에 따릅니다. Hy-MT2에서는 기존 38개 언어가 지원됩니다.
- **소스 언어 자동 감지**: 소스 셀렉트를 "자동"으로 두면 원문의 문자 스크립트(한국어·일본어·중국어·키릴 문자 계열, 아랍 문자 계열, 히브리어·타이·인도 문자 계열 등)로 출발 언어를 정합니다. 감지 결과가 타깃과 같으면 이번 번역에만 방향을 바꾸며, 선택한 언어 설정은 그대로 유지합니다. 감지한 언어는 소스 셀렉트에 표시합니다. 로마자 계열(영어·독일어 등)은 서로 구분하지 않고, 저장된 출발 언어가 로마자 계열이면 그 언어로 봅니다. 원문이 이미 타깃 언어일 수 있거나 문자를 인식하지 못하면 직접 선택하도록 알립니다.
- **모델 관리 내장**: Tencent 공식 GGUF 저장소에서 검증된 파일 크기와 함께 다운로드(이어받기 지원), 로컬 `.gguf` 자동 스캔.
- **엔진 감독**: llama.cpp 서버 프로세스를 앱이 직접 관리하고, `/health`가 준비될 때까지 상태를 보여 줍니다. 크래시해도 UI는 살아 있습니다.
- **트레이·자동 실행**: 설정에서 창을 닫아도 트레이 아이콘으로 유지하거나 Windows 시작 시 자동 실행할 수 있습니다.
- **이식성**: 포터블 배포 시 exe 옆 폴더에 데이터가 함께 있습니다(저장 위치 참고).

## 요구 사항 (Windows 11)

| 항목 | 요구 사항 |
| --- | --- |
| OS | Windows 11 x64 |
| Go | 소스 빌드 시 1.27 이상 (`go.mod` 기준), 빌드 도구 추가 설치 불필요 |
| 런타임 | `llama-server.exe` (llama.cpp Windows 빌드) — 앱에 포함되지 않습니다 |
| 디스크 | 모델 1.06GB(1.8B Q4) ~ 8GB(7B Q8) + 런타임 약 100MB |
| 메모리 | 1.8B Q4 기준 3GB 이상, 7B Q4 기준 8GB 이상 권장 |

## 빠른 시작

1. **앱 실행**
   GitHub Releases의 설치 마법사(`-setup.exe`) 또는 휴대용 ZIP을 사용하거나, 소스에서 빌드합니다.
   ```powershell
   git clone <this-repo> mygo-translator
   cd mygo-translator
   go build -trimpath -ldflags "-s -w -H windowsgui" -o dist\mygo-translator.exe .
   ```

2. **llama.cpp 런타임 준비**
   첫 실행 화면에서 **런타임 자동 다운로드**를 누르면 앱이 [llama.cpp b12973](https://github.com/ggml-org/llama.cpp/releases/tag/b12973)의 Windows x64 ZIP을 직접 내려받아 모든 ZIP의 SHA-256을 검증한 뒤 `%LOCALAPPDATA%\mygo-translator\runtime\`에 설치합니다. PowerShell 스크립트로 미리 설치할 수도 있습니다.
   ```powershell
   powershell -ExecutionPolicy Bypass -File scripts\setup-runtime.ps1 -Variant cpu
   ```
   NVIDIA GPU라면 `-Variant cuda`(CUDA 12.4; 같은 버전의 CUDA DLL ZIP 포함), Vulkan은 `-Variant vulkan`을 사용합니다. 직접 설치하려면 같은 릴리스에서 백엔드에 맞는 파일을 받아 스크립트에 고정된 SHA-256과 비교한 뒤 압축을 풀고, `llama-server.exe`와 DLL을 같은 런타임 폴더에 넣습니다.

3. **모델 다운로드**
   앱 실행 → **모델** 탭 → `Hy-MT3-1.8B-Q4_K_M.gguf`(권장)의 **설치됨** 여부 확인, 없으면 내려받기. 다운로드가 끝나면 사용할 모델을 선택하고 **모델 적용**을 누른 뒤 엔진을 시작합니다. **자동 선택**은 모델 폴더에서 권장 모델을 우선 선택합니다. 파일을 직접 넣었다면 **목록 새로고침**을 누르세요.
   사내망 등으로 다운로드가 안 되면 `.gguf` 파일을 직접 `%LOCALAPPDATA%\mygo-translator\models\`에 넣으세요.

4. **번역**
   원문을 입력하거나 **붙여넣기**를 누른 뒤 **번역하기** 또는 `Ctrl+Enter`로 번역합니다. 번역 탭의 글자 크기(`A−` / `A+`)로 양쪽 에디터 크기를 조절할 수 있습니다.
   앱 전체 화면 배율은 **설정 > 일반**의 **화면 배율**(75~200%)에서 조절하고 **일반 설정 저장**을 누르면 적용·저장됩니다.
   다른 앱의 선택 텍스트를 번역하려면 **설정 탭**에서 **선택한 텍스트를 자동 번역**을 켜세요(기본 단축키 `Ctrl+Shift+C`).

## 모델 선택 가이드

모델 변경은 **엔진 중지 → 모델 선택 → 모델 적용 → 엔진 시작** 순서로 진행합니다. 설정 탭의 **엔진 실행 설정**에서는 llama-server 절대 경로(공란이면 자동 탐색), 포트, 컨텍스트 크기, 스레드 수, GPU 레이어, 앱 실행 시 엔진 자동 시작을 바꿀 수 있습니다. 엔진을 중지한 뒤 **엔진 설정 적용**을 누르면 저장되며, 다음 엔진 시작부터 적용됩니다. 다른 환경설정의 **설정 저장**과는 별도입니다. 생성 파라미터는 Tencent 권장 기본값을 유지합니다.

Tencent 공식 GGUF 저장소의 파일만 카탈로그에 넣었습니다(파일명·크기는 Hugging Face API에서 확인).

| 모델 | 파일 | 크기 | 권장 상황 |
| --- | --- | --- | --- |
| Hy-MT3-1.8B | `Hy-MT3-1.8B-Q4_K_M.gguf` | 1.26 GB | **기본 권장**, 최신 3세대, CPU에서도 빠름 |
| Hy-MT3-1.8B | `Hy-MT3-1.8B-Q8_0.gguf` | 1.78 GB | 품질 우선, RAM 4GB+ |
| Hy-MT3-7B | `Hy-MT3-7B-Q4_K_M.gguf` | 4.79 GB | 품질 우선, RAM 8GB+ 또는 GPU |
| Hy-MT3-7B | `Hy-MT3-7B-Q8_0.gguf` | 8.13 GB | 7B 최고 품질, RAM 12GB+ |
| Hy-MT2-1.8B | `Hy-MT2-1.8B-Q4_K_M.gguf` | 1.06 GB | 이전 세대, 가장 가벼움 |
| Hy-MT2-1.8B | `Hy-MT2-1.8B-Q6_K.gguf` | 1.37 GB | 품질 약간 우선 |
| Hy-MT2-1.8B | `Hy-MT2-1.8B-Q8_0.gguf` | 1.78 GB | 품질 우선, RAM 4GB+ |
| Hy-MT2-7B | `Hy-MT2-7B-Q4_K_M.gguf` | 4.31 GB | 품질 우선, RAM 8GB+ 또는 GPU |
| Hy-MT2-7B | `HY-MT2-7B-Q6_K.gguf` | 5.74 GB | RAM 10GB+ |
| Hy-MT2-7B | `HY-MT2-7B-Q8_0.gguf` | 7.43 GB | RAM 12GB+ |

- Hy-MT3는 Hy-MT2와 같은 아키텍처·채팅 템플릿·공식 프롬프트·권장 생성 파라미터를 사용하므로 설정 변경 없이 바꿔 쓸 수 있습니다. Tencent 발표 기준 오역은 43%, 누락·추가는 74% 줄었습니다. 이미 Hy-MT2를 쓰고 있다면 그대로 사용해도 됩니다.
- **30B-A3B (MoE)** 도 지원됩니다. 앱이 모델 폴더를 스캔하므로 `tencent/Hy-MT3-30B-A3B-GGUF`(또는 `tencent/Hy-MT2-30B-A3B-GGUF`)에서 직접 받아 `models` 폴더에 넣으면 목록에 나타납니다. 4비트 기준 약 18GB의 메모리가 필요합니다.
- **1.25bit(약 440MB) 초경량 모델**은 llama.cpp의 STQ 커널([PR #22836](https://github.com/ggml-org/llama.cpp/pull/22836))이 포함된 빌드가 필요합니다. 일반 빌드에서는 로드되지 않을 수 있습니다.
- Hy-MT3/Hy-MT2 GGUF는 `--jinja` 채팅 템플릿을 사용합니다. 앱이 자동으로 전달하므로 직접 실행할 때도 `--jinja`를 넣으세요.

## 번역 지시문 (모델 카드 원문 기준)

프롬프트는 `tencent/Hy-MT2-1.8B-GGUF` 모델 카드의 공식 예시를 그대로 사용합니다(`tencent/Hy-MT3-1.8B-GGUF` 모델 카드의 템플릿도 동일합니다). 핵심 규칙: **언어 이름은 약어가 아니라 전체 이름**을 쓰고, **중국어 지시문에는 중국어 이름, 영어 지시문에는 영어 이름**을 씁니다.

| 모드 | 영어 지시문(요약) |
| --- | --- |
| 기본 | `Translate the following text into {target}. Note that you should only output the translated result without any additional explanation:` |
| 용어집 | `Reference the following translations:` + `{src} translates to {dst}` 목록 + 기본 지시문 |
| 스타일 | `... the translation style must strictly conform to [{style}]:` |
| 구분자 | `... retain the exact same number of delimiters ...` |

중국어 대상(중국어·번체·광둥어)일 때는 자동으로 중국어 템플릿(`将以下文本翻译为{target}，注意只需要输出翻译后的结果，不要额外解释：`)을 사용합니다. 설정에서 고정할 수도 있습니다.

**용어집 형식** (설정 탭):
```text
API => 인터페이스
Zed	제드
# 주석은 무시됩니다
```
최대 200개, 용어당 120자까지 반영됩니다.

## 단축키로 선택 텍스트 번역

트리거가 발동하면:

1. 포커스된 앱의 **선택 텍스트**를 읽습니다. 대부분의 앱은 합성 `Ctrl+C`로 복사해 클립보드에서 읽습니다(원래 클립보드 내용은 복사 후 복원됩니다). 합성 복사를 위해 입력 중인 수정키(Ctrl·Shift·Alt·Win)를 논리적으로 뗐다가 되돌리므로, `Ctrl+Shift+C`를 누르고 있어도 복사가 막히지 않습니다.
2. 창을 띄우고 원문에 넣어 **바로 번역**합니다. 언어 쌍은 주 창에 선택된 값을 그대로 사용합니다.
3. UI Automation(Chrome·Word 같은 직접 읽기)은 지원하지 않고, 항상 클립보드 방식입니다.

다른 프로그램이 같은 조합을 이미 쓰면 등록이 실패하고, 상태는 앱 하단 알림으로 표시됩니다. 찾는 앱이 관리자 권한으로 실행 중이면 보안(UIPI) 때문에 합성 Ctrl+C가 실패할 수 있습니다.

## 이미지 글자 인식

설정의 **번역 · 용어집 → 글자 인식**에서 고릅니다.

| 방법 | 준비 | 읽는 언어 |
| --- | --- | --- |
| **Windows 내장 OCR** (기본) | 추가 다운로드 없음 | 출발 언어를 직접 고르면 그 언어, **자동**이면 Windows 사용자 언어 |
| **로컬 모델** | 모델 탭에서 **PaddleOCR-VL-1.8** 다운로드(1.69GB) | 여러 언어를 구분 없이 읽음 |

- 내장 OCR은 Windows에 해당 언어의 광학 문자 인식이 설치되어 있어야 합니다. 없으면 **Windows 언어 설정 열기**로 언어를 추가하세요. 일본어나 중국어 이미지는 출발 언어를 그 언어로 고르면 더 정확합니다.
- 로컬 모델은 번역 엔진과 별도의 `llama-server`로 실행합니다. 이미지를 처음 읽을 때 시작하고 5분 동안 쓰지 않으면 종료합니다. 스레드와 GPU 레이어는 엔진 설정을 따릅니다.
- 모델 파일은 `models\ocr\`에 저장하며 번역 모델 목록에는 나타나지 않습니다.

## 저장 위치

- 기본: `%LOCALAPPDATA%\mygo-translator\` (`settings.json`, `models\`, `runtime\`, `logs\`)
- 포터블 모드: exe 옆에 `portable.txt` 파일이나 `models` 폴더가 있으면 exe 폴더를 사용합니다.

`%LOCALAPPDATA%\mygo-translator\`가 없는 경우 첫 실행 시 기존 `%LOCALAPPDATA%\offline-translator\` 폴더를 새 이름으로 이동합니다. 두 폴더가 모두 있으면 합치거나 덮어쓰지 않습니다. 기존 `%LOCALAPPDATA%\HyMT\` 데이터는 자동으로 이동하거나 복사하지 않습니다.

`settings.json`에는 언어 쌍(출발 언어 자동 감지 상태 포함), 생성 파라미터(기본값은 Tencent 권장값: temperature 0.7, top_p 0.6, top_k 20, repetition_penalty 1.05, max_tokens 4096), 프롬프트 옵션, 서버 옵션(ctx, threads, GPU layers, port), 트레이·자동 실행 옵션, 단축키 옵션, 에디터 글자 크기, 화면 배율이 저장됩니다. 파일 레이아웃은 과거 버전과 호환됩니다.

## 문제 해결

| 증상 | 해결 |
| --- | --- |
| "사용할 수 있는 문구 없음" | 모델 탭에서 GGUF를 내려받거나 `%LOCALAPPDATA%\mygo-translator\models\`에 넣기 |
| "llama-server를 찾을 수 없습니다" | `%LOCALAPPDATA%\mygo-translator\runtime\llama-server.exe` 존재 여부 확인, 또는 `scripts\setup-runtime.ps1` 실행 |
| 포트 충돌 | 엔진 중지 후 설정 탭에서 포트를 바꾸고 **엔진 설정 적용**, 엔진 재시작 |
| GPU를 쓰고 싶다 | 설정에서 GPU layers를 99(전부)나 -1(자동)로. CUDA/Vulkan 빌드의 llama-server 필요 |
| 번역이 느림 | threads를 물리 코어 수에 맞추고, 1.8B Q4 모델 사용 |
| 단축키를 눌렀는데 아무 동작이 없음 | 설정 탭에서 스위치가 켜져 있는지 확인. 대상 앱이 관리자 권한이면 UIPI 때문에 합성 Ctrl+C가 실패합니다. 앱을 일반 권한으로 실행하거나 텍스트를 직접 복사해 사용하세요 |

## 구조

```
main.go             진입점 (app.Run)
internal/
  app/              mygo 화면·트레이·상태 연결
    app.go          앱 상태·창·트레이·전역 단축키
    translation.go  번역 요청·결과·취소와 UI 상태 연결
    download.go     모델 다운로드와 UI 진행률 연결
    engine.go       엔진 실행 설정·이벤트와 UI 상태 연결
    ui.go           번역/모델/설정 탭
    image_input.go  이미지 붙여넣기·끌어놓기·열기와 크기·방향 보정
    ocr.go          글자 인식 실행·취소와 UI 상태 연결
    assets.go       아이콘 embed (`internal/app/assets`)
  core/             플랫폼 독립 코어 (표준 라이브러리 + x/sys만)
    lang.go         102개 언어표
    prompt.go       Hy-MT2 공식 프롬프트 템플릿
    prompt_settings.go 설정에서 프롬프트 모드·언어 선택
    server.go       OpenAI 호환 스트리밍 번역 클라이언트, /health 대기
    engine.go       llama-server 탐색·실행 인자·프로세스 감독
    engine_log.go   동시 접근 가능한 최근 엔진 로그·오류 요약
    models.go       공식 GGUF 카탈로그·다운로드·진행률
    ocr.go          글자 인식 요청·언어 태그·결과 정리
    ocr_models.go   글자 인식 모델 파일 정의
    ocr_server.go   글자 인식용 llama-server 시작·유휴 종료
    settings.go     설정 검증·원자적 저장
    server_limits.go 설정 보정·편집 폼이 공유하는 서버 숫자 범위
    paths.go        설치/포터블 경로 해석
    glossary.go     용어집 파서
    normalize.go    출력 정규화
  winapi/           mygo가 감싸지 않는 Win32·WinRT (선택 텍스트 복사 합성, 클립보드, 내장 OCR)
scripts/
  setup-runtime.ps1 llama.cpp 런타임 내려받기
  installer.iss     Inno Setup 설치 마법사 스크립트
```

### 검증 상태

- `go test ./...`: 코어(프롬프트, 언어표, SSE 청크 분할, 취소, 타임아웃, 헬스 대기, 모델 선택, 설정 검증(단축키 포함), 경로, 용어집, 출력 정규화) 통과. PATH에 llama-server가 있으면 서버 탐색 테스트만 실패합니다(상단 참고).
- `gofmt -l .` / `go vet ./...` 통과.
- Windows 내장 OCR은 `TestBuiltinRecognizerReadsText`가 설치된 언어(영어·한국어)로 실제 글자 이미지를 읽어 확인합니다. GitHub Actions의 Windows에는 영어만 있어 한국어는 건너뜁니다.
- 단축키의 실제 등록·트리거·캡처 동작과 UI 조작은 Windows 전용이라 이 저장소의 자동화 범위 밖입니다. Windows에서 설정 탭 → 단축키 스위치로 직접 확인하세요.

## 라이선스 및 출처

- 모델: Tencent **Hy-MT3** / **Hy-MT2** (Apache-2.0) — <https://huggingface.co/collections/tencent/hy-mt3>, <https://huggingface.co/collections/tencent/hy-mt2>
- 글자 인식 모델(선택): PaddlePaddle **PaddleOCR-VL-1.8** (Apache-2.0) — <https://huggingface.co/PaddlePaddle/PaddleOCR-VL-1.8-GGUF>
- 추론: [llama.cpp](https://github.com/ggml-org/llama.cpp) (MIT)
- UI: [mygo](https://github.com/egoist/mygo)
- 이 애플리케이션 코드: MIT OR Apache-2.0

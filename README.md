# Remote Debug Test with Delve

Go 언어로 작성된 EC2 원격 디버깅 테스트용 애플리케이션입니다.

## 프로젝트 구조

```
remote-debug-test/
├── debugonly/
│   ├── debug.go      # debugger 빌드 태그용 (조건부 breakpoint)
│   └── nodebug.go    # 프로덕션용 (breakpoint 비활성화)
├── worker/
│   └── worker.go     # 고루틴 워커 로직 (라벨링 적용)
├── main.go           # HTTP 서버
├── go.mod
├── build.sh          # Linux/macOS 빌드 스크립트
└── build.bat         # Windows 빌드 스크립트
```

## 주요 기능

### 1. 조건부 디버깅 (Conditional Debugging)
- `//go:build debugger` 태그를 사용한 안전한 breakpoint 관리
- 프로덕션 코드에 실수로 포함되어도 안전
- 특정 조건(workerID, 반복 횟수)에서만 breakpoint 발동

### 2. 고루틴 라벨링 (Goroutine Labeling)
- `runtime/pprof` 패키지를 사용한 고루틴 식별
- 각 워커 고루틴에 `workerID`, `channelIndex` 라벨 부여
- 디버거에서 특정 고루틴을 쉽게 식별 가능

### 3. HTTP 서버
- `/` : 도움말
- `/process` : 워커 고루틴 실행 (디버깅 포인트 포함)
- `/health` : 헬스체크

## 빌드 방법

### Windows
```cmd
build.bat
```

### Linux/macOS
```bash
chmod +x build.sh
./build.sh
```

### 수동 빌드

**디버그 모드:**
```bash
go build -tags=debugger -gcflags=all=-N -gcflags=all=-l -o app-debug
```

**프로덕션 모드:**
```bash
go build -o app
```

## 로컬 실행 테스트

### 1. 디버그 모드로 실행
```bash
./app-debug
```

### 2. 다른 터미널에서 요청
```bash
curl http://localhost:8080/process
```

### 3. 로그 확인
- `[DEBUG MODE]` 메시지 확인
- `>>> BREAKPOINT CONDITION HIT` 메시지 확인 (조건 만족 시)

## EC2 원격 디버깅 방법

### 1. EC2에 파일 업로드
```bash
# 프로젝트 압축
tar -czf remote-debug-test.tar.gz remote-debug-test/

# SCP로 전송
scp -i your-key.pem remote-debug-test.tar.gz ec2-user@YOUR_EC2_IP:~

# EC2에서 압축 해제
ssh -i your-key.pem ec2-user@YOUR_EC2_IP
tar -xzf remote-debug-test.tar.gz
cd remote-debug-test
```

### 2. EC2에서 빌드
```bash
./build.sh
```

### 3. Delve headless 모드로 실행
```bash
dlv exec ./app-debug --headless --listen=:2345 --api-version=2 --accept-multiclient
```

### 4. VSCode에서 원격 디버깅 설정

`.vscode/launch.json`:
```json
{
    "version": "0.2.0",
    "configurations": [
        
        {
            "name": "Connect to EC2 Remote Debug",
            "type": "go",
            "request": "attach",
            "mode": "remote",
            "substitutePath": [
                {
                    "from": "/Users/yeongki/Downloads/remote-debug-test",
                    "to": "/home/ec2-user/remote-debug-test"
                }
            ],
            "host": "43.203.221.112",
            "port": 2345
        }
    ]
}
```

### 5. 디버깅 시작
1. VSCode에서 F5 또는 디버그 시작
2. EC2에서 curl 요청: `curl http://localhost:8080/process`
3. Breakpoint가 걸리면 VSCode에서 디버깅 가능

## 디버깅 포인트

### Breakpoint 1: Worker "node2", iteration 2
```go
if workerID == "node2" && i == 2 {
    debugonly.BreakHere()
}
```

### Breakpoint 2: Channel 1, iteration 3
```go
if channelIdx == 1 && i == 3 {
    debugonly.BreakHere()
}
```

## 고루틴 라벨 확인 방법

디버거에서 breakpoint가 걸렸을 때:
1. Goroutines 패널에서 라벨 확인
2. `workerID`, `channelIndex` 값 확인
3. 원하는 고루틴으로 전환 가능

## 보안 그룹 설정 (EC2)

Terraform에 다음 규칙 추가 필요:
```hcl
ingress {
  from_port   = 2345
  to_port     = 2345
  protocol    = "tcp"
  cidr_blocks = ["YOUR_IP/32"]
}
```

## 빌드 플래그 설명

### `-tags=debugger`
- `//go:build debugger` 태그가 있는 파일 포함
- `debugonly.BreakHere()`가 실제로 동작

### `-gcflags=all=-N`
- 최적화 비활성화
- 디버거가 코드를 정확히 추적 가능

### `-gcflags=all=-l`
- 인라이닝 비활성화
- 함수 호출을 그대로 유지하여 디버깅 용이

## 주의사항

1. **프로덕션 환경에서는 절대 `-tags=debugger` 사용 금지**
2. **EC2 보안그룹에서 디버깅 포트(2345)는 본인 IP만 허용**
3. **디버깅 완료 후 프로세스 종료 필수**

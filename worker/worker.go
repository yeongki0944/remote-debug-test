package worker

import (
	"context"
	"fmt"
	"runtime/pprof"
	"strconv"
	"sync"
	"time"

	"remote-debug-test/debugonly"
)

type Worker struct {
	ID      string
	Channel int
}

// ProcessTasks는 여러 워커를 고루틴으로 실행하고 각각에 라벨을 부여합니다
func ProcessTasks(ctx context.Context, workers []Worker) error {
	var wg sync.WaitGroup

	for _, w := range workers {
		wg.Add(1)

		// 클로저 변수 캡처 문제 방지
		workerID, channelIdx := w.ID, w.Channel

		go func() {
			defer wg.Done()

			// 고루틴에 라벨 부여
			lbl := pprof.Labels(
				"phase", "processing",
				"workerID", workerID,
				"channelIndex", strconv.Itoa(channelIdx),
			)

			// 현재 고루틴에 라벨 즉시 적용
			pprof.SetGoroutineLabels(pprof.WithLabels(ctx, lbl))

			// 디버깅 활성화 여부 로그
			if debugonly.Enabled() {
				fmt.Printf("[DEBUG MODE] Worker %s (channel %d) started\n", workerID, channelIdx)
			} else {
				fmt.Printf("[PRODUCTION MODE] Worker %s (channel %d) started\n", workerID, channelIdx)
			}

			// 작업 시뮬레이션
			for i := 0; i < 5; i++ {
				select {
				case <-ctx.Done():
					fmt.Printf("Worker %s (channel %d) cancelled\n", workerID, channelIdx)
					return
				default:
					// 조건부 breakpoint 1: 특정 workerID일 때
					if workerID == "node2" && i == 2 {
						fmt.Printf(">>> BREAKPOINT CONDITION HIT: Worker %s at iteration %d\n", workerID, i)
						debugonly.BreakHere()
					}

					// 조건부 breakpoint 2: 특정 채널 인덱스와 반복 횟수 조합
					if channelIdx == 1 && i == 3 {
						fmt.Printf(">>> BREAKPOINT CONDITION HIT: Channel %d at iteration %d\n", channelIdx, i)
						debugonly.BreakHere()
					}

					// 실제 작업 시뮬레이션
					fmt.Printf("Worker %s (channel %d) - iteration %d\n", workerID, channelIdx, i)
					time.Sleep(500 * time.Millisecond)
				}
			}

			fmt.Printf("Worker %s (channel %d) completed\n", workerID, channelIdx)
		}()
	}

	wg.Wait()
	return nil
}

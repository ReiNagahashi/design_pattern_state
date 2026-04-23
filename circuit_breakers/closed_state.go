package circuitbreakers

import (
	circuitstate "circuitbreaker/circuit_state"
	"fmt"
	"time"
)

// 通常の状態→ここで失敗の回数や解放状態における具体的な処理内容を記述する
type ClosedState struct{}

func (s *ClosedState) Name() string {
	return "CLOSED"
}

func (s *ClosedState) Execute(ctx *circuitstate.CircuitBreaker, action func() error) (circuitstate.CircuitState, error) {
	// 解放状態における所望の処理
	err := action()
	if err != nil {
		fmt.Printf("%s: 処理に失敗しました。\n", s.Name())
		ctx.FailureCount++
		if ctx.FailureCount >= 3 {
			fmt.Printf("%s: 失敗数が一定数を超えたため、一定期間、拒絶フェーズに遷移します。\n", s.Name())
			return &OpenState{Start: time.Now()}, err
		}
		
		return s, nil
	}
	fmt.Printf("%s: 処理が完了しました。\n", s.Name())
	ctx.FailureCount = 0

	return s, nil
}

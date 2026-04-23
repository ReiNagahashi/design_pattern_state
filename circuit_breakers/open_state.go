package circuitbreakers

import (
	circuitstate "circuitbreaker/circuit_state"
	"fmt"
	"time"
)

type OpenState struct {
	Start time.Time
}

func (s *OpenState) Name() string {
	return "OPEN"
}

func (s *OpenState) Execute(ctx *circuitstate.CircuitBreaker, action func() error) (circuitstate.CircuitState, error) {
	// 一定時間を過ぎているかチェック→それに応じて状態遷移するかどうか
	if time.Since(s.Start) > 2 * time.Second{
		fmt.Printf("%s: 拒絶状態から一定時間が経過しました。試験フェーズに遷移します。\n", s.Name())
		return &HalfOpenState{}, nil
	}
	// 一切リクエストを拒否
	fmt.Printf("%s: 現在は拒絶状態です。リクエストが拒否されました。\n", s.Name())
	return s, nil
}

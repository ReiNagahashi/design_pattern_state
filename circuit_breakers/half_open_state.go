package circuitbreakers

import (
	circuitstate "circuitbreaker/circuit_state"
	"fmt"
	"time"
)

type HalfOpenState struct{

}

func (s *HalfOpenState) Name()string{
	return "HALF-OPEN"
}

func (s *HalfOpenState) Execute(ctx *circuitstate.CircuitBreaker, action func()error) (circuitstate.CircuitState, error){
	err := action()
	if err != nil{
		fmt.Printf("%s: リクエスト処理に失敗しました。\n", s.Name())
		return &OpenState{time.Now()}, err
	}

	fmt.Printf("%s: 処理が完了しました。通常の状態に遷移します。\n", s.Name())
	ctx.FailureCount = 0
	return &ClosedState{}, nil
}
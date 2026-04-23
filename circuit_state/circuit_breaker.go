package circuitstate

import (
	"fmt"
)

type CircuitState interface{
	Name() string
	Execute(ctx *CircuitBreaker, action func() error)(CircuitState, error)
}

// 状態を保持している実体 状態,失敗回数
type CircuitBreaker struct{
	State 			CircuitState
	FailureCount 	int
}

// 最初は通常の状態であるClosedStateを渡す
func NewCircuitBreaker(state CircuitState)*CircuitBreaker{
	return &CircuitBreaker{State: state, FailureCount: 0}
}

// クライアントコードで使用される　この中でメンバ変数であるstateを失敗回数などに基づいて切り替える
// 状態を実際に切り替えるのは全てここ。具象クラス内ではstateを変更することはない
func (cb *CircuitBreaker) Do(action func()error) error{
	// 🟡この具象クラスであるcircuitBreakerインスタンスを毎回インターフェースメソッドであるExexcuteの引数に渡す理由がよくわkらない
	// nextStateには、現在の状態の具象クラスによるExecuteの結果によって状態遷移の可能性がある
	nextState, err := cb.State.Execute(cb, action)
	if nextState.Name() != cb.State.Name(){
		fmt.Printf(">>> 状態遷移: %s -> %s\n", cb.State.Name(), nextState.Name())
		cb.State = nextState
	}

	return err
}



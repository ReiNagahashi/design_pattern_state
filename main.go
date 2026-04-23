package main

import (
	circuitbreakers "circuitbreaker/circuit_breakers"
	circuitstate "circuitbreaker/circuit_state"
	"errors"
	"fmt"
	"time"
)

func main(){
	// stateによってリクエストに対する挙動の異なるインスタンス
	cb := circuitstate.NewCircuitBreaker(&circuitbreakers.ClosedState{})
	// 引数のブール値によってリクエストへの処理の成功・失敗(エラー)を返す関数を生成するAPI
	flaskyAPI := func(shouldFail bool)func()error{
		return func() error{
			if shouldFail{
				return errors.New("API ERROR 500")
			}
			return nil
		}
	}

	// 3回失敗させる→遮断状態に遷移
	for range 3{
		cb.Do(flaskyAPI(true))
	}

	// 一定時間が経過するまではリクエストを一切受け付けない
	cb.Do(flaskyAPI(false))

	// 一定時間経過
	fmt.Println("---3秒待機...---")
	time.Sleep(3 * time.Second)
	// halfOpenに遷移→以降の処理が成功したら、Closedに遷移
	cb.Do(flaskyAPI(false)) //closedに遷移
	cb.Do(flaskyAPI(false))
	cb.Do(flaskyAPI(true))
	cb.Do(flaskyAPI(false))
	
}
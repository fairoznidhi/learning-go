package main

import (
	"fmt"
	"time"
)

type PressureGauge struct {
	ch chan struct{}
}

func New(limit int) *PressureGauge {
	return &PressureGauge{
		ch: make(chan struct{}, limit),
	}
}

func (pg *PressureGauge) Process(f func()) error {
	select {
	case pg.ch <- struct{}{}:
		defer func() { <-pg.ch }()
		f()
		return nil
		//default:
		//	return errors.New("no more capacity")
	}
}
func task() {
	time.Sleep(2 * time.Second)
}

func main() {
	pg := New(2)
	done := make(chan struct{})
	for i := 0; i < 5; i++ {
		go func() {
			err := pg.Process(task)
			if err != nil {
				fmt.Printf("Task %d: %v\n", i, err)
			} else {
				fmt.Printf("Task %d completed\n", i)
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 5; i++ {
		<-done
	}
	fmt.Println("All tasks handled")
}

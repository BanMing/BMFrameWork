package task

import (
	"fmt"
	"math/rand"
	"testing"
)

const testCount = 100000

type MockExecutor struct {
	count  int
	chTask chan func()
}

func (m *MockExecutor) Run(fn func()) {
	m.chTask <- fn
}

func (m *MockExecutor) start() {
	for {
		select {
		case f, ok := <-m.chTask:
			if !ok {
				return
			}
			f()
			fmt.Println("get", m.count)
			if m.count == testCount {
				return
			}
		}
	}
}

func TestManager_NewTask(t *testing.T) {
	executor := &MockExecutor{
		chTask: make(chan func(), 1<<8),
	}

	mgr := NewManager(executor)
	for i := 0; i < testCount; i++ {
		mgr.NewTask(func() (interface{}, error) {
			r := rand.Intn(100000)
			var total int
			for x := 0; x < r; x++ {
				total += x
			}
			return total, nil
		}).Then(func(i interface{}, e error) {
			if e != nil {
				t.Fatal()
			}
			fmt.Println(i)
			executor.count++
		}).Run()
	}

	executor.start()
	fmt.Println("end")
}

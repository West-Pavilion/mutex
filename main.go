package main

import (
	"context"
	"fmt"
	"sync"
)

type resource struct {
	remaining int
}

var lock = make(chan struct{}, 1)

func Operate(f func() error) error {
	// lock <- struct{}{}
	// defer func() { <-lock }()
	return f()
}

func main() {
	res := new(resource)
	var wg sync.WaitGroup

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg.Add(100)
	for i := 0; i < 100; i++ {
		go func() {
			defer wg.Done()
			for {
				//res.remaining += 1
				//if res.remaining > 2000 {
				//	break
				//}
				select {
				case <-ctx.Done():
					return
				default:
				}
				Operate(func() error {
					fmt.Println("my signal came")
					if res.remaining >= 2000 {
						//lock <- struct{}{}
						cancel()
					}
					res.remaining++
					return nil
				})
			}
		}()
	}
	wg.Wait()
	fmt.Println(res.remaining)
}

//func (r *resource) useOne() error {
//
//}
//
//func main() {
//
//}

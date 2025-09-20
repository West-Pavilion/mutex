package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

type resource struct {
	remaining int64 // use atomic on this field
}

// Operate just calls the function; kept for parity with your structure
func Operate(f func() error) error {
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
				select {
				case <-ctx.Done():
					return
				default:
				}

				Operate(func() error {
					for {
						cur := atomic.LoadInt64(&res.remaining)
						if cur >= 2000 {
							// threshold reached; broadcast stop and exit without increment
							cancel()
							return nil
						}
						// try to increment atomically
						if atomic.CompareAndSwapInt64(&res.remaining, cur, cur+1) {
							if cur+1 >= 2000 {
								cancel()
							}
							return nil
						}
						// CAS failed; retry
					}
					// unreachable
				})
			}
		}()
	}
	wg.Wait()
	fmt.Println(atomic.LoadInt64(&res.remaining))
}

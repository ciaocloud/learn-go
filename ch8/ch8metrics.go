package main

import (
	"fmt"
	"runtime/metrics"
	"sync"
	"time"
)

func main() {
	//const nGo = "/sched/goroutines:goroutines"
	const nGo = "/sched/goroutines:goroutines"
	getMetric := make([]metrics.Sample, 1)
	getMetric[0].Name = nGo

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(4 * time.Second)
		}()
		metrics.Read(getMetric)
		if getMetric[0].Value.Kind() == metrics.KindBad {
			fmt.Printf("metrics %q no longer supported\n",nGo)
		}
		mval := getMetric[0].Value.Uint64()
		fmt.Printf("# of goroutines: %d\n", mval)
	}
	wg.Wait()
	mval := getMetric[0].Value.Uint64()
	fmt.Printf("Before exiting: %d\n", mval)
}

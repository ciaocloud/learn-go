package main

import (
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"math/rand"
	"net/http"
	"runtime"
	"runtime/metrics"
	"time"
)

var PORT = ":1234"

//var counter = prometheus.NewCounter(prometheus.CounterOpts{
//	Namespace: "myns",
//	Name: "mycounter",
//	Help: "This is my counter",
//})
//
//var gauge = prometheus.NewGauge(prometheus.GaugeOpts{
//	Namespace: "myns",
//	Name: "mygauge",
//	Help: "This is my gauge",
//})
//
//var hist = prometheus.NewHistogram(prometheus.HistogramOpts{
//	Namespace: "myns",
//	Name: "myhist",
//	Help: "This is my histogram",
//})
//
//var summary = prometheus.NewSummary(prometheus.SummaryOpts{
//	Namespace: "myns",
//	Name: "mysum",
//	Help: "This is my summary",
//})

var numGoroutines = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "my_ns",
	Name: "num_go_routines",
	Help: "number of go routines",
})

var memUsage = prometheus.NewGauge(prometheus.GaugeOpts{
	Namespace: "my_ns",
	Name: "memory_usage",
	Help: "memory usage",
})

func main() {
	rand.Seed(time.Now().Unix())
	//prometheus.MustRegister(counter)
	//prometheus.MustRegister(gauge)
	//prometheus.MustRegister(hist)
	//prometheus.MustRegister(summary)

	prometheus.MustRegister(numGoroutines)
	prometheus.MustRegister(memUsage)

	const ngr = "/sched/goroutines:goroutines"
	const mem = "/memory/classes/heap/free:bytes"

	samples := make([]metrics.Sample, 2)
	samples[0].Name = ngr
	samples[1].Name = mem

	http.Handle("/metrics", promhttp.Handler())

	go func() {
		for {
			for i := 1; i < 4; i++ {
				go func() {
					_ = make([]int, 1000000)
					time.Sleep(time.Duration(rand.Intn(10)) * time.Second)
				}()
			}
			runtime.GC()
			metrics.Read(samples)
			ngrVal := samples[0].Value.Uint64()
			memVal := samples[1].Value.Uint64()
			time.Sleep(time.Duration(rand.Intn(15)) * time.Second)

			numGoroutines.Set(float64(ngrVal))
			memUsage.Set(float64(memVal))

			//counter.Add(rand.Float64() * 5)
			//gauge.Add(rand.Float64()*15 - 5)
			//hist.Observe(rand.Float64() * 10)
			//summary.Observe(rand.Float64() * 10)
			//time.Sleep(2 * time.Second)
		}
	}()
	//http.Handle("/metrics", promhttp.Handler())
	fmt.Println("Listening to port", PORT)
	fmt.Println(http.ListenAndServe(PORT, nil))
}
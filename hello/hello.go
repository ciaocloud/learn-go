package hello

import (
	quotev3 "rsc.io/quote/v3"
)

func hello() string {
	//return "Hello World"
	return quotev3.HelloV3()
}

func proverb() string {
	return quotev3.Concurrency()
}
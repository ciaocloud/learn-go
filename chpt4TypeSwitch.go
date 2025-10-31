package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var JSONRecord = `{
	"Flag": true,
	"Array": ["a","b","c"],
	"Entity": {
		"a1": "b1",
		"a2": "b2",
		"Val": -456,
		"Null": null
	},
	"Msg": "Hello go!"
}`

func typeSwitch(m map[string]interface{}) {
	for k, v := range m {
		switch c := v.(type) {
		case string:
			fmt.Println("string type,", k, c)
		case float64:
			fmt.Println("float64 type,", k, c)
		case bool:
			fmt.Println("bool type", k, c)
		case map[string]interface{}:
			fmt.Println("map!", k, c)
			typeSwitch(v.(map[string]interface{}))
		default:
			fmt.Printf("%v : %T\n", k, c)
		}
	}
	return
}

func exploreMap(m map[string]interface{}) {
	for k, v := range m {
		embmap, ok := v.(map[string]interface{})
		if ok {
			fmt.Printf("{\"%v\": \n", k)
			exploreMap(embmap)
			fmt.Printf("}\n")
		} else {
			fmt.Printf("~%v: %v\n", k, v)
		}
	}
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("*** using default json record")
	} else {
		JSONRecord = os.Args[1]
	}
	JsonMap := make(map[string]interface{})
	err := json.Unmarshal([]byte(JSONRecord), &JsonMap)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("--------")
	exploreMap(JsonMap)
	fmt.Println("--------")
	typeSwitch(JsonMap)
}
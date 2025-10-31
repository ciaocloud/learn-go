package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
)

type User struct {
	Name	string	`json:"username"`
	Surname	string	`json:"surname,omitempty"`
	Year	int		`json:"created,omitempty"`
	Pswd	string	`json:"-"`
}

type Data struct {
	Key	string	`json:"key"`
	Val	int		`json:"value"`
}

var DataRecords []Data

func randint(min, max int) int {
	return rand.Intn(max-min) + min
}

func randString(length int64) string {
	startChar := "A"
	temp := ""
	var i int64 = 1
	for {
		k := randint(0, 26)
		char := string(startChar[0] + byte(k))
		temp += char
		if i == length {
			break
		}
		i++
	}
	return temp
}

//func Serialize(encoder *json.Encoder, data interface{}) error {
//	return encoder.Encode(data)
//}
//
//func Deserialize(decoder *json.Decoder, data interface{}) error {
//	return decoder.Decode(data)
//}

//func PrettyPrint(v interface{}) error {
//	b, err := json.MarshalIndent(v, "", "\t")
//	if err != nil {
//		fmt.Println(string(b), err)
//	}
//	return err
//}

func main() {
	//user := UseAll{Name: "Shane", Surname: "Wang", Year: 1999, Pswd: "mypswd"}
	user := User{Name: "S", Pswd: "hehe"}

	// encoding: go struct -> json
	t, err := json.Marshal(&user)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Val: %s\n", t)
	}

	// decoding: json -> go struct
	str := `{"Username": "X.", "surname": "W", "CREATEDda":2020}`
	record := []byte(str)
	temp := User{}
	err = json.Unmarshal(record, &temp)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Data type %T with value %v\n", temp, temp)
	}

	// Sample stream data
	var data Data
	for i := 0; i < 2; i++ {
		data = Data{
			Key: randString(5),
			Val: randint(1, 100),
		}
		DataRecords = append(DataRecords, data)
	}
	//fmt.Println("Last records:", data)
	//_ = PrettyPrint(data)

	buf := new(bytes.Buffer) // bytes.Buffer is both an io.Reader & io.Writer
	encoder := json.NewEncoder(buf)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(DataRecords)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print("After Serialization:\n", buf)

	var records []Data
	decoder := json.NewDecoder(buf)
	err = decoder.Decode(&records)
	fmt.Println("After Deserialization:")
	for k, v := range records {
		fmt.Println(k, v)
	}
}

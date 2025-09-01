package main

import (
	"fmt"
	"jp/lexer"
	"jp/parser"
)

// type SampleJson struct {
// 	Key string `json:"key"`
// 	Obj struct {
// 		Bool bool    `json:"bool"`
// 		Num  float64 `json:"num"`
// 		Yes  string  `json:"yes"`
// 		Arr  []any   `json:"arr"`
// 	} `json:"obj"`
// }

func main() {
	input := `
		{
   			"key": "value",
			"obj": {
				"bool": true,
				"num": -123.45,
				"yes": "no",
				"arr": [
					1,
					"yes",
					true
				]
			}
		}
	`
	lexer := lexer.New(input)
	tokens := lexer.GenerateTokens()

	parser := parser.New(tokens)
	op, err := parser.Parse()

	if err != nil {
		fmt.Printf("Error %+v", err)
		return
	}

	fmt.Printf("%+v", op)
}

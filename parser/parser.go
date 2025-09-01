package parser

import (
	"errors"
	"fmt"
	"jp/token"
	"strconv"
)

type Parser struct {
	tokens  []token.Token
	current int // index of current token
}

func (p *Parser) currentToken() token.Token {
	totalTokens := len(p.tokens)

	if p.current >= totalTokens {
		return p.tokens[totalTokens-1]
	}

	return p.tokens[p.current]
}

func (p *Parser) advance() {
	p.current++
}

func New(tokens []token.Token) *Parser {
	return &Parser{
		tokens: tokens,
	}
}

func (p *Parser) parseObject() (any, error) {
	var obj = make(map[string]any)

	currTok := p.currentToken()

	// empty object
	if currTok.Type == token.RIGHT_BRACE {
		return obj, nil
	}

	for {
		// currTok is the key
		if currTok.Type != token.STRING {
			return nil, errors.New("key has to be a string")
		}

		key := currTok.Value

		// advance and expect a colon
		p.advance()

		currTok = p.currentToken()

		if currTok.Type != token.COLON {
			return nil, fmt.Errorf("expected : but got %s at line %d and column %d", currTok.Value, currTok.Line, currTok.Column)
		}

		// get value
		p.advance()

		currTok = p.currentToken()

		value, _ := p.parseValue()

		obj[key] = value

		currTok = p.currentToken()

		if currTok.Type == token.RIGHT_BRACE {
			break
		}

		if currTok.Type == token.COMMA {
			p.advance()
			currTok = p.currentToken()
		}
	}

	return obj, nil
}

func (p *Parser) parseArray() (any, error) {
	arr := make([]any, 0)

	currTok := p.currentToken()

	// empty array
	if currTok.Type == token.RIGHT_BRACKET {
		return arr, nil
	}

	for {
		val, _ := p.parseValue()

		arr = append(arr, val)

		currTok = p.currentToken()

		if currTok.Type == token.RIGHT_BRACKET {
			p.advance()
			break
		}

		if currTok.Type == token.COMMA {
			p.advance()
			currTok = p.currentToken()
		}
	}

	return arr, nil
}

func (p *Parser) parseValue() (any, error) {
	tok := p.currentToken()

	switch tok.Type {
	case token.STRING:
		p.advance()
		return tok.Value, nil
	case token.NUMBER:
		p.advance()
		return strconv.ParseFloat(tok.Value, 64)
	case token.TRUE:
		p.advance()
		return true, nil
	case token.FALSE:
		p.advance()
		return false, nil
	case token.NULL:
		p.advance()
		return nil, nil
	case token.LEFT_BRACE:
		p.advance()
		return p.parseObject()
	case token.LEFT_BRACKET:
		p.advance()
		return p.parseArray()
	default:
		if tok.Type == token.COMMA {
			p.advance()
		}
		return nil, fmt.Errorf("unexpected token type: %s", tok.Type)
	}
}

func (p *Parser) Parse() (any, error) {
	return p.parseValue()
}

// Trying to make Parsing typesafe
// func (p *Parser) ParseInto(target any) error {
// 	result, err := p.Parse()
// 	if err != nil {
// 		return err
// 	}

// 	return mapToStruct(result, target)
// }

// func mapToStruct(data any, target any) error {
// 	targetValue := reflect.ValueOf(target)
// 	if targetValue.Kind() != reflect.Ptr || targetValue.Elem().Kind() != reflect.Struct {
// 		return errors.New("target must be a pointer to struct")
// 	}

// 	targetStruct := targetValue.Elem()

// 	dataMap, ok := data.(map[string]any)
// 	if !ok {
// 		return errors.New("data is not a map")
// 	}

// 	for i := 0; i < targetStruct.NumField(); i++ {
// 		field := targetStruct.Type().Field(i)
// 		fieldValue := targetStruct.Field(i)

// 		jsonTag := field.Tag.Get("json")
// 		if jsonTag == "" {
// 			jsonTag = field.Name
// 		}

// 		if value, exists := dataMap[jsonTag]; exists {
// 			if err := setFieldValue(fieldValue, value); err != nil {
// 				return err
// 			}
// 		}
// 	}

// 	return nil
// }

// func setFieldValue(field reflect.Value, value any) error {
// 	if !field.CanSet() {
// 		return nil
// 	}

// 	switch field.Kind() {
// 	case reflect.String:
// 		if str, ok := value.(string); ok {
// 			field.SetString(str)
// 		}

// 	case reflect.Float64:
// 		if num, ok := value.(float64); ok {
// 			field.SetFloat(num)
// 		}

// 	case reflect.Bool:
// 		if b, ok := value.(bool); ok {
// 			field.SetBool(b)
// 		}

// 	case reflect.Slice:
// 		if slice, ok := value.([]any); ok {
// 			newSlice := reflect.MakeSlice(field.Type(), len(slice), len(slice))
// 			for i, item := range slice {
// 				setFieldValue(newSlice.Index(i), item)
// 			}
// 			field.Set(newSlice)
// 		}

// 	case reflect.Struct:
// 		if mapData, ok := value.(map[string]any); ok {
// 			newStruct := reflect.New(field.Type()).Interface()
// 			mapToStruct(mapData, newStruct)
// 			field.Set(reflect.ValueOf(newStruct).Elem())
// 		}
// 	}

// 	return nil
// }

package lexer

import (
	"jp/token"
	"strings"
)

type Lexer struct {
	input       string
	position    int  // current position in input
	currentChar byte // current char under examination
	line        int
	column      int
}

func New(input string) *Lexer {
	l := &Lexer{
		input: input,
	}

	l.next()

	return l
}

func (l *Lexer) skipWhitespace() {
	for l.currentChar == ' ' || l.currentChar == '\t' || l.currentChar == '\n' || l.currentChar == '\r' {
		l.next()
	}
}

func isAlpha(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || char == '_'
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isPeriod(char byte) bool {
	return char == '.'
}

func (l *Lexer) readString() string {
	l.next() // skip beginning quote
	str := strings.Builder{}

	for l.currentChar != '"' && l.currentChar != 0 {
		str.WriteByte(l.currentChar)
		l.next()
	}

	l.next() // skip ending quote
	return str.String()
}

func (l *Lexer) readWord() string {
	word := strings.Builder{}

	for isAlpha(l.currentChar) {
		word.WriteByte(l.currentChar)
		l.next()
	}

	return word.String()
}

func (l *Lexer) readNumber() string {
	num := strings.Builder{}
	periodWasIncluded := false

	if l.currentChar == '-' {
		num.WriteByte(l.currentChar)
		l.next()
	}

	for isDigit(l.currentChar) || (isPeriod(l.currentChar) && !periodWasIncluded) {
		if isPeriod(l.currentChar) {
			periodWasIncluded = true
		}

		num.WriteByte(l.currentChar)
		l.next()
	}

	return num.String()
}

func (l *Lexer) next() {
	inputLength := len(l.input)

	if l.currentChar == '\n' {
		l.line++
		l.column = 0
	} else {
		l.column++
	}

	if l.position >= inputLength {
		l.currentChar = 0
	} else {
		l.currentChar = l.input[l.position]
	}

	l.position++
}

func (l *Lexer) NextToken() token.Token {
	l.skipWhitespace()

	ch := l.currentChar

	switch ch {
	case '{':
		l.next()
		return token.New(token.LEFT_BRACE, "{", l.line, l.column)

	case '}':
		l.next()
		return token.New(token.RIGHT_BRACE, "}", l.line, l.column)

	case '[':
		l.next()
		return token.New(token.LEFT_BRACKET, "[", l.line, l.column)

	case ']':
		l.next()
		return token.New(token.RIGHT_BRACKET, "]", l.line, l.column)

	case ':':
		l.next()
		return token.New(token.COLON, ":", l.line, l.column)

	case ',':
		l.next()
		return token.New(token.COMMA, ",", l.line, l.column)

	case '"':
		str := l.readString()
		return token.New(token.STRING, str, l.line, l.column)

	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '-':
		num := l.readNumber()
		return token.New(token.NUMBER, num, l.line, l.column)

	case 't', 'f', 'n':
		word := l.readWord()
		if word == "true" {
			return token.New(token.TRUE, "true", l.line, l.column)
		}

		if word == "false" {
			return token.New(token.FALSE, "false", l.line, l.column)
		}

		if word == "null" {
			return token.New(token.NULL, "null", l.line, l.column)
		}

		return token.New(token.ILLEGAL, "", l.line, l.column)

	case 0:
		return token.New(token.EOF, "EOF", l.line, l.column)

	default:
		return token.New(token.ILLEGAL, "", l.line, l.column)
	}
}

func (l *Lexer) GenerateTokens() []token.Token {
	var toks []token.Token

	for {
		nextTok := l.NextToken()
		toks = append(toks, nextTok)
		if nextTok.Type == token.EOF {
			break
		}
	}

	return toks
}

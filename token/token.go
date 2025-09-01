package token

type TokenType = string

type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

func New(Type, Value string, Line, Column int) Token {
	return Token{
		Type:   Type,
		Value:  Value,
		Line:   Line,
		Column: Column,
	}
}

const (
	LEFT_BRACE    = "LEFT_BRACE"
	RIGHT_BRACE   = "RIGHT_BRACE"
	LEFT_BRACKET  = "LEFT_BRACKET"
	RIGHT_BRACKET = "RIGHT_BRACKET"
	COLON         = "COLON"
	COMMA         = "COMMA"
	TRUE          = "TRUE"
	FALSE         = "FALSE"
	NULL          = "NULL"
	STRING        = "STRING"
	NUMBER        = "NUMBER"
	EOF           = "EOF"
	ILLEGAL       = "ILLEGAL"
)

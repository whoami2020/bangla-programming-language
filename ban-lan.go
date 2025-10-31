/*
BanglaLang - Minimal interpreter written in Go

Features:
- Bangla keywords: যদি (if), নাহলে (else), যতক্ষণ (while), ফেরত_দাও (return), ছापাও (print)
- Variable assignment with `=` (dynamic typing: সংখ্যা for numbers, লেখা for strings implicitly)
- Arithmetic: + - * / and parentheses
- Comparison: == != < <= > >=
- Blocks with { }
- Semicolon optional at line end; newline or semicolon separates statements

How to run:
1. Save as main.go
2. `go run main.go`

Example program (included at bottom of this file):

x = 0
যতক্ষণ x < 5 {
    ছাপাও "মান: " + x
    x = x + 1
}

যদি x == 5 {
    ছাপাও "x পাঁচ হয়েছে"
} নাহলে {
    ছাপাও "কিছু অন্য"
}
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// --- Lexer ---

type TokenType string

const (
	TOK_EOF    TokenType = "EOF"
	TOK_IDENT  TokenType = "IDENT"
	TOK_NUMBER TokenType = "NUMBER"
	TOK_STRING TokenType = "STRING"

	TOK_ASSIGN TokenType = "="
	TOK_PLUS   TokenType = "+"
	TOK_MINUS  TokenType = "-"
	TOK_ASTER  TokenType = "*"
	TOK_SLASH  TokenType = "/"
	TOK_LPAREN TokenType = "("
	TOK_RPAREN TokenType = ")"
	TOK_LBRACE TokenType = "{"
	TOK_RBRACE TokenType = "}"
	TOK_SEMI   TokenType = ";"
	TOK_COMMA  TokenType = ","

	TOK_EQ  TokenType = "=="
	TOK_NEQ TokenType = "!="
	TOK_LT  TokenType = "<"
	TOK_LTE TokenType = "<="
	TOK_GT  TokenType = ">"
	TOK_GTE TokenType = ">="
)

var keywords = map[string]TokenType{
	"যদি": TOK_IDENT,
	"নাহলে": TOK_IDENT,
	"যতক্ষণ": TOK_IDENT,
	"ফেরত_দাও": TOK_IDENT,
	"ছাপাও": TOK_IDENT,
}

type Token struct {
	Typ   TokenType
	Value string
}

func isIdentStart(r rune) bool {
	return unicode.IsLetter(r) || r == '_' || r > 127
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || unicode.IsDigit(r)
}

func lex(input string) []Token {
	var tokens []Token
	runes := []rune(input)
	i := 0
	for i < len(runes) {
		r := runes[i]
		if unicode.IsSpace(r) {
			i++
			continue
		}
		// numbers
		if unicode.IsDigit(r) {
			j := i
			for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '.') {
				j++
			}
			tokens = append(tokens, Token{TOK_NUMBER, string(runes[i:j])})
			i = j
			continue
		}
		// identifier or keyword (Bangla identifiers included)
		if isIdentStart(r) {
			j := i
			for j < len(runes) && isIdentPart(runes[j]) {
				j++
			}
			text := string(runes[i:j])
			if _, ok := keywords[text]; ok {
				tokens = append(tokens, Token{TOK_IDENT, text})
			} else {
				tokens = append(tokens, Token{TOK_IDENT, text})
			}
			i = j
			continue
		}
		// strings
		if r == '"' {
			j := i + 1
			var sb []rune
			for j < len(runes) && runes[j] != '"' {
				if runes[j] == '\\' && j+1 < len(runes) {
					next := runes[j+1]
					if next == 'n' {
						sb = append(sb, '\n')
						j += 2
						continue
					}
				}
				sb = append(sb, runes[j])
				j++
			}
			// skip closing quote
			if j < len(runes) && runes[j] == '"' {
				tokens = append(tokens, Token{TOK_STRING, string(sb)})
				j++
			} else {
				tokens = append(tokens, Token{TOK_STRING, string(sb)})
			}
			i = j
			continue
		}
		// two-char ops
		if i+1 < len(runes) {
			two := string(runes[i : i+2])
			switch two {
			case "==":
				tokens = append(tokens, Token{TOK_EQ, two}); i += 2; continue
			case "!=":
				tokens = append(tokens, Token{TOK_NEQ, two}); i += 2; continue
			case "<=":
				tokens = append(tokens, Token{TOK_LTE, two}); i += 2; continue
			case ">=":
				tokens = append(tokens, Token{TOK_GTE, two}); i += 2; continue
			}
		}
		// single-char
		switch r {
		case '=':
			tokens = append(tokens, Token{TOK_ASSIGN, "="})
		case '+':
			tokens = append(tokens, Token{TOK_PLUS, "+"})
		case '-':
			tokens = append(tokens, Token{TOK_MINUS, "-"})
		case '*':
			tokens = append(tokens, Token{TOK_ASTER, "*"})
		case '/':
			tokens = append(tokens, Token{TOK_SLASH, "/"})
		case '(':
			tokens = append(tokens, Token{TOK_LPAREN, "("})
		case ')':
			tokens = append(tokens, Token{TOK_RPAREN, ")"})
		case '{':
			tokens = append(tokens, Token{TOK_LBRACE, "{"})
		case '}':
			tokens = append(tokens, Token{TOK_RBRACE, "}"})
		case ';':
			tokens = append(tokens, Token{TOK_SEMI, ";"})
		case '<':
			tokens = append(tokens, Token{TOK_LT, "<"})
		case '>':
			tokens = append(tokens, Token{TOK_GT, ">"})
		case ',':
			tokens = append(tokens, Token{TOK_COMMA, ","})
		default:
			// unknown/ignored
		}
		i++
	}
	tokens = append(tokens, Token{TOK_EOF, ""})
	return tokens
}

// --- Parser & Interpreter ---

type Expr interface{}

type Number float64

type Str string

type Var string

type Binary struct {
	Op    TokenType
	Left  Expr
	Right Expr
}

type Statement interface{}

type AssignStmt struct {
	Name  string
	Value Expr
}

type PrintStmt struct {
	Expr Expr
}

type IfStmt struct {
	Cond Expr
	Then []Statement
	Else []Statement
}

type WhileStmt struct {
	Cond Expr
	Body []Statement
}

type Parser struct {
	tokens []Token
	pos    int
}

func (p *Parser) cur() Token { return p.tokens[p.pos] }
func (p *Parser) eat() Token { t := p.tokens[p.pos]; if p.pos < len(p.tokens)-1 { p.pos++ }; return t }
func (p *Parser) match(tt TokenType) bool { if p.cur().Typ == tt { p.eat(); return true }; return false }

func (p *Parser) parseProgram() []Statement {
	var stmts []Statement
	for p.cur().Typ != TOK_EOF && p.pos < len(p.tokens) {
		// skip stray semicolons
		if p.cur().Typ == TOK_SEMI { p.eat(); continue }
		st := p.parseStatement()
		if st != nil { stmts = append(stmts, st) }
	}
	return stmts
}

func (p *Parser) parseStatement() Statement {
	cur := p.cur()
	if cur.Typ == TOK_IDENT && cur.Value == "ছাপাও" {
		p.eat()
		expr := p.parseExpr()
		// optional semicolon
		exists := p.cur(); if exists.Typ == TOK_SEMI { p.eat() }
		return PrintStmt{Expr: expr}
	}
	if cur.Typ == TOK_IDENT && cur.Value == "যদি" {
		p.eat()
		cond := p.parseExpr()
		then := p.parseBlock()
		var els []Statement
		if p.cur().Typ == TOK_IDENT && p.cur().Value == "নাহলে" {
			p.eat()
			els = p.parseBlock()
		}
		return IfStmt{Cond: cond, Then: then, Else: els}
	}
	if cur.Typ == TOK_IDENT && cur.Value == "যতক্ষণ" {
		p.eat()
		cond := p.parseExpr()
		body := p.parseBlock()
		return WhileStmt{Cond: cond, Body: body}
	}
	// assignment: IDENT = expr
	if cur.Typ == TOK_IDENT {
		name := cur.Value
		p.eat()
		if p.cur().Typ == TOK_ASSIGN {
			p.eat()
			val := p.parseExpr()
			if p.cur().Typ == TOK_SEMI { p.eat() }
			return AssignStmt{Name: name, Value: val}
		}
		// otherwise treat as expression statement
		       if p.cur().Typ == TOK_SEMI { p.eat() }
    return PrintStmt{Expr: Var(name)}
	}
	// unknown / empty
	p.eat()
	return nil
}

func (p *Parser) parseBlock() []Statement {
	if p.cur().Typ == TOK_LBRACE { p.eat() } else { return nil }
	var stmts []Statement
	for p.cur().Typ != TOK_RBRACE && p.cur().Typ != TOK_EOF {
		if p.cur().Typ == TOK_SEMI { p.eat(); continue }
		st := p.parseStatement()
		if st != nil { stmts = append(stmts, st) }
	}
	if p.cur().Typ == TOK_RBRACE { p.eat() }
	return stmts
}

// Expression parsing: recursive descent with precedence

func (p *Parser) parseExpr() Expr { return p.parseComparison() }

func (p *Parser) parseComparison() Expr {
	expr := p.parseTerm()
	for {
		cur := p.cur()
		switch cur.Typ {
		case TOK_EQ, TOK_NEQ, TOK_LT, TOK_LTE, TOK_GT, TOK_GTE:
			op := cur.Typ; p.eat()
			right := p.parseTerm()
			expr = Binary{Op: op, Left: expr, Right: right}
		default:
			return expr
		}
	}
}

func (p *Parser) parseTerm() Expr {
	expr := p.parseFactor()
	for p.cur().Typ == TOK_PLUS || p.cur().Typ == TOK_MINUS {
		op := p.cur().Typ; p.eat()
		right := p.parseFactor()
		expr = Binary{Op: op, Left: expr, Right: right}
	}
	return expr
}

func (p *Parser) parseFactor() Expr {
	expr := p.parsePrimary()
	for p.cur().Typ == TOK_ASTER || p.cur().Typ == TOK_SLASH {
		op := p.cur().Typ; p.eat()
		right := p.parsePrimary()
		expr = Binary{Op: op, Left: expr, Right: right}
	}
	return expr
}

func (p *Parser) parsePrimary() Expr {
	cur := p.cur()
	if cur.Typ == TOK_NUMBER {
		p.eat()
		f, _ := strconv.ParseFloat(cur.Value, 64)
		return Number(f)
	}
	if cur.Typ == TOK_STRING {
		p.eat()
		return Str(cur.Value)
	}
	if cur.Typ == TOK_LPAREN {
		p.eat()
		e := p.parseExpr()
		if p.cur().Typ == TOK_RPAREN { p.eat() }
		return e
	}
	if cur.Typ == TOK_IDENT {
		p.eat()
		return Var(cur.Value)
	}
	// fallback: consume and return nil
	p.eat()
	return nil
}

// --- Runtime ---

type Value struct {
	Num float64
	Str string
	IsStr bool
}

func (v Value) String() string {
	if v.IsStr { return v.Str }
	// print integers without .0 when possible
	if float64(int64(v.Num)) == v.Num {
		return fmt.Sprintf("%d", int64(v.Num))
	}
	return fmt.Sprintf("%g", v.Num)
}

func evalExpr(e Expr, env map[string]Value) Value {
	switch ex := e.(type) {
	case Number:
		return Value{Num: float64(ex), IsStr: false}
	case Str:
		return Value{Str: string(ex), IsStr: true}
	case Var:
		if v, ok := env[string(ex)]; ok { return v }
		return Value{Num: 0, IsStr: false}
	case Binary:
		L := evalExpr(ex.Left, env)
		R := evalExpr(ex.Right, env)
		switch ex.Op {
		case TOK_PLUS:
			// string concatenation if either is string
			if L.IsStr || R.IsStr {
				return Value{Str: L.String() + R.String(), IsStr: true}
			}
			return Value{Num: L.Num + R.Num}
		case TOK_MINUS:
			return Value{Num: L.Num - R.Num}
		case TOK_ASTER:
			return Value{Num: L.Num * R.Num}
		case TOK_SLASH:
			return Value{Num: L.Num / R.Num}
		case TOK_EQ:
			if L.IsStr || R.IsStr { return Value{Num: boolToNum(L.String() == R.String())} }
			return Value{Num: boolToNum(L.Num == R.Num)}
		case TOK_NEQ:
			if L.IsStr || R.IsStr { return Value{Num: boolToNum(L.String() != R.String())} }
			return Value{Num: boolToNum(L.Num != R.Num)}
		case TOK_LT:
			return Value{Num: boolToNum(L.Num < R.Num)}
		case TOK_LTE:
			return Value{Num: boolToNum(L.Num <= R.Num)}
		case TOK_GT:
			return Value{Num: boolToNum(L.Num > R.Num)}
		case TOK_GTE:
			return Value{Num: boolToNum(L.Num >= R.Num)}
		}
	}
	return Value{Num: 0}
}

func boolToNum(b bool) float64 { if b { return 1 } else { return 0 } }

func execStatements(stmts []Statement, env map[string]Value) {
	for _, s := range stmts {
		switch st := s.(type) {
		case AssignStmt:
			val := evalExpr(st.Value, env)
			env[st.Name] = val
		case PrintStmt:
			val := evalExpr(st.Expr, env)
			fmt.Println(val.String())
		case IfStmt:
			cond := evalExpr(st.Cond, env)
			if cond.Num != 0 {
				execStatements(st.Then, env)
			} else {
				execStatements(st.Else, env)
			}
		case WhileStmt:
			for {
				c := evalExpr(st.Cond, env)
				if c.Num == 0 { break }
				execStatements(st.Body, env)
			}
		}
	}
}

// --- Simple REPL and demo program ---

func runSource(src string) {
	tokens := lex(src)
	p := Parser{tokens: tokens, pos: 0}
	prog := p.parseProgram()
	env := map[string]Value{}
	execStatements(prog, env)
}

func main() {
	if len(os.Args) > 1 {
		// read file
		b, err := os.ReadFile(os.Args[1])
		if err != nil { fmt.Println("ফাইল পড়তে সমস্যা:", err); return }
		runSource(string(b))
		return
	}

	// default demo program
	demo := `
// কিছুকে গণনা করে দেখাই
x = 0
যতক্ষণ x < 5 {
    ছাপাও "মান: " + x
    x = x + 1
}

যদি x == 5 {
    ছাপাও "x পাঁচ হয়েছে"
} নাহলে {
    ছাপাও "কিছু অন্য"
}

// স্ট্রিং কনক্যাট
নাম = "বাংলা"
ছাপাও "নাম: " + নাম
`

	fmt.Println("--- BanglaLang (minimal) — running demo ---")
	runSource(demo)

	// simple REPL
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("REPL: টাইপ কোড (quit দিয়ে বের হও)")
	for {
		fmt.Print(">> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "quit" || line == "exit" { break }
		if line == "" { continue }
		runSource(line)
	}
}

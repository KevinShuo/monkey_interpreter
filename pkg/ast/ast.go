package ast

import "monkey_interpreter/pkg/token"

type Node interface {
	TokenLiteral() string
}

type Statemnet interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

type Program struct {
	Statemnets []Statemnet
}

func (p *Program) TokenLiteral() string {
	if len(p.Statemnets) > 0 {
		return p.Statemnets[0].TokenLiteral()
	} else {
		return ""
	}
}

type LetStatment struct {
	Token token.Token
	Name  *Identifier
	Value Expression
}

func (ls *LetStatment) statementNode() {}

func (ls *LetStatment) TokenLiteral() string {
	return ls.Token.Literal
}

type Identifier struct {
	Token token.Token
	Value string
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }

type ReturnStatement struct {
	Token       token.Token
	ReturnValue Expression
}

func (rs *ReturnStatement) statementNode()       {}
func (rs *ReturnStatement) TokenLiteral() string { return rs.Token.Literal }

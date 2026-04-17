package generator

import (
	"fmt"
	"strings"
)

type dslPrinter struct {
	sb     strings.Builder
	indent int
}

// Line записывает строку с текущим уровнем отступа
func (p *dslPrinter) Line(format string, args ...any) {
	p.sb.WriteString(strings.Repeat("  ", p.indent))
	p.sb.WriteString(fmt.Sprintf(format, args...))
	p.sb.WriteString("\n")
}

// StartBlock записывает строку, открывает блок '{' и увеличивает отступ
func (p *dslPrinter) StartBlock(format string, args ...any) {
	p.Line(format+" {", args...)
	p.indent++
}

// EndBlock уменьшает отступ и закрывает блок '}'
func (p *dslPrinter) EndBlock() {
	p.indent--
	p.Line("}")
}

// String возвращает итоговый текст
func (p *dslPrinter) String() string {
	return p.sb.String()
}

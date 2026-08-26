package frame

type Parser struct{ buffer []byte }

func (p *Parser) Parse(payload string) []byte {
	p.buffer = append(p.buffer[:0], payload...)
	return p.buffer
}

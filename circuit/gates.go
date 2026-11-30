package circuit

type ANDGate struct{ output bool }

func NewANDGate() *ANDGate { return &ANDGate{} }

func (g *ANDGate) Update(inputs ...bool) {
	g.output = true
	for _, input := range inputs {
		g.output = g.output && input
	}
}

func (g *ANDGate) Output() bool { return g.output }

type ORGate struct{ output bool }

func NewORGate() *ORGate { return &ORGate{} }

func (g *ORGate) Update(inputs ...bool) {
	g.output = false
	for _, input := range inputs {
		g.output = g.output || input
	}
}

func (g *ORGate) Output() bool { return g.output }

type NOTGate struct{ output bool }

func NewNOTGate() *NOTGate { return &NOTGate{} }

func (g *NOTGate) Update(input bool) { g.output = !input }

func (g *NOTGate) Output() bool { return g.output }

type XORGate struct{ output bool }

func NewXORGate() *XORGate { return &XORGate{} }

func (g *XORGate) Update(left, right bool) { g.output = left != right }

func (g *XORGate) Output() bool { return g.output }

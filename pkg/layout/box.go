package layout

import "github.com/wick/browser/pkg/dom"

// Box represents a layout box with position and dimensions
type Box struct {
	Node     *dom.Node
	X        float32
	Y        float32
	Width    float32
	Height   float32
	Children []*Box
}

// NewBox creates a new layout box
func NewBox(node *dom.Node) *Box {
	return &Box{
		Node:     node,
		Children: make([]*Box, 0),
	}
}

// AppendChild adds a child box
func (b *Box) AppendChild(child *Box) {
	b.Children = append(b.Children, child)
}

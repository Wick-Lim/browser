package dom

// NodeType represents the type of a DOM node
type NodeType int

const (
	ElementNode NodeType = iota
	TextNode
	DocumentNode
)

// Node represents a node in the DOM tree
type Node struct {
	Type     NodeType
	Tag      string            // For element nodes (e.g., "div", "p")
	Text     string            // For text nodes
	Attrs    map[string]string // Element attributes
	Children []*Node
	Parent   *Node
}

// NewElement creates a new element node
func NewElement(tag string, attrs map[string]string) *Node {
	return &Node{
		Type:     ElementNode,
		Tag:      tag,
		Attrs:    attrs,
		Children: make([]*Node, 0),
	}
}

// NewText creates a new text node
func NewText(text string) *Node {
	return &Node{
		Type: TextNode,
		Text: text,
	}
}

// NewDocument creates a new document node
func NewDocument() *Node {
	return &Node{
		Type:     DocumentNode,
		Children: make([]*Node, 0),
	}
}

// AppendChild adds a child node
func (n *Node) AppendChild(child *Node) {
	child.Parent = n
	n.Children = append(n.Children, child)
}

// GetAttr gets an attribute value
func (n *Node) GetAttr(key string) (string, bool) {
	val, ok := n.Attrs[key]
	return val, ok
}

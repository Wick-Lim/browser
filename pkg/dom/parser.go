package dom

import (
	"strings"

	"golang.org/x/net/html"
)

// Parse parses HTML into our custom DOM tree
func Parse(htmlContent []byte) (*Node, error) {
	doc, err := html.Parse(strings.NewReader(string(htmlContent)))
	if err != nil {
		return nil, err
	}

	// Convert golang.org/x/net/html to our DOM structure
	return convertNode(doc), nil
}

// convertNode recursively converts html.Node to our Node type
func convertNode(n *html.Node) *Node {
	switch n.Type {
	case html.ElementNode:
		// Create element node
		attrs := make(map[string]string)
		for _, attr := range n.Attr {
			attrs[attr.Key] = attr.Val
		}

		node := NewElement(n.Data, attrs)

		// Recursively convert children
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			childNode := convertNode(child)
			if childNode != nil {
				node.AppendChild(childNode)
			}
		}

		return node

	case html.TextNode:
		// Skip empty text nodes (whitespace only)
		text := strings.TrimSpace(n.Data)
		if text == "" {
			return nil
		}
		return NewText(text)

	case html.DocumentNode:
		// Document node - process children
		doc := NewDocument()
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			childNode := convertNode(child)
			if childNode != nil {
				doc.AppendChild(childNode)
			}
		}
		return doc

	default:
		// Ignore comment nodes, doctype, etc.
		return nil
	}
}

// FindBody finds the <body> element in the DOM tree
func FindBody(root *Node) *Node {
	if root == nil {
		return nil
	}

	if root.Type == ElementNode && root.Tag == "body" {
		return root
	}

	for _, child := range root.Children {
		if body := FindBody(child); body != nil {
			return body
		}
	}

	return nil
}

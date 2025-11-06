package browser

import (
	"fmt"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"

	"github.com/wick/browser/pkg/dom"
	layoutpkg "github.com/wick/browser/pkg/layout"
	"github.com/wick/browser/pkg/network"
	"github.com/wick/browser/pkg/render"
)

// Browser represents the browser instance
type Browser struct {
	url        string
	domTree    *dom.Node
	layoutTree *layoutpkg.Box
	painter    *render.Painter
}

// New creates a new browser instance
func New(url string) *Browser {
	return &Browser{
		url:     url,
		painter: render.NewPainter(),
	}
}

// Run starts the browser
func (b *Browser) Run() error {
	// Fetch and parse HTML
	if err := b.loadPage(); err != nil {
		return fmt.Errorf("failed to load page: %w", err)
	}

	// Run the UI
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Go Browser Engine"))
		w.Option(app.Size(1280, 720))
		if err := b.runUI(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()

	app.Main()
	return nil
}

// loadPage fetches and parses the HTML page
func (b *Browser) loadPage() error {
	log.Printf("Fetching URL: %s", b.url)

	// Fetch HTML
	html, err := network.Fetch(b.url)
	if err != nil {
		return fmt.Errorf("network fetch failed: %w", err)
	}

	log.Printf("Downloaded %d bytes", len(html))

	// Parse HTML to DOM
	domTree, err := dom.Parse(html)
	if err != nil {
		return fmt.Errorf("HTML parsing failed: %w", err)
	}

	b.domTree = domTree
	log.Println("DOM tree created")

	// Find body element
	body := dom.FindBody(domTree)
	if body == nil {
		log.Println("No <body> found, using entire DOM")
		body = domTree
	}

	// Perform layout
	b.layoutTree = layoutpkg.LayoutBlock(body, 1280) // Window width
	log.Printf("Layout complete: %dx%.0f", int(b.layoutTree.Width), b.layoutTree.Height)

	return nil
}

// runUI runs the UI event loop
func (b *Browser) runUI(w *app.Window) error {
	var ops op.Ops

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err

		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Paint the page
			if b.layoutTree != nil {
				b.painter.Paint(gtx, b.layoutTree)
			}

			e.Frame(gtx.Ops)
		}
	}
}

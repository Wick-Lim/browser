package main

import (
	"flag"
	"log"

	"github.com/wick/browser/pkg/browser"
)

func main() {
	// CLI flags
	url := flag.String("url", "https://www.google.com", "Initial URL to navigate")
	flag.Parse()

	log.Println("🌐 Starting Custom Go Browser Engine...")
	log.Printf("   Initial URL: %s", *url)

	// Create browser with custom engine
	b := browser.New(*url)

	// Run browser (blocks until window is closed)
	if err := b.Run(); err != nil {
		log.Fatalf("Browser error: %v", err)
	}

	log.Println("Browser closed")
}

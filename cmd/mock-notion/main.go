// mock-notion serves the mock Notion API with the online-orders fixture, for
// trying domain-index by hand.
//
//	go run ./cmd/mock-notion [--port 8787]
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/MixTapeSoftware/domain/internal/mocknotion"
)

func main() {
	port := flag.Int("port", 8787, "port to listen on")
	flag.Parse()
	base, err := mocknotion.New(mocknotion.OnlineOrders()).Listen(fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Mock Notion API at %s (token \"%s\")\n", base, mocknotion.Token)
	select {}
}

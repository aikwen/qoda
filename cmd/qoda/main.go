package main

import (
	"log"

	"github.com/aikwen/qoda/desktop"
)

func main() {
	if err := desktop.Run(); err != nil {
		log.Fatal(err)
	}
}

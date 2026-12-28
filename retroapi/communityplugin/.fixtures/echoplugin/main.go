package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/egdaemon/wasinet/wasinet"
)

func main() {
	query, ok := strings.CutPrefix(os.Args[2], "--query=")
	if os.Args[1] != "search" || !ok {
		log.Fatalln("unexpected arguments", os.Args)
	}

	fmt.Printf("{\"url\": \"https://example.com/%s.xml\", \"description\": %q, \"cache_ttl\": 60}\n", os.Getenv("ECHO_NAME"), query)
	fmt.Println("not json")

	switch os.Getenv("ECHO_MODE") {
	case "fail":
		log.Fatalln("told to fail")
	case "read":
		conn, err := wasinet.Dial("tcp", os.Getenv("ECHO_ADDRESS"))
		if err != nil {
			log.Fatalln(err)
		}
		if _, err = io.Copy(io.Discard, conn); err != nil {
			log.Fatalln(err)
		}
		fmt.Printf("{\"url\": \"https://example.com/%s.read.xml\", \"description\": %q, \"cache_ttl\": 60}\n", os.Getenv("ECHO_NAME"), query)
	case "hang":
		for {
		}
	}
}

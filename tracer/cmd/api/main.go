package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	command := os.Args
	// gotrace --port 9000 --target http://example.com --record trace.json
	// ./gotrace --target http://localhost --port 1234 --method GET --record trace.json
	// wordPtr := flag.String("word", "foo", "a string")
	portFlag := flag.Int("port", 9000, "default port for the tracer server")
	targetUrlFlag := flag.String("target", "example.com", "target url")
	methodFlag := flag.String("method", "GET", "give the http method to apply on the url")
	flag.Parse()
	
	fmt.Println(*portFlag)
	fmt.Println(*targetUrlFlag)
	fmt.Println(*methodFlag)
	fmt.Println(command)
}
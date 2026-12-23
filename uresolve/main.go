package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"sync"
)

func main() {
	concurrency := 20
	flag.IntVar(&concurrency, "c", 20, "Set the concurrency level")
	flag.Parse()

	jobs := make(chan string)

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for domain := range jobs {
				if domain == "" {
					continue
				}
				if _, err := net.LookupHost(domain); err == nil {
					fmt.Println(domain)
				}
			}
		}()
	}

	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		jobs <- sc.Text()
	}
	close(jobs)

	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to read input: %s\n", err)
	}

	wg.Wait()
}

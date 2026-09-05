package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const fetchURL = "https://web.archive.org/cdx/search/cdx?url=*.%s/*&output=json&fl=original&collapse=urlkey"

const maxBodyBytes = 10 << 20 // 10MB cap for wayback responses

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

func main() {

	var domains []string

	flag.Parse()

	if flag.NArg() > 0 {
		// fetch for a single domain
		domains = []string{flag.Arg(0)}
	} else {

		// fetch for all domains from stdin
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc.Scan() {
			domains = append(domains, sc.Text())
		}

		if err := sc.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to read input: %s\n", err)
		}
	}

	for _, domain := range domains {

		urls, err := getWaybackURLs(domain)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to fetch URLs for [%s]: %s\n", domain, err)
			continue
		}

		for _, url := range urls {
			fmt.Println(url)
		}
	}

}

func getWaybackURLs(domain string) ([]string, error) {

	out := make([]string, 0)

	res, err := httpClient.Get(fmt.Sprintf(fetchURL, domain))
	if err != nil {
		return out, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return out, fmt.Errorf("unexpected status: %s", res.Status)
	}

	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBodyBytes))
	if err != nil {
		return out, err
	}

	var wrapper [][]string
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return out, err
	}

	skip := true
	for _, urls := range wrapper {
		// The first item is always just the string "original",
		// so we should skip the first item
		if skip {
			skip = false
			continue
		}
		out = append(out, urls...)
	}

	return out, nil

}

package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	aliveHosts = make(map[string]struct{})
	aliveMutex = &sync.Mutex{}

	client    *http.Client
	transport *http.Transport
	wg        sync.WaitGroup

	concurrency = 50
	maxSize     = int64(1024000)
)

func main() {
	insecure := false
	flag.BoolVar(&insecure, "k", false, "Skip TLS certificate verification")
	flag.Parse()

	var input io.Reader
	input = os.Stdin

	if flag.NArg() > 0 {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to open file: %s\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}

	sc := bufio.NewScanner(input)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	client = &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        concurrency,
			MaxIdleConnsPerHost: concurrency,
			MaxConnsPerHost:     concurrency,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: insecure,
			},
		},
		Timeout: 5 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	semaphore := make(chan bool, concurrency)

	for sc.Scan() {
		raw := sc.Text()
		wg.Add(1)
		semaphore <- true
		go func(raw string) {
			defer wg.Done()
			defer func() { <-semaphore }()
			u, err := url.ParseRequestURI(raw)
			if err != nil {
				return
			}
			resp, ws, err := fetchURL(u)
			if err != nil {
				return
			}
			if resp.StatusCode <= 300 || resp.StatusCode >= 500 {
				fmt.Printf("%-3d %-9d %-5d %s\n", resp.StatusCode, resp.ContentLength, ws, u.String())
			}
		}(raw)
	}

	wg.Wait()

	if sc.Err() != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", sc.Err())
	}
}

func fetchURL(u *url.URL) (*http.Response, int, error) {
	wordsSize := 0

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("User-Agent", "burl/0.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}

	defer resp.Body.Close()

	if resp.ContentLength <= maxSize {
		if respbody, err := io.ReadAll(io.LimitReader(resp.Body, maxSize)); err == nil {
			resp.ContentLength = int64(utf8.RuneCountInString(string(respbody)))
			wordsSize = len(strings.Split(string(respbody), " "))
		}
	}

	io.Copy(io.Discard, resp.Body)

	return resp, wordsSize, err
}

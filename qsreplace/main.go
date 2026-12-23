package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
)

func main() {
	var appendMode bool
	flag.BoolVar(&appendMode, "a", false, "Append the value instead of replacing it")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: qsreplace [-a] <replacement>")
		flag.Usage()
		os.Exit(2)
	}
	replacement := flag.Arg(0)

	seen := make(map[string]bool)

	// read URLs on stdin, then replace the values in the query string
	// with some user-provided value
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		text := sc.Text()
		u, err := url.Parse(text)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse url %s [%s]\n", text, err)
			continue
		}

		q := u.Query()

		// Go's maps aren't ordered, but we want to use all the param names
		// as part of the key to output only unique requests. To do that, put
		// them into a slice and then sort it.
		pp := make([]string, 0, len(q))
		for p := range q {
			pp = append(pp, p)
		}
		sort.Strings(pp)

		key := fmt.Sprintf("%s%s?%s", u.Hostname(), u.EscapedPath(), strings.Join(pp, "&"))

		// Only output each host + path + params combination once
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = true

		qs := url.Values{}
		for param, vv := range q {
			if len(vv) == 0 {
				qs.Set(param, replacement)
				continue
			}
			if appendMode {
				qs.Set(param, vv[0]+replacement)
			} else {
				qs.Set(param, replacement)
			}
		}

		u.RawQuery = qs.Encode()

		fmt.Printf("%s\n", u)

	}

	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to read input: %s\n", err)
	}

}

package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "auth" {
		if err := runAuth(os.Args[2:], os.Getenv("AUTH_TOKEN")); err != nil {
			fmt.Fprintln(os.Stderr, "auth:", err)
			os.Exit(1)
		}
		fmt.Println("auth: success!")
		return
	}

	fmt.Println("some-opensource-tool: ok")
}

// runAuth sends a GET to --host with the token in X-Authenticated-User and fails on a non-2xx reply.
func runAuth(args []string, token string) error {
	fs := flag.NewFlagSet("auth", flag.ContinueOnError)
	host := fs.String("host", "", "URL or host to authenticate against (https:// is assumed when no scheme is given)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *host == "" {
		return errors.New("--host is required")
	}
	if token == "" {
		return errors.New("AUTH_TOKEN is not set")
	}

	url := *host

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Authenticated-User", token)

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s returned %s", url, resp.Status)
	}
	return nil
}

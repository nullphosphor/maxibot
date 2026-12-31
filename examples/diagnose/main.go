// Command diagnose checks GET /me without using any bot credentials.
package main

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	client := &http.Client{Timeout: 15 * time.Second}
	if path := os.Getenv("MAX_CA_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		client, err = maxi.NewMAXHTTPClient(data)
		if err != nil {
			return err
		}
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://platform-api2.max.ru/me", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		var unknown x509.UnknownAuthorityError
		if errors.As(err, &unknown) {
			return errors.New("TLS issuer not trusted. Check the certificate chain and MAX_CA_FILE.")
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		return fmt.Errorf("GET /me returned HTTP %d, expected 401 without credentials", resp.StatusCode)
	}
	fmt.Println("GET /me returned HTTP 401 as expected without credentials.")
	return nil
}

package cli

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/qdm12/gluetun/internal/configuration/settings"
	"github.com/qdm12/gluetun/internal/healthcheck"
	"github.com/qdm12/gosettings/reader"
)

func (c *CLI) HealthCheck(ctx context.Context, reader *reader.Reader, _ Warner) (err error) {
	// Extract the health server port from the configuration.
	var config settings.Health
	err = config.Read(reader)
	if err != nil {
		return err
	}

	config.SetDefaults()

	err = config.Validate()
	if err != nil {
		return err
	}

	host, port, err := net.SplitHostPort(config.ServerAddress)
	if err != nil {
		return err
	}
	switch host {
	case "", "0.0.0.0":
		// Listening on all interfaces, query it over IPv4 loopback
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}

	const timeout = 10 * time.Second
	httpClient := &http.Client{Timeout: timeout}
	client := healthcheck.NewClient(httpClient)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	url := "http://" + net.JoinHostPort(host, port)
	return client.Check(ctx, url)
}

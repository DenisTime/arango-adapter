// Copyright (c) 2025 denisbytes
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package arangoadapter // import "github.com/DenisBytes/arango-adapter"

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/arangodb/go-driver/v2/arangodb"
	"github.com/arangodb/go-driver/v2/connection"
	"golang.org/x/net/http2"
)

// Config holds the connection and storage configuration for the adapter.
type Config struct {
	Endpoints      []string
	Username       string
	Password       string
	DatabaseName   string
	CollectionName string
	TLSEnabled     bool
	CACertPath     string
	TLSConfig      *tls.Config
}

// Option is a functional option for configuring the adapter.
type Option func(*Config)

// WithEndpoints sets the ArangoDB server endpoints.
func WithEndpoints(endpoints ...string) Option {
	return func(c *Config) {
		c.Endpoints = endpoints
	}
}

// WithAuthentication sets the database credentials.
func WithAuthentication(username, password string) Option {
	return func(c *Config) {
		c.Username = username
		c.Password = password
	}
}

// WithDatabase sets the database name.
func WithDatabase(name string) Option {
	return func(c *Config) {
		c.DatabaseName = name
	}
}

// WithCollection sets the collection name.
func WithCollection(name string) Option {
	return func(c *Config) {
		c.CollectionName = name
	}
}

// WithTLS enables TLS with an optional CA certificate path.
func WithTLS(caCertPath string) Option {
	return func(c *Config) {
		c.TLSEnabled = true
		c.CACertPath = caCertPath
	}
}

// WithTLSConfig enables TLS with a custom tls.Config.
func WithTLSConfig(tlsConfig *tls.Config) Option {
	return func(c *Config) {
		c.TLSEnabled = true
		c.TLSConfig = tlsConfig
	}
}

// NewConfig creates a Config with sensible defaults, then applies the given options.
func NewConfig(opts ...Option) *Config {
	cfg := &Config{
		Endpoints:      []string{"http://localhost:8529"},
		Username:       "root",
		Password:       "",
		DatabaseName:   defaultDatabaseName,
		CollectionName: defaultCollectionName,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	return cfg
}

func (c *Config) createConnection() (arangodb.Client, error) {
	endpoint := connection.NewRoundRobinEndpoints(c.Endpoints)
	auth := connection.NewBasicAuth(c.Username, c.Password)

	var conn connection.Connection

	if c.TLSEnabled {
		var tlsConfig *tls.Config
		if c.TLSConfig != nil {
			tlsConfig = c.TLSConfig
		} else if c.CACertPath != "" {
			caCert, err := os.ReadFile(c.CACertPath)
			if err != nil {
				return nil, err
			}
			caCertPool := x509.NewCertPool()
			if !caCertPool.AppendCertsFromPEM(caCert) {
				return nil, fmt.Errorf("failed to parse CA certificate from %s", c.CACertPath)
			}
			tlsConfig = &tls.Config{
				MinVersion: tls.VersionTLS12,
				RootCAs:    caCertPool,
			}
		} else {
			tlsConfig = &tls.Config{
				MinVersion: tls.VersionTLS12,
			}
		}

		transport := &http2.Transport{
			TLSClientConfig: tlsConfig,
		}

		conn = connection.NewHttp2Connection(connection.Http2Configuration{
			Transport:      transport,
			Endpoint:       endpoint,
			Authentication: auth,
			ContentType:    "application/json",
		})
	} else {
		config := connection.DefaultHTTP2ConfigurationWrapper(endpoint, false)
		config.Authentication = auth
		conn = connection.NewHttp2Connection(config)
	}

	return arangodb.NewClient(conn), nil
}

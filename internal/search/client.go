package search

import (
	"context"

	"github.com/meilisearch/meilisearch-go"
)

const DictionaryIndexUID = "dictionary"

// Client wraps the Meilisearch ServiceManager for dictionary operations.
type Client struct {
	service meilisearch.ServiceManager
}

// NewClient creates a Meilisearch client connected to host with apiKey.
func NewClient(host, apiKey string) *Client {
	var opts []meilisearch.Option
	if apiKey != "" {
		opts = append(opts, meilisearch.WithAPIKey(apiKey))
	}
	return &Client{
		service: meilisearch.New(host, opts...),
	}
}

// DictionaryIndex returns the IndexManager for the dictionary index.
func (c *Client) DictionaryIndex() meilisearch.IndexManager {
	return c.service.Index(DictionaryIndexUID)
}

// Health verifies connectivity to the Meilisearch server.
func (c *Client) Health(ctx context.Context) error {
	_, err := c.service.Health(ctx)
	return err
}

// Close releases underlying client resources.
func (c *Client) Close() {
	c.service.Close()
}

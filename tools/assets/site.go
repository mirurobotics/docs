package main

import (
	"context"
	"fmt"
	"net/http"
)

type site struct {
	client *http.Client
	base   string
}

func (s site) has(ctx context.Context, key string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, s.base+key, nil)
	if err != nil {
		return false, fmt.Errorf("head %s: %w", key, err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("head %s: %w", key, err)
	}
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("head %s: unexpected status %s", key, resp.Status)
	}
}

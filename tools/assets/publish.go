package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
)

type bucket interface {
	etag(ctx context.Context, key string) (string, bool, error)
	putNew(ctx context.Context, key string, body []byte, mimeType string) error
}

func publish(ctx context.Context, pub publisher, base, head string) ([]result, error) {
	keys, err := pub.repo.addedKeys(base, head)
	if err != nil {
		return nil, err
	}
	var results []result
	for _, key := range keys {
		outcome, err := pub.publishKey(ctx, key)
		if err != nil {
			return nil, err
		}
		results = append(results, result{key: key, status: outcome})
	}
	return results, nil
}

type publisher struct {
	repo   repo
	bucket bucket
	images string
	staged map[string]bool
}

func (p publisher) publishKey(ctx context.Context, key string) (status, error) {
	etag, found, err := p.bucket.etag(ctx, key)
	if err != nil {
		return upToDate, err
	}
	if found {
		return p.compare(key, etag)
	}
	if !p.staged[key] {
		return notStaged, nil
	}
	mimeType, ok := contentType(key)
	if !ok {
		return unsupportedType, nil
	}
	content, err := p.repo.read(p.images, key)
	if err != nil {
		return upToDate, err
	}
	if err := p.bucket.putNew(ctx, key, content, mimeType); err != nil {
		return upToDate, err
	}
	return uploaded, nil
}

func (p publisher) compare(key, etag string) (status, error) {
	if !p.staged[key] {
		return upToDate, nil
	}
	content, err := p.repo.read(p.images, key)
	if err != nil {
		return upToDate, err
	}
	sum := md5.Sum(content)
	if hex.EncodeToString(sum[:]) == etag {
		return upToDate, nil
	}
	return alreadyPublished, nil
}

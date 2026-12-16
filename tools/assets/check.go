package main

import "context"

type assetSite interface {
	has(ctx context.Context, key string) (bool, error)
}

func check(
	ctx context.Context, r repo, s assetSite, base, images string,
) ([]result, error) {
	staged, err := r.images(images)
	if err != nil {
		return nil, err
	}
	keys, err := r.changedKeys(base, "HEAD")
	if err != nil {
		return nil, err
	}
	results := typeResults(staged)
	isStaged := setOf(staged)
	for _, key := range keys {
		published, err := s.has(ctx, key)
		if err != nil {
			return nil, err
		}
		if st := checkKey(published, isStaged[key]); st != upToDate {
			results = append(results, result{key: key, status: st})
		}
	}
	return results, nil
}

func typeResults(staged []string) []result {
	var results []result
	for _, key := range staged {
		if _, ok := contentType(key); !ok {
			results = append(results, result{key: key, status: unsupportedType})
		}
	}
	return results
}

func checkKey(published, staged bool) status {
	switch {
	case published && staged:
		return alreadyPublished
	case !published && !staged:
		return notStaged
	default:
		return upToDate
	}
}

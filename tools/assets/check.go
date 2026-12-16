package main

import "context"

type assetSite interface {
	has(ctx context.Context, key string) (bool, error)
}

func check(
	ctx context.Context, repository repo, lookup assetSite, base, images string,
) ([]result, error) {
	staged, err := repository.images(images)
	if err != nil {
		return nil, err
	}
	keys, err := repository.addedKeys(base, "HEAD")
	if err != nil {
		return nil, err
	}
	results := typeResults(staged)
	isStaged := setOf(staged)
	for _, key := range keys {
		published, err := lookup.has(ctx, key)
		if err != nil {
			return nil, err
		}
		if outcome := checkKey(published, isStaged[key]); outcome != upToDate {
			results = append(results, result{key: key, status: outcome})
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

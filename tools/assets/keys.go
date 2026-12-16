package main

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	assetsURL     = "https://assets.mirurobotics.com/"
	previewPrefix = "/assets/"
)

func assetURLPattern() *regexp.Regexp {
	return regexp.MustCompile(`https://assets\.mirurobotics\.com/(docs/[^\s"'()<>\]]+)`)
}

func assetKeys(text string) []string {
	var keys []string
	for _, match := range assetURLPattern().FindAllStringSubmatch(text, -1) {
		keys = append(keys, match[1])
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

func contentType(key string) (string, bool) {
	types := map[string]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".webp": "image/webp",
	}
	ct, ok := types[strings.ToLower(path.Ext(key))]
	return ct, ok
}

func rewriteStaged(text string, staged map[string]bool) string {
	return assetURLPattern().ReplaceAllStringFunc(text, func(url string) string {
		key := strings.TrimPrefix(url, assetsURL)
		if !staged[key] {
			return url
		}
		return previewPrefix + key
	})
}

func setOf(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

package main

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	assetsURL     = "https://assets.mirurobotics.com/"
	previewPrefix = "/assets/"
)

type (
	assetPath = string
	assetSet  = map[assetPath]bool
	fileExt   = string
)

func assetKeys(text string) []string {
	var keys []string
	for _, match := range assetURLPattern().FindAllStringSubmatch(text, -1) {
		if !strings.Contains(match[1], "$") {
			keys = append(keys, match[1])
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

func contentType(key string) (string, bool) {
	mimeType, ok := mimeTypes()[strings.ToLower(path.Ext(key))]
	return mimeType, ok
}

func supportedExtensions() string {
	return strings.Join(slices.Sorted(maps.Keys(mimeTypes())), ", ")
}

func mimeTypes() map[fileExt]string {
	return map[fileExt]string{
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".webp": "image/webp",
		".svg":  "image/svg+xml",
		".mp4":  "video/mp4",
	}
}

func rewriteStaged(text string, staged assetSet) string {
	return assetURLPattern().ReplaceAllStringFunc(text, func(url string) string {
		key := strings.TrimPrefix(url, assetsURL)
		if !staged[key] {
			return url
		}
		return previewPrefix + key
	})
}

func assetURLPattern() *regexp.Regexp {
	return regexp.MustCompile(
		"https://assets\\.mirurobotics\\.com/(docs/[^\\s\"'()<>\\]{}`]+)",
	)
}

func setOf(items []string) assetSet {
	set := make(assetSet, len(items))
	for _, item := range items {
		set[item] = true
	}
	return set
}

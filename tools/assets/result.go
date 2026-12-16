package main

type status int

const (
	upToDate status = iota
	uploaded
	unsupportedType
	alreadyPublished
	notStaged
)

type result struct {
	key    string
	status status
}

func (r result) failed() bool {
	switch r.status {
	case unsupportedType, alreadyPublished, notStaged:
		return true
	default:
		return false
	}
}

func (r result) message() string {
	switch r.status {
	case uploaded:
		return "Published " + assetsURL + r.key
	case unsupportedType:
		return r.key + ": only .png, .jpg, .jpeg, .gif, .webp, .svg and .mp4 files" +
			" can be published"
	case alreadyPublished:
		return assetsURL + r.key + " is already published and is never overwritten:" +
			" put the new image on the images branch under a new name"
	default:
		return assetsURL + r.key + " is neither published nor on the images branch"
	}
}

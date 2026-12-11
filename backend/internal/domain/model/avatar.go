package model

const MaxAvatarSize = 40_000_000

type Avatar struct {
	Key, Name, ContentType string
	Size                   int64
}

package eventbus

import (
	"errors"
)

var (
	ErrTopicNotFound = errors.New("topic not found")
)

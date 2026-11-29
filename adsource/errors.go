package adsource

import "errors"

// ErrRobotRejected is returned for bot traffic when [WithRejectRobots] is on
var ErrRobotRejected = errors.New("bot traffic rejected")

// SourceError contains only errors from some source drivers
type SourceError struct {
	Source  any
	Message string
}

func (e *SourceError) Error() string {
	return e.Message
}

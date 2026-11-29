package adsource

import (
	"time"

	"github.com/geniusrabbit/adcorelib/adtype"
)

// Option sets some property of the server
type Option func(wrp *MultisourceWrapper)

// WithServersCount returns the number of ad servers
func WithServersCount(serversCount int) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.serversCount = serversCount
	}
}

// WithSourceAccessor for the server
func WithSourceAccessor(sources adtype.SourceAccessor) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.sources = sources
	}
}

// WithTimeout of one request
func WithTimeout(timeout time.Duration) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.requestTimeout = timeout
	}
}

// WithMaxParallelRequests returns count of requests to external sources by one request
func WithMaxParallelRequests(maxParallelRequest int) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.maxParallelRequest = maxParallelRequest
	}
}

// WithResponsePreprocessor returns a response preprocessor
func WithResponsePreprocessor(preprocessor ResponsePreprocessor) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.responsePreprocessor = preprocessor
	}
}

// WithRejectRobots makes the wrapper answer requests flagged as bots
// (BidRequester.IsRobot) with an empty response, without asking any source.
func WithRejectRobots(reject bool) Option {
	return func(wrp *MultisourceWrapper) {
		wrp.rejectRobots = reject
	}
}

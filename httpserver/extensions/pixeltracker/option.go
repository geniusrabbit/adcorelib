package pixeltracker

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/geniusrabbit/adcorelib/eventtraking/eventgenerator"
	"github.com/geniusrabbit/adcorelib/eventtraking/eventstream"
	"github.com/geniusrabbit/adcorelib/httpserver/wrappers/httphandler"
)

// Option type
type Option[EventT EventType] func(ext *Extension[EventT])

// WithEventStream setter
func WithEventStream[EventT EventType](eventStream eventstream.Stream) Option[EventT] {
	return func(ext *Extension[EventT]) {
		ext.eventStream = eventStream
	}
}

// WithHTTPHandlerWrapper setter
func WithHTTPHandlerWrapper[EventT EventType](handlerWrapper *httphandler.HTTPHandlerWrapper) Option[EventT] {
	return func(ext *Extension[EventT]) {
		ext.handlerWrapper = handlerWrapper
	}
}

// WithDirectHosts limits the direct pixel (/go/m) redirect to these hosts
// (host or host:port, case-insensitive). Empty values are ignored. Without
// this option any absolute http(s) URL is allowed.
func WithDirectHosts[EventT EventType](hosts ...string) Option[EventT] {
	return func(ext *Extension[EventT]) {
		for _, h := range hosts {
			h = strings.ToLower(strings.TrimSpace(h))
			if h == "" {
				continue
			}
			if ext.directHosts == nil {
				ext.directHosts = make(map[string]struct{}, len(hosts))
			}
			ext.directHosts[h] = struct{}{}
		}
	}
}

// WithDirectMetrics registers the direct pixel (/go/m) metrics in reg:
// direct_pixel_requests_total{method,result,ua}, direct_pixel_repeats_total
// and direct_pixel_since_event_seconds. Without it nothing is recorded.
func WithDirectMetrics[EventT EventType](reg prometheus.Registerer) Option[EventT] {
	return func(ext *Extension[EventT]) {
		if reg != nil {
			ext.direct = newDirectMetrics(reg)
		}
	}
}

// WithEventAllocator setter
func WithEventAllocator[EventT EventType](eventAllocator eventgenerator.Allocator[EventT]) Option[EventT] {
	return func(ext *Extension[EventT]) {
		ext.eventAllocator = eventAllocator
	}
}

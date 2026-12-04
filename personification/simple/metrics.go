package simple

import (
	"github.com/prometheus/client_golang/prometheus"
)

// resolveStep is how the catalog family of the browser or OS was found.
type resolveStep uint8

const (
	stepMiss           resolveStep = iota // no catalog family
	stepName                              // the parser or UA rule name, or the rule fallback name
	stepFallbackParser                    // the fallback UA parser
	stepPattern                           // a catalog match_ua_exp pattern
	stepHints                             // Client Hints brands
	stepCount
)

var stepNames = [stepCount]string{
	stepMiss:           "miss",
	stepName:           "name",
	stepFallbackParser: "fallback_parser",
	stepPattern:        "pattern",
	stepHints:          "hints",
}

// stepOf is step when the family was found (id != 0), else stepMiss.
func stepOf(id uint, step resolveStep) resolveStep {
	if id == 0 {
		return stepMiss
	}
	return step
}

// detectMetrics holds the resolved counters per axis and step, created once
// so a detection does not look labels up.
type detectMetrics struct {
	os, browser [stepCount]prometheus.Counter
}

// SetMetrics registers person_detect_resolve_total{axis, step} on reg and
// counts every detection by how the browser and the OS family were found:
// name, fallback_parser, pattern, hints, or miss. The miss share is the
// traffic whose family is not in the catalog. A nil reg turns the metrics off.
func (s *SimpleClient) SetMetrics(reg prometheus.Registerer) error {
	if reg == nil {
		s.metrics.Store(nil)
		return nil
	}
	vec := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "person_detect_resolve_total",
		Help: "Person detections by axis (browser, os) and the step that found the catalog family.",
	}, []string{"axis", "step"})
	if err := reg.Register(vec); err != nil {
		if are, ok := err.(prometheus.AlreadyRegisteredError); ok {
			vec = are.ExistingCollector.(*prometheus.CounterVec)
		} else {
			return err
		}
	}
	m := &detectMetrics{}
	for step := range stepCount {
		m.os[step] = vec.WithLabelValues("os", stepNames[step])
		m.browser[step] = vec.WithLabelValues("browser", stepNames[step])
	}
	s.metrics.Store(m)
	return nil
}

func (s *SimpleClient) observe(os, browser resolveStep) {
	if m := s.metrics.Load(); m != nil {
		m.os[os].Inc()
		m.browser[browser].Inc()
	}
}

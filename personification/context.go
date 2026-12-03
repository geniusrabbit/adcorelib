package personification

import (
	"context"

	"github.com/demdxx/gocast/v2"
	"github.com/geniusrabbit/udetect"

	"github.com/geniusrabbit/adcorelib/personification/dummy"
)

var (
	dummyClient         dummy.DummyClient
	ContextKeySignature = struct{ s string }{s: "personification.signature"}
)

func WithSignature(ctx context.Context, signature *Signature) context.Context {
	return context.WithValue(ctx, ContextKeySignature, signature)
}

func SignatureFromContext(ctx context.Context) *Signature {
	if sign, ok := ctx.Value(ContextKeySignature).(*Signature); ok {
		return sign
	}
	return nil
}

func DetectorFromContext(ctx context.Context) Client {
	if sign := SignatureFromContext(ctx); sign != nil {
		return sign.Detector
	}
	return &dummyClient
}

// IdentifyFromContext detects the visitor described by request with the
// [Signature] in ctx (see [Signature.Identify] for country). Without a
// signature it falls back to the detector from [DetectorFromContext], so
// tools and tests that only set a detector still get a device.
//
// It is the one entry point for protocols that carry the visitor in the
// request body or query (OpenRTB, push, rtbdirect). It never reads HTTP
// headers. The returned Person is never nil: a failed detection gives
// [EmptyPerson] together with the error.
func IdentifyFromContext(ctx context.Context, request *udetect.Request, country string) (Person, error) {
	if request == nil {
		return EmptyPerson, nil
	}
	if sign := SignatureFromContext(ctx); sign != nil {
		person, err := sign.Identify(ctx, request, country)
		if err != nil || person == nil {
			return EmptyPerson, err
		}
		return person, nil
	}
	response, err := DetectorFromContext(ctx).Detect(ctx, request)
	if err != nil || response == nil {
		return EmptyPerson, err
	}
	return &PersonType{
		Request: request,
		UserInfoValue: UserInfo{
			User:   gocast.IfThen(response.User != nil, response.User, &udetect.User{}),
			Device: gocast.IfThen(response.Device != nil, response.Device, &udetect.DeviceDefault),
			Geo:    gocast.IfThen(response.Geo != nil, response.Geo, &udetect.GeoDefault),
		},
	}, nil
}

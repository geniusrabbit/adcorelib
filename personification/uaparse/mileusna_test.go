package uaparse

import (
	"testing"

	"github.com/geniusrabbit/udetect"
	"github.com/stretchr/testify/require"
)

func TestMileusna(t *testing.T) {
	var p Parser = Mileusna{}
	r := p.Parse("Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36")
	require.Equal(t, "Chrome", r.BrowserName)
	require.Equal(t, "131.0.0.0", r.BrowserVersion)
	require.Equal(t, "Android", r.OSName)
	require.Equal(t, udetect.DeviceTypePhone, r.DeviceType)
	require.Empty(t, r.Model, "Chrome's reduced-UA placeholder model K is dropped")
	require.False(t, r.Bot)

	r = p.Parse("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	require.Equal(t, udetect.DeviceTypePC, r.DeviceType)
	require.Equal(t, "Windows", r.OSName)

	require.True(t, p.Parse("curl/8.4.0").Bot)
	require.True(t, p.Parse("Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0.0.0 Safari/537.36").Bot)

	empty := p.Parse("")
	require.True(t, empty.IsEmpty())
}

func TestParserFunc(t *testing.T) {
	var p Parser = ParserFunc(func(ua string) Result { return Result{BrowserName: ua} })
	require.Equal(t, "x", p.Parse("x").BrowserName)
}

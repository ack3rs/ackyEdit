package clipboard

import (
	"runtime"
	"testing"
)

type fakeTerm struct{ got []byte }

func (f *fakeTerm) SetClipboard(b []byte) { f.got = b }

func TestRemoteUsesOSC52AndInternalFallback(t *testing.T) {
	c := &Clipboard{Remote: true}
	ft := &fakeTerm{}
	if err := c.Copy(ft, "héllo 👋"); err != nil {
		t.Fatal(err)
	}
	if string(ft.got) != "héllo 👋" {
		t.Fatalf("OSC52 got %q", ft.got)
	}
	if c.Paste() != "héllo 👋" {
		t.Fatal("remote paste should use internal copy")
	}
}

// Round-trips through the real macOS clipboard, including non-ASCII.
func TestLocalRoundTripMac(t *testing.T) {
	if runtime.GOOS != "darwin" || testing.Short() {
		t.Skip("macOS only")
	}
	c := &Clipboard{}
	const text = "ackyEdit ✓ café 👋\nline two"
	if err := c.Copy(nil, text); err != nil {
		t.Fatal(err)
	}
	c.internal = ""
	if got := c.Paste(); got != text {
		t.Fatalf("got %q", got)
	}
}

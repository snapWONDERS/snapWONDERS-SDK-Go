package snapwonders

import (
	"strings"
	"testing"
)

// The SDK names itself in User-Agent so the service can tell its calls apart (#832).
func TestBuildUserAgent(t *testing.T) {
	if ua := BuildUserAgent(""); !strings.HasPrefix(ua, "snapwonders-go/"+Version+" go/") {
		t.Fatalf("default User-Agent %q", ua)
	}
	if ua := BuildUserAgent("my-app/2.0"); !strings.HasPrefix(ua, "my-app/2.0 snapwonders-go/") {
		t.Fatalf("prefixed User-Agent %q", ua)
	}
}

func TestNewClientSetsUserAgent(t *testing.T) {
	c := NewClient("sw_x", WithUserAgent("probe/1"))
	if !strings.HasPrefix(c.transport.userAgent, "probe/1 snapwonders-go/") {
		t.Fatalf("client User-Agent %q", c.transport.userAgent)
	}
}

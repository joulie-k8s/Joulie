package fsname

import "testing"

func TestRoundTrip(t *testing.T) {
	for _, s := range []string{"intel-rapl:0:0", "0000:c1:00.0", "a%3Ab", "100%", "plain_name", "bus/pci/0000:c1:00.0/x", ""} {
		if got := Decode(Encode(s)); got != s {
			t.Errorf("Decode(Encode(%q)) = %q", s, got)
		}
	}
	if got := Encode("intel-rapl:0:0"); got != "intel-rapl%3A0%3A0" {
		t.Errorf("Encode = %q", got)
	}
}

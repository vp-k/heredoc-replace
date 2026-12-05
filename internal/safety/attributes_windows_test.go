package safety

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestDACLFingerprint(t *testing.T) {
	fingerprint := func(sddl string) string {
		t.Helper()
		sd, err := windows.SecurityDescriptorFromString(sddl)
		if err != nil {
			t.Fatal(err)
		}
		dacl, protected, err := daclFingerprint(sd)
		if err != nil {
			t.Fatal(err)
		}
		if protected {
			return "protected:" + dacl
		}
		return dacl
	}
	const inherited = "D:(A;ID;FA;;;SY)(A;ID;FR;;;BA)"
	want := fingerprint(inherited)
	if got := fingerprint("D:AI(A;ID;FA;;;SY)(A;ID;FR;;;BA)"); got != want {
		t.Fatalf("automatic inheritance marker changed fingerprint: %q, want %q", got, want)
	}
	for _, different := range []string{
		"D:P(A;ID;FA;;;SY)(A;ID;FR;;;BA)",
		"D:(A;;FA;;;SY)(A;ID;FR;;;BA)",
		"D:(A;ID;FA;;;SY)(A;ID;FW;;;BA)",
	} {
		if got := fingerprint(different); got == want {
			t.Errorf("changed DACL %s has the original fingerprint", different)
		}
	}
}

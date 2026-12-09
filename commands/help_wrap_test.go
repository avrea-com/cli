package commands

import (
	"slices"
	"testing"
)

// A long word breaks after a hyphen between letters, but an option name
// moves to the next line whole unless no line can hold it.
func TestHelpWordsKeepOptionNamesWhole(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{"unless --max-owned-vms or --no-vm-create changes it", 22, []string{"unless --max-owned-vms", "or --no-vm-create", "changes it"}},
		{"grant options (--vm, --all-vms and --billing-usage) replace", 24, []string{"grant options (--vm,", "--all-vms and", "--billing-usage) replace"}},
		{"pass --idempotency-key=KEY-VALUE again", 20, []string{"pass --idempotency-", "key=KEY-VALUE again"}},
		{"a firewall-rule grant is read-only", 12, []string{"a firewall-", "rule grant", "is read-only"}},
	} {
		if got := helpWords(tc.text, tc.width); !slices.Equal(got, tc.want) {
			t.Errorf("%q at %d: %q, want %q", tc.text, tc.width, got, tc.want)
		}
	}
}

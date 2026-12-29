package onenight

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The table lists the cards of a match in wake-up order, from a list of its own.
func TestTableListsRolesInWakeOrder(t *testing.T) {
	src, err := os.ReadFile("../../../cmd/server/web/onenight.js")
	if err != nil {
		t.Fatal(err)
	}
	_, list, ok := strings.Cut(string(src), "const WAKE_ORDER = [")
	if !ok {
		t.Fatal("no WAKE_ORDER in onenight.js")
	}
	list, _, _ = strings.Cut(list, "]")
	var js []string
	for _, m := range regexp.MustCompile(`"(\w+)"`).FindAllStringSubmatch(list, -1) {
		js = append(js, m[1])
	}

	all := map[string]int{}
	for _, r := range AllRoles {
		all[r.ID] = 1
	}
	for _, vamps := range []bool{false, true} {
		var want []string
		for _, st := range buildPlan(all, vamps) {
			// A master wakes with the vampires, not by a call of their own.
			for _, r := range []string{st.Role, RoleMaster} {
				if (r == st.Role || st.Role == RoleVampire) && !slices.Contains(want, r) {
					want = append(want, r)
				}
			}
		}
		got := slices.Clone(js)
		if vamps {
			got = slices.DeleteFunc(got, func(r string) bool { return r == RoleDoppelganger })
			got = slices.Insert(got, 1, RoleDoppelganger)
		} else {
			got = slices.DeleteFunc(got, func(r string) bool { return !slices.Contains(want, r) })
		}
		if !slices.Equal(got, want) {
			t.Errorf("vampires %v:\n js:     %v\n server: %v", vamps, got, want)
		}
	}
}

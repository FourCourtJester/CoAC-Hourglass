package classkit

import "testing"

// A cut with its sign the wrong way round would make a cooldown longer or give the target armor, without anything else
// going wrong, so the kit stops there and then.
func TestCutsOnlyCut(t *testing.T) {
	for name, cut := range map[string]func(){
		"a cooldown": func() { Sooner(nil, nil, -1) },
		"armor":      func() { (&Kit{}).ArmorCut(1, 20) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("a cut that adds to %s goes through", name)
				}
			}()
			cut()
		}()
	}
}

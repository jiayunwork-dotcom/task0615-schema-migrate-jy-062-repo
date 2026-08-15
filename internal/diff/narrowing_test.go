package diff

import "testing"

func TestIsTypeNarrowing_SameIntFamilyNotNarrowing(t *testing.T) {
	if isTypeNarrowing("int", "integer") {
		t.Fatal("int → integer should not be type narrowing")
	}
}

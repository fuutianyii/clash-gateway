package sys

import "testing"

func TestGetSetIPEnableRouter(t *testing.T) {
	orig, err := GetIPEnableRouter()
	if err != nil {
		t.Skipf("cannot read registry (may not be admin): %v", err)
	}
	t.Logf("original IPEnableRouter = %v", orig)

	if err := SetIPEnableRouter(!orig); err != nil {
		t.Fatalf("SetIPEnableRouter(%v) failed: %v", !orig, err)
	}
	val, err := GetIPEnableRouter()
	if err != nil {
		t.Fatalf("GetIPEnableRouter failed: %v", err)
	}
	if val != !orig {
		t.Fatalf("expected %v, got %v", !orig, val)
	}

	if err := SetIPEnableRouter(orig); err != nil {
		t.Fatalf("failed to restore original value: %v", err)
	}
}

func TestSetIPEnableRouter_Enable(t *testing.T) {
	if err := SetIPEnableRouter(true); err != nil {
		t.Skipf("skipping (requires admin): %v", err)
	}
	val, err := GetIPEnableRouter()
	if err != nil {
		t.Fatal(err)
	}
	if !val {
		t.Fatal("IPEnableRouter should be true")
	}
}

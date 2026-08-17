package cache

import (
	"testing"
	"time"
)

func TestBug2StatsSweepsSingleExpiredEntry(t *testing.T) {
	clk := newClock()
	c := newCache(1, LRU, clk)
	c.Put("only", "v", time.Second)
	clk.advance(2 * time.Second)
	if st := c.Stats(); st.Size != 0 {
		t.Fatalf("stats size = %d, want 0 after sweeping one expired entry", st.Size)
	}
}

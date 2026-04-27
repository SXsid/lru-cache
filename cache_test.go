package main

import "testing"

func TestBasicPutGet(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("name", "sudhanshu")
	cache.put("age", 100)

	if v, ok := cache.get("name"); !ok || v != "sudhanshu" {
		t.Errorf("expected sudhanshu, got %v (ok=%v)", v, ok)
	}

	if v, ok := cache.get("age"); !ok || v != 100 {
		t.Errorf("expected 100, got %v (ok=%v)", v, ok)
	}
}

func TestEvictionPolicy(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)
	cache.get("a")    // a becomes MRU
	cache.put("c", 3) // should evict b

	if _, ok := cache.get("b"); ok {
		t.Errorf("expected b to be evicted")
	}

	if v, ok := cache.get("a"); !ok || v != 1 {
		t.Errorf("expected a=1, got %v (ok=%v)", v, ok)
	}
}

func TestUpdateExistingKey(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("a", 10) // update + move to head

	if v, ok := cache.get("a"); !ok || v != 10 {
		t.Errorf("expected 10, got %v (ok=%v)", v, ok)
	}
}

func TestCapacityOne(t *testing.T) {
	cache := NewLruCache(1)

	cache.put("a", 1)
	cache.put("b", 2) // evict a

	if _, ok := cache.get("a"); ok {
		t.Errorf("expected a to be evicted")
	}

	if v, ok := cache.get("b"); !ok || v != 2 {
		t.Errorf("expected b=2, got %v (ok=%v)", v, ok)
	}
}

func TestAccessUpdatesRecency(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)
	cache.get("a")    // a becomes MRU
	cache.put("c", 3) // evict b

	if _, ok := cache.get("b"); ok {
		t.Errorf("expected b to be evicted")
	}
}

func TestMissingKey(t *testing.T) {
	cache := NewLruCache(2)

	if _, ok := cache.get("ghost"); ok {
		t.Errorf("expected ghost to be missing")
	}
}

func TestRepeatedAccess(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)

	for i := 0; i < 10; i++ {
		cache.get("a")
	}

	cache.put("c", 3) // evict b

	if _, ok := cache.get("b"); ok {
		t.Errorf("expected b to be evicted after repeated access")
	}
}

func TestMultipleEvictions(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)
	cache.put("c", 3) // evict a
	cache.put("d", 4) // evict b

	if _, ok := cache.get("a"); ok {
		t.Errorf("expected a to be evicted")
	}
	if _, ok := cache.get("b"); ok {
		t.Errorf("expected b to be evicted")
	}
}

func TestUpdateMovesToHead(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)

	cache.put("a", 10) // should become MRU
	cache.put("c", 3)  // evict b

	if _, ok := cache.get("b"); ok {
		t.Errorf("expected b to be evicted after update of a")
	}
}

func TestGetHeadRepeatedly(t *testing.T) {
	cache := NewLruCache(2)

	cache.put("a", 1)
	cache.put("b", 2)

	// b is head
	cache.get("b")
	cache.get("b")
	cache.get("b")

	cache.put("c", 3) // should evict a

	if _, ok := cache.get("a"); ok {
		t.Errorf("expected a to be evicted (head stability test)")
	}
}

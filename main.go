package main

type LruCache interface {
	// get form chace if donse't exist return -1
	get(key string) (any, bool)
	// put if chace pull deleete it the tail value
	// if same value is geting put update the value in ther refe
	put(key string, val any)
}

func main() {
	cache := NewLruCache(2)
	cache.put("name", "sudhanshu")
	cache.put("age", 100)
	cache.get("age")
	cache.put("sex", 'M')
}

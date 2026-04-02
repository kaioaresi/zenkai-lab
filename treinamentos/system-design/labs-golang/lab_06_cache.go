package main

import (
	"container/list"
	"fmt"
	"math/rand"
	"time"
)

type user struct {
	ID    int
	Nome  string
	Email string
	Score int
}

type slowDatabase struct {
	data       map[string]user
	readCount  int
	writeCount int
}

func newSlowDatabase() *slowDatabase {
	db := &slowDatabase{data: map[string]user{}}
	for i := 1; i <= 100; i++ {
		db.data[fmt.Sprintf("user:%d", i)] = user{
			ID:    i,
			Nome:  fmt.Sprintf("Usuario_%d", i),
			Email: fmt.Sprintf("user%d@example.com", i),
			Score: rand.Intn(1000),
		}
	}
	return db
}

func (db *slowDatabase) get(key string) (user, bool) {
	time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
	db.readCount++
	value, ok := db.data[key]
	return value, ok
}

func (db *slowDatabase) set(key string, value user) {
	time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
	db.writeCount++
	db.data[key] = value
}

type cacheItem struct {
	key        string
	value      user
	expireTime time.Time
}

type lruCache struct {
	capacity   int
	defaultTTL time.Duration
	items      map[string]*list.Element
	order      *list.List
	hits       int
	misses     int
}

func newLRUCache(capacity int, defaultTTL time.Duration) *lruCache {
	return &lruCache{
		capacity:   capacity,
		defaultTTL: defaultTTL,
		items:      map[string]*list.Element{},
		order:      list.New(),
	}
}

func (c *lruCache) get(key string) (user, bool) {
	if elem, ok := c.items[key]; ok {
		item := elem.Value.(*cacheItem)
		if time.Now().Before(item.expireTime) {
			c.hits++
			c.order.MoveToBack(elem)
			return item.value, true
		}
		c.order.Remove(elem)
		delete(c.items, key)
	}
	c.misses++
	return user{}, false
}

func (c *lruCache) set(key string, value user, ttl time.Duration) {
	if ttl == 0 {
		ttl = c.defaultTTL
	}
	if elem, ok := c.items[key]; ok {
		item := elem.Value.(*cacheItem)
		item.value = value
		item.expireTime = time.Now().Add(ttl)
		c.order.MoveToBack(elem)
		return
	}
	if c.order.Len() >= c.capacity {
		evicted := c.order.Front()
		if evicted != nil {
			item := evicted.Value.(*cacheItem)
			fmt.Printf("  [EVICT] Removido do cache: %s\n", item.key)
			delete(c.items, item.key)
			c.order.Remove(evicted)
		}
	}
	item := &cacheItem{key: key, value: value, expireTime: time.Now().Add(ttl)}
	c.items[key] = c.order.PushBack(item)
}

func (c *lruCache) stats() map[string]any {
	total := c.hits + c.misses
	hitRatio := 0.0
	if total > 0 {
		hitRatio = float64(c.hits) / float64(total) * 100
	}
	return map[string]any{
		"size":      c.order.Len(),
		"capacity":  c.capacity,
		"hits":      c.hits,
		"misses":    c.misses,
		"hit_ratio": fmt.Sprintf("%.1f%%", hitRatio),
	}
}

type cacheAsideService struct {
	db    *slowDatabase
	cache *lruCache
}

func (s *cacheAsideService) getUser(userID int) (user, bool) {
	key := fmt.Sprintf("user:%d", userID)
	if cached, ok := s.cache.get(key); ok {
		return cached, true
	}
	data, ok := s.db.get(key)
	if ok {
		s.cache.set(key, data, 0)
	}
	return data, ok
}

type writeThroughService struct {
	db    *slowDatabase
	cache *lruCache
}

func (s *writeThroughService) getUser(userID int) (user, bool) {
	key := fmt.Sprintf("user:%d", userID)
	if cached, ok := s.cache.get(key); ok {
		return cached, true
	}
	data, ok := s.db.get(key)
	if ok {
		s.cache.set(key, data, 0)
	}
	return data, ok
}

func (s *writeThroughService) updateUser(userID int, score int) user {
	key := fmt.Sprintf("user:%d", userID)
	current := s.db.data[key]
	current.Score = score
	s.cache.set(key, current, 0)
	s.db.set(key, current)
	return current
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("\n============================================================")
	fmt.Println("  LAB 6: CACHING - Do Zero ao Hero (Go)")
	fmt.Println("============================================================")

	const numRequests = 200
	const cacheCapacity = 50
	popularUsers := []int{1, 2, 3, 4, 5, 6}
	normalUsers := []int{}
	for i := 7; i <= 30; i++ {
		normalUsers = append(normalUsers, i)
	}
	userIDs := []int{}
	for i := 0; i < 8; i++ {
		userIDs = append(userIDs, popularUsers...)
	}
	for i := 0; i < 2; i++ {
		userIDs = append(userIDs, normalUsers...)
	}

	tempoSem := benchmarkSemCache(newSlowDatabase(), numRequests, userIDs)
	cacheAside := &cacheAsideService{db: newSlowDatabase(), cache: newLRUCache(cacheCapacity, 5*time.Minute)}
	tempoCom := benchmarkComCache(cacheAside, numRequests, userIDs)

	writeThrough := &writeThroughService{db: newSlowDatabase(), cache: newLRUCache(cacheCapacity, 5*time.Minute)}
	benchmarkWriteThrough(writeThrough, 150, 50, userIDs)

	speedup := tempoSem / tempoCom
	fmt.Println("\n============================================================")
	fmt.Println("  RESULTADO FINAL")
	fmt.Println("============================================================")
	fmt.Printf("  Sem cache:  %.2fs\n", tempoSem.Seconds())
	fmt.Printf("  Com cache:  %.2fs\n", tempoCom.Seconds())
	fmt.Printf("  Speedup:    %.1fx mais rapido!\n", speedup)
	fmt.Println("============================================================")
}

func benchmarkSemCache(db *slowDatabase, numRequests int, userIDs []int) time.Duration {
	fmt.Println("\n============================================================")
	fmt.Println("  BENCHMARK: SEM CACHE (direto no DB)")
	fmt.Println("============================================================")

	var latencias []float64
	start := time.Now()
	for i := 0; i < numRequests; i++ {
		userID := userIDs[rand.Intn(len(userIDs))]
		t0 := time.Now()
		db.get(fmt.Sprintf("user:%d", userID))
		latencias = append(latencias, time.Since(t0).Seconds()*1000)
	}
	duracao := time.Since(start)
	printLatencySummary(numRequests, duracao, latencias, db.readCount)
	return duracao
}

func benchmarkComCache(service *cacheAsideService, numRequests int, userIDs []int) time.Duration {
	fmt.Println("\n============================================================")
	fmt.Println("  BENCHMARK: COM CACHE (Cache-Aside + LRU)")
	fmt.Println("============================================================")

	var latencias []float64
	var hitRatioPorBloco []string
	blocoSize := numRequests / 10
	start := time.Now()
	for i := 0; i < numRequests; i++ {
		userID := userIDs[rand.Intn(len(userIDs))]
		t0 := time.Now()
		service.getUser(userID)
		latencias = append(latencias, time.Since(t0).Seconds()*1000)
		if (i+1)%blocoSize == 0 {
			stats := service.cache.stats()
			hitRatioPorBloco = append(hitRatioPorBloco, stats["hit_ratio"].(string))
		}
	}
	duracao := time.Since(start)
	stats := service.cache.stats()

	printLatencySummary(numRequests, duracao, latencias, service.db.readCount)
	fmt.Printf("  Cache hits:   %v\n", stats["hits"])
	fmt.Printf("  Cache misses: %v\n", stats["misses"])
	fmt.Printf("  Hit ratio:    %v\n", stats["hit_ratio"])

	fmt.Println("\n  Evolucao do Hit Ratio ao longo do tempo:")
	fmt.Println("  ---------------------------------------------")
	for idx, ratio := range hitRatioPorBloco {
		fmt.Printf("  Req %5d: %6s\n", (idx+1)*blocoSize, ratio)
	}
	fmt.Println("  ---------------------------------------------")
	return duracao
}

func benchmarkWriteThrough(service *writeThroughService, reads, writes int, userIDs []int) {
	fmt.Println("\n============================================================")
	fmt.Println("  BENCHMARK: WRITE-THROUGH")
	fmt.Println("============================================================")

	ops := []string{}
	for i := 0; i < reads; i++ {
		ops = append(ops, "read")
	}
	for i := 0; i < writes; i++ {
		ops = append(ops, "write")
	}
	rand.Shuffle(len(ops), func(i, j int) { ops[i], ops[j] = ops[j], ops[i] })

	var readLats []float64
	var writeLats []float64
	start := time.Now()

	for _, op := range ops {
		userID := userIDs[rand.Intn(len(userIDs))]
		t0 := time.Now()
		if op == "read" {
			service.getUser(userID)
			readLats = append(readLats, time.Since(t0).Seconds()*1000)
		} else {
			service.updateUser(userID, rand.Intn(1000))
			writeLats = append(writeLats, time.Since(t0).Seconds()*1000)
		}
	}

	duracao := time.Since(start)
	stats := service.cache.stats()
	fmt.Printf("  Total ops:    %d\n", reads+writes)
	fmt.Printf("  Reads:        %d\n", reads)
	fmt.Printf("  Writes:       %d\n", writes)
	fmt.Printf("  Duracao:      %.2fs\n", duracao.Seconds())
	fmt.Printf("  Cache stats:  %v hit ratio\n", stats["hit_ratio"])
	fmt.Printf("  Read avg:     %.1fms\n", mediaFloat(readLats))
	fmt.Printf("  Write avg:    %.1fms\n", mediaFloat(writeLats))
	fmt.Println("============================================================")
}

func printLatencySummary(total int, duracao time.Duration, latencias []float64, dbReads int) {
	sortFloat64(latencias)
	fmt.Printf("  Requests:     %d\n", total)
	fmt.Printf("  Duracao:      %.2fs\n", duracao.Seconds())
	fmt.Printf("  Throughput:   %.1f req/s\n", float64(total)/duracao.Seconds())
	fmt.Printf("  Latencia avg: %.1fms\n", mediaFloat(latencias))
	fmt.Printf("  Latencia p50: %.1fms\n", latencias[len(latencias)/2])
	fmt.Printf("  Latencia p99: %.1fms\n", latencias[int(float64(len(latencias)-1)*0.99)])
	fmt.Printf("  DB reads:     %d\n", dbReads)
	fmt.Println("============================================================")
}

func mediaFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var soma float64
	for _, v := range vals {
		soma += v
	}
	return soma / float64(len(vals))
}

func sortFloat64(vals []float64) {
	for i := 0; i < len(vals); i++ {
		for j := i + 1; j < len(vals); j++ {
			if vals[j] < vals[i] {
				vals[i], vals[j] = vals[j], vals[i]
			}
		}
	}
}

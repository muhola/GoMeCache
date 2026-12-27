type CacheItem struct {
	Value    interface{}
	CasToken int // Unique version/token for this item
}
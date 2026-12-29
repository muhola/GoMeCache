package cache

import (
	"errors"
	"sync/atomic"

	lru "github.com/hashicorp/golang-lru/v2"
)

type Cache struct {
	lru            *lru.Cache[string, *CacheItem]
	globalCASToken uint64
}

type CacheItem struct {
	Value     []byte
	ExpiresAt int64 // Unix timestamp in seconds
	CasToken  uint64
}

func (c *Cache) nextCasToken() uint64 { // the action
	return atomic.AddUint64(&c.globalCASToken, 1)
}

/*Expiration times are specified in unsigned integer seconds. They can be set from 0, meaning “never expire”, to 30 days (60*60*24*30). Any time higher than 30 days is interpreted as a unix timestamp date. If you want to expire an object on january 1st of next year, this is how you do that.*/
func NewCache(numberOfKeys int) (*Cache, error) {
	//need to expand with  cache time later
	c, err := lru.New[string, *CacheItem](numberOfKeys)
	if err != nil {
		return nil, err
	}
	return &Cache{lru: c, globalCASToken: 1}, nil
}

//Retrieval Commands  as https://docs.memcached.org/protocols/basic/

// Need to implement so it can access multiple keys as per Memcache docs
func (c *Cache) Get(key string) ([]byte, error) {
	item, ok := c.lru.Get(key)
	if !ok {
		return nil, errors.New("No cache with that key")
	}

	return item.Value, nil
}

// Storage Commands
func (c *Cache) Set(key string, value []byte, expiration int64) error {

	item := &CacheItem{
		Value:     value,
		ExpiresAt: expiration,
		CasToken:  c.nextCasToken(),
	}

	c.lru.Add(key, item)
	return nil
}

func (c *Cache) Add(key string, value []byte) error {

	//promotes item to the first in that stack
	if _, ok := c.lru.Get(key); ok {
		return errors.New("Key already exists")
	}

	item := CacheItem{Value: value, CasToken: c.nextCasToken()} // Initialize CAS token
	c.lru.Add(key, &item)
	return nil
}

func (c *Cache) Replace(key string, value []byte) {
	//need to implement
}

func (c *Cache) Append(key string, value []byte) error {
	//Add this data after the last byte in an existing item. This does not allow you to extend past the item limit. Useful for managing lists.

	//need to implement
	return nil

}

func (c *Cache) Prepend(key string, value []byte) {
	//Same as append, but adding new data before existing data
}

//Delete Commands

func (c *Cache) Delete(key string) {
	c.lru.Remove(key)
}

func (c *Cache) FlushAll(invalid int) {
	c.lru.Purge()
}

// Statistics Commands http://www.pal-blog.de/entwicklung/perl/memcached-statistics-stats-command.html
func (c *Cache) Stats(key string, value []byte) {
	//need to implement
}
func (c *Cache) StatsSlabs(key string, value []byte) {
	//need to implement
}
func (c *Cache) StatSizes(key string, value []byte) {
	//need to implement
}

// Misc commands
func (c *Cache) IncrDecr(key string, value []byte) {
	//need to implement
}

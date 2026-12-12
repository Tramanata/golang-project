package main

import (
	"sync"
)

type Cache struct {
	cacheMap sync.Map
}

var CacheAllowList = map[string]struct{}{
	"a": {},
	"b": {},
	"c": {},
}

func checkCache(blockNumber uint64, method string) {
	return

}

func cleanCache() {
	return
}

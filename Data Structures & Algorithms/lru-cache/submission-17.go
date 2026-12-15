type entry struct {
	key int
	value int
}

type LRUCache struct {
	capacity int
	ll *list.List
	items map[int]*list.Element
}

func Constructor(capacity int) LRUCache {
   return LRUCache{
	capacity: capacity,
	ll: list.New(),
	items: make(map[int]*list.Element),
   } 
}

func (this *LRUCache) Get(key int) int {
   e, ok := this.items[key]
   if !ok {
	return -1
   } 
   this.ll.MoveToFront(e)
   return e.Value.(*entry).value
}

func (this *LRUCache) Put(key int, value int) {
   if e, ok := this.items[key]; ok {
	e.Value.(*entry).value = value
	this.ll.MoveToFront(e)
	return
   } 
   if this.ll.Len() >= this.capacity {
	last := this.ll.Back()
	this.ll.Remove(last)
	delete(this.items, last.Value.(*entry).key)
   }

   e := this.ll.PushFront(&entry{key: key, value: value})
   this.items[key] = e
}

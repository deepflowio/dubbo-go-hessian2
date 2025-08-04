package hessian

import "sync"

// SafeMap 专为 TinyGo WASM 设计的超安全 Map
type SafeMap struct {
	mu          sync.Mutex
	initialized bool
	data        map[interface{}]interface{}
}

// NewSafeMap 创建新的 SafeMap 实例
func NewSafeMap() *SafeMap {
	m := &SafeMap{
		initialized: false,
	}
	m.ensureInitialized()
	return m
}

// ensureInitialized 确保 map 被安全初始化
func (m *SafeMap) ensureInitialized() {
	if !m.initialized {
		m.data = make(map[interface{}]interface{})
		m.initialized = true
	}
}

// safeEnsureInit 在持锁状态下确保初始化
func (m *SafeMap) safeEnsureInit() {
	if m.data == nil || !m.initialized {
		m.data = make(map[interface{}]interface{})
		m.initialized = true
	}
}

// Store 存储键值对
func (m *SafeMap) Store(key, value interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()
	m.data[key] = value
}

// Load 加载值
func (m *SafeMap) Load(key interface{}) (value interface{}, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()
	value, ok = m.data[key]
	return
}

// LoadOrStore 加载或存储
func (m *SafeMap) LoadOrStore(key, value interface{}) (actual interface{}, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()

	if actual, loaded = m.data[key]; loaded {
		return actual, true
	}
	m.data[key] = value
	return value, false
}

// LoadAndDelete 加载并删除
func (m *SafeMap) LoadAndDelete(key interface{}) (value interface{}, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()

	if value, loaded = m.data[key]; loaded {
		delete(m.data, key)
	}
	return
}

// Delete 删除键
func (m *SafeMap) Delete(key interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()
	delete(m.data, key)
}

// Range 遍历所有键值对
func (m *SafeMap) Range(f func(key, value interface{}) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()

	for k, v := range m.data {
		if !f(k, v) {
			break
		}
	}
}

// Len 返回元素数量
func (m *SafeMap) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.safeEnsureInit()
	return len(m.data)
}

// Clear 清空所有元素
func (m *SafeMap) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[interface{}]interface{})
	m.initialized = true
}

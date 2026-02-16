package bootcamp

type MyMap struct {
	store []mapItem
}

type mapItem struct {
	Key   string
	Value interface{}
}

func (m *MyMap) Set(k string, v interface{}) {
	for i := range m.store {
		if m.store[i].Key == k {
			m.store[i].Value = v
			return
		}
	}
	m.store = append(m.store, mapItem{Key: k, Value: v})
}

func (m *MyMap) Get(k string) interface{} {
	for i := range m.store {
		if m.store[i].Key == k {
			return m.store[i].Value
		}
	}
	return nil
}

func (m *MyMap) Has(k string) bool {
	for i := range m.store {
		if m.store[i].Key == k {
			return true
		}
	}
	return false
}

func (m *MyMap) Delete(k string) {
	for i := range m.store {
		if m.store[i].Key == k {
			if i == len(m.store) {
				m.store = m.store[:i]
				return
			}
			m.store = append(m.store[:i], m.store[i+1:]...)
			return
		}
	}
}

func (m *MyMap) Items() []mapItem {
	return m.store
}

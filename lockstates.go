package bootcamp

type Lock struct { // Define fields here
	Status bool
}

func (l *Lock) Lock() bool {
	if l.IsLocked() {
		return false
	}
	l.Status = false
	return true
}

func (l *Lock) Unlock() bool {
	if l.IsLocked() {
		l.Status = true
		return true
	}
	return false
}

func (l *Lock) IsLocked() bool {
	return !l.Status
}

func NewLock() Lock {
	return Lock{Status: true}
}

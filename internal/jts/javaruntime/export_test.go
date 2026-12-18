package javaruntime

func SideHashCount() int {
	sideHashMu.Lock()
	defer sideHashMu.Unlock()
	return len(sideHashes)
}

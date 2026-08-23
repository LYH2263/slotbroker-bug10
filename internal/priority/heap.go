package priority

// Int 返回较大优先级值（用于排队）。
func Int(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp 限制优先级范围。
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func reverseBits(n int) int {
	res := 0
	for i := 0; i < 32; i++ {
		res = (res << 1) | (n & 1)  // check the right end if it's one.
		n >>= 1 // next bit
	}
		return res
}

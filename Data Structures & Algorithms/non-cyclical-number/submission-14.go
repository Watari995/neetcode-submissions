func isHappy(n int) bool {
   seen := make(map[int]bool) 
   for  n != 1 {
		total := 0
		for _, v := range strconv.Itoa(n) {
			d := int(v-'0') 
			sq := d * d
			total += sq
		}
		if _, ok := seen[total]; ok {
			return false
		}
		seen[total] = true
		n = total
   }
   return true
}

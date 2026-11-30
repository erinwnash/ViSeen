package codec

// crc8Table is the precomputed lookup table for CRC-8/SMBUS (poly 0x07).
var crc8Table [256]uint8

func init() {
	const poly uint8 = 0x07
	for i := 0; i < 256; i++ {
		c := uint8(i)
		for bit := 0; bit < 8; bit++ {
			if c&0x80 != 0 {
				c = (c << 1) ^ poly
			} else {
				c <<= 1
			}
		}
		crc8Table[i] = c
	}
}

// CRC8 computes an 8-bit CRC over the 4 little-endian bytes of a 25-bit payload.
func CRC8(payload25 uint32) uint8 {
	b := [4]byte{
		byte(payload25),
		byte(payload25 >> 8),
		byte(payload25 >> 16),
		byte(payload25 >> 24),
	}
	var crc uint8
	for _, v := range b {
		crc = crc8Table[crc^v]
	}
	return crc
}

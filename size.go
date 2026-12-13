package base84

const (
	bitsPerByte     = 8
	byteMask        = 1<<bitsPerByte - 1
	wordBits        = 2 * bitsPerByte
	tripleBits      = 3 * bitsPerByte
	groupCharacters = 5
	// Largest whole number of bits that fits in each partial Base84 group.
	oneDigitBits   = 6
	twoDigitBits   = 12
	threeDigitBits = 19
	fourDigitBits  = 25
	groupBits      = 31
	groupMask      = uint64(1<<groupBits - 1)
	lowWordMask    = uint64(1<<32 - 1)
	extraBitLimit  = uint64(2034635776)
)

// EncodedLen returns the maximum encoded length for a source length.
// It returns the largest int when the mathematical bound does not fit in int.
func (*Encoding) EncodedLen(sourceLength int) int {
	return encodedSizeUpperBound(sourceLength)
}

// DecodedLen returns the maximum decoded length for an encoded length.
func (*Encoding) DecodedLen(encodedLength int) int {
	return decodedSizeUpperBound(encodedLength)
}

func encodedSizeUpperBound(sourceLength int) int {
	if sourceLength <= 0 {
		return 0
	}

	fullPeriods := sourceLength / groupBits
	remainder := sourceLength % groupBits
	remainderCharacters := 0

	if remainder > 0 {
		groups := (bitsPerByte*remainder - 1) / groupBits
		tailBits := uint(bitsPerByte*remainder - groupBits*groups)
		remainderCharacters = groups*groupCharacters + tailCharacterCount(tailBits)
	}

	maximumInt := int(^uint(0) >> 1)
	if fullPeriods > (maximumInt-remainderCharacters)/(bitsPerByte*groupCharacters) {
		return maximumInt
	}

	return fullPeriods*(bitsPerByte*groupCharacters) + remainderCharacters
}

func decodedSizeUpperBound(encodedLength int) int {
	if encodedLength <= 0 {
		return 0
	}

	chunkBits := [...]int{0, oneDigitBits, twoDigitBits, threeDigitBits, fourDigitBits}

	return encodedLength/groupCharacters*4 + chunkBits[encodedLength%groupCharacters]/bitsPerByte
}

func groupBitCount(value uint64) uint {
	if value&groupMask < extraBitLimit {
		return groupBits + 1
	}

	return groupBits
}

func tailBitCount(characters int, pendingBits uint, value uint64) (uint, error) {
	var bits uint
	if characters == 1 && pendingBits == 1 {
		bits = 7
	} else {
		for candidate := uint(1); candidate <= fourDigitBits; candidate++ {
			paddingBits := (bitsPerByte - candidate%bitsPerByte) % bitsPerByte
			if tailCharacterCount(candidate) == characters && paddingBits == pendingBits {
				bits = candidate

				break
			}
		}
	}

	if bits == 0 || value>>bits != 0 {
		return 0, ErrInvalidPadding
	}

	if characters > 1 && fitsOneCharacter(bits, value) {
		return 0, ErrInvalidPadding
	}

	return bits, nil
}

func tailCharacterCount(bits uint) int {
	for index, limit := range [...]uint{oneDigitBits, twoDigitBits, threeDigitBits, fourDigitBits} {
		if bits <= limit {
			return index + 1
		}
	}

	return groupCharacters
}

func fitsOneCharacter(bits uint, value uint64) bool {
	return bits <= 7 && value < alphabetSize
}

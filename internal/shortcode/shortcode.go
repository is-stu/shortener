package shortcode

import (
	"crypto/rand"
	"errors"
	"math"
	"math/big"
	"strings"
)

const Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(Alphabet))

var (
	ErrInvalidLength = errors.New("shortcode: Invalid length")
	ErrInvalidChar   = errors.New("shortcode: Invalid character")
	ErrOverflow      = errors.New("shortcode: Value overflows uint64")
)

func Encode(id uint64) string {
	var buf [11]byte
	i := len(buf)
	for {
		i--
		buf[i] = Alphabet[id%base]
		id = id / base
		if id == 0 {
			break
		}
	}
	return string(buf[i:])
}

func Decode(code string) (uint64, error) {
	if code == "" {
		return 0, ErrInvalidLength
	}
	var result uint64
	for i := 0; i < len(code); i++ {
		charPos := strings.IndexByte(Alphabet, code[i])
		if charPos == -1 {
			return 0, ErrInvalidChar
		}
		charPosConverted := uint64(charPos)
		if result > (math.MaxUint64-charPosConverted)/base {
			return 0, ErrOverflow
		}
		result = result*base + charPosConverted
	}

	return result, nil
}

func Generate(length int) (string, error) {
	if length <= 0 {
		return "", ErrInvalidLength
	}
	limit := big.NewInt(int64(base))
	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		code[i] = Alphabet[n.Int64()]
	}
	return string(code), nil
}

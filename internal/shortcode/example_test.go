package shortcode_test

import (
	"fmt"

	"github.com/is-stu/shortener/internal/shortcode"
)

func ExampleEncode() {
	fmt.Println(shortcode.Encode(1000000))
	// Output: 4c92
}

func ExampleDecode() {
	fmt.Println(shortcode.Decode("10"))
	// Output: 62 <nil>
}

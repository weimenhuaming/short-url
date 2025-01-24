package shortcode

import (
	"fmt"
	"strconv"
	"testing"
)

func TestBase62(t *testing.T) {
	var idstr = "http://localhost:8080/test"
	id, _ := strconv.ParseInt(idstr, 10, 64)
	fmt.Println(characters)
	t.Log(base62Encode(id))
	fmt.Println(base62Encode(id))
}

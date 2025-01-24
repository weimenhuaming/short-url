package snowflake

import (
	"MyWeb/internal/pkg/shortcode"
	"testing"
)

func TestSnowFlake(t *testing.T) {
	_ = SnowInit(1)
	id, err := GetID()
	if err != nil {
		t.Fatal(err)
	}
	t.Log(id)

	ShortURL := shortcode.GenerateShortUrl(id)
	t.Log(ShortURL)
}

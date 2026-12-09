package ui2

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPriceTickerSourceName(t *testing.T) {
	require.Equal(t, "coingecko", PriceTicker{Source: "coingecko"}.SourceName())
	require.Equal(t, "coinpaprika", PriceTicker{Source: "coinpaprika"}.SourceName())
	require.Equal(t, "coinpaprika", PriceTicker{}.SourceName(), "the Angular wallet's default")
	require.Equal(t, "coinpaprika", PriceTicker{Source: "elsewhere"}.SourceName())
}

// The node's fiber config names the price ticker, and the pages hand it to
// price.js with the amounts to value.
func TestPricePages(t *testing.T) {
	n := testNode()
	body := get(t, Handler(n, Options{}), "/history").Body.String()
	require.NotContains(t, body, "data-price-id", "a coin with no ticker shows no USD value")

	n.priceID = "sky-skycoin"
	h := Handler(n, Options{})
	body = get(t, h, "/history").Body.String()
	require.Contains(t, body, `data-price-id="sky-skycoin"`)
	require.Contains(t, body, `data-price-source="coinpaprika"`)
	require.Contains(t, body, `data-msg-usd="≈ {usd} ({source})"`)
	require.Contains(t, body, Asset("price.js"))

	body = get(t, h, "/history/list?filter=w%3Aa.wlt").Body.String()
	require.Contains(t, body, `data-usd="1.000000" hidden`)

	body = get(t, h, "/send?id=a.wlt").Body.String()
	require.Contains(t, body, "data-usd-total hidden")
}

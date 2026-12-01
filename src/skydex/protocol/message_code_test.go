package protocol

import "testing"

func TestErrorResponseCodedCarriesMessageCode(t *testing.T) {
	env := ErrorResponseCoded("1", CodeInvalidRequest, "payout_address_missing", "add a BTC payout address", map[string]string{"coin": "BTC"})
	var e ErrorData
	if err := env.Bind(&e); err != nil {
		t.Fatal(err)
	}
	if e.Code != CodeInvalidRequest || e.Message == "" || e.MessageCode != "payout_address_missing" || e.Params["coin"] != "BTC" {
		t.Fatalf("unexpected error data %+v", e)
	}
}

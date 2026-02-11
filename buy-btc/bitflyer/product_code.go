package bitflyer

type ProductCode int

const (
	Btcjpy ProductCode = iota
	Ethjpy
	Fxbtc
	Ethbtc
	bchbtc
)

func (code ProductCode) String() string {
	switch code {
	case Btcjpy:
		return "BTC_JPY"
	case Ethjpy:
		return "ETH_JPY"
	case Fxbtc:

		return "FX_BTC_JPY"
	case Ethbtc:

		return "ETH_BTC"
	case bchbtc:

		return "BCH_BTC"
	default:
		return "BTC_JPY"
	}
}

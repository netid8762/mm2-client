package external_services

import (
	"mm2_client/helpers"
)

func RetrieveUSDValIfSupported(coin string, expirePriceValidity int) (string, string, string) {
	//! Binance
	val, date, _, provider := BinanceRetrieveUSDValIfSupported(coin)

	elapsed := helpers.DateToTimeElapsed(date)
	expirePriceValidityF := float64(expirePriceValidity)

        //! Gecko
        if helpers.AsFloat(val) <= 0 || (expirePriceValidity > 0 && elapsed > expirePriceValidityF) {
                val, date, provider = CoingeckoRetrieveUSDValIfSupported(coin)
                elapsed = helpers.DateToTimeElapsed(date)
        }

	//! Paprika
	if helpers.AsFloat(val) <= 0 || (expirePriceValidity > 0 && elapsed > expirePriceValidityF) {
		val, date, provider = CoinpaprikaRetrieveUSDValIfSupported(coin)
		if helpers.AsFloat(val) <= 0 {
			val, date, provider = CoinpaprikaRetrieveUSDValIfSupported(helpers.RetrieveMainTicker(coin))
		}
		elapsed = helpers.DateToTimeElapsed(date)
	}

	//! Swapscope
	if helpers.AsFloat(val) <= 0 || (expirePriceValidity > 0 && elapsed > expirePriceValidityF) {
		val, date, provider = SwapscopeRetrieveUSDValIfSupported(coin)
		elapsed = helpers.DateToTimeElapsed(date)
	}

        //! LCW
        if helpers.AsFloat(val) <= 0 || (expirePriceValidity > 0 && elapsed > expirePriceValidityF) {
                val, date, provider = LcwRetrieveUSDValIfSupported(coin)
                elapsed = helpers.DateToTimeElapsed(date)
        }

	//! Forex
	if helpers.AsFloat(val) <= 0 || (expirePriceValidity > 0 && elapsed > expirePriceValidityF) {
		val, date, provider = ForexRetrieveUSDValIfSupported(coin)
		if helpers.AsFloat(val) > 0 {
			return val, date, provider
		}
	}

	//! Verification
	if helpers.AsFloat(val) > 0 {
		return val, date, provider
	} else {
		return val, date, "unknown"
	}
}

func RetrieveCEXRatesFromPair(base string, rel string) (string, bool, string, string) {
	//! Binance
	val, calculated, date, provider := BinanceRetrieveCEXRatesFromPair(base, rel)

        //! Gecko
        if helpers.AsFloat(val) <= 0 {
                val, calculated, date, provider = CoingeckoRetrieveCEXRatesFromPair(base, rel)
        }

	//! Paprika
	if helpers.AsFloat(val) <= 0 {
		val, calculated, date, provider = CoinpaprikaRetrieveCEXRatesFromPair(base, rel)
	}

	//! Swapscope
	if helpers.AsFloat(val) <= 0 {
		val, calculated, date, provider = SwapscopeRetrieveCEXRatesFromPair(base, rel)
	}

        //! LCW
        if helpers.AsFloat(val) <= 0 {
                val, calculated, date, provider = LcwRetrieveCEXRatesFromPair(base, rel)
        }

	//! Verification
	if helpers.AsFloat(val) > 0 {
		return val, calculated, date, provider
	} else {
		return val, calculated, date, "unknown"
	}
}

func RetrieveVolume24h(coin string) (string, string, string) {
	volume, date, provider := CoingeckoGetTotalVolume(coin)

	if helpers.AsFloat(volume) <= 0 {
		volume, date, provider = CoinpaprikaTotalVolume(coin)
	}

	if helpers.AsFloat(volume) <= 0 {
		volume, date, provider = LcwGetTotalVolume(coin)
	}

	if helpers.AsFloat(volume) > 0 {
		return volume, date, provider
	} else {
		return volume, date, "unknown"
	}
}

func RetrieveSparkline7D(coin string) (*[]float64, string, string) {
	sparklineData, date, provider := CoingeckoGetSparkline7D(coin)

	if sparklineData == nil {
		return sparklineData, date, "unknown"
	}
	return sparklineData, date, provider
}

func RetrievePercentChange24h(coin string) (string, string, string) {
	_, date, change24h, provider := BinanceRetrieveUSDValIfSupported(coin)

        if helpers.AsFloat(change24h) == 0 {
                change24h, date, provider = CoingeckoGetChange24h(coin)
        }

	if helpers.AsFloat(change24h) == 0 {
		change24h, date, provider = CoinpaprikaGetChange24h(coin)
	}

	if helpers.AsFloat(change24h) == 0 {
		change24h, date, provider = SwapscopeGetChange24h(coin)
	}

        if helpers.AsFloat(change24h) == 0 {
                change24h, date, provider = LcwGetChange24h(coin)
        }

	if helpers.AsFloat(change24h) != 0 {
		return change24h, date, provider
	} else {
		return change24h, date, "unknown"
	}
}

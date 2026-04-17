package configuration

import (
	"golang.org/x/time/rate"
)

var ApiCfg *ApiConfiguration

type ApiConfiguration struct {
	ApiCountryStateState string
	Limiter              *rate.Limiter
	UserAgent            string
}

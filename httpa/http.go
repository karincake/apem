package httpa

import (
	"net/http"

	"github.com/karincake/apem/appa"
)

type HttpCfg struct {
	Host string
	Port int
	// ReadTimeout and WriteTimeout are in seconds; 0 (unset) keeps the 60s default.
	ReadTimeout  int `yaml:"readTimeout"`
	WriteTimeout int `yaml:"writeTimeout"`
}

type RateLimiterCfg struct {
	Enabled bool
	Rps     float64
	Burst   int
}

type HttpItf interface {
	Init(*HttpCfg, *http.Handler, *appa.AppCfg)
}

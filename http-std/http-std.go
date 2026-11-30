package httpstd

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/karincake/apem/appa"
	"github.com/karincake/apem/httpa"
	"github.com/karincake/apem/loggera"
)

type httpStd struct{}

var O httpStd = httpStd{}

const defaultTimeout = 60 * time.Second

// secondsOr converts a configured number of seconds, falling back when unset.
func secondsOr(seconds int, fallback time.Duration) time.Duration {
	if seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}

var wg sync.WaitGroup

func (obj *httpStd) Init(c *httpa.HttpCfg, h *http.Handler, a *appa.AppCfg, l loggera.LoggerItf) {
	srv := &http.Server{
		Addr:         fmt.Sprintf("%v:%v", c.Host, c.Port),
		Handler:      *h,
		IdleTimeout:  time.Minute,
		ReadTimeout:  secondsOr(c.ReadTimeout, defaultTimeout),
		WriteTimeout: secondsOr(c.WriteTimeout, defaultTimeout),
	}

	// Gracefull shutdown
	shutdownError := make(chan error)
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		s := <-sig

		l.Info().String("source", "net/http").String("action", "stopage").String("status", "done").String("signal", s.String()).String("host", c.Host).Int("port", c.Port).Send()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		wg.Wait()
		shutdownError <- nil
	}()

	l.Info().String("source", "net/http").String("action", "instantiation").String("status", "listening").String("host", c.Host).Int("port", c.Port).
		String("readTimeout", srv.ReadTimeout.String()).String("writeTimeout", srv.WriteTimeout.String()).Send()
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err.Error())
	}

	err = <-shutdownError
	if err != nil {
		log.Fatal(err.Error())
	}
	l.Info().String("source", "net/http").String("action", "stopage").String("status", "done").String("host", c.Host).Int("port", c.Port).Send()
}

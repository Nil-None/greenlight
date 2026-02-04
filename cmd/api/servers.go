package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func (app *application) serve() error {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.config.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
	}

	// create a shutdown channel, use this to receive any errors returned
	// by graceful  shutdown function
	shutdownError := make(chan error)

	go func() {
		// start a quit channel which carries os.Signal values
		quit := make(chan os.Signal, 1)

		// Use signal.Notify to listen for SIGINT and SIGTERM
		// and relay them to quit, any another signals will not be caught by
		// signal.Notify
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

		// Read the signal from the quit channel, will block until a signal is received
		s := <-quit

		// log a message to say that the signal has been caught
		// notice the `String()` method on the signal
		app.logger.Info("caught signal", "signal", s.String())

		// create a context with a timeout of 30 seconds timeout
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// call Shutdown() on the server to gracefully shutdown
		// shutdownError channel if it runs an error
		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		// log a message to say that we are waiting for any background goroutine to complete
		app.logger.Info("waiting for background goroutines to complete...")
		app.wg.Wait()
		shutdownError <- nil
	}()

	// Likewise log a string server message
	app.logger.Info("starting server", "addr", srv.Addr, "env", app.config.env)

	// Calling Shutdown() on the server will cause ListenAndServe() to immediately return
	// an http.ErrServerClosed error, so can see this error
	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	// otherwise, wait to receive value from Shutdown() on the shutdownError channel
	// if return value is an error, know that there was a problem
	err = <-shutdownError
	if err != nil {
		return err
	}

	// at this point, log a message to say that we're ready for the next one
	app.logger.Info("stopped server", "addr", srv.Addr)
	return nil
}

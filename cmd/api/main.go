package main

import (
	"context"
	"database/sql"
	"flag"
	_ "github.com/lib/pq"
	"greenlight/internal/data"
	"greenlight/internal/mailer"
	"log/slog"
	"os"
	"sync"
	"time"
)

const version = "1.0.0"

type config struct {
	port int
	env  string
	db   struct {
		dsn          string
		maxOpenConns int
		maxIdleConns int
		maxIdleTime  time.Duration
	}

	// Add a new limiter struct containing fields for the requests.per-second and burst
	// values, and a boolean field we can use to enable/disable rate limiting altogether
	limiter struct {
		rps     float64
		burst   int
		enabled bool
	}

	smtp struct {
		host     string
		port     int
		username string
		password string
		sender   string
	}
}

type application struct {
	config config
	logger *slog.Logger
	models data.Models
	mailer mailer.Mailer // update the application struct to include a mailer field
	wg     sync.WaitGroup
}

func main() {
	// Declare an instance of the config struct.
	var cfg config
	// Read the value of the port and env command-line flags into the config struct. We
	// default to using the port number 4000 and the environment "development" if no
	// corresponding flags are provided.
	flag.IntVar(&cfg.port, "port", 4000, "API server port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development|staging|production)")
	flag.StringVar(&cfg.db.dsn, "db-url",
		"postgresql://neondb_owner:npg_VzvOCEq4Zs1H@ep-calm-block-adfxhwny-pooler.c-2.us-east-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require", "Database URL")

	// Read the connection pool settings from command-line flags into the config struct
	flag.IntVar(&cfg.db.maxOpenConns, "db-max-open-conns", 25, "Database max open connections")
	flag.IntVar(&cfg.db.maxIdleConns, "db-max-idle-conns", 25, "Database max idle connections")
	flag.DurationVar(&cfg.db.maxIdleTime, "db-max-idle-time", 15*time.Minute, "Database max connection idle time")

	// Create command line flags to read the setting values into the config struct.
	// Notice that we use true as the default for the enabled setting --
	flag.Float64Var(&cfg.limiter.rps,
		"limiter-rps", 2, "Rate limiter maximum requests per second")
	flag.IntVar(&cfg.limiter.burst, "limiter-burst", 4, "Rate limiter maximum burst")
	flag.BoolVar(&cfg.limiter.enabled, "limiter-enabled", true, "Enable rate limiter")

	// Read the SMTP settings from command-line flags into the config struct.
	// Mailtrap settings as the default
	flag.StringVar(&cfg.smtp.host, "smtp-host", "sandbox.smtp.mailtrap.io", "SMTP host")
	flag.IntVar(&cfg.smtp.port, "smtp-port", 25, "SMTP port")
	flag.StringVar(&cfg.smtp.username, "smtp-username", "b9a90a67a5bd09", "SMTP username")
	flag.StringVar(&cfg.smtp.password, "smtp-password", "e1e98fb1189811", "SMTP password")
	flag.StringVar(&cfg.smtp.sender, "smtp-sender",
		"Greenlight <no-reply@greenlight.alexedwards.net>", "SMTP sender")
	flag.Parse()
	// Initialize a new structured logger which writes log entries to the standard out
	// stream.
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Call the openDB() helper to create the connection pool.
	db, err := openDB(cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("database connection pool established")

	// Declare an instance of the application struct, containing the config struct and
	// the logger.
	app := &application{
		config: cfg,
		logger: logger,
		models: data.NewModels(db),
		mailer: mailer.New(cfg.smtp.host, cfg.smtp.port, cfg.smtp.username, cfg.smtp.password, cfg.smtp.sender),
	}

	err = app.serve()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

// The openDB() function returns a sql.DB connection pool.
func openDB(cfg config) (*sql.DB, error) {
	db, err := sql.Open("postgres",
		"postgresql://neondb_owner:npg_VzvOCEq4Zs1H@ep-calm-block-adfxhwny-pooler.c-2.us-east-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require")
	if err != nil {
		return nil, err
	}

	// create a context with a 5s timeout deadline
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

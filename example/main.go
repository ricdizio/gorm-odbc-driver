package main

import (
	"bufio"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/alexbrainman/odbc"
	odbc_driver "github.com/ricdizio/gorm-odbc-driver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Job struct {
	Job string `gorm:"column:job"`
}

func (Job) TableName() string {
	return "JCM_MASTER__JOB"
}

func main() {
	// Load configuration from a .env file so credentials are not hard-coded.
	if err := loadEnvFile(".env"); err != nil {
		log.Fatalf("failed to load .env file: %v", err)
	}

	// Read the DSN (Data Source Name) for your source from the environment.
	// The driver name should be the desired ODBC driver, e.g., "200ODBC".
	// Ensure the driver is installed. Adjust the `dbq` path and credentials as necessary.
	dsn := os.Getenv("ODBC_DSN")
	if dsn == "" {
		log.Fatal("ODBC_DSN is not set; add it to .env or your environment")
	}

	newLogger := logger.New(log.New(os.Stdout, "\r\n", log.LstdFlags), logger.Config{
		SlowThreshold: time.Second,
		LogLevel:      logger.Info, // use logger.Info or logger.Debug for SQL output
		Colorful:      false,
	})

	db, err := gorm.Open(odbc_driver.Open(dsn), &gorm.Config{Logger: newLogger})
	db = db.Debug() // or remove this if newLogger already logs SQL

	if err != nil {
		log.Fatalf("failed to open ODBC connection: %v", err)
	}

	// Query a subset of rows using Limit. The custom dialect will turn
	// this into `SELECT TOP n`. Note that offset is not supported.
	log.Printf("About to execute query on table: %s", (&Job{}).TableName())

	var jobs []Job
	if err := db.Table("JCM_MASTER__JOB").Limit(5).Find(&jobs).Error; err != nil {
		log.Fatalf("query failed: %v", err)
	}

	log.Printf("retrieved %d rows\n", len(jobs))
	for i, row := range jobs {
		log.Printf("%d: %#v\n", i+1, row)
	}
}

// loadEnvFile reads key=value pairs from a simple .env file and sets them in the process environment.
func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if key != "" {
			os.Setenv(key, val)
		}
	}

	return scanner.Err()
}

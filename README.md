# ODBC Driver for GORM

This repository contains a custom **GORM Dialector** implementation that allows applications written in Go to communicate with **ODBC** databases. The standard GORM dialects (SQLite, MySQL, Postgres, etc.) cannot speak to odbc directly, so this driver bridges the gap.

> **Note**
> This driver focuses on **read‑only access** to ODBC. The underlying ODBC driver does not support Data Definition Language (DDL) and has very limited support for transactions. Write operations are not encouraged and migrations are disabled entirely.

## Features

- **Custom Dialector** — Implements GORM’s `Dialector` interface to open and manage ODBC connections.
- **Clause Builders** — Includes examples of custom SQL clause builders to adapt SQL generation to ODBC’s syntax (e.g., using `TOP` instead of `LIMIT`).
- **Quoter** — Uses square brackets (`[Table]`, `[Column]`) when quoting identifiers, matching the expectations of the ODBC layer.
- **No‑op Migrator** — Returns a migrator that performs no schema modifications since the target ODBC might not support migrations.

## Getting Started

### Prerequisites

1. **ODBC Driver**: Ensure that the destination driver is installed on the machine running your Go application.
2. **Go**: This code targets Go 1.20 or later and uses Go modules.

### Installation

Clone this repository into your Go workspace or reference it directly in your `go.mod`:

```sh
go get github.com/ricdizio/gorm-odbc-driver
```

Make sure to also install the ODBC driver dependency:

```sh
go get github.com/alexbrainman/odbc
```

### Usage

The following example demonstrates how to use the ODBC dialector with GORM to query data:

```go
package main

import (
    "log"
    "gorm.io/gorm"
    "github.com/ricdizio/gorm-odbc-driver"
)

// User is an example GORM model corresponding to an ODBC table.
type User struct {
    ID    int    `gorm:"column:ID"`
    Name  string `gorm:"column:NAME"`
    Email string `gorm:"column:EMAIL"`
}

func main() {
    // Construct a DSN appropriate for your environment.  See your ODBC database documentation for required fields.
    dsn := `Driver={TARGET_DRIVER};dbq=\\path\to\data;standardmode=1;uid=USERNAME;pwd=PASSWORD;`

    db, err := gorm.Open(odbc.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect to ODBC: %v", err)
    }

    var users []User
    // Perform a simple query limiting the number of rows returned.
    result := db.Limit(10).Find(&users)
    if result.Error != nil {
        log.Fatalf("query failed: %v", result.Error)
    }
    log.Printf("retrieved %d users", result.RowsAffected)
}
```

### Directory Structure

Below is an overview of the most important files in this repository:

| Path          | Purpose                                                                                                                                                                   |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `go.mod`      | Defines the module path and Go version; lists dependencies on GORM and the ODBC driver.                                                                                   |
| `dialect.go`  | Implements the core `Dialector` interface for GORM. Responsible for opening ODBC connections, disabling migrations, registering clause builders, and quoting identifiers. |
| `migrator.go` | Provides a no‑op migrator. (TODO)                                                                                                                                         |
| `quoter.go`   | Supplies a clause builder that quotes table and column names using square brackets.                                                                                       |
| `example/`    | Contains a simple Go program showing how to connect to ODBC and execute a query with GORM.                                                                                |

## Limitations

- **Read‑only**: The ODBC interface to ODBC is optimized for reading data. Writing may be unsupported or limited.
- **No nested transactions**: ODBC might not support savepoints. Attempting to use `SavePoint` will result in errors.
- **No schema migrations**: GORM’s migration features are disabled. (TODO)

## Contributing

Contributions are welcome! If you encounter bugs or have improvements, please open an issue or submit a pull request. When adding new clause builders or enhancing the driver, include appropriate documentation and tests.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

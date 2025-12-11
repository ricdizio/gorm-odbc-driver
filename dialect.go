package odbc_driver

import (
	"database/sql"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// Dialector implements the gorm.Dialector interface for ODBC.
//
// A Dialector is responsible for opening a connection, defining how SQL is
// constructed (quoting identifiers, handling bind variables), and returning
// components such as the migrator and clause builders.  Because some aspects of
// ODBC driver differs significantly from standard SQL engines, this
// implementation customizes a number of behaviours.
type Dialector struct {
	// DSN is the ODBC data source name used to connect to ODBC.  It must
	// include the `Driver`, `dbq` (database path), and authentication
	// information appropriate for your environment.
	DSN string
}

// Open returns a new Dialector instance for the given DSN.  Use this
// function instead of constructing Dialector directly to follow the
// conventions used by other GORM drivers.
func Open(dsn string) gorm.Dialector {
	return &Dialector{DSN: dsn}
}

// Name returns the name of the dialect.  GORM uses this string in logs and
// when applying driver‑specific behaviours (e.g., handling of default values).
func (d *Dialector) Name() string {
	return "odbc_driver"
}

// Initialize configures the provided *gorm.DB with an ODBC connection and
// registers custom clause builders.  It is called by GORM when opening a
// database with this dialector.
func (d *Dialector) Initialize(db *gorm.DB) error {
	// Register the ODBC driver.  The blank import in your main package
	// (`_ "github.com/alexbrainman/odbc"`) registers the driver globally.
	sqlDB, err := sql.Open("odbc", d.DSN)
	if err != nil {
		return err
	}
	// Assign the connection pool to GORM.  gorm.DB manages connection
	// lifecycle, pooling, and transaction handling via this ConnPool.
	db.ConnPool = sqlDB

	// Some ODBC drivers do not support foreign key constraints.  Disable their
	// generation in migrations (even though migrations are no-ops in this driver).
	db.DisableForeignKeyConstraintWhenMigrating = true

	// Register custom clause builders.  These override the default SQL
	// generation for specific clauses.

	// Register the default GORM callbacks so queries are built/executed.
	// Without this, BuildClauses remain empty and SQL strings stay blank.
	callbacks.RegisterDefaultCallbacks(db, &callbacks.Config{})

	return nil
}

// Migrator returns a no‑op migrator.  Some ODBC drivers do not
// allow schema modifications (DDL).  All migration calls on gorm.DB will
// therefore succeed without performing any actions.
func (d *Dialector) Migrator(db *gorm.DB) gorm.Migrator {
	return NoOpMigrator{db}
}

// DataTypeOf maps Go struct field types to approximate ODBC column types.
// Because some ODBC drivers dictionary might not accessible through tge driver, these
// definitions are conservative.  Adjust as necessary for your schema.
func (d *Dialector) DataTypeOf(field *schema.Field) string {
	// Use the field’s data type to determine the SQL type.  See
	// gorm.io/gorm/schema for more details on available types.
	switch field.DataType {
	case schema.Int, schema.Uint:
		return "INT"
	case schema.Float:
		return "DOUBLE"
	case schema.Bool:
		return "BIT"
	case schema.Time:
		return "DATETIME"
	case schema.Bytes:
		return "VARBINARY(255)"
	default:
		// Default to a variable‑length string.
		return "VARCHAR(255)"
	}
}

// DefaultValueOf returns the SQL expression for a field’s default value.
// Some ODBC drivers dont' support complex default expressions; return literal
// values when available, otherwise NULL.
func (d *Dialector) DefaultValueOf(field *schema.Field) clause.Expression {
	if field.DefaultValue == "" {
		return clause.Expr{SQL: "NULL"}
	}
	return clause.Expr{SQL: field.DefaultValue}
}

// BindVarTo writes the bind variable placeholder into the clause writer.
// ODBC uses positional parameters (?), similar to MySQL.  GORM will call
// this for each value that needs binding.
func (d *Dialector) BindVarTo(w clause.Writer, stmt *gorm.Statement, v interface{}) {
	w.WriteByte('?')
}

// QuoteTo writes a quoted identifier to the clause writer.  Sage’s ODBC
// implementation treats identifiers as case‑insensitive, but surrounding
// them in square brackets protects against reserved words and spaces.
func (d *Dialector) QuoteTo(w clause.Writer, str string) {
	w.WriteByte('[')
	w.WriteString(str)
	w.WriteByte(']')
}

// Explain formats a SQL statement with its bound variables for logging.
// This naive implementation simply replaces each question mark with the
// corresponding variable’s string representation.  It is not safe for
// production use if values contain question marks or quotes; consider
// improving it for your environment.
func (d *Dialector) Explain(sql string, vars ...interface{}) string {
	for _, v := range vars {
		replacement := fmt.Sprintf("'%v'", v)
		sql = strings.Replace(sql, "?", replacement, 1)
	}
	return sql
}

// Ensure Dialector implements gorm.Dialector.  The compiler will
// complain if required methods are not present.
var _ gorm.Dialector = (*Dialector)(nil)

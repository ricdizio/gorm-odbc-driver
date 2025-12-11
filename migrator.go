package odbc_driver

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// NoOpMigrator is a placeholder migrator. This ODBC
// driver does not support schema‑altering operations, so all methods
// return success without performing any actions.  This type implements
// gorm.Migrator so that it can be returned from Dialector.Migrator.
type NoOpMigrator struct {
	db *gorm.DB
}

// AutoMigrate satisfies the gorm.Migrator interface but does nothing.  It
// returns nil to indicate success.
func (m NoOpMigrator) AutoMigrate(dst ...interface{}) error { return nil }

// GetTypeAliases returns nil because this driver does not expose database-specific aliases.
func (m NoOpMigrator) GetTypeAliases(databaseTypeName string) []string { return nil }

// CurrentDatabase returns an empty string because ODBC might not have the
// concept of a named database in the ODBC connection string.  You may
// customize this if you wish to return the path component of the DSN.
func (m NoOpMigrator) CurrentDatabase() string { return "" }

// GetTables returns nil because schema inspection is not supported.
func (m NoOpMigrator) GetTables() ([]string, error) { return nil, nil }

// FullDataTypeOf returns a clause.Expr describing the complete data type
// definition for a field.  Because ODBC might not provide metadata, the
// default mapping in Dialector.DataTypeOf is used instead.
func (m NoOpMigrator) FullDataTypeOf(field *schema.Field) clause.Expr {
	return clause.Expr{SQL: m.db.Dialector.DataTypeOf(field)}
}

// The remaining migrator methods are intentionally stubbed.  They return
// nil or false, indicating that the requested operation has neither been
// performed nor is supported.  GORM expects these methods when it
// generates or modifies database schemas.  Feel free to extend these
// implementations if you need additional introspection or support.
func (m NoOpMigrator) CreateTable(dst ...interface{}) error           { return nil }
func (m NoOpMigrator) DropTable(dst ...interface{}) error             { return nil }
func (m NoOpMigrator) HasTable(dst interface{}) bool                  { return false }
func (m NoOpMigrator) HasColumn(dst interface{}, name string) bool    { return false }
func (m NoOpMigrator) RenameTable(oldName, newName interface{}) error { return nil }
func (m NoOpMigrator) AddColumn(dst interface{}, name string) error   { return nil }
func (m NoOpMigrator) DropColumn(dst interface{}, name string) error  { return nil }
func (m NoOpMigrator) AlterColumn(dst interface{}, name string) error { return nil }
func (m NoOpMigrator) MigrateColumn(dst interface{}, field *schema.Field, columnType gorm.ColumnType) error {
	return nil
}
func (m NoOpMigrator) RenameColumn(dst interface{}, oldName, newName string) error {
	return nil
}
func (m NoOpMigrator) CreateView(name string, option gorm.ViewOption) error { return nil }
func (m NoOpMigrator) DropView(name string) error                           { return nil }
func (m NoOpMigrator) CreateConstraint(dst interface{}, name string) error  { return nil }
func (m NoOpMigrator) DropConstraint(dst interface{}, name string) error    { return nil }
func (m NoOpMigrator) HasConstraint(dst interface{}, name string) bool      { return false }
func (m NoOpMigrator) CreateIndex(dst interface{}, name string) error       { return nil }
func (m NoOpMigrator) DropIndex(dst interface{}, name string) error         { return nil }
func (m NoOpMigrator) HasIndex(dst interface{}, name string) bool           { return false }
func (m NoOpMigrator) RenameIndex(dst interface{}, oldName, newName string) error {
	return nil
}
func (m NoOpMigrator) GetIndexes(dst interface{}) ([]gorm.Index, error)       { return nil, nil }
func (m NoOpMigrator) ColumnTypes(dst interface{}) ([]gorm.ColumnType, error) { return nil, nil }

package odbc_driver

import "gorm.io/gorm/clause"

// OdbcQuoter delegates to the clause expression; actual quoting is handled by Dialector.QuoteTo.
func OdbcQuoter(c clause.Clause, builder clause.Builder) {
	if c.Expression != nil {
		c.Expression.Build(builder)
	}
}

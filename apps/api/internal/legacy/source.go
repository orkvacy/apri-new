package legacy

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"apri/api/internal/db"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

var versionRE = regexp.MustCompile(`^(\d+)\.(\d+)`)

// readOnlyVar returns the session variable that makes a connection read-only
// for the given @@version: MySQL (5.7.20+/8) uses transaction_read_only,
// MariaDB uses tx_read_only before 11.1 and transaction_read_only from 11.1.
func readOnlyVar(version string) string {
	if !strings.Contains(strings.ToLower(version), "mariadb") {
		return "transaction_read_only"
	}
	if m := versionRE.FindStringSubmatch(version); m != nil {
		major, _ := strconv.Atoi(m[1])
		minor, _ := strconv.Atoi(m[2])
		if major > 11 || major == 11 && minor >= 1 {
			return "transaction_read_only"
		}
	}
	return "tx_read_only"
}

// OpenSource opens the legacy database so that every connection of the pool,
// including ones opened later after a reconnect, is read-only: the read-only
// session variable is part of the DSN and is verified before returning.
func OpenSource(dsn string) (*sqlx.DB, error) {
	probe, err := db.Open(dsn)
	if err != nil {
		return nil, err
	}
	var version string
	err = probe.Get(&version, "SELECT @@version")
	probe.Close()
	if err != nil {
		return nil, err
	}
	name := readOnlyVar(version)
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params[name] = "1"
	src, err := db.Open(cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	var on int
	if err := src.Get(&on, "SELECT @@"+name); err != nil || on != 1 {
		src.Close()
		return nil, fmt.Errorf("legacy connection is not read-only (@@%s = %d, err %v)", name, on, err)
	}
	return src, nil
}

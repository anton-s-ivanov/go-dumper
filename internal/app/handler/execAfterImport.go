package handler

import (
	"fmt"
	"update-test_server-db/internal/utils/db"
)

// Выполнить SQL и SHELL команды.
func execAfterImport(targetPointTo pointParams, dbType string) (err error, done bool) {
	if targetPointTo.DBParams.Name == "" {
		return nil, false
	}

	baseSqlCmd, err := db.GetSqlExecBaseCommandPart(dbType, targetPointTo.DBParams.User, targetPointTo.DBParams.Password, targetPointTo.DBParams.Name)
	if err != nil {
		return fmt.Errorf("db type %s not available", dbType), false
	}
	if targetPointTo.SSHParams.Host != "" {
		err := db.ExecSqlRemote(baseSqlCmd, targetPointTo.DBParams.Password, targetPointTo.SSHParams, targetPointTo.ExecCommands.sql)
		if err != nil {
			return err, false
		}

		err = db.ExecShellCommandsRemote(targetPointTo.SSHParams, targetPointTo.ExecCommands.shell)
		if err != nil {
			return err, false
		}

	} else {
		err := db.ExecSqlLocal(baseSqlCmd, targetPointTo.DBParams.Password, targetPointTo.ExecCommands.sql)
		if err != nil {
			return err, false
		}

		err = db.ExecShellCommandsLocal(targetPointTo.ExecCommands.shell)
		if err != nil {
			return err, false
		}
	}

	return nil, true
}

package handler

import (
	"fmt"
	"os"
	"update-test_server-db/internal/utils/archiver"
	"update-test_server-db/internal/utils/db"
	"update-test_server-db/internal/utils/db/dump"
)

// Сделать дамп БД.
func makeDump(targetPointFrom pointParams, dbType string) (err error, done bool) {
	if targetPointFrom.DBParams.Name == "" {
		return
	}

	archiver, err := archiver.GetArchiver(targetPointFrom.SSHParams)
	if err != nil {
		err = fmt.Errorf("makeDump failed get archiver: %v", err)
		return
	}

	cmd, err := db.GetMakeDumpCommand(dbType, targetPointFrom.DBParams.User, targetPointFrom.DBParams.Name, targetPointFrom.DBParams.Password, os.ExpandEnv(targetPointFrom.DumpPath), archiver)
	if err != nil {
		err = fmt.Errorf("db type %s not available", dbType)
		return
	}

	if targetPointFrom.SSHParams.Host != "" {
		err = dump.MakeDumpRemote(cmd, targetPointFrom.DBParams.Password, targetPointFrom.SSHParams)
		if err != nil {
			return
		}

	} else {
		err = dump.MakeDumpLocal(cmd, targetPointFrom.DBParams.Password, os.ExpandEnv(targetPointFrom.DumpPath))
		if err != nil {
			return
		}
	}

	done = true

	return
}

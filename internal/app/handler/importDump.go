package handler

import (
	"fmt"
	"os"
	"strings"
	"update-test_server-db/internal/utils/archiver"
	"update-test_server-db/internal/utils/db"
	"update-test_server-db/internal/utils/db/dump"
)

// Импортировать дамп БД.
func importDump(targetPointTo pointParams, dbType string) (err error, done bool) {
	if targetPointTo.DBParams.Name == "" {
		return nil, false
	}

	archiver, err := archiver.GetArchiver(targetPointTo.SSHParams)
	if err != nil {
		err = fmt.Errorf("makeDump failed get archiver: %v", err)
		return
	}

	if archiver == "pigz" {
		archiver = archiver + " -d"
	}

	if archiver == "gzip" {
		archiver = "gunzip"
	}

	cmd, err := db.GetImportDumpCommand(dbType, targetPointTo.DBParams.User, targetPointTo.DBParams.Name, targetPointTo.DBParams.Password, os.ExpandEnv(targetPointTo.DumpPath), archiver)
	if err != nil {
		return fmt.Errorf("db type %s not available", dbType), false
	}

	err = resetDb(targetPointTo, dbType)
	if err != nil {
		return fmt.Errorf("resetDb failed %v", err), false
	}

	if targetPointTo.SSHParams.Host != "" {
		err := dump.ImportDumpRemote(cmd, targetPointTo.DBParams.Password, targetPointTo.SSHParams)
		if err != nil {
			return err, false
		}

	} else {
		err := dump.ImportDumpLocal(cmd, targetPointTo.DBParams.Password, os.ExpandEnv(targetPointTo.DumpPath))
		if err != nil {
			return err, false
		}
	}

	return nil, true
}

// Удалить и создать заново БД.
func resetDb(targetPointTo pointParams, dbType string) (err error) {
	connectDbCommand, err := db.GetConnectDbCommand(dbType, targetPointTo.DBParams.User, targetPointTo.DBParams.Password)
	if err != nil {
		return err
	}

	var baseSqlCmd string
	var dropDbCmd string

	createDbCmd := fmt.Sprintf("CREATE DATABASE %s", targetPointTo.DBParams.Name)

	if strings.Contains(connectDbCommand, "psql ") {
		baseSqlCmd = connectDbCommand + " -c "
		dropDbCmd = fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", targetPointTo.DBParams.Name)
	}

	if strings.Contains(connectDbCommand, "mysql ") {
		baseSqlCmd = connectDbCommand + " -e "
		dropDbCmd = fmt.Sprintf("DROP DATABASE IF EXISTS %s", targetPointTo.DBParams.Name)
	}

	sqlCommands := []string{
		dropDbCmd,
		createDbCmd,
	}

	if targetPointTo.SSHParams.Host != "" {
		err := db.ExecSqlRemote(baseSqlCmd, targetPointTo.DBParams.Password, targetPointTo.SSHParams, sqlCommands)
		if err != nil {
			return err
		}

	} else {
		err := db.ExecSqlLocal(baseSqlCmd, targetPointTo.DBParams.Password, sqlCommands)
		if err != nil {
			return err
		}
	}

	return err
}

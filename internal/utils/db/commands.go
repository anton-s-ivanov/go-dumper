package db

import (
	"fmt"
	"strings"
)

// Команды SQL.
var sqlCommands = map[string]map[string]string{
	"mysql": {
		"make_dump":   "mysqldump -u %s -p %s --single-transaction -q | %s > %s",
		"import_dump": "%s < %s | mysql -u %s -p %s",
		"connect_db":  "mysql -u %s -p",
	},

	"pgsql": {
		"make_dump":   "pg_dump -U %s -d %s -W --serializable-deferrable | %s > %s",
		"import_dump": "%s < %s | psql -U %s -d %s -W",
		"connect_db":  "psql -U %s -W",
	},
}

// Получить команду создания дампа.
func GetMakeDumpCommand(dbType string, userName string, dbName string, dbPassword string, dumpPath string, archiver string) (string, error) {
	cmd := sqlCommands[dbType]["make_dump"]
	if cmd == "" {
		return cmd, fmt.Errorf("wrong make dump command params dbType: %s", dbType)
	}

	if dbType == "mysql" && dbPassword == "" {
		cmd = strings.Replace(cmd, " -p", " --password= ", 1)
	}

	if dbType == "pgsql" {
		cmd = strings.Replace(cmd, " -W", " -W -h localhost", 1)
	}

	return fmt.Sprintf(cmd, userName, dbName, archiver, dumpPath), nil
}

// Получить команду импорта дампа.
func GetImportDumpCommand(dbType string, userName string, dbName string, dbPassword string, dumpPath string, archiver string) (string, error) {
	cmd := sqlCommands[dbType]["import_dump"]
	if cmd == "" {
		return cmd, fmt.Errorf("wrong import command params dbType: %s", dbType)
	}

	if dbType == "mysql" && dbPassword == "" {
		cmd = strings.Replace(cmd, " -p", " --password= ", 1)
	}

	if dbType == "pgsql" {
		cmd = strings.Replace(cmd, " -W", " -W -h localhost", 1)
	}

	return fmt.Sprintf(cmd, archiver, dumpPath, userName, dbName), nil
}

// Получить команду соединения с БД.
func GetConnectDbCommand(dbType string, userName string, dbPassword string) (string, error) {
	cmd := sqlCommands[dbType]["connect_db"]
	if cmd == "" {
		return cmd, fmt.Errorf("wrong import command params dbType: %s", dbType)
	}

	if dbType == "mysql" && dbPassword == "" {
		cmd = strings.Replace(cmd, " -p", " --password= ", 1)
	}

	if dbType == "pgsql" {
		cmd = strings.Replace(cmd, " -W", " -W -h localhost", 1)
	}

	return fmt.Sprintf(cmd, userName), nil
}

// Получить команду выполнения SQL-запроса.
func GetSqlExecBaseCommandPart(dbType string, userName string, dbPassword string, dbName string) (string, error) {
	connectDbCommand, err := GetConnectDbCommand(dbType, userName, dbPassword)
	if err != nil {
		return "", err
	}

	var cmd string

	if strings.Contains(connectDbCommand, "psql ") {
		cmd = connectDbCommand + " -d " + dbName + " -c "
	}

	if strings.Contains(connectDbCommand, "mysql ") {
		cmd = connectDbCommand + " " + dbName + " -e "
	}

	return cmd, nil
}

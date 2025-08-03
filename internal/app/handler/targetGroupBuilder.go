package handler

import (
	"fmt"
	"os"
	"update-test_server-db/internal/utils/config"
	"update-test_server-db/internal/utils/files"
	"update-test_server-db/internal/utils/ssh"
)

// Поддерживаемые типы БД.
var dbTypesAvailable = map[string]bool{
	"mysql": true,
	"pgsql": true,
}

// Получить параметрые группы серверов передачи - получения данных.
func NewTargetsGroup(targetsGroupConfig config.Configuration) (tg targetsGroup, err error) {
	dbType, found := targetsGroupConfig.GetString("db_type")
	if !found || !dbTypesAvailable[dbType] {
		return targetsGroup{}, fmt.Errorf("db_type parameter must be in [mysql, pgsql]")
	}

	tg.db_type = dbType

	pointsConfig, found := targetsGroupConfig.GetSection("points")
	if !found {
		err = fmt.Errorf("points section not specified")
		return
	}

	pointsFromConfig, found := pointsConfig.GetSection("from")
	if found {
		fromParams, err := getPointParams(pointsFromConfig)
		if err != nil {
			return targetsGroup{}, fmt.Errorf("points:from error: %v", err)
		}

		tg.points.from = fromParams
	}

	pointsToConfig, found := pointsConfig.GetSection("to")

	var toParams pointParams

	if found {
		toParams, err = getPointParams(pointsToConfig)
		if err != nil {
			return targetsGroup{}, fmt.Errorf("points:to error: %v", err)
		}

		tg.points.to = toParams
	}

	return
}

// Получить параметры сервера передачи или получения данных.
func getPointParams(sectionConfig config.Configuration) (pointParams pointParams, err error) {
	sshParams, err := getSshParams(sectionConfig)
	if err != nil {
		return
	}

	dbConnectionConfig, _ := sectionConfig.GetSection("db_connection")

	dbParams, err := getDbParams(dbConnectionConfig, sshParams)
	if err != nil {
		return
	}

	execCommands, err := getExecCommands(sectionConfig)
	if err != nil {
		return
	}

	dumpPath, _ := sectionConfig.GetString("dump_path")

	pointParams.SSHParams = sshParams
	pointParams.DBParams = dbParams
	pointParams.DumpPath = dumpPath
	pointParams.ExecCommands = execCommands

	return
}

// Получить параметры SSH-соединения.
func getSshParams(sectionConfig config.Configuration) (sshParams ssh.SSHParams, err error) {
	sshSectionConfig, found := sectionConfig.GetSection("ssh_params")
	if !found {
		return sshParams, err
	}

	host, _ := sshSectionConfig.GetString("host")
	user, _ := sshSectionConfig.GetString("user")

	portFloat, _ := sshSectionConfig.GetFloat("port")

	var port string
	if portFloat == 0 {
		port = ""
	} else {
		port = fmt.Sprintf("%g", portFloat)
	}

	if (host != "" || port != "" || user != "") && (host == "" || port == "" || user == "") {
		err = fmt.Errorf("wrong ssh params")
		return
	}

	if host == "" {
		return
	}

	sshParams.Host = host
	sshParams.Port = port
	sshParams.User = user

	return
}

// Получить параметры БД.
func getDbParams(sectionConfig config.Configuration, sshParams ssh.SSHParams) (dbParams DbParams, err error) {
	if sectionConfig == nil {
		return
	}

	envName, _ := sectionConfig.GetString("params:db_name")
	envUser, _ := sectionConfig.GetString("params:db_user")
	envPassword, _ := sectionConfig.GetString("params:db_password")

	envPath, found := sectionConfig.GetString("from_env_file")
	if !found {
		dbParams.Name = envName
		dbParams.User = envUser
		dbParams.Password = envPassword

		return
	}

	var envContent string

	if sshParams.Host != "" {
		client, err := sshParams.GetClient()
		if err != nil {
			return dbParams, err
		}
		defer client.Close()

		envContent, err = files.ReadRemoteFile(client, envPath)
		if err != nil {
			return dbParams, fmt.Errorf("failed read env: %s error: %v", envPath, err)
		}

	} else {
		envContentBytes, err := os.ReadFile(envPath)
		if err != nil {
			return dbParams, err
		}

		envContent = string(envContentBytes)
	}

	envTargetParams := []string{envName, envUser, envPassword}
	envParams, err := files.GetEnvValues(envTargetParams, envContent)
	if err != nil {
		return
	}

	dbParams.Name = envParams[0]
	dbParams.User = envParams[1]
	dbParams.Password = envParams[2]

	if dbParams.Password == "false" {
		dbParams.Password = ""
	}

	return
}

// Получить SQL и SHELL команды  для выполнения в конце скрипта.
func getExecCommands(sectionConfig config.Configuration) (execCommands execCommands, err error) {
	execCommandsSection, found := sectionConfig.GetSection("exec")
	if !found {
		return
	}

	sqlCommandsRaw, found := execCommandsSection.GetArray("sql")

	if found {
		sqlCommands, err := getCommands(sqlCommandsRaw)
		if err != nil {
			return execCommands, err
		}

		execCommands.sql = sqlCommands
	}

	shellCommandsRaw, found := execCommandsSection.GetArray("shell")

	if found {
		shellCommands, err := getCommands(shellCommandsRaw)
		if err != nil {
			return execCommands, err
		}

		execCommands.shell = shellCommands
	}

	return
}

// Получить список команд.
func getCommands(sqlCommandsRaw []interface{}) (commands []string, error error) {
	for _, cmd := range sqlCommandsRaw {
		if str, ok := cmd.(string); ok {
			commands = append(commands, str)
		} else {
			return commands, fmt.Errorf("command %v is not string", cmd)
		}
	}

	return
}

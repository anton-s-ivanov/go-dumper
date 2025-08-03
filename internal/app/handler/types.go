package handler

import "update-test_server-db/internal/utils/ssh"

type targetsGroup struct {
	db_type string
	points  points
}

type points struct {
	from pointParams
	to   pointParams
}

type pointParams struct {
	SSHParams    ssh.SSHParams
	DBParams     DbParams
	DumpPath     string
	ExecCommands execCommands
}
type DbParams struct {
	Name     string
	User     string
	Password string
}

type execCommands struct {
	sql   []string
	shell []string
}

type scriptResultType struct {
	makeDump     bool
	moveFile     bool
	importDump   bool
	commandsExec bool
}

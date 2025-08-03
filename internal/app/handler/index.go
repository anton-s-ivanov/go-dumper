package handler

import (
	"fmt"
	"sync"
	"update-test_server-db/internal/utils/config"
	"update-test_server-db/internal/utils/logging"
)

var appCfg config.Configuration
var appLogger logging.Logger

// Начать выполнение срипта.
func Handle(cfg config.Configuration, logger logging.Logger) {
	appCfg = cfg
	appLogger = logger

	targets, found := appCfg.GetSection("targets")

	if !found {
		appLogger.Panic("Failed get targets")
	} else {
		processTargets(targets)
	}
}

// Получить группы серверов отправки - получения данных.
func processTargets(targets config.Configuration) {
	targetsMap := targets.GetMap()

	var wg sync.WaitGroup
	for targetName := range targetsMap {
		wg.Add(1)

		go func() {
			defer wg.Done()
			var scriptResult scriptResultType

			targetsGroupConfig, _ := appCfg.GetSection("targets:" + targetName)

			tg, err := NewTargetsGroup(targetsGroupConfig)

			if err != nil {
				appLogger.Warnf("target: %s error: %v | scriptResult: %#v", targetName, err, scriptResult)
			} else {
				err = pipeline(tg, &scriptResult)
				if err != nil {
					appLogger.Warnf("target: %s, error: %v | scriptResult: %#v", targetName, err, scriptResult)
				} else {
					appLogger.Infof("%s: done success. | scriptResult: %#v", targetName, scriptResult)
				}
			}
		}()
	}

	wg.Wait()
}

// Выполнить пайплайн для каждой группы серверов отправки - получения данных.
func pipeline(tg targetsGroup, scriptResult *scriptResultType) (err error) {
	err, done := makeDump(tg.points.from, tg.db_type)
	if err != nil {
		return fmt.Errorf("makeDump error: %v", err)
	}
	scriptResult.makeDump = done

	err, done = moveFile(tg.points)
	if err != nil {
		return fmt.Errorf("moveFile error: %v", err)
	}
	scriptResult.moveFile = done

	err, done = importDump(tg.points.to, tg.db_type)
	if err != nil {
		return fmt.Errorf("importDump error: %v", err)
	}
	scriptResult.importDump = done

	err, done = execAfterImport(tg.points.to, tg.db_type)
	if err != nil {
		return fmt.Errorf("execAfterImport error: %v", err)
	}
	scriptResult.commandsExec = done

	return
}

package config

const ConfigFile = "config.json"

type Configuration interface {
	GetString(name string) (configValue string, found bool)
	GetInt(name string) (configValue int, found bool)
	GetBool(name string) (configValue bool, found bool)
	GetFloat(name string) (configValue float64, found bool)
	GetArray(name string) (configValue []interface{}, found bool)
	GetMap() (configValue map[string]interface{})

	GetStringDefault(name, defVal string) (configValue string)
	GetIntDefault(name string, defVal int) (configValue int)
	GetBoolDefault(name string, defVal bool) (configValue bool)
	GetFloatDefault(name string, defVal float64) (configValue float64)

	GetSection(sectionName string) (section Configuration, found bool)
}

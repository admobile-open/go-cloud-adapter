package config

var (
	envMap = make(map[string]string)
)

func GetEnv(key string) string {
	value, ok := envMap[key]
	if ok {
		return value
	}
	return exampleEnvMap[key]
}

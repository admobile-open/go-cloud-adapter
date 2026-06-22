package config

var (
	exampleEnvMap = make(map[string]string)
)

func init() {
	// 日志服务配置
	exampleEnvMap["log_service_provider"] = "aliyun" // aliyun or volc

	// 阿里云SLS配置
	exampleEnvMap["sls_region"] = ""
	exampleEnvMap["sls_endpoint"] = ""
	exampleEnvMap["sls_key"] = ""
	exampleEnvMap["sls_secret"] = ""
	exampleEnvMap["sls_project"] = ""
	exampleEnvMap["sls_logstore"] = ""

	// 火山云TLS配置
	exampleEnvMap["tls_region"] = ""
	exampleEnvMap["tls_endpoint"] = ""
	exampleEnvMap["tls_key"] = ""
	exampleEnvMap["tls_secret"] = ""
	exampleEnvMap["tls_project"] = ""
	exampleEnvMap["tls_topic"] = ""

	// 对象存储服务配置
	exampleEnvMap["storage_service_provider"] = "aliyun" // aliyun or volc

	// 阿里云 OSS
	exampleEnvMap["oss_access_key_id"] = ""
	exampleEnvMap["oss_access_key_secret"] = ""
	exampleEnvMap["oss_region"] = ""
	exampleEnvMap["oss_endpoint"] = ""
	exampleEnvMap["oss_bucket"] = ""
	exampleEnvMap["oss_dir"] = ""

	// 火山云 TOS
	exampleEnvMap["tos_access_key_id"] = ""
	exampleEnvMap["tos_access_key_secret"] = ""
	exampleEnvMap["tos_region"] = ""
	exampleEnvMap["tos_endpoint"] = ""
	exampleEnvMap["tos_bucket"] = ""
	exampleEnvMap["tos_dir"] = ""
}

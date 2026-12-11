package cpa

const (
	cpaManagementServerIDEndpoint            = "/v8/management/server/server-id"
	cpaManagementCredentialsEndpoint         = "/v8/management/credentials"
	cpaManagementCredentialsDownloadEndpoint = "/v8/management/credentials/download"
	cpaManagementCredentialsStatusEndpoint   = "/v8/management/credentials/status"
	cpaManagementCredentialsFieldsEndpoint   = "/v8/management/credentials/fields"
	cpaManagementAPIKeysEndpoint             = "/v8/management/config/access/api-keys"
	// cpaManagementAPIKeysWriteEndpoint 保留 v0 写接口：CPA v8 仍注册它，并提供单键 PATCH old→new 与 DELETE ?value= 语义。
	cpaManagementAPIKeysWriteEndpoint        = "/v0/management/api-keys"
	cpaManagementVertexAPIKeyEndpoint        = "/v8/management/config/api-keys/vertex"
	cpaManagementGeminiAPIKeyEndpoint        = "/v8/management/config/api-keys/gemini"
	cpaManagementCodexAPIKeyEndpoint         = "/v8/management/config/api-keys/codex"
	cpaManagementClaudeAPIKeyEndpoint        = "/v8/management/config/api-keys/claude"
	cpaManagementMetaAPIKeyEndpoint          = "/v8/management/config/api-keys/meta"
	cpaManagementOpenAICompatibilityEndpoint = "/v8/management/config/api-keys/openai-compatibility"
	cpaManagementUsageQueueEndpoint          = "/v8/management/observability/usage/queue"
	cpaManagementAPICallEndpoint             = "/v8/management/requests/api-call"
	cpaManagementResetQuotaEndpoint          = "/v8/management/routing/cooldown/reset"
	cpaManagementRequestLogByIDEndpoint      = "/v8/management/observability/logs/requests"
	cpaModelsEndpoint                        = "/v1/models"

	cpaManagementRedisNetwork       = "tcp"
	ManagementRedisDefaultPort      = "8317"
	ManagementRedisAuthCommand      = "AUTH"
	ManagementRedisPopCommand       = "LPOP"
	ManagementRedisSubscribeCommand = "SUBSCRIBE"
	ManagementUsageQueueKey         = "usage"
	ManagementUsageLegacyQueueKey   = "queue"
	ManagementUsageSubscribeChannel = "usage"
	// ManagementErrorsSubscribeChannel 是 CPA 只广播、不提供 LPOP 补偿的凭证错误 channel。
	ManagementErrorsSubscribeChannel = "errors"
	ManagementUsageQueueMaxBatchSize = 10000
)

const (
	// cpaManagementInteractionsAPIKeyEndpoint 只读取 Gemini Interactions metadata，不参与 usage 拉取。
	cpaManagementInteractionsAPIKeyEndpoint = "/v8/management/config/api-keys/interactions"
	// cpaManagementXAIAPIKeyEndpoint 只读取 xAI API Key metadata，不改变现有 xAI OAuth 或 quota 路径。
	cpaManagementXAIAPIKeyEndpoint = "/v8/management/config/api-keys/xai"

	// key-model-access 插件管理接口（LTbinglingfeng/key-model-access，v0 管理路由）。
	cpaManagementPluginsEndpoint                   = "/v0/management/plugins"
	cpaManagementKeyModelAccessStatusEndpoint      = "/v0/management/plugins/key-model-access/status"
	cpaManagementKeyModelAccessModelsEndpoint      = "/v0/management/plugins/key-model-access/models"
	cpaManagementKeyModelAccessPoliciesEndpoint    = "/v0/management/plugins/key-model-access/policies"
	cpaManagementKeyModelAccessReloadEndpoint      = "/v0/management/plugins/key-model-access/reload"
	cpaManagementKeyModelAccessInitStorageEndpoint = "/v0/management/plugins/key-model-access/initialize-storage"
	cpaManagementKeyModelAccessConfigEndpoint      = "/v0/management/plugins/key-model-access/config"
)

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	rpcutil "github.com/alibabacloud-go/tea-rpc-utils/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	antchainutil "github.com/antchain-openapi-sdk-go/antchain-util/service"
	"io"
)

// Description:
//
// Model for initing client
type Config struct {
	// accesskey id
	AccessKeyId *string `json:"accessKeyId,omitempty" xml:"accessKeyId,omitempty"`
	// accesskey secret
	AccessKeySecret *string `json:"accessKeySecret,omitempty" xml:"accessKeySecret,omitempty"`
	// security token
	SecurityToken *string `json:"securityToken,omitempty" xml:"securityToken,omitempty"`
	// http protocol
	//
	// example:
	//
	// http
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// read timeout
	//
	// example:
	//
	// 10
	ReadTimeout *int `json:"readTimeout,omitempty" xml:"readTimeout,omitempty"`
	// connect timeout
	//
	// example:
	//
	// 10
	ConnectTimeout *int `json:"connectTimeout,omitempty" xml:"connectTimeout,omitempty"`
	// http proxy
	//
	// example:
	//
	// http://localhost
	HttpProxy *string `json:"httpProxy,omitempty" xml:"httpProxy,omitempty"`
	// https proxy
	//
	// example:
	//
	// https://localhost
	HttpsProxy *string `json:"httpsProxy,omitempty" xml:"httpsProxy,omitempty"`
	// endpoint
	//
	// example:
	//
	// cs.aliyuncs.com
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// proxy white list
	//
	// example:
	//
	// http://localhost
	NoProxy *string `json:"noProxy,omitempty" xml:"noProxy,omitempty"`
	// max idle conns
	//
	// example:
	//
	// 3
	MaxIdleConns *int `json:"maxIdleConns,omitempty" xml:"maxIdleConns,omitempty"`
	// user agent
	//
	// example:
	//
	// Alibabacloud/1
	UserAgent *string `json:"userAgent,omitempty" xml:"userAgent,omitempty"`
	// socks5 proxy
	Socks5Proxy *string `json:"socks5Proxy,omitempty" xml:"socks5Proxy,omitempty"`
	// socks5 network
	//
	// example:
	//
	// TCP
	Socks5NetWork *string `json:"socks5NetWork,omitempty" xml:"socks5NetWork,omitempty"`
	// 长链接最大空闲时长
	MaxIdleTimeMillis *int `json:"maxIdleTimeMillis,omitempty" xml:"maxIdleTimeMillis,omitempty"`
	// 长链接最大连接时长
	KeepAliveDurationMillis *int `json:"keepAliveDurationMillis,omitempty" xml:"keepAliveDurationMillis,omitempty"`
	// 最大连接数（长链接最大总数）
	MaxRequests *int `json:"maxRequests,omitempty" xml:"maxRequests,omitempty"`
	// 每个目标主机的最大连接数（分主机域名的长链接最大总数
	MaxRequestsPerHost *int `json:"maxRequestsPerHost,omitempty" xml:"maxRequestsPerHost,omitempty"`
}

func (s Config) String() string {
	return tea.Prettify(s)
}

func (s Config) GoString() string {
	return s.String()
}

func (s *Config) SetAccessKeyId(v string) *Config {
	s.AccessKeyId = &v
	return s
}

func (s *Config) SetAccessKeySecret(v string) *Config {
	s.AccessKeySecret = &v
	return s
}

func (s *Config) SetSecurityToken(v string) *Config {
	s.SecurityToken = &v
	return s
}

func (s *Config) SetProtocol(v string) *Config {
	s.Protocol = &v
	return s
}

func (s *Config) SetReadTimeout(v int) *Config {
	s.ReadTimeout = &v
	return s
}

func (s *Config) SetConnectTimeout(v int) *Config {
	s.ConnectTimeout = &v
	return s
}

func (s *Config) SetHttpProxy(v string) *Config {
	s.HttpProxy = &v
	return s
}

func (s *Config) SetHttpsProxy(v string) *Config {
	s.HttpsProxy = &v
	return s
}

func (s *Config) SetEndpoint(v string) *Config {
	s.Endpoint = &v
	return s
}

func (s *Config) SetNoProxy(v string) *Config {
	s.NoProxy = &v
	return s
}

func (s *Config) SetMaxIdleConns(v int) *Config {
	s.MaxIdleConns = &v
	return s
}

func (s *Config) SetUserAgent(v string) *Config {
	s.UserAgent = &v
	return s
}

func (s *Config) SetSocks5Proxy(v string) *Config {
	s.Socks5Proxy = &v
	return s
}

func (s *Config) SetSocks5NetWork(v string) *Config {
	s.Socks5NetWork = &v
	return s
}

func (s *Config) SetMaxIdleTimeMillis(v int) *Config {
	s.MaxIdleTimeMillis = &v
	return s
}

func (s *Config) SetKeepAliveDurationMillis(v int) *Config {
	s.KeepAliveDurationMillis = &v
	return s
}

func (s *Config) SetMaxRequests(v int) *Config {
	s.MaxRequests = &v
	return s
}

func (s *Config) SetMaxRequestsPerHost(v int) *Config {
	s.MaxRequestsPerHost = &v
	return s
}

// 版本范围边界定义
type Bound struct {
	// 边界版本号；eKYT 范围匹配要求使用 x.y.z 数字版本格式。
	// example:
	//
	// 1.0.0
	VersionNo *string `json:"version_no,omitempty" xml:"version_no,omitempty"`
	// 是否包含该边界；true 表示闭区间，false 表示开区间。
	// example:
	//
	// true
	Inclusive *bool `json:"inclusive,omitempty" xml:"inclusive,omitempty"`
}

func (s Bound) String() string {
	return tea.Prettify(s)
}

func (s Bound) GoString() string {
	return s.String()
}

func (s *Bound) SetVersionNo(v string) *Bound {
	s.VersionNo = &v
	return s
}

func (s *Bound) SetInclusive(v bool) *Bound {
	s.Inclusive = &v
	return s
}

// 结构化版本谓词
type ContinuousOtaVersionPredicate struct {
	// 匹配类型：ANY、EXACT 或 RANGE；非 eKYT 模块仅支持 ANY 和 EXACT。
	// example:
	//
	// ANY
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// 精确匹配的版本号，仅在 type 为 EXACT 时使用。
	// example:
	//
	// 1.0.0
	ExactVersionNo *string `json:"exact_version_no,omitempty" xml:"exact_version_no,omitempty"`
	// 版本范围下界，仅在 type 为 RANGE 时使用。
	// example:
	//
	// undefined
	Lower *Bound `json:"lower,omitempty" xml:"lower,omitempty"`
	// 版本范围上界，仅在 type 为 RANGE 时使用。
	// example:
	//
	// undefined
	Upper *Bound `json:"upper,omitempty" xml:"upper,omitempty"`
}

func (s ContinuousOtaVersionPredicate) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaVersionPredicate) GoString() string {
	return s.String()
}

func (s *ContinuousOtaVersionPredicate) SetType(v string) *ContinuousOtaVersionPredicate {
	s.Type = &v
	return s
}

func (s *ContinuousOtaVersionPredicate) SetExactVersionNo(v string) *ContinuousOtaVersionPredicate {
	s.ExactVersionNo = &v
	return s
}

func (s *ContinuousOtaVersionPredicate) SetLower(v *Bound) *ContinuousOtaVersionPredicate {
	s.Lower = v
	return s
}

func (s *ContinuousOtaVersionPredicate) SetUpper(v *Bound) *ContinuousOtaVersionPredicate {
	s.Upper = v
	return s
}

// iot平台权限数据
type IotBasicPermissionData struct {
	// 权限编码
	// example:
	//
	// ADD_DEVICE
	PermissionCode *string `json:"permission_code,omitempty" xml:"permission_code,omitempty" require:"true"`
	// 权限名称
	// example:
	//
	// 注册设备
	PermissionName *string `json:"permission_name,omitempty" xml:"permission_name,omitempty" require:"true"`
	// 权限内容
	// example:
	//
	// 权限内容
	PermissionData *string `json:"permission_data,omitempty" xml:"permission_data,omitempty" require:"true"`
	// 权限类型
	// example:
	//
	// 权限类型
	PermissionType *string `json:"permission_type,omitempty" xml:"permission_type,omitempty" require:"true"`
	// 权限模块
	// example:
	//
	// 权限模块
	Module *string `json:"module,omitempty" xml:"module,omitempty" require:"true"`
}

func (s IotBasicPermissionData) String() string {
	return tea.Prettify(s)
}

func (s IotBasicPermissionData) GoString() string {
	return s.String()
}

func (s *IotBasicPermissionData) SetPermissionCode(v string) *IotBasicPermissionData {
	s.PermissionCode = &v
	return s
}

func (s *IotBasicPermissionData) SetPermissionName(v string) *IotBasicPermissionData {
	s.PermissionName = &v
	return s
}

func (s *IotBasicPermissionData) SetPermissionData(v string) *IotBasicPermissionData {
	s.PermissionData = &v
	return s
}

func (s *IotBasicPermissionData) SetPermissionType(v string) *IotBasicPermissionData {
	s.PermissionType = &v
	return s
}

func (s *IotBasicPermissionData) SetModule(v string) *IotBasicPermissionData {
	s.Module = &v
	return s
}

// OTA 连续推送规则响应
type ContinuousOtaOpenApiRuleResponse struct {
	// 规则 ID
	// example:
	//
	// 735103937447464960
	RuleId *string `json:"rule_id,omitempty" xml:"rule_id,omitempty"`
	// 规则在请求列表中的位置
	// example:
	//
	// 规则在请求列表中的位置
	RequestIndex *string `json:"request_index,omitempty" xml:"request_index,omitempty"`
	// 规则乐观锁版本号
	// example:
	//
	// 规则乐观锁版本号
	LockVersion *string `json:"lock_version,omitempty" xml:"lock_version,omitempty"`
	// 触发连续推送规则的设备上报模块名
	// example:
	//
	// BLE
	TriggerModuleName *string `json:"trigger_module_name,omitempty" xml:"trigger_module_name,omitempty"`
	// 结构化版本谓词
	// example:
	//
	// undefined
	VersionPredicate *ContinuousOtaVersionPredicate `json:"version_predicate,omitempty" xml:"version_predicate,omitempty"`
	// 服务端规范化版本谓词后生成的摘要
	// example:
	//
	// 服务端规范化版本谓词后生成的摘要
	PredicateHash *string `json:"predicate_hash,omitempty" xml:"predicate_hash,omitempty"`
	// 规则命中后需要升级的目标固件 ID
	// example:
	//
	// 规则命中后需要升级的目标固件 ID
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// 目标固件模块名
	// example:
	//
	// 目标固件模块名
	TargetModuleName *string `json:"target_module_name,omitempty" xml:"target_module_name,omitempty"`
	// 目标固件版本号
	// example:
	//
	// 目标固件版本号
	TargetVersionNo *string `json:"target_version_no,omitempty" xml:"target_version_no,omitempty"`
	// 目标设备选择类型
	// example:
	//
	// 目标设备选择类型
	TargetSelection *string `json:"target_selection,omitempty" xml:"target_selection,omitempty"`
	// 规则执行通道
	// example:
	//
	// 规则执行通道
	ExecutionChannel *string `json:"execution_channel,omitempty" xml:"execution_channel,omitempty"`
	// OTA 升级模式
	// example:
	//
	// OTA 升级模式
	UpgradeMode *string `json:"upgrade_mode,omitempty" xml:"upgrade_mode,omitempty"`
	// 是否主动推送升级
	// example:
	//
	// 是否主动推送升级
	NeedPush *bool `json:"need_push,omitempty" xml:"need_push,omitempty"`
	// 是否需要设备确认
	// example:
	//
	// 是否需要设备确认
	NeedConfirm *bool `json:"need_confirm,omitempty" xml:"need_confirm,omitempty"`
	// 失败重试次数
	// example:
	//
	// 失败重试次数
	RetryCount *string `json:"retry_count,omitempty" xml:"retry_count,omitempty"`
	// 重试间隔
	// example:
	//
	// 重试间隔
	RetryInterval *string `json:"retry_interval,omitempty" xml:"retry_interval,omitempty"`
	// 单次升级超时时间
	// example:
	//
	// 单次升级超时时间
	TimeoutInMinutes *string `json:"timeout_in_minutes,omitempty" xml:"timeout_in_minutes,omitempty"`
	// 规则命中后的延迟执行时间
	// example:
	//
	// 规则命中后的延迟执行时间
	DelayInSeconds *string `json:"delay_in_seconds,omitempty" xml:"delay_in_seconds,omitempty"`
	// 规则是否启用
	// example:
	//
	// 规则是否启用
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 规则设备范围
	// example:
	//
	// 规则设备范围
	DeviceScopeType *string `json:"device_scope_type,omitempty" xml:"device_scope_type,omitempty"`
	// 规则生命周期状态
	// example:
	//
	// 规则生命周期状态
	LifecycleStatus *string `json:"lifecycle_status,omitempty" xml:"lifecycle_status,omitempty"`
	// 规则创建来源
	// example:
	//
	// 规则创建来源
	CreationSource *string `json:"creation_source,omitempty" xml:"creation_source,omitempty"`
	// 规则创建来源说明
	// example:
	//
	// 规则创建来源说明
	CreationSourceDescription *string `json:"creation_source_description,omitempty" xml:"creation_source_description,omitempty"`
	// 自动建批接口的幂等请求号
	// example:
	//
	// 自动建批接口的幂等请求号
	CreateRequestId *string `json:"create_request_id,omitempty" xml:"create_request_id,omitempty"`
}

func (s ContinuousOtaOpenApiRuleResponse) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaOpenApiRuleResponse) GoString() string {
	return s.String()
}

func (s *ContinuousOtaOpenApiRuleResponse) SetRuleId(v string) *ContinuousOtaOpenApiRuleResponse {
	s.RuleId = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetRequestIndex(v string) *ContinuousOtaOpenApiRuleResponse {
	s.RequestIndex = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetLockVersion(v string) *ContinuousOtaOpenApiRuleResponse {
	s.LockVersion = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetTriggerModuleName(v string) *ContinuousOtaOpenApiRuleResponse {
	s.TriggerModuleName = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetVersionPredicate(v *ContinuousOtaVersionPredicate) *ContinuousOtaOpenApiRuleResponse {
	s.VersionPredicate = v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetPredicateHash(v string) *ContinuousOtaOpenApiRuleResponse {
	s.PredicateHash = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetFirmwareId(v string) *ContinuousOtaOpenApiRuleResponse {
	s.FirmwareId = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetTargetModuleName(v string) *ContinuousOtaOpenApiRuleResponse {
	s.TargetModuleName = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetTargetVersionNo(v string) *ContinuousOtaOpenApiRuleResponse {
	s.TargetVersionNo = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetTargetSelection(v string) *ContinuousOtaOpenApiRuleResponse {
	s.TargetSelection = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetExecutionChannel(v string) *ContinuousOtaOpenApiRuleResponse {
	s.ExecutionChannel = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetUpgradeMode(v string) *ContinuousOtaOpenApiRuleResponse {
	s.UpgradeMode = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetNeedPush(v bool) *ContinuousOtaOpenApiRuleResponse {
	s.NeedPush = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetNeedConfirm(v bool) *ContinuousOtaOpenApiRuleResponse {
	s.NeedConfirm = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetRetryCount(v string) *ContinuousOtaOpenApiRuleResponse {
	s.RetryCount = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetRetryInterval(v string) *ContinuousOtaOpenApiRuleResponse {
	s.RetryInterval = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetTimeoutInMinutes(v string) *ContinuousOtaOpenApiRuleResponse {
	s.TimeoutInMinutes = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetDelayInSeconds(v string) *ContinuousOtaOpenApiRuleResponse {
	s.DelayInSeconds = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetEnabled(v bool) *ContinuousOtaOpenApiRuleResponse {
	s.Enabled = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetDeviceScopeType(v string) *ContinuousOtaOpenApiRuleResponse {
	s.DeviceScopeType = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetLifecycleStatus(v string) *ContinuousOtaOpenApiRuleResponse {
	s.LifecycleStatus = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetCreationSource(v string) *ContinuousOtaOpenApiRuleResponse {
	s.CreationSource = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetCreationSourceDescription(v string) *ContinuousOtaOpenApiRuleResponse {
	s.CreationSourceDescription = &v
	return s
}

func (s *ContinuousOtaOpenApiRuleResponse) SetCreateRequestId(v string) *ContinuousOtaOpenApiRuleResponse {
	s.CreateRequestId = &v
	return s
}

// Agent MCP 工具服务配置：含工具白名单与审批声明（R2 授权流，approval_* 三字段缺省走服务端 fail-closed 安全缺省）
type McpInfo struct {
	// mcp名字
	// example:
	//
	// undefined
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 协议类型：STREAM_HTTP / SSE / STDIO（大小写不敏感）
	// example:
	//
	// STREAM_HTTP
	Transport *string `json:"transport,omitempty" xml:"transport,omitempty" require:"true"`
	// 协议地址
	// example:
	//
	// undefined
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// 请求头键值对 JSON 字符串，可含鉴权密钥
	// example:
	//
	// undefined
	Headers *string `json:"headers,omitempty" xml:"headers,omitempty"`
	// mcp 幂等标识（agent.detail 回传值，编辑复用）
	// example:
	//
	// undefined
	McpId *string `json:"mcp_id,omitempty" xml:"mcp_id,omitempty" require:"true"`
	// 工具名白名单：只列出的工具暴露给 LLM，至少 1 个
	// example:
	//
	// undefined
	Tools []*string `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
	// 该 MCP 的工具默认是否需要用户审批确认（R2 授权流）；缺省按服务端安全缺省 true
	// example:
	//
	// undefined
	ApprovalRequired *bool `json:"approval_required,omitempty" xml:"approval_required,omitempty"`
	// 免审批工具名名单：无需用户确认直接执行；缺省空（全部按 approval_required 判定）
	// example:
	//
	// undefined
	ApprovalExemptTools []*string `json:"approval_exempt_tools,omitempty" xml:"approval_exempt_tools,omitempty" type:"Repeated"`
	// 审批交互开关：true 时需审批工具经 INTERACTION_REQUIRED→DECIDE 用户确认；false 时需审批工具不派发（fail-closed）
	// example:
	//
	// undefined
	ApprovalEnabled *bool `json:"approval_enabled,omitempty" xml:"approval_enabled,omitempty"`
}

func (s McpInfo) String() string {
	return tea.Prettify(s)
}

func (s McpInfo) GoString() string {
	return s.String()
}

func (s *McpInfo) SetName(v string) *McpInfo {
	s.Name = &v
	return s
}

func (s *McpInfo) SetTransport(v string) *McpInfo {
	s.Transport = &v
	return s
}

func (s *McpInfo) SetEndpoint(v string) *McpInfo {
	s.Endpoint = &v
	return s
}

func (s *McpInfo) SetHeaders(v string) *McpInfo {
	s.Headers = &v
	return s
}

func (s *McpInfo) SetMcpId(v string) *McpInfo {
	s.McpId = &v
	return s
}

func (s *McpInfo) SetTools(v []*string) *McpInfo {
	s.Tools = v
	return s
}

func (s *McpInfo) SetApprovalRequired(v bool) *McpInfo {
	s.ApprovalRequired = &v
	return s
}

func (s *McpInfo) SetApprovalExemptTools(v []*string) *McpInfo {
	s.ApprovalExemptTools = v
	return s
}

func (s *McpInfo) SetApprovalEnabled(v bool) *McpInfo {
	s.ApprovalEnabled = &v
	return s
}

// 资源定位信息
type BaiResourceLocation struct {
	// 资源定位类型
	// HTTP_URL：资源url
	// STRING_BASE64：资源base64字符串（不带base64头部）
	// example:
	//
	// HTTP_URL, STRING_BASE64
	LocationType *string `json:"location_type,omitempty" xml:"location_type,omitempty" require:"true"`
	// 资源定位值
	// example:
	//
	// abc
	LocationValue *string `json:"location_value,omitempty" xml:"location_value,omitempty" require:"true"`
}

func (s BaiResourceLocation) String() string {
	return tea.Prettify(s)
}

func (s BaiResourceLocation) GoString() string {
	return s.String()
}

func (s *BaiResourceLocation) SetLocationType(v string) *BaiResourceLocation {
	s.LocationType = &v
	return s
}

func (s *BaiResourceLocation) SetLocationValue(v string) *BaiResourceLocation {
	s.LocationValue = &v
	return s
}

// 语音参数（I-0133）
type OpenApiVoiceParameters struct {
	// 未确证规范映射/默认为null，不把SDK rate默认当规范已生效
	// example:
	//
	// undefined
	Speed *int64 `json:"speed,omitempty" xml:"speed,omitempty" require:"true"`
	// 未确证为null；SDK pitchRate默认1不等于半音0
	// example:
	//
	// undefined
	Pitch *int64 `json:"pitch,omitempty" xml:"pitch,omitempty" require:"true"`
	// Cosyvoice原应用默认100；其他未确证默认null
	// example:
	//
	// undefined
	Volume *int64 `json:"volume,omitempty" xml:"volume,omitempty" require:"true"`
}

func (s OpenApiVoiceParameters) String() string {
	return tea.Prettify(s)
}

func (s OpenApiVoiceParameters) GoString() string {
	return s.String()
}

func (s *OpenApiVoiceParameters) SetSpeed(v int64) *OpenApiVoiceParameters {
	s.Speed = &v
	return s
}

func (s *OpenApiVoiceParameters) SetPitch(v int64) *OpenApiVoiceParameters {
	s.Pitch = &v
	return s
}

func (s *OpenApiVoiceParameters) SetVolume(v int64) *OpenApiVoiceParameters {
	s.Volume = &v
	return s
}

// skill信息
type SkillInfo struct {
	// skill名称
	// example:
	//
	// xxx
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 版本
	// example:
	//
	// 1.2
	Version *string `json:"version,omitempty" xml:"version,omitempty" require:"true"`
	// oss地址
	// example:
	//
	// url
	Url *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	// skillId
	// example:
	//
	// 11223344556778899
	SkillId *string `json:"skill_id,omitempty" xml:"skill_id,omitempty" require:"true"`
}

func (s SkillInfo) String() string {
	return tea.Prettify(s)
}

func (s SkillInfo) GoString() string {
	return s.String()
}

func (s *SkillInfo) SetName(v string) *SkillInfo {
	s.Name = &v
	return s
}

func (s *SkillInfo) SetVersion(v string) *SkillInfo {
	s.Version = &v
	return s
}

func (s *SkillInfo) SetUrl(v string) *SkillInfo {
	s.Url = &v
	return s
}

func (s *SkillInfo) SetSkillId(v string) *SkillInfo {
	s.SkillId = &v
	return s
}

// Turn 级 token 汇总（首段与所有续接之和）；推理/缓存分项仅在可确认时返回
type TurnUsageTotal struct {
	// 输入 token 合计
	// example:
	//
	// undefined
	InputTokens *int64 `json:"input_tokens,omitempty" xml:"input_tokens,omitempty" require:"true"`
	// 输出 token 合计
	// example:
	//
	// undefined
	OutputTokens *int64 `json:"output_tokens,omitempty" xml:"output_tokens,omitempty" require:"true"`
	// token 总量合计
	// example:
	//
	// undefined
	TotalTokens *int64 `json:"total_tokens,omitempty" xml:"total_tokens,omitempty" require:"true"`
	// 推理 token；口径未知时不返回，不代表 0
	// example:
	//
	// undefined
	ReasoningTokens *int64 `json:"reasoning_tokens,omitempty" xml:"reasoning_tokens,omitempty"`
	// 缓存命中 token；口径未知时不返回
	// example:
	//
	// undefined
	CachedReadTokens *int64 `json:"cached_read_tokens,omitempty" xml:"cached_read_tokens,omitempty"`
	// 缓存写入 token；口径未知时不返回
	// example:
	//
	// undefined
	CachedWriteTokens *int64 `json:"cached_write_tokens,omitempty" xml:"cached_write_tokens,omitempty"`
}

func (s TurnUsageTotal) String() string {
	return tea.Prettify(s)
}

func (s TurnUsageTotal) GoString() string {
	return s.String()
}

func (s *TurnUsageTotal) SetInputTokens(v int64) *TurnUsageTotal {
	s.InputTokens = &v
	return s
}

func (s *TurnUsageTotal) SetOutputTokens(v int64) *TurnUsageTotal {
	s.OutputTokens = &v
	return s
}

func (s *TurnUsageTotal) SetTotalTokens(v int64) *TurnUsageTotal {
	s.TotalTokens = &v
	return s
}

func (s *TurnUsageTotal) SetReasoningTokens(v int64) *TurnUsageTotal {
	s.ReasoningTokens = &v
	return s
}

func (s *TurnUsageTotal) SetCachedReadTokens(v int64) *TurnUsageTotal {
	s.CachedReadTokens = &v
	return s
}

func (s *TurnUsageTotal) SetCachedWriteTokens(v int64) *TurnUsageTotal {
	s.CachedWriteTokens = &v
	return s
}

// sdk信息
type SdkModel struct {
	// 主键id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 修改时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 设备SDK公钥
	// example:
	//
	// MEUCIDxNwV7tXGlZ9VW19p...
	VerifyKey *string `json:"verify_key,omitempty" xml:"verify_key,omitempty" require:"true"`
	// SDK版本号
	// example:
	//
	// mqV1.0
	SdkVersionStr *string `json:"sdk_version_str,omitempty" xml:"sdk_version_str,omitempty"`
	// sdk模型
	// example:
	//
	// {"version":"1.0.0"}
	MetaModel *string `json:"meta_model,omitempty" xml:"meta_model,omitempty"`
	// 平台
	// example:
	//
	// windows
	Platform *string `json:"platform,omitempty" xml:"platform,omitempty"`
	// 公司名称
	// example:
	//
	// alipay
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty"`
}

func (s SdkModel) String() string {
	return tea.Prettify(s)
}

func (s SdkModel) GoString() string {
	return s.String()
}

func (s *SdkModel) SetId(v int64) *SdkModel {
	s.Id = &v
	return s
}

func (s *SdkModel) SetGmtCreate(v string) *SdkModel {
	s.GmtCreate = &v
	return s
}

func (s *SdkModel) SetGmtModified(v string) *SdkModel {
	s.GmtModified = &v
	return s
}

func (s *SdkModel) SetVerifyKey(v string) *SdkModel {
	s.VerifyKey = &v
	return s
}

func (s *SdkModel) SetSdkVersionStr(v string) *SdkModel {
	s.SdkVersionStr = &v
	return s
}

func (s *SdkModel) SetMetaModel(v string) *SdkModel {
	s.MetaModel = &v
	return s
}

func (s *SdkModel) SetPlatform(v string) *SdkModel {
	s.Platform = &v
	return s
}

func (s *SdkModel) SetCorpName(v string) *SdkModel {
	s.CorpName = &v
	return s
}

// ProductKey信息
type ProductKeyModel struct {
	// 主键id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 设备端ProductKey
	// example:
	//
	// DEV-0101
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 场景码
	// example:
	//
	// testScene
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 租户Id
	// example:
	//
	// testTenant
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty" require:"true"`
	// 数据模型id
	// example:
	//
	// model_001
	DataModelId *string `json:"data_model_id,omitempty" xml:"data_model_id,omitempty" require:"true"`
	// sdk前缀
	// example:
	//
	// sdk_
	SdkVersionPrefix *string `json:"sdk_version_prefix,omitempty" xml:"sdk_version_prefix,omitempty" require:"true"`
	// 制造商
	// example:
	//
	// alibaba
	Manufacturer *string `json:"manufacturer,omitempty" xml:"manufacturer,omitempty"`
	// 顾客
	// example:
	//
	// alipay
	Customer *string `json:"customer,omitempty" xml:"customer,omitempty"`
}

func (s ProductKeyModel) String() string {
	return tea.Prettify(s)
}

func (s ProductKeyModel) GoString() string {
	return s.String()
}

func (s *ProductKeyModel) SetId(v int64) *ProductKeyModel {
	s.Id = &v
	return s
}

func (s *ProductKeyModel) SetGmtCreate(v string) *ProductKeyModel {
	s.GmtCreate = &v
	return s
}

func (s *ProductKeyModel) SetGmtModified(v string) *ProductKeyModel {
	s.GmtModified = &v
	return s
}

func (s *ProductKeyModel) SetProductKey(v string) *ProductKeyModel {
	s.ProductKey = &v
	return s
}

func (s *ProductKeyModel) SetScene(v string) *ProductKeyModel {
	s.Scene = &v
	return s
}

func (s *ProductKeyModel) SetTenantName(v string) *ProductKeyModel {
	s.TenantName = &v
	return s
}

func (s *ProductKeyModel) SetDataModelId(v string) *ProductKeyModel {
	s.DataModelId = &v
	return s
}

func (s *ProductKeyModel) SetSdkVersionPrefix(v string) *ProductKeyModel {
	s.SdkVersionPrefix = &v
	return s
}

func (s *ProductKeyModel) SetManufacturer(v string) *ProductKeyModel {
	s.Manufacturer = &v
	return s
}

func (s *ProductKeyModel) SetCustomer(v string) *ProductKeyModel {
	s.Customer = &v
	return s
}

// 场景码信息
type SceneModel struct {
	// 主键id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 修改时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 场景名
	// example:
	//
	// testScene
	SceneName *string `json:"scene_name,omitempty" xml:"scene_name,omitempty" require:"true"`
	// 是否托管
	// example:
	//
	// ESCROWED
	Escrowed *string `json:"escrowed,omitempty" xml:"escrowed,omitempty"`
	// 私钥密码
	// example:
	//
	// MEUCI..
	PrivateKeyPassword *string `json:"private_key_password,omitempty" xml:"private_key_password,omitempty"`
	// 租户
	// example:
	//
	// testTenant
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty"`
	// 场景类型
	// example:
	//
	// 共享单车
	SceneType *string `json:"scene_type,omitempty" xml:"scene_type,omitempty"`
	// 是否跳过中台数据校验处理
	// example:
	//
	// true, false
	SkipPegasus *bool `json:"skip_pegasus,omitempty" xml:"skip_pegasus,omitempty"`
	// 定制数据处理类 , 使用用逗号分隔
	// example:
	//
	// XXX_GPS_PROCESSOR
	CustomerProcessor *string `json:"customer_processor,omitempty" xml:"customer_processor,omitempty"`
}

func (s SceneModel) String() string {
	return tea.Prettify(s)
}

func (s SceneModel) GoString() string {
	return s.String()
}

func (s *SceneModel) SetId(v int64) *SceneModel {
	s.Id = &v
	return s
}

func (s *SceneModel) SetGmtCreate(v string) *SceneModel {
	s.GmtCreate = &v
	return s
}

func (s *SceneModel) SetGmtModified(v string) *SceneModel {
	s.GmtModified = &v
	return s
}

func (s *SceneModel) SetSceneName(v string) *SceneModel {
	s.SceneName = &v
	return s
}

func (s *SceneModel) SetEscrowed(v string) *SceneModel {
	s.Escrowed = &v
	return s
}

func (s *SceneModel) SetPrivateKeyPassword(v string) *SceneModel {
	s.PrivateKeyPassword = &v
	return s
}

func (s *SceneModel) SetTenantName(v string) *SceneModel {
	s.TenantName = &v
	return s
}

func (s *SceneModel) SetSceneType(v string) *SceneModel {
	s.SceneType = &v
	return s
}

func (s *SceneModel) SetSkipPegasus(v bool) *SceneModel {
	s.SkipPegasus = &v
	return s
}

func (s *SceneModel) SetCustomerProcessor(v string) *SceneModel {
	s.CustomerProcessor = &v
	return s
}

// 数据校验失败返回体
type DataVerifyFailureData struct {
	// 主键id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// Alipay-0101
	// example:
	//
	// 场景码
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 设备ID
	// example:
	//
	// device_id_001
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	// 发行设备ID
	// example:
	//
	// 00202009111700539276
	DisDeviceId *string `json:"dis_device_id,omitempty" xml:"dis_device_id,omitempty"`
	// 类型：0:数据上报;1:数据完整性校验
	// example:
	//
	// 0
	Type *int64 `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// c89b65a2e3afd604977c0....
	// example:
	//
	// 公钥
	PublicKey *string `json:"public_key,omitempty" xml:"public_key,omitempty"`
	// 验签类型：0(RAW_DATA)；1(公钥格式为PEM)；2(公钥格式为DER)
	// example:
	//
	// 0
	FormatType *int64 `json:"format_type,omitempty" xml:"format_type,omitempty"`
	// 验证内容hash
	// example:
	//
	// aa5304221185b370ea84d...
	ContentId *string `json:"content_id,omitempty" xml:"content_id,omitempty"`
	// 验证内容
	// example:
	//
	// {"content":"demo",...}
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 签名
	// example:
	//
	// 9b47e12b0ddb8df...
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
	// 错误信息
	// example:
	//
	// 数据验真失败
	FailMessage *string `json:"fail_message,omitempty" xml:"fail_message,omitempty"`
	// 补充数据
	// example:
	//
	// {“DEVICE-ID”:"DEMO-001"}
	ExtraData *string `json:"extra_data,omitempty" xml:"extra_data,omitempty"`
	// 数据来源：0(普通数据上报)；1(MAAS数据上报)；2(设备业务数据上报);3(标签流转)
	// example:
	//
	// 0
	Source *int64 `json:"source,omitempty" xml:"source,omitempty"`
}

func (s DataVerifyFailureData) String() string {
	return tea.Prettify(s)
}

func (s DataVerifyFailureData) GoString() string {
	return s.String()
}

func (s *DataVerifyFailureData) SetId(v int64) *DataVerifyFailureData {
	s.Id = &v
	return s
}

func (s *DataVerifyFailureData) SetGmtCreate(v string) *DataVerifyFailureData {
	s.GmtCreate = &v
	return s
}

func (s *DataVerifyFailureData) SetScene(v string) *DataVerifyFailureData {
	s.Scene = &v
	return s
}

func (s *DataVerifyFailureData) SetDeviceId(v string) *DataVerifyFailureData {
	s.DeviceId = &v
	return s
}

func (s *DataVerifyFailureData) SetDisDeviceId(v string) *DataVerifyFailureData {
	s.DisDeviceId = &v
	return s
}

func (s *DataVerifyFailureData) SetType(v int64) *DataVerifyFailureData {
	s.Type = &v
	return s
}

func (s *DataVerifyFailureData) SetPublicKey(v string) *DataVerifyFailureData {
	s.PublicKey = &v
	return s
}

func (s *DataVerifyFailureData) SetFormatType(v int64) *DataVerifyFailureData {
	s.FormatType = &v
	return s
}

func (s *DataVerifyFailureData) SetContentId(v string) *DataVerifyFailureData {
	s.ContentId = &v
	return s
}

func (s *DataVerifyFailureData) SetContent(v string) *DataVerifyFailureData {
	s.Content = &v
	return s
}

func (s *DataVerifyFailureData) SetSignature(v string) *DataVerifyFailureData {
	s.Signature = &v
	return s
}

func (s *DataVerifyFailureData) SetFailMessage(v string) *DataVerifyFailureData {
	s.FailMessage = &v
	return s
}

func (s *DataVerifyFailureData) SetExtraData(v string) *DataVerifyFailureData {
	s.ExtraData = &v
	return s
}

func (s *DataVerifyFailureData) SetSource(v int64) *DataVerifyFailureData {
	s.Source = &v
	return s
}

// iotx时间
type TripDuration struct {
	// 时间
	// example:
	//
	// "1.2"
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
	// 时间单位
	// example:
	//
	// "h"
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty" require:"true"`
}

func (s TripDuration) String() string {
	return tea.Prettify(s)
}

func (s TripDuration) GoString() string {
	return s.String()
}

func (s *TripDuration) SetValue(v string) *TripDuration {
	s.Value = &v
	return s
}

func (s *TripDuration) SetUnit(v string) *TripDuration {
	s.Unit = &v
	return s
}

// 字典对象
type DictionaryInfoBO struct {
	// 字典key
	// example:
	//
	// key1
	Label *string `json:"label,omitempty" xml:"label,omitempty" require:"true"`
	// 字典value
	// example:
	//
	// a
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
}

func (s DictionaryInfoBO) String() string {
	return tea.Prettify(s)
}

func (s DictionaryInfoBO) GoString() string {
	return s.String()
}

func (s *DictionaryInfoBO) SetLabel(v string) *DictionaryInfoBO {
	s.Label = &v
	return s
}

func (s *DictionaryInfoBO) SetValue(v string) *DictionaryInfoBO {
	s.Value = &v
	return s
}

// 租户信息
type PermissionedTenantModel struct {
	// 主键Id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10 10:10:00
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 修改时间
	// example:
	//
	// 2018-10-10 10:10:00
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 租户名称
	// example:
	//
	// testTenant
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty" require:"true"`
	// 公司名称
	// example:
	//
	// alipay
	OrgName *string `json:"org_name,omitempty" xml:"org_name,omitempty" require:"true"`
	// 租户所有人标识
	// example:
	//
	// alipay
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// 网关私钥
	// example:
	//
	// MEUCIDxNw...
	GatewayPrivateKey *string `json:"gateway_private_key,omitempty" xml:"gateway_private_key,omitempty"`
	// 网关公钥
	// example:
	//
	// MEUCID...
	GatewayPublicKey *string `json:"gateway_public_key,omitempty" xml:"gateway_public_key,omitempty"`
}

func (s PermissionedTenantModel) String() string {
	return tea.Prettify(s)
}

func (s PermissionedTenantModel) GoString() string {
	return s.String()
}

func (s *PermissionedTenantModel) SetId(v int64) *PermissionedTenantModel {
	s.Id = &v
	return s
}

func (s *PermissionedTenantModel) SetGmtCreate(v string) *PermissionedTenantModel {
	s.GmtCreate = &v
	return s
}

func (s *PermissionedTenantModel) SetGmtModified(v string) *PermissionedTenantModel {
	s.GmtModified = &v
	return s
}

func (s *PermissionedTenantModel) SetTenantName(v string) *PermissionedTenantModel {
	s.TenantName = &v
	return s
}

func (s *PermissionedTenantModel) SetOrgName(v string) *PermissionedTenantModel {
	s.OrgName = &v
	return s
}

func (s *PermissionedTenantModel) SetOwner(v string) *PermissionedTenantModel {
	s.Owner = &v
	return s
}

func (s *PermissionedTenantModel) SetGatewayPrivateKey(v string) *PermissionedTenantModel {
	s.GatewayPrivateKey = &v
	return s
}

func (s *PermissionedTenantModel) SetGatewayPublicKey(v string) *PermissionedTenantModel {
	s.GatewayPublicKey = &v
	return s
}

// 产品模板信息（I-0133）
type OpenApiTemplateInfo struct {
	// example:
	//
	// undefined
	Language *string `json:"language,omitempty" xml:"language,omitempty" require:"true"`
	// example:
	//
	// id_example
	VoiceId *string `json:"voice_id,omitempty" xml:"voice_id,omitempty" require:"true"`
	// example:
	//
	// 示例说明
	RolePrompt *string `json:"role_prompt,omitempty" xml:"role_prompt,omitempty" require:"true"`
	// example:
	//
	// id_example
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// example:
	//
	// undefined
	VoiceParameters *OpenApiVoiceParameters `json:"voice_parameters,omitempty" xml:"voice_parameters,omitempty" require:"true"`
	// example:
	//
	// id_example
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	// example:
	//
	// 测试产品
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// undefined
	DefaultTemplate *bool `json:"default_template,omitempty" xml:"default_template,omitempty" require:"true"`
	// example:
	//
	// undefined
	BaseTemplateId *string `json:"base_template_id,omitempty" xml:"base_template_id,omitempty"`
}

func (s OpenApiTemplateInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiTemplateInfo) GoString() string {
	return s.String()
}

func (s *OpenApiTemplateInfo) SetLanguage(v string) *OpenApiTemplateInfo {
	s.Language = &v
	return s
}

func (s *OpenApiTemplateInfo) SetVoiceId(v string) *OpenApiTemplateInfo {
	s.VoiceId = &v
	return s
}

func (s *OpenApiTemplateInfo) SetRolePrompt(v string) *OpenApiTemplateInfo {
	s.RolePrompt = &v
	return s
}

func (s *OpenApiTemplateInfo) SetModelId(v string) *OpenApiTemplateInfo {
	s.ModelId = &v
	return s
}

func (s *OpenApiTemplateInfo) SetVoiceParameters(v *OpenApiVoiceParameters) *OpenApiTemplateInfo {
	s.VoiceParameters = v
	return s
}

func (s *OpenApiTemplateInfo) SetTemplateId(v string) *OpenApiTemplateInfo {
	s.TemplateId = &v
	return s
}

func (s *OpenApiTemplateInfo) SetName(v string) *OpenApiTemplateInfo {
	s.Name = &v
	return s
}

func (s *OpenApiTemplateInfo) SetDefaultTemplate(v bool) *OpenApiTemplateInfo {
	s.DefaultTemplate = &v
	return s
}

func (s *OpenApiTemplateInfo) SetBaseTemplateId(v string) *OpenApiTemplateInfo {
	s.BaseTemplateId = &v
	return s
}

// 商品数字指纹子鉴定项鉴定结果
type GoodsDigitalFingerprintPointIdentificationResult struct {
	// 子鉴定项
	// example:
	//
	// 子鉴定项
	SubPointName *string `json:"sub_point_name,omitempty" xml:"sub_point_name,omitempty" require:"true"`
	// 商品数字指纹鉴定子项鉴定结果
	// example:
	//
	// REAL
	Result *string `json:"result,omitempty" xml:"result,omitempty" require:"true"`
	// 鉴定子项鉴定得分
	// example:
	//
	// 0.92
	Grade *string `json:"grade,omitempty" xml:"grade,omitempty" require:"true"`
}

func (s GoodsDigitalFingerprintPointIdentificationResult) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintPointIdentificationResult) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintPointIdentificationResult) SetSubPointName(v string) *GoodsDigitalFingerprintPointIdentificationResult {
	s.SubPointName = &v
	return s
}

func (s *GoodsDigitalFingerprintPointIdentificationResult) SetResult(v string) *GoodsDigitalFingerprintPointIdentificationResult {
	s.Result = &v
	return s
}

func (s *GoodsDigitalFingerprintPointIdentificationResult) SetGrade(v string) *GoodsDigitalFingerprintPointIdentificationResult {
	s.Grade = &v
	return s
}

// 设备采购订单元素
type IotBasicDeviceOrderItem struct {
	// 蚂蚁链IoT平台设备唯一ID
	// example:
	//
	// 12321321
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 设备唯一编号
	// example:
	//
	// 12321321
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备金额，精确到小数后两位
	// example:
	//
	// 234.01
	PaymentAmount *string `json:"payment_amount,omitempty" xml:"payment_amount,omitempty" require:"true"`
}

func (s IotBasicDeviceOrderItem) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceOrderItem) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceOrderItem) SetDeviceDid(v string) *IotBasicDeviceOrderItem {
	s.DeviceDid = &v
	return s
}

func (s *IotBasicDeviceOrderItem) SetDeviceSn(v string) *IotBasicDeviceOrderItem {
	s.DeviceSn = &v
	return s
}

func (s *IotBasicDeviceOrderItem) SetPaymentAmount(v string) *IotBasicDeviceOrderItem {
	s.PaymentAmount = &v
	return s
}

// 产品级 OTA 连续推送策略响应
type ContinuousOtaOpenApiPolicyResponse struct {
	// 租户id
	// example:
	//
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 策略所属产品可信标识
	// example:
	//
	// A7njznJkBrCCDdeIKl
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品策略主键
	// example:
	//
	// 734794542196985856
	PolicyId *string `json:"policy_id,omitempty" xml:"policy_id,omitempty"`
	// 产品下规则集合版本
	// example:
	//
	// 产品下规则集合版本
	RulesVersion *string `json:"rules_version,omitempty" xml:"rules_version,omitempty"`
	// 产品全局白名单版本
	// example:
	//
	// 产品全局白名单版本
	WhitelistVersion *string `json:"whitelist_version,omitempty" xml:"whitelist_version,omitempty"`
	// 当前有效白名单成员数量
	// example:
	//
	// 当前有效白名单成员数量
	WhitelistCount *string `json:"whitelist_count,omitempty" xml:"whitelist_count,omitempty"`
	// 当前产品配置是否允许整体删除
	// example:
	//
	// false
	Deletable *bool `json:"deletable,omitempty" xml:"deletable,omitempty"`
	// 当前产品配置不可删除的稳定原因编码列表
	// example:
	//
	// undefined
	DeleteBlockedReasons []*string `json:"delete_blocked_reasons,omitempty" xml:"delete_blocked_reasons,omitempty" type:"Repeated"`
	// 产品当前生效的连续推送规则列表
	// example:
	//
	// undefined
	Rules []*ContinuousOtaOpenApiRuleResponse `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
}

func (s ContinuousOtaOpenApiPolicyResponse) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaOpenApiPolicyResponse) GoString() string {
	return s.String()
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetTenantId(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.TenantId = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetTrustProductKey(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.TrustProductKey = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetPolicyId(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.PolicyId = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetRulesVersion(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.RulesVersion = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetWhitelistVersion(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.WhitelistVersion = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetWhitelistCount(v string) *ContinuousOtaOpenApiPolicyResponse {
	s.WhitelistCount = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetDeletable(v bool) *ContinuousOtaOpenApiPolicyResponse {
	s.Deletable = &v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetDeleteBlockedReasons(v []*string) *ContinuousOtaOpenApiPolicyResponse {
	s.DeleteBlockedReasons = v
	return s
}

func (s *ContinuousOtaOpenApiPolicyResponse) SetRules(v []*ContinuousOtaOpenApiRuleResponse) *ContinuousOtaOpenApiPolicyResponse {
	s.Rules = v
	return s
}

// iot平台角色信息
type IotBasicRolePermission struct {
	// 角色编码
	// example:
	//
	// 角色编码
	RoleCode *string `json:"role_code,omitempty" xml:"role_code,omitempty" require:"true"`
	// 角色名称
	// example:
	//
	// 角色名称
	RoleName *string `json:"role_name,omitempty" xml:"role_name,omitempty" require:"true"`
	// 权限列表
	// example:
	//
	// 权限列表
	PermissionList []*IotBasicPermissionData `json:"permission_list,omitempty" xml:"permission_list,omitempty" require:"true" type:"Repeated"`
}

func (s IotBasicRolePermission) String() string {
	return tea.Prettify(s)
}

func (s IotBasicRolePermission) GoString() string {
	return s.String()
}

func (s *IotBasicRolePermission) SetRoleCode(v string) *IotBasicRolePermission {
	s.RoleCode = &v
	return s
}

func (s *IotBasicRolePermission) SetRoleName(v string) *IotBasicRolePermission {
	s.RoleName = &v
	return s
}

func (s *IotBasicRolePermission) SetPermissionList(v []*IotBasicPermissionData) *IotBasicRolePermission {
	s.PermissionList = v
	return s
}

// 管理面连续推送规则响应
type ContinuousOtaRuleResponse struct {
	// 规则 ID
	// example:
	//
	// 649425581309837312
	RuleId *string `json:"rule_id,omitempty" xml:"rule_id,omitempty"`
	// 规则在请求列表中的位置；非请求校验响应时为空
	// example:
	//
	// 1
	RequestIndex *int64 `json:"request_index,omitempty" xml:"request_index,omitempty"`
	// 规则乐观锁版本号，以字符串返回
	// example:
	//
	// 1
	LockVersion *string `json:"lock_version,omitempty" xml:"lock_version,omitempty"`
	// 触发连续推送规则的设备上报模块名
	// example:
	//
	// BLE
	TriggerModuleName *string `json:"trigger_module_name,omitempty" xml:"trigger_module_name,omitempty"`
	// 触发版本匹配条件
	// example:
	//
	// undefined
	VersionPredicate *ContinuousOtaVersionPredicate `json:"version_predicate,omitempty" xml:"version_predicate,omitempty"`
	// 服务端规范化版本谓词后生成的摘要
	// example:
	//
	// ee76b371d0352fc0fbb17a19fdf584b2352eb8948583a620ce8ba3b238956c3c
	PredicateHash *string `json:"predicate_hash,omitempty" xml:"predicate_hash,omitempty"`
	// 规则命中后需要升级的目标固件 ID
	// example:
	//
	// 84a1f449422946d2a4e87c1c23503f6b
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// 目标固件模块名
	// example:
	//
	// ble
	TargetModuleName *string `json:"target_module_name,omitempty" xml:"target_module_name,omitempty"`
	// 目标固件版本号
	// example:
	//
	// 1.0.0
	TargetVersionNo *string `json:"target_version_no,omitempty" xml:"target_version_no,omitempty"`
	// 目标设备选择类型，管理面固定为 SPECIFIC
	// example:
	//
	// SPECIFIC
	TargetSelection *string `json:"target_selection,omitempty" xml:"target_selection,omitempty"`
	// 规则执行通道
	// example:
	//
	// TUYA_4G
	ExecutionChannel *string `json:"execution_channel,omitempty" xml:"execution_channel,omitempty"`
	// OTA 升级模式
	// example:
	//
	// SILENT
	UpgradeMode *string `json:"upgrade_mode,omitempty" xml:"upgrade_mode,omitempty"`
	// 是否主动推送升级
	// example:
	//
	// true
	NeedPush *bool `json:"need_push,omitempty" xml:"need_push,omitempty"`
	// 是否需要设备确认
	// example:
	//
	// true
	NeedConfirm *bool `json:"need_confirm,omitempty" xml:"need_confirm,omitempty"`
	// 失败重试次数
	// example:
	//
	// 5
	RetryCount *int64 `json:"retry_count,omitempty" xml:"retry_count,omitempty"`
	// 重试间隔，单位为分钟
	// example:
	//
	// 5
	RetryInterval *int64 `json:"retry_interval,omitempty" xml:"retry_interval,omitempty"`
	// 单次升级超时时间，单位为分钟
	// example:
	//
	// 1
	TimeoutInMinutes *int64 `json:"timeout_in_minutes,omitempty" xml:"timeout_in_minutes,omitempty"`
	// 规则命中后的延迟执行时间，单位为秒
	// example:
	//
	// 1
	DelayInSeconds *int64 `json:"delay_in_seconds,omitempty" xml:"delay_in_seconds,omitempty"`
	// 规则是否启用
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 规则设备范围
	// example:
	//
	// ALL_DEVICES
	DeviceScopeType *string `json:"device_scope_type,omitempty" xml:"device_scope_type,omitempty"`
	// 规则生命周期状态
	// example:
	//
	// READY
	LifecycleStatus *string `json:"lifecycle_status,omitempty" xml:"lifecycle_status,omitempty"`
	// 规则创建来源：MANUAL_CONFIG 或 MODULE_VERSION_JOB。
	// example:
	//
	// MANUAL_CONFIG
	CreationSource *string `json:"creation_source,omitempty" xml:"creation_source,omitempty"`
	// 规则创建来源说明
	// example:
	//
	// 由连续推送规则配置接口创建
	CreationSourceDescription *string `json:"creation_source_description,omitempty" xml:"creation_source_description,omitempty"`
	// 自动建批接口的幂等请求号
	// example:
	//
	// 自动建批接口的幂等请求号
	CreateRequestId *string `json:"create_request_id,omitempty" xml:"create_request_id,omitempty"`
}

func (s ContinuousOtaRuleResponse) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaRuleResponse) GoString() string {
	return s.String()
}

func (s *ContinuousOtaRuleResponse) SetRuleId(v string) *ContinuousOtaRuleResponse {
	s.RuleId = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetRequestIndex(v int64) *ContinuousOtaRuleResponse {
	s.RequestIndex = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetLockVersion(v string) *ContinuousOtaRuleResponse {
	s.LockVersion = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetTriggerModuleName(v string) *ContinuousOtaRuleResponse {
	s.TriggerModuleName = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetVersionPredicate(v *ContinuousOtaVersionPredicate) *ContinuousOtaRuleResponse {
	s.VersionPredicate = v
	return s
}

func (s *ContinuousOtaRuleResponse) SetPredicateHash(v string) *ContinuousOtaRuleResponse {
	s.PredicateHash = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetFirmwareId(v string) *ContinuousOtaRuleResponse {
	s.FirmwareId = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetTargetModuleName(v string) *ContinuousOtaRuleResponse {
	s.TargetModuleName = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetTargetVersionNo(v string) *ContinuousOtaRuleResponse {
	s.TargetVersionNo = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetTargetSelection(v string) *ContinuousOtaRuleResponse {
	s.TargetSelection = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetExecutionChannel(v string) *ContinuousOtaRuleResponse {
	s.ExecutionChannel = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetUpgradeMode(v string) *ContinuousOtaRuleResponse {
	s.UpgradeMode = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetNeedPush(v bool) *ContinuousOtaRuleResponse {
	s.NeedPush = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetNeedConfirm(v bool) *ContinuousOtaRuleResponse {
	s.NeedConfirm = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetRetryCount(v int64) *ContinuousOtaRuleResponse {
	s.RetryCount = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetRetryInterval(v int64) *ContinuousOtaRuleResponse {
	s.RetryInterval = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetTimeoutInMinutes(v int64) *ContinuousOtaRuleResponse {
	s.TimeoutInMinutes = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetDelayInSeconds(v int64) *ContinuousOtaRuleResponse {
	s.DelayInSeconds = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetEnabled(v bool) *ContinuousOtaRuleResponse {
	s.Enabled = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetDeviceScopeType(v string) *ContinuousOtaRuleResponse {
	s.DeviceScopeType = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetLifecycleStatus(v string) *ContinuousOtaRuleResponse {
	s.LifecycleStatus = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetCreationSource(v string) *ContinuousOtaRuleResponse {
	s.CreationSource = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetCreationSourceDescription(v string) *ContinuousOtaRuleResponse {
	s.CreationSourceDescription = &v
	return s
}

func (s *ContinuousOtaRuleResponse) SetCreateRequestId(v string) *ContinuousOtaRuleResponse {
	s.CreateRequestId = &v
	return s
}

// GoodsIdAndCount
type GoodsIdAndCount struct {
	// 商品id
	// example:
	//
	// 23123131
	GoodsSkuId *int64 `json:"goods_sku_id,omitempty" xml:"goods_sku_id,omitempty" require:"true"`
	// 商品采购数量
	// example:
	//
	// 100
	Count *int64 `json:"count,omitempty" xml:"count,omitempty" require:"true"`
}

func (s GoodsIdAndCount) String() string {
	return tea.Prettify(s)
}

func (s GoodsIdAndCount) GoString() string {
	return s.String()
}

func (s *GoodsIdAndCount) SetGoodsSkuId(v int64) *GoodsIdAndCount {
	s.GoodsSkuId = &v
	return s
}

func (s *GoodsIdAndCount) SetCount(v int64) *GoodsIdAndCount {
	s.Count = &v
	return s
}

// 上下文占用分项明细（按 系统提示词/Skills/工具定义/对话 四类拆分，估算值，加总约等于 estimated_input_tokens）
type ContextBreakdown struct {
	// 系统提示词占用token数（估算）
	// example:
	//
	// undefined
	SystemPrompt *int64 `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// Skill/插件提示词占用token数（估算）
	// example:
	//
	// undefined
	Skills *int64 `json:"skills,omitempty" xml:"skills,omitempty"`
	// 工具定义占用token数（估算）
	// example:
	//
	// undefined
	ToolDefinitions *int64 `json:"tool_definitions,omitempty" xml:"tool_definitions,omitempty"`
	// 对话历史占用token数（估算）
	// example:
	//
	// undefined
	Conversation *int64 `json:"conversation,omitempty" xml:"conversation,omitempty"`
}

func (s ContextBreakdown) String() string {
	return tea.Prettify(s)
}

func (s ContextBreakdown) GoString() string {
	return s.String()
}

func (s *ContextBreakdown) SetSystemPrompt(v int64) *ContextBreakdown {
	s.SystemPrompt = &v
	return s
}

func (s *ContextBreakdown) SetSkills(v int64) *ContextBreakdown {
	s.Skills = &v
	return s
}

func (s *ContextBreakdown) SetToolDefinitions(v int64) *ContextBreakdown {
	s.ToolDefinitions = &v
	return s
}

func (s *ContextBreakdown) SetConversation(v int64) *ContextBreakdown {
	s.Conversation = &v
	return s
}

// 查询业务数据交易结果对象数据
type QueryChainDataTransactionResultData struct {
	// 所属业务
	// example:
	//
	// SMART_CAR_KEY
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true"`
	// 数据资产类型
	// example:
	//
	// 123
	DataScene *string `json:"data_scene,omitempty" xml:"data_scene,omitempty" require:"true"`
	// 资产ID
	// example:
	//
	// 123
	AssetId *string `json:"asset_id,omitempty" xml:"asset_id,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// ASDFGHJK
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 业务数据hash
	// example:
	//
	// 123
	TextHash *string `json:"text_hash,omitempty" xml:"text_hash,omitempty" require:"true"`
	// 时间
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s QueryChainDataTransactionResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryChainDataTransactionResultData) GoString() string {
	return s.String()
}

func (s *QueryChainDataTransactionResultData) SetBizScene(v string) *QueryChainDataTransactionResultData {
	s.BizScene = &v
	return s
}

func (s *QueryChainDataTransactionResultData) SetDataScene(v string) *QueryChainDataTransactionResultData {
	s.DataScene = &v
	return s
}

func (s *QueryChainDataTransactionResultData) SetAssetId(v string) *QueryChainDataTransactionResultData {
	s.AssetId = &v
	return s
}

func (s *QueryChainDataTransactionResultData) SetTenantId(v string) *QueryChainDataTransactionResultData {
	s.TenantId = &v
	return s
}

func (s *QueryChainDataTransactionResultData) SetTextHash(v string) *QueryChainDataTransactionResultData {
	s.TextHash = &v
	return s
}

func (s *QueryChainDataTransactionResultData) SetTimestamp(v int64) *QueryChainDataTransactionResultData {
	s.Timestamp = &v
	return s
}

// 商品单点鉴定结果
type BaiGoodsPointIdentificationResult struct {
	// 鉴定点大项名称
	// example:
	//
	// 内包装
	PointName *string `json:"point_name,omitempty" xml:"point_name,omitempty" require:"true"`
	// 鉴定点子项名称
	// example:
	//
	// 顶部
	SubPointName *string `json:"sub_point_name,omitempty" xml:"sub_point_name,omitempty" require:"true"`
	// 单点鉴定结果
	// REAL：鉴定为真
	// FAKE：鉴定为假
	// UNABLE_IDENTIFY：无法鉴定
	// example:
	//
	// REAL
	Result *string `json:"result,omitempty" xml:"result,omitempty" require:"true"`
	// 鉴定分数
	// example:
	//
	// 0.92
	Grade *string `json:"grade,omitempty" xml:"grade,omitempty"`
	// 用户侧的鉴定点point_id，直接将用户传入的user_point_id返回
	// example:
	//
	// 100
	UserPointId *string `json:"user_point_id,omitempty" xml:"user_point_id,omitempty"`
	// 鉴定评价
	// example:
	//
	// 完全同一，趋于同一，不同一
	AppraiseMessage *string `json:"appraise_message,omitempty" xml:"appraise_message,omitempty"`
	// 鉴定点图片资源定位符
	ResourceLocation *BaiResourceLocation `json:"resource_location,omitempty" xml:"resource_location,omitempty"`
}

func (s BaiGoodsPointIdentificationResult) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsPointIdentificationResult) GoString() string {
	return s.String()
}

func (s *BaiGoodsPointIdentificationResult) SetPointName(v string) *BaiGoodsPointIdentificationResult {
	s.PointName = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetSubPointName(v string) *BaiGoodsPointIdentificationResult {
	s.SubPointName = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetResult(v string) *BaiGoodsPointIdentificationResult {
	s.Result = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetGrade(v string) *BaiGoodsPointIdentificationResult {
	s.Grade = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetUserPointId(v string) *BaiGoodsPointIdentificationResult {
	s.UserPointId = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetAppraiseMessage(v string) *BaiGoodsPointIdentificationResult {
	s.AppraiseMessage = &v
	return s
}

func (s *BaiGoodsPointIdentificationResult) SetResourceLocation(v *BaiResourceLocation) *BaiGoodsPointIdentificationResult {
	s.ResourceLocation = v
	return s
}

// 二轮车操作日志
type EBikeOperationLog struct {
	// 日志时间
	// example:
	//
	// 2018-10-10 10:10
	Time *string `json:"time,omitempty" xml:"time,omitempty" require:"true"`
	// 租户
	// example:
	//
	// XXXXX
	Tenant *string `json:"tenant,omitempty" xml:"tenant,omitempty" require:"true"`
	// 小程序应用Id
	// example:
	//
	// 7006071575519
	AppId *string `json:"app_id,omitempty" xml:"app_id,omitempty" require:"true"`
	// 用户id
	// example:
	//
	// 700607
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 设备id
	// example:
	//
	// DEVICE700607157
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	// 操作时间
	// example:
	//
	// 2018-10-10 10:10:00
	OperateTime *string `json:"operate_time,omitempty" xml:"operate_time,omitempty" require:"true"`
	// 操作描述
	// example:
	//
	// 开锁成功
	OperateDesc *string `json:"operate_desc,omitempty" xml:"operate_desc,omitempty" require:"true"`
	// 操作是否成功
	// example:
	//
	// true, false
	Success *bool `json:"success,omitempty" xml:"success,omitempty" require:"true"`
	// 日志等级(info、warn、error)
	// example:
	//
	// info
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
}

func (s EBikeOperationLog) String() string {
	return tea.Prettify(s)
}

func (s EBikeOperationLog) GoString() string {
	return s.String()
}

func (s *EBikeOperationLog) SetTime(v string) *EBikeOperationLog {
	s.Time = &v
	return s
}

func (s *EBikeOperationLog) SetTenant(v string) *EBikeOperationLog {
	s.Tenant = &v
	return s
}

func (s *EBikeOperationLog) SetAppId(v string) *EBikeOperationLog {
	s.AppId = &v
	return s
}

func (s *EBikeOperationLog) SetUserId(v string) *EBikeOperationLog {
	s.UserId = &v
	return s
}

func (s *EBikeOperationLog) SetDeviceId(v string) *EBikeOperationLog {
	s.DeviceId = &v
	return s
}

func (s *EBikeOperationLog) SetOperateTime(v string) *EBikeOperationLog {
	s.OperateTime = &v
	return s
}

func (s *EBikeOperationLog) SetOperateDesc(v string) *EBikeOperationLog {
	s.OperateDesc = &v
	return s
}

func (s *EBikeOperationLog) SetSuccess(v bool) *EBikeOperationLog {
	s.Success = &v
	return s
}

func (s *EBikeOperationLog) SetLevel(v string) *EBikeOperationLog {
	s.Level = &v
	return s
}

// 插件信息（I-0133）
type OpenApiPluginInfo struct {
	// example:
	//
	// id_example
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
	// example:
	//
	// undefined
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// 枚举:OFFICIAL,CUSTOM
	// example:
	//
	// undefined
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
	// example:
	//
	// 测试产品
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// 示例说明
	Purpose *string `json:"purpose,omitempty" xml:"purpose,omitempty" require:"true"`
	// 插件公开参数JSON Schema，不含Header值；JSON对象字符串
	// example:
	//
	// undefined
	ParameterDefinitions *string `json:"parameter_definitions,omitempty" xml:"parameter_definitions,omitempty"`
}

func (s OpenApiPluginInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiPluginInfo) GoString() string {
	return s.String()
}

func (s *OpenApiPluginInfo) SetPluginId(v string) *OpenApiPluginInfo {
	s.PluginId = &v
	return s
}

func (s *OpenApiPluginInfo) SetType(v string) *OpenApiPluginInfo {
	s.Type = &v
	return s
}

func (s *OpenApiPluginInfo) SetProvider(v string) *OpenApiPluginInfo {
	s.Provider = &v
	return s
}

func (s *OpenApiPluginInfo) SetName(v string) *OpenApiPluginInfo {
	s.Name = &v
	return s
}

func (s *OpenApiPluginInfo) SetPurpose(v string) *OpenApiPluginInfo {
	s.Purpose = &v
	return s
}

func (s *OpenApiPluginInfo) SetParameterDefinitions(v string) *OpenApiPluginInfo {
	s.ParameterDefinitions = &v
	return s
}

// 商品数字指纹鉴定点
type GoodsDigitalFingerprintPoint struct {
	// 鉴定点子项
	// example:
	//
	// 正面
	SubPointName *string `json:"sub_point_name,omitempty" xml:"sub_point_name,omitempty" require:"true"`
	// 微观图片url
	// example:
	//
	// http://1001
	MicroImageUrl *string `json:"micro_image_url,omitempty" xml:"micro_image_url,omitempty" require:"true"`
	// 宏观图片url
	// example:
	//
	// http://xxxx1002
	MacroImageUrl *string `json:"macro_image_url,omitempty" xml:"macro_image_url,omitempty" require:"true"`
}

func (s GoodsDigitalFingerprintPoint) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintPoint) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintPoint) SetSubPointName(v string) *GoodsDigitalFingerprintPoint {
	s.SubPointName = &v
	return s
}

func (s *GoodsDigitalFingerprintPoint) SetMicroImageUrl(v string) *GoodsDigitalFingerprintPoint {
	s.MicroImageUrl = &v
	return s
}

func (s *GoodsDigitalFingerprintPoint) SetMacroImageUrl(v string) *GoodsDigitalFingerprintPoint {
	s.MacroImageUrl = &v
	return s
}

// 告警策略
type AlertStrategy struct {
	// 主键ID
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 租户
	// example:
	//
	// alipay
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty" require:"true"`
	// 场景码
	//
	// example:
	//
	// alipay-0101
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 策略类型：DEBUG（技术联调）；MONITOR（生产监控）
	// example:
	//
	// MONITOR
	StrategyType *string `json:"strategy_type,omitempty" xml:"strategy_type,omitempty" require:"true"`
	// 策略详情，json格式
	// example:
	//
	// [{  "alert_method": "DING_TALK",   "addresses": "",  "alert_strategy": "",   "params": {     "fail_days" : 10   } }, {  "alert_method": "EMAIL",   "addresses": "",  "alert_strategy": "",  "params": {       } }]
	StrategyDetail *string `json:"strategy_detail,omitempty" xml:"strategy_detail,omitempty" require:"true"`
	// 是否启用，默认false
	// example:
	//
	// true, false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty" require:"true"`
	// 备注
	// example:
	//
	// 这是一条测试数据
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
}

func (s AlertStrategy) String() string {
	return tea.Prettify(s)
}

func (s AlertStrategy) GoString() string {
	return s.String()
}

func (s *AlertStrategy) SetId(v int64) *AlertStrategy {
	s.Id = &v
	return s
}

func (s *AlertStrategy) SetGmtCreate(v string) *AlertStrategy {
	s.GmtCreate = &v
	return s
}

func (s *AlertStrategy) SetGmtModified(v string) *AlertStrategy {
	s.GmtModified = &v
	return s
}

func (s *AlertStrategy) SetTenantName(v string) *AlertStrategy {
	s.TenantName = &v
	return s
}

func (s *AlertStrategy) SetScene(v string) *AlertStrategy {
	s.Scene = &v
	return s
}

func (s *AlertStrategy) SetStrategyType(v string) *AlertStrategy {
	s.StrategyType = &v
	return s
}

func (s *AlertStrategy) SetStrategyDetail(v string) *AlertStrategy {
	s.StrategyDetail = &v
	return s
}

func (s *AlertStrategy) SetEnabled(v bool) *AlertStrategy {
	s.Enabled = &v
	return s
}

func (s *AlertStrategy) SetRemark(v string) *AlertStrategy {
	s.Remark = &v
	return s
}

// 子智能体详情
type SubAgentInfo struct {
	// 智能体ID
	// example:
	//
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 智能体名称
	// example:
	//
	// 碳矩阵智能体
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 模型提供方
	// example:
	//
	// aliyun
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 模型
	// example:
	//
	// qwen-plus
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// skill信息
	// example:
	//
	// undefined
	Skills []*SkillInfo `json:"skills,omitempty" xml:"skills,omitempty" require:"true" type:"Repeated"`
	// mcp功能
	// example:
	//
	// undefined
	Mcps []*McpInfo `json:"mcps,omitempty" xml:"mcps,omitempty" require:"true" type:"Repeated"`
	// 实例id
	// example:
	//
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
}

func (s SubAgentInfo) String() string {
	return tea.Prettify(s)
}

func (s SubAgentInfo) GoString() string {
	return s.String()
}

func (s *SubAgentInfo) SetAgentId(v string) *SubAgentInfo {
	s.AgentId = &v
	return s
}

func (s *SubAgentInfo) SetAgentName(v string) *SubAgentInfo {
	s.AgentName = &v
	return s
}

func (s *SubAgentInfo) SetModelProvider(v string) *SubAgentInfo {
	s.ModelProvider = &v
	return s
}

func (s *SubAgentInfo) SetModelId(v string) *SubAgentInfo {
	s.ModelId = &v
	return s
}

func (s *SubAgentInfo) SetSkills(v []*SkillInfo) *SubAgentInfo {
	s.Skills = v
	return s
}

func (s *SubAgentInfo) SetMcps(v []*McpInfo) *SubAgentInfo {
	s.Mcps = v
	return s
}

func (s *SubAgentInfo) SetInstanceId(v string) *SubAgentInfo {
	s.InstanceId = &v
	return s
}

// 轮次模型调用用量
type TurnModelCallsUsages struct {
	// 模型名
	// example:
	//
	// undefined
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// 调用状态
	// example:
	//
	// undefined
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 输入token
	// example:
	//
	// undefined
	InputTokens *int64 `json:"input_tokens,omitempty" xml:"input_tokens,omitempty"`
	// 输出token
	// example:
	//
	// undefined
	OutputTokens *int64 `json:"output_tokens,omitempty" xml:"output_tokens,omitempty"`
	// 总token
	// example:
	//
	// undefined
	TotalTokens *int64 `json:"total_tokens,omitempty" xml:"total_tokens,omitempty"`
	// 推理token
	// example:
	//
	// undefined
	ReasoningTokens *int64 `json:"reasoning_tokens,omitempty" xml:"reasoning_tokens,omitempty"`
	// 缓存读取token
	// example:
	//
	// undefined
	CachedReadTokens *int64 `json:"cached_read_tokens,omitempty" xml:"cached_read_tokens,omitempty"`
	// 缓存写入token
	// example:
	//
	// undefined
	CachedWriteTokens *int64 `json:"cached_write_tokens,omitempty" xml:"cached_write_tokens,omitempty"`
	// 单次模型调用耗时(毫秒)
	// example:
	//
	// undefined
	ModelDurationMs *int64 `json:"model_duration_ms,omitempty" xml:"model_duration_ms,omitempty"`
	// 轮次ID
	// example:
	//
	// undefined
	TurnId *string `json:"turn_id,omitempty" xml:"turn_id,omitempty"`
	// 该轮用量是否完整计量
	// example:
	//
	// undefined
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty"`
	// 轮次总耗时(毫秒，含模型调用+工具执行)
	// example:
	//
	// undefined
	TurnDurationMs *int64 `json:"turn_duration_ms,omitempty" xml:"turn_duration_ms,omitempty"`
}

func (s TurnModelCallsUsages) String() string {
	return tea.Prettify(s)
}

func (s TurnModelCallsUsages) GoString() string {
	return s.String()
}

func (s *TurnModelCallsUsages) SetModel(v string) *TurnModelCallsUsages {
	s.Model = &v
	return s
}

func (s *TurnModelCallsUsages) SetStatus(v string) *TurnModelCallsUsages {
	s.Status = &v
	return s
}

func (s *TurnModelCallsUsages) SetInputTokens(v int64) *TurnModelCallsUsages {
	s.InputTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetOutputTokens(v int64) *TurnModelCallsUsages {
	s.OutputTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetTotalTokens(v int64) *TurnModelCallsUsages {
	s.TotalTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetReasoningTokens(v int64) *TurnModelCallsUsages {
	s.ReasoningTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetCachedReadTokens(v int64) *TurnModelCallsUsages {
	s.CachedReadTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetCachedWriteTokens(v int64) *TurnModelCallsUsages {
	s.CachedWriteTokens = &v
	return s
}

func (s *TurnModelCallsUsages) SetModelDurationMs(v int64) *TurnModelCallsUsages {
	s.ModelDurationMs = &v
	return s
}

func (s *TurnModelCallsUsages) SetTurnId(v string) *TurnModelCallsUsages {
	s.TurnId = &v
	return s
}

func (s *TurnModelCallsUsages) SetComplete(v bool) *TurnModelCallsUsages {
	s.Complete = &v
	return s
}

func (s *TurnModelCallsUsages) SetTurnDurationMs(v int64) *TurnModelCallsUsages {
	s.TurnDurationMs = &v
	return s
}

// 商品的鉴定点图片信息
type BaiGoodsPoint struct {
	// 鉴定点名称
	// example:
	//
	// 内包装
	PointName *string `json:"point_name,omitempty" xml:"point_name,omitempty" require:"true"`
	// 鉴定点子项
	// example:
	//
	// 正面
	SubPointName *string `json:"sub_point_name,omitempty" xml:"sub_point_name,omitempty" require:"true"`
	// 鉴定点图片的url
	// example:
	//
	// https://xxxxxx/a.png
	ImageUrl *string `json:"image_url,omitempty" xml:"image_url,omitempty"`
	// 图片内容base64编码的字符串，该字段与image_url至少一个非空，同时传入以image_url为准
	// example:
	//
	// /9j/4QyXRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEa......
	ImageBase64 *string `json:"image_base64,omitempty" xml:"image_base64,omitempty"`
	// 用户侧鉴定单关联id
	// example:
	//
	// 100
	UserPointId *string `json:"user_point_id,omitempty" xml:"user_point_id,omitempty"`
}

func (s BaiGoodsPoint) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsPoint) GoString() string {
	return s.String()
}

func (s *BaiGoodsPoint) SetPointName(v string) *BaiGoodsPoint {
	s.PointName = &v
	return s
}

func (s *BaiGoodsPoint) SetSubPointName(v string) *BaiGoodsPoint {
	s.SubPointName = &v
	return s
}

func (s *BaiGoodsPoint) SetImageUrl(v string) *BaiGoodsPoint {
	s.ImageUrl = &v
	return s
}

func (s *BaiGoodsPoint) SetImageBase64(v string) *BaiGoodsPoint {
	s.ImageBase64 = &v
	return s
}

func (s *BaiGoodsPoint) SetUserPointId(v string) *BaiGoodsPoint {
	s.UserPointId = &v
	return s
}

// OTA 对外设备展示标识
type DeviceIdentity struct {
	// EKYT 全局唯一设备 ID
	// example:
	//
	// FF9999995FF1020260610262F9D641B9
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty"`
	// 可信唯一产品标识
	// example:
	//
	// 5C7ku13XSCK1a7AKzR
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 可信唯一设备标识
	// example:
	//
	// device_7480821483460534272
	TrustDeviceId *string `json:"trust_device_id,omitempty" xml:"trust_device_id,omitempty"`
	// 设备名称
	// example:
	//
	// 02:27:06:a6:10:ae
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
}

func (s DeviceIdentity) String() string {
	return tea.Prettify(s)
}

func (s DeviceIdentity) GoString() string {
	return s.String()
}

func (s *DeviceIdentity) SetTuid(v string) *DeviceIdentity {
	s.Tuid = &v
	return s
}

func (s *DeviceIdentity) SetTrustProductKey(v string) *DeviceIdentity {
	s.TrustProductKey = &v
	return s
}

func (s *DeviceIdentity) SetTrustDeviceId(v string) *DeviceIdentity {
	s.TrustDeviceId = &v
	return s
}

func (s *DeviceIdentity) SetDeviceName(v string) *DeviceIdentity {
	s.DeviceName = &v
	return s
}

// 原始数据包
type RawData struct {
	// 链上设备id
	// example:
	//
	// 1122
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty"`
	// 数据内容
	// example:
	//
	// {"a","11"}
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// 设备id
	// example:
	//
	// 433
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	// 上链哈希
	// example:
	//
	// 5533
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 上链时间
	TxTime *int64 `json:"tx_time,omitempty" xml:"tx_time,omitempty" require:"true"`
	// 链上外围设备ID
	// example:
	//
	// 123123
	ChainPeripheralId *string `json:"chain_peripheral_id,omitempty" xml:"chain_peripheral_id,omitempty"`
	// 外围设备ID
	// example:
	//
	// 123123
	PeripheralId *string `json:"peripheral_id,omitempty" xml:"peripheral_id,omitempty"`
}

func (s RawData) String() string {
	return tea.Prettify(s)
}

func (s RawData) GoString() string {
	return s.String()
}

func (s *RawData) SetChainDeviceId(v string) *RawData {
	s.ChainDeviceId = &v
	return s
}

func (s *RawData) SetContent(v string) *RawData {
	s.Content = &v
	return s
}

func (s *RawData) SetDeviceId(v string) *RawData {
	s.DeviceId = &v
	return s
}

func (s *RawData) SetTxHash(v string) *RawData {
	s.TxHash = &v
	return s
}

func (s *RawData) SetTxTime(v int64) *RawData {
	s.TxTime = &v
	return s
}

func (s *RawData) SetChainPeripheralId(v string) *RawData {
	s.ChainPeripheralId = &v
	return s
}

func (s *RawData) SetPeripheralId(v string) *RawData {
	s.PeripheralId = &v
	return s
}

// OTA 模块定位信息
type ModuleLocator struct {
	// 模块定位信息：EKYT_MID / MODULE_NAME / CHANNEL_EXTERNAL_ID
	// example:
	//
	// EKYT_MID
	LocatorType *string `json:"locator_type,omitempty" xml:"locator_type,omitempty" require:"true"`
	// EKYT 模块 ID
	// example:
	//
	// fda6f23a7767486d9d5f29e7567a2004
	Mid *string `json:"mid,omitempty" xml:"mid,omitempty"`
	// 模块名称
	// example:
	//
	// BLE
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty"`
	// channel 维度外部模块 ID
	// example:
	//
	// 123456
	ExternalId *string `json:"external_id,omitempty" xml:"external_id,omitempty"`
}

func (s ModuleLocator) String() string {
	return tea.Prettify(s)
}

func (s ModuleLocator) GoString() string {
	return s.String()
}

func (s *ModuleLocator) SetLocatorType(v string) *ModuleLocator {
	s.LocatorType = &v
	return s
}

func (s *ModuleLocator) SetMid(v string) *ModuleLocator {
	s.Mid = &v
	return s
}

func (s *ModuleLocator) SetModuleName(v string) *ModuleLocator {
	s.ModuleName = &v
	return s
}

func (s *ModuleLocator) SetExternalId(v string) *ModuleLocator {
	s.ExternalId = &v
	return s
}

// 品类目录项（I-0133）
type OpenApiCategoryInfo struct {
	// example:
	//
	// id_example
	Id *string `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// example:
	//
	// 测试产品
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// undefined
	ServiceForms []*string `json:"service_forms,omitempty" xml:"service_forms,omitempty" require:"true" type:"Repeated"`
	// example:
	//
	// undefined
	NetworkModes []*string `json:"network_modes,omitempty" xml:"network_modes,omitempty" require:"true" type:"Repeated"`
	// example:
	//
	// undefined
	ActivationTypes []*string `json:"activation_types,omitempty" xml:"activation_types,omitempty" require:"true" type:"Repeated"`
}

func (s OpenApiCategoryInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiCategoryInfo) GoString() string {
	return s.String()
}

func (s *OpenApiCategoryInfo) SetId(v string) *OpenApiCategoryInfo {
	s.Id = &v
	return s
}

func (s *OpenApiCategoryInfo) SetName(v string) *OpenApiCategoryInfo {
	s.Name = &v
	return s
}

func (s *OpenApiCategoryInfo) SetServiceForms(v []*string) *OpenApiCategoryInfo {
	s.ServiceForms = v
	return s
}

func (s *OpenApiCategoryInfo) SetNetworkModes(v []*string) *OpenApiCategoryInfo {
	s.NetworkModes = v
	return s
}

func (s *OpenApiCategoryInfo) SetActivationTypes(v []*string) *OpenApiCategoryInfo {
	s.ActivationTypes = v
	return s
}

// 租赁合同信息
type RentContractInfo struct {
	// 租赁合同ID
	// example:
	//
	// 2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2
	ContractId *string `json:"contract_id,omitempty" xml:"contract_id,omitempty" require:"true"`
	// 租约时间
	// example:
	//
	// 6个月 或 1年
	LeaseTime *string `json:"lease_time,omitempty" xml:"lease_time,omitempty" require:"true"`
	// 入住时间
	// example:
	//
	// 2006-01-02 15:04:05
	CheckinDate *string `json:"checkin_date,omitempty" xml:"checkin_date,omitempty" require:"true"`
	// 退租时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	CheckoutDate *string `json:"checkout_date,omitempty" xml:"checkout_date,omitempty" require:"true"`
}

func (s RentContractInfo) String() string {
	return tea.Prettify(s)
}

func (s RentContractInfo) GoString() string {
	return s.String()
}

func (s *RentContractInfo) SetContractId(v string) *RentContractInfo {
	s.ContractId = &v
	return s
}

func (s *RentContractInfo) SetLeaseTime(v string) *RentContractInfo {
	s.LeaseTime = &v
	return s
}

func (s *RentContractInfo) SetCheckinDate(v string) *RentContractInfo {
	s.CheckinDate = &v
	return s
}

func (s *RentContractInfo) SetCheckoutDate(v string) *RentContractInfo {
	s.CheckoutDate = &v
	return s
}

// code,name
type CodeListView struct {
	// 数据code
	// example:
	//
	// ahog
	DataCode *string `json:"data_code,omitempty" xml:"data_code,omitempty" require:"true"`
	// 数据名称
	// example:
	//
	// name
	DataName *string `json:"data_name,omitempty" xml:"data_name,omitempty" require:"true"`
}

func (s CodeListView) String() string {
	return tea.Prettify(s)
}

func (s CodeListView) GoString() string {
	return s.String()
}

func (s *CodeListView) SetDataCode(v string) *CodeListView {
	s.DataCode = &v
	return s
}

func (s *CodeListView) SetDataName(v string) *CodeListView {
	s.DataName = &v
	return s
}

// 凭证申请接口返回参数
type CarKeyInitData struct {
	// IIFFAA 根密钥
	// example:
	//
	// fs
	RootPubKey *string `json:"root_pub_key,omitempty" xml:"root_pub_key,omitempty" require:"true"`
	// IIFAA 设备唯一ID
	// example:
	//
	// e2eer
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty" require:"true"`
	// 业务密钥
	// example:
	//
	// erw
	BizPrivKey *string `json:"biz_priv_key,omitempty" xml:"biz_priv_key,omitempty" require:"true"`
	// 设备唯一密钥
	// example:
	//
	// fdsw
	DevicePrivKey *string `json:"device_priv_key,omitempty" xml:"device_priv_key,omitempty" require:"true"`
	// 无感空车凭证
	// example:
	//
	// rew
	KeyLessAuthy *string `json:"key_less_authy,omitempty" xml:"key_less_authy,omitempty" require:"true"`
}

func (s CarKeyInitData) String() string {
	return tea.Prettify(s)
}

func (s CarKeyInitData) GoString() string {
	return s.String()
}

func (s *CarKeyInitData) SetRootPubKey(v string) *CarKeyInitData {
	s.RootPubKey = &v
	return s
}

func (s *CarKeyInitData) SetTuid(v string) *CarKeyInitData {
	s.Tuid = &v
	return s
}

func (s *CarKeyInitData) SetBizPrivKey(v string) *CarKeyInitData {
	s.BizPrivKey = &v
	return s
}

func (s *CarKeyInitData) SetDevicePrivKey(v string) *CarKeyInitData {
	s.DevicePrivKey = &v
	return s
}

func (s *CarKeyInitData) SetKeyLessAuthy(v string) *CarKeyInitData {
	s.KeyLessAuthy = &v
	return s
}

// provision数据
type Data struct {
	// provision数据
	// example:
	//
	// 123XXX
	ProvisionData *string `json:"provision_data,omitempty" xml:"provision_data,omitempty" require:"true"`
	// 余量
	// example:
	//
	// 0
	Remaining *int64 `json:"remaining,omitempty" xml:"remaining,omitempty"`
}

func (s Data) String() string {
	return tea.Prettify(s)
}

func (s Data) GoString() string {
	return s.String()
}

func (s *Data) SetProvisionData(v string) *Data {
	s.ProvisionData = &v
	return s
}

func (s *Data) SetRemaining(v int64) *Data {
	s.Remaining = &v
	return s
}

// JT设备所关联实体设备信息
type RelatedEntity struct {
	// 所关联实体的类型
	// example:
	//
	// COSTOMER_ENETITY
	EntityType *string `json:"entity_type,omitempty" xml:"entity_type,omitempty" require:"true"`
	// 所关联实体的trustiot唯一ID
	// example:
	//
	// 7006071575276187649
	RelatedEntityTrustiotId *int64 `json:"related_entity_trustiot_id,omitempty" xml:"related_entity_trustiot_id,omitempty" require:"true"`
}

func (s RelatedEntity) String() string {
	return tea.Prettify(s)
}

func (s RelatedEntity) GoString() string {
	return s.String()
}

func (s *RelatedEntity) SetEntityType(v string) *RelatedEntity {
	s.EntityType = &v
	return s
}

func (s *RelatedEntity) SetRelatedEntityTrustiotId(v int64) *RelatedEntity {
	s.RelatedEntityTrustiotId = &v
	return s
}

// 设备注册 请求对象
type IotBasicDeviceRegisterInfo struct {
	// 设备规格
	// example:
	//
	// xxx
	DeviceSpecs *string `json:"device_specs,omitempty" xml:"device_specs,omitempty" require:"true"`
	// 设备型号
	// example:
	//
	// xxx
	DeviceModel *string `json:"device_model,omitempty" xml:"device_model,omitempty" require:"true"`
	// 设备名称
	// example:
	//
	// test
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// xx
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备标签
	// example:
	//
	// telpo
	NickName *string `json:"nick_name,omitempty" xml:"nick_name,omitempty"`
	// 安装位置
	// example:
	//
	// 杭州市
	Location *string `json:"location,omitempty" xml:"location,omitempty"`
	// 设备扩展信息
	// example:
	//
	// [{ "txHash" : "2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2" }]
	DeviceExt *string `json:"device_ext,omitempty" xml:"device_ext,omitempty"`
	// 设备安全认证ID
	// example:
	//
	// secid
	SecId *string `json:"sec_id,omitempty" xml:"sec_id,omitempty"`
}

func (s IotBasicDeviceRegisterInfo) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceRegisterInfo) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceRegisterInfo) SetDeviceSpecs(v string) *IotBasicDeviceRegisterInfo {
	s.DeviceSpecs = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetDeviceModel(v string) *IotBasicDeviceRegisterInfo {
	s.DeviceModel = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetDeviceName(v string) *IotBasicDeviceRegisterInfo {
	s.DeviceName = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetDeviceSn(v string) *IotBasicDeviceRegisterInfo {
	s.DeviceSn = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetNickName(v string) *IotBasicDeviceRegisterInfo {
	s.NickName = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetLocation(v string) *IotBasicDeviceRegisterInfo {
	s.Location = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetDeviceExt(v string) *IotBasicDeviceRegisterInfo {
	s.DeviceExt = &v
	return s
}

func (s *IotBasicDeviceRegisterInfo) SetSecId(v string) *IotBasicDeviceRegisterInfo {
	s.SecId = &v
	return s
}

// 模块版本上报数据信息
type ModuleVersionItem struct {
	// 模块定位信息
	// example:
	//
	// undefined
	ModuleLocator *ModuleLocator `json:"module_locator,omitempty" xml:"module_locator,omitempty"`
	// 当前模块版本号
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ModuleVersionItem) String() string {
	return tea.Prettify(s)
}

func (s ModuleVersionItem) GoString() string {
	return s.String()
}

func (s *ModuleVersionItem) SetModuleLocator(v *ModuleLocator) *ModuleVersionItem {
	s.ModuleLocator = v
	return s
}

func (s *ModuleVersionItem) SetVersion(v string) *ModuleVersionItem {
	s.Version = &v
	return s
}

// 客户自定义实体
type CustomEntityInfo struct {
	// 客户自定义实体类型，默认为JSSDK_ACCOUNT
	// example:
	//
	// JSSDK_ACCOUNT
	CustomerEntityType *string `json:"customer_entity_type,omitempty" xml:"customer_entity_type,omitempty" require:"true"`
	// 客户自定义实体内容
	// example:
	//
	// {...}
	CustomerEntityContent *string `json:"customer_entity_content,omitempty" xml:"customer_entity_content,omitempty" require:"true"`
}

func (s CustomEntityInfo) String() string {
	return tea.Prettify(s)
}

func (s CustomEntityInfo) GoString() string {
	return s.String()
}

func (s *CustomEntityInfo) SetCustomerEntityType(v string) *CustomEntityInfo {
	s.CustomerEntityType = &v
	return s
}

func (s *CustomEntityInfo) SetCustomerEntityContent(v string) *CustomEntityInfo {
	s.CustomerEntityContent = &v
	return s
}

// 创建xr用户通行证结果信息
type XrUserTicketResultInfo struct {
	// xr通行证资源池名称
	// example:
	//
	// 资源池001
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 购买数量，失败列表有值
	// example:
	//
	// 10
	Count *int64 `json:"count,omitempty" xml:"count,omitempty"`
	// 失败原因，失败列表有值
	// example:
	//
	// 参数错误
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty"`
	// 通行证编号，成功列表有值
	// example:
	//
	// 123123
	XrTicketCode *string `json:"xr_ticket_code,omitempty" xml:"xr_ticket_code,omitempty"`
}

func (s XrUserTicketResultInfo) String() string {
	return tea.Prettify(s)
}

func (s XrUserTicketResultInfo) GoString() string {
	return s.String()
}

func (s *XrUserTicketResultInfo) SetXrTicketPoolName(v string) *XrUserTicketResultInfo {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrUserTicketResultInfo) SetCount(v int64) *XrUserTicketResultInfo {
	s.Count = &v
	return s
}

func (s *XrUserTicketResultInfo) SetErrorMsg(v string) *XrUserTicketResultInfo {
	s.ErrorMsg = &v
	return s
}

func (s *XrUserTicketResultInfo) SetXrTicketCode(v string) *XrUserTicketResultInfo {
	s.XrTicketCode = &v
	return s
}

// PurchaseOrderInfoDetail
type PurchaseOrderInfoDetail struct {
	// 租赁订单号
	//
	// example:
	//
	// dadadasda
	OrderNumber *string `json:"order_number,omitempty" xml:"order_number,omitempty" require:"true"`
	// 收货人姓名
	//
	// example:
	//
	// 立敢
	ConsigneeName *string `json:"consignee_name,omitempty" xml:"consignee_name,omitempty" require:"true"`
	// 收货人身份证号
	// example:
	//
	// 424234324324234
	ConsigneeIdNumber *string `json:"consignee_id_number,omitempty" xml:"consignee_id_number,omitempty" require:"true"`
	// 收货人手机号
	//
	// example:
	//
	// 13400113344
	ConsigneePhone *string `json:"consignee_phone,omitempty" xml:"consignee_phone,omitempty" require:"true"`
	// 收货人地址
	// example:
	//
	// 北京市海淀区XXXXXXXX
	ConsigneeAddress *string `json:"consignee_address,omitempty" xml:"consignee_address,omitempty" require:"true"`
	// 供货商名称
	//
	// example:
	//
	// fsafsafaf
	SupplierName *string `json:"supplier_name,omitempty" xml:"supplier_name,omitempty" require:"true"`
	// 供货商租户id
	//
	// example:
	//
	// fsffafaf
	SupplierId *string `json:"supplier_id,omitempty" xml:"supplier_id,omitempty" require:"true"`
	// 采购商id
	//
	// example:
	//
	// fafsafaf
	LeaseId *string `json:"lease_id,omitempty" xml:"lease_id,omitempty" require:"true"`
	// 商品信息列表
	GoodsIdAndCount []*GoodsIdAndCount `json:"goods_id_and_count,omitempty" xml:"goods_id_and_count,omitempty" require:"true" type:"Repeated"`
}

func (s PurchaseOrderInfoDetail) String() string {
	return tea.Prettify(s)
}

func (s PurchaseOrderInfoDetail) GoString() string {
	return s.String()
}

func (s *PurchaseOrderInfoDetail) SetOrderNumber(v string) *PurchaseOrderInfoDetail {
	s.OrderNumber = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetConsigneeName(v string) *PurchaseOrderInfoDetail {
	s.ConsigneeName = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetConsigneeIdNumber(v string) *PurchaseOrderInfoDetail {
	s.ConsigneeIdNumber = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetConsigneePhone(v string) *PurchaseOrderInfoDetail {
	s.ConsigneePhone = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetConsigneeAddress(v string) *PurchaseOrderInfoDetail {
	s.ConsigneeAddress = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetSupplierName(v string) *PurchaseOrderInfoDetail {
	s.SupplierName = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetSupplierId(v string) *PurchaseOrderInfoDetail {
	s.SupplierId = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetLeaseId(v string) *PurchaseOrderInfoDetail {
	s.LeaseId = &v
	return s
}

func (s *PurchaseOrderInfoDetail) SetGoodsIdAndCount(v []*GoodsIdAndCount) *PurchaseOrderInfoDetail {
	s.GoodsIdAndCount = v
	return s
}

// 授权返回实体
type GrantDeviceInfo struct {
	// 授权ID
	// example:
	//
	// 00000001
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 授权ID
	// example:
	//
	// m6XFxJeTpllXZQ3BEZCyhovWZjoiCqqW
	AuthRecordId *string `json:"auth_record_id,omitempty" xml:"auth_record_id,omitempty" require:"true"`
}

func (s GrantDeviceInfo) String() string {
	return tea.Prettify(s)
}

func (s GrantDeviceInfo) GoString() string {
	return s.String()
}

func (s *GrantDeviceInfo) SetDeviceId(v string) *GrantDeviceInfo {
	s.DeviceId = &v
	return s
}

func (s *GrantDeviceInfo) SetAuthRecordId(v string) *GrantDeviceInfo {
	s.AuthRecordId = &v
	return s
}

// iotbasic发布批次信息
type IotbasicReleaseOrderInfo struct {
	// 应用名称
	// example:
	//
	// 应用名称
	ApkName *string `json:"apk_name,omitempty" xml:"apk_name,omitempty" require:"true"`
	// 应用版本号
	// example:
	//
	// apkVersion
	ApkVersion *string `json:"apk_version,omitempty" xml:"apk_version,omitempty" require:"true"`
	// 工单id
	// example:
	//
	// orderId
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 工单名称
	// example:
	//
	// orderName
	OrderName *string `json:"order_name,omitempty" xml:"order_name,omitempty" require:"true"`
	// 发布批次状态
	// 升级中：IN_PROGRESS
	// 取消中：CANCELING
	// 部分成功：PARTIAL_SUCCESS
	// 部分失败：PARTIAL_FAILED
	// 部分取消：PARTIAL_CANCELED
	// 全部成功：ALL_SUCCESS
	// 全部失败：ALL_FAILED
	// 全部取消：ALL_CANCELED
	// example:
	//
	// IN_PROGRESS
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 发布时间
	// example:
	//
	// 2024-06-06 11:11:11
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty" require:"true"`
	// 设备升级总数
	ReleaseTotal *int64 `json:"release_total,omitempty" xml:"release_total,omitempty" require:"true"`
	// 设备升级完成数
	ReleaseFinished *int64 `json:"release_finished,omitempty" xml:"release_finished,omitempty" require:"true"`
	// 工单状态变更时间
	// example:
	//
	// 2024-06-06 11:11:11
	StatusChangeTime *string `json:"status_change_time,omitempty" xml:"status_change_time,omitempty" require:"true"`
}

func (s IotbasicReleaseOrderInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicReleaseOrderInfo) GoString() string {
	return s.String()
}

func (s *IotbasicReleaseOrderInfo) SetApkName(v string) *IotbasicReleaseOrderInfo {
	s.ApkName = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetApkVersion(v string) *IotbasicReleaseOrderInfo {
	s.ApkVersion = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetOrderId(v string) *IotbasicReleaseOrderInfo {
	s.OrderId = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetOrderName(v string) *IotbasicReleaseOrderInfo {
	s.OrderName = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetStatus(v string) *IotbasicReleaseOrderInfo {
	s.Status = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetReleaseTime(v string) *IotbasicReleaseOrderInfo {
	s.ReleaseTime = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetReleaseTotal(v int64) *IotbasicReleaseOrderInfo {
	s.ReleaseTotal = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetReleaseFinished(v int64) *IotbasicReleaseOrderInfo {
	s.ReleaseFinished = &v
	return s
}

func (s *IotbasicReleaseOrderInfo) SetStatusChangeTime(v string) *IotbasicReleaseOrderInfo {
	s.StatusChangeTime = &v
	return s
}

// 知识库信息（I-0133）
type OpenApiKbInfo struct {
	// example:
	//
	// undefined
	KbId *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 映射kbName
	// example:
	//
	// undefined
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 映射kbDescription
	// example:
	//
	// undefined
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 枚举:OFFICIAL,CUSTOM
	// example:
	//
	// undefined
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
	// example:
	//
	// undefined
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
	// 映射docCount
	// example:
	//
	// undefined
	ContentCount *int64 `json:"content_count,omitempty" xml:"content_count,omitempty" require:"true"`
	// example:
	//
	// undefined
	ParagraphCount *int64 `json:"paragraph_count,omitempty" xml:"paragraph_count,omitempty" require:"true"`
	// 沿现有关联查询聚合；不新增版本账本
	// example:
	//
	// undefined
	AssociatedProductKeys []*string `json:"associated_product_keys,omitempty" xml:"associated_product_keys,omitempty" require:"true" type:"Repeated"`
	// 归属实例ID（按实例创建的知识库）；租户范围库为 null
	// example:
	//
	// undefined
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s OpenApiKbInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiKbInfo) GoString() string {
	return s.String()
}

func (s *OpenApiKbInfo) SetKbId(v string) *OpenApiKbInfo {
	s.KbId = &v
	return s
}

func (s *OpenApiKbInfo) SetName(v string) *OpenApiKbInfo {
	s.Name = &v
	return s
}

func (s *OpenApiKbInfo) SetDescription(v string) *OpenApiKbInfo {
	s.Description = &v
	return s
}

func (s *OpenApiKbInfo) SetProvider(v string) *OpenApiKbInfo {
	s.Provider = &v
	return s
}

func (s *OpenApiKbInfo) SetEnable(v bool) *OpenApiKbInfo {
	s.Enable = &v
	return s
}

func (s *OpenApiKbInfo) SetContentCount(v int64) *OpenApiKbInfo {
	s.ContentCount = &v
	return s
}

func (s *OpenApiKbInfo) SetParagraphCount(v int64) *OpenApiKbInfo {
	s.ParagraphCount = &v
	return s
}

func (s *OpenApiKbInfo) SetAssociatedProductKeys(v []*string) *OpenApiKbInfo {
	s.AssociatedProductKeys = v
	return s
}

func (s *OpenApiKbInfo) SetInstanceId(v string) *OpenApiKbInfo {
	s.InstanceId = &v
	return s
}

// AI仪表下发请求响应
type AiPanelPushResponse struct {
	// 是否已成功进入设备下发链路
	// example:
	//
	// true
	Accepted *bool `json:"accepted,omitempty" xml:"accepted,omitempty"`
	// 任务标识，与请求消息标识一致
	// example:
	//
	// ac1002c017876357242061390225
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s AiPanelPushResponse) String() string {
	return tea.Prettify(s)
}

func (s AiPanelPushResponse) GoString() string {
	return s.String()
}

func (s *AiPanelPushResponse) SetAccepted(v bool) *AiPanelPushResponse {
	s.Accepted = &v
	return s
}

func (s *AiPanelPushResponse) SetTaskId(v string) *AiPanelPushResponse {
	s.TaskId = &v
	return s
}

// iotbasic项目空间信息
type ProjectSpaceInfo struct {
	// 项目名称
	// example:
	//
	// 温控节能
	ProjectName *string `json:"project_name,omitempty" xml:"project_name,omitempty" require:"true"`
	// 项目编码
	// example:
	//
	// TEMP_CONTROL
	ProjectCode *string `json:"project_code,omitempty" xml:"project_code,omitempty" require:"true"`
	// 项目描述
	// example:
	//
	// 这是描述
	ProjectDesc *string `json:"project_desc,omitempty" xml:"project_desc,omitempty"`
}

func (s ProjectSpaceInfo) String() string {
	return tea.Prettify(s)
}

func (s ProjectSpaceInfo) GoString() string {
	return s.String()
}

func (s *ProjectSpaceInfo) SetProjectName(v string) *ProjectSpaceInfo {
	s.ProjectName = &v
	return s
}

func (s *ProjectSpaceInfo) SetProjectCode(v string) *ProjectSpaceInfo {
	s.ProjectCode = &v
	return s
}

func (s *ProjectSpaceInfo) SetProjectDesc(v string) *ProjectSpaceInfo {
	s.ProjectDesc = &v
	return s
}

// 查询交易结果信息
type QueryTransactionResultInfo struct {
	// 区块hash
	// example:
	//
	// 123
	BlockHash *string `json:"block_hash,omitempty" xml:"block_hash,omitempty"`
	// 父区块hash
	// example:
	//
	// 123
	ParentBlockHash *string `json:"parent_block_hash,omitempty" xml:"parent_block_hash,omitempty"`
	// 交易时间戳
	// example:
	//
	// 123
	Timestamp *string `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
	// 该交易所能消耗的最大gas
	Gas *int64 `json:"gas,omitempty" xml:"gas,omitempty"`
	// 交易发起方账户
	// example:
	//
	// 123
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// 交易接收方账户
	// example:
	//
	// 123
	To *string `json:"to,omitempty" xml:"to,omitempty"`
	// 交易类型
	// example:
	//
	// 123
	TxType *string `json:"tx_type,omitempty" xml:"tx_type,omitempty"`
	// 交易返回的数据
	Data *QueryChainDataTransactionResultData `json:"data,omitempty" xml:"data,omitempty"`
}

func (s QueryTransactionResultInfo) String() string {
	return tea.Prettify(s)
}

func (s QueryTransactionResultInfo) GoString() string {
	return s.String()
}

func (s *QueryTransactionResultInfo) SetBlockHash(v string) *QueryTransactionResultInfo {
	s.BlockHash = &v
	return s
}

func (s *QueryTransactionResultInfo) SetParentBlockHash(v string) *QueryTransactionResultInfo {
	s.ParentBlockHash = &v
	return s
}

func (s *QueryTransactionResultInfo) SetTimestamp(v string) *QueryTransactionResultInfo {
	s.Timestamp = &v
	return s
}

func (s *QueryTransactionResultInfo) SetGas(v int64) *QueryTransactionResultInfo {
	s.Gas = &v
	return s
}

func (s *QueryTransactionResultInfo) SetFrom(v string) *QueryTransactionResultInfo {
	s.From = &v
	return s
}

func (s *QueryTransactionResultInfo) SetTo(v string) *QueryTransactionResultInfo {
	s.To = &v
	return s
}

func (s *QueryTransactionResultInfo) SetTxType(v string) *QueryTransactionResultInfo {
	s.TxType = &v
	return s
}

func (s *QueryTransactionResultInfo) SetData(v *QueryChainDataTransactionResultData) *QueryTransactionResultInfo {
	s.Data = v
	return s
}

// 设备模块版本明细
type OtaModuleVersionItemResponse struct {
	// 对外模块定位信息
	// example:
	//
	// undefined
	ModuleLocator *ModuleLocator `json:"module_locator,omitempty" xml:"module_locator,omitempty"`
	// 设备最近一次被接受的上报版本号
	// example:
	//
	// 1.0.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// 设备上报时间戳，单位毫秒。
	// example:
	//
	// 设备上报时间戳，单位毫秒。
	ReportedAt *string `json:"reported_at,omitempty" xml:"reported_at,omitempty"`
}

func (s OtaModuleVersionItemResponse) String() string {
	return tea.Prettify(s)
}

func (s OtaModuleVersionItemResponse) GoString() string {
	return s.String()
}

func (s *OtaModuleVersionItemResponse) SetModuleLocator(v *ModuleLocator) *OtaModuleVersionItemResponse {
	s.ModuleLocator = v
	return s
}

func (s *OtaModuleVersionItemResponse) SetVersion(v string) *OtaModuleVersionItemResponse {
	s.Version = &v
	return s
}

func (s *OtaModuleVersionItemResponse) SetReportedAt(v string) *OtaModuleVersionItemResponse {
	s.ReportedAt = &v
	return s
}

// 信物链存证请求结构体
type EvidenceStorageReq struct {
	// 业务数据，原文上链，或者加密（label若为CRYPTO）上链，上链后的业务数据，通过授权可被区块链其他业务方查询
	// example:
	//
	// [{"content":"{业务数据}","label":"CRYPTO","timestamp":0}]
	BizData *string `json:"biz_data,omitempty" xml:"biz_data,omitempty"`
	// 不同上链方式
	// 空/"": 默认
	// "TTTS": 溯源
	// "IOTPAY": 支付
	// "CZ": 存证
	// "RAW":文本
	// example:
	//
	// "CZ"
	Category *string `json:"category,omitempty" xml:"category,omitempty" require:"true"`
	// 上链实体id(设备/空间)
	// 不可和project_uid同时为空
	// example:
	//
	// "did:iot:a9147bd2b83d4732b56dc06b346588f5619f80a2d4d2412fab535cbd37293a00"
	IotDid *string `json:"iot_did,omitempty" xml:"iot_did,omitempty"`
	// 需要上链的证据的哈希值
	// example:
	//
	// "ace1213412313"
	Hash *string `json:"hash,omitempty" xml:"hash,omitempty"`
	// 上链的附属信息
	// example:
	//
	// "附属信息json"
	MetaJson *string `json:"meta_json,omitempty" xml:"meta_json,omitempty"`
	// 上链的项目id,
	// 不可和iot_did同时为空
	// example:
	//
	// "上链的项目id"
	ProjectUid *string `json:"project_uid,omitempty" xml:"project_uid,omitempty"`
}

func (s EvidenceStorageReq) String() string {
	return tea.Prettify(s)
}

func (s EvidenceStorageReq) GoString() string {
	return s.String()
}

func (s *EvidenceStorageReq) SetBizData(v string) *EvidenceStorageReq {
	s.BizData = &v
	return s
}

func (s *EvidenceStorageReq) SetCategory(v string) *EvidenceStorageReq {
	s.Category = &v
	return s
}

func (s *EvidenceStorageReq) SetIotDid(v string) *EvidenceStorageReq {
	s.IotDid = &v
	return s
}

func (s *EvidenceStorageReq) SetHash(v string) *EvidenceStorageReq {
	s.Hash = &v
	return s
}

func (s *EvidenceStorageReq) SetMetaJson(v string) *EvidenceStorageReq {
	s.MetaJson = &v
	return s
}

func (s *EvidenceStorageReq) SetProjectUid(v string) *EvidenceStorageReq {
	s.ProjectUid = &v
	return s
}

// iotbasic项目品类信息
type CategoryInfo struct {
	// 品类名称
	// example:
	//
	// 电力仪表
	CategoryName *string `json:"category_name,omitempty" xml:"category_name,omitempty" require:"true"`
	// 品类编码
	// example:
	//
	// ant_power_meter
	CategoryCode *string `json:"category_code,omitempty" xml:"category_code,omitempty" require:"true"`
	// 描述内容
	// example:
	//
	// 这是描述
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// 行业
	// example:
	//
	// 工业
	Industry *string `json:"industry,omitempty" xml:"industry,omitempty" require:"true"`
	// 场景
	// example:
	//
	// 智能工业
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
}

func (s CategoryInfo) String() string {
	return tea.Prettify(s)
}

func (s CategoryInfo) GoString() string {
	return s.String()
}

func (s *CategoryInfo) SetCategoryName(v string) *CategoryInfo {
	s.CategoryName = &v
	return s
}

func (s *CategoryInfo) SetCategoryCode(v string) *CategoryInfo {
	s.CategoryCode = &v
	return s
}

func (s *CategoryInfo) SetRemark(v string) *CategoryInfo {
	s.Remark = &v
	return s
}

func (s *CategoryInfo) SetIndustry(v string) *CategoryInfo {
	s.Industry = &v
	return s
}

func (s *CategoryInfo) SetScene(v string) *CategoryInfo {
	s.Scene = &v
	return s
}

// 清单访问范围项：一个场景及其允许访问的目标 ID 集合
type AccessScopeItem struct {
	// 场景码。范围项归属的业务场景，同一请求内可以出现多个不同场景的范围项。
	// example:
	//
	// SCENE_001
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 访问目标 ID 清单
	// example:
	//
	// ["dev-8801","dev-8802"]
	Targets []*string `json:"targets,omitempty" xml:"targets,omitempty" require:"true" type:"Repeated"`
}

func (s AccessScopeItem) String() string {
	return tea.Prettify(s)
}

func (s AccessScopeItem) GoString() string {
	return s.String()
}

func (s *AccessScopeItem) SetScene(v string) *AccessScopeItem {
	s.Scene = &v
	return s
}

func (s *AccessScopeItem) SetTargets(v []*string) *AccessScopeItem {
	s.Targets = v
	return s
}

// Agent挂载知识库项（IoTAgent kb.list 响应 items 元素）
type OpenApiKbMountItem struct {
	// 知识库ID
	// example:
	//
	// 7470569204104081408
	KbId *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 映射kbName
	// example:
	//
	// 产品使用手册
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 映射kbDescription
	// example:
	//
	// 产品使用说明与FAQ
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 枚举:OFFICIAL,CUSTOM
	// example:
	//
	// OFFICIAL
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
}

func (s OpenApiKbMountItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiKbMountItem) GoString() string {
	return s.String()
}

func (s *OpenApiKbMountItem) SetKbId(v string) *OpenApiKbMountItem {
	s.KbId = &v
	return s
}

func (s *OpenApiKbMountItem) SetName(v string) *OpenApiKbMountItem {
	s.Name = &v
	return s
}

func (s *OpenApiKbMountItem) SetDescription(v string) *OpenApiKbMountItem {
	s.Description = &v
	return s
}

func (s *OpenApiKbMountItem) SetProvider(v string) *OpenApiKbMountItem {
	s.Provider = &v
	return s
}

// 实体上链数据
type EntityChainData struct {
	// 实体ID
	// example:
	//
	// 123456
	EntityId *string `json:"entity_id,omitempty" xml:"entity_id,omitempty" require:"true"`
	// 数据原文
	// example:
	//
	// content
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// 数据原文对应的签名
	// example:
	//
	// 1ac3dfe2
	Sign *string `json:"sign,omitempty" xml:"sign,omitempty" require:"true"`
	// 数据原文上链哈希
	// example:
	//
	// 1f2a9ec2b
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
}

func (s EntityChainData) String() string {
	return tea.Prettify(s)
}

func (s EntityChainData) GoString() string {
	return s.String()
}

func (s *EntityChainData) SetEntityId(v string) *EntityChainData {
	s.EntityId = &v
	return s
}

func (s *EntityChainData) SetContent(v string) *EntityChainData {
	s.Content = &v
	return s
}

func (s *EntityChainData) SetSign(v string) *EntityChainData {
	s.Sign = &v
	return s
}

func (s *EntityChainData) SetTxHash(v string) *EntityChainData {
	s.TxHash = &v
	return s
}

// 数据模型
type DataModel struct {
	//  数据模型Id
	// example:
	//
	// 112233
	DataModelId *string `json:"data_model_id,omitempty" xml:"data_model_id,omitempty" require:"true"`
	// 数据模型名称
	// example:
	//
	// 检测设备模型
	DataModelName *string `json:"data_model_name,omitempty" xml:"data_model_name,omitempty"`
	// 数据模型
	// example:
	//
	// {          "PIC-URL": {                 "type": "string",                 "require":false              } }
	DataModel *string `json:"data_model,omitempty" xml:"data_model,omitempty" require:"true"`
	// 数据模型类别
	// example:
	//
	// ORDER
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 用户自定义版本
	// example:
	//
	// V1.0
	CustomerVersion *string `json:"customer_version,omitempty" xml:"customer_version,omitempty"`
	// 数据样例
	// example:
	//
	// {"name":"zhangsan"}
	DataDemo *string `json:"data_demo,omitempty" xml:"data_demo,omitempty"`
}

func (s DataModel) String() string {
	return tea.Prettify(s)
}

func (s DataModel) GoString() string {
	return s.String()
}

func (s *DataModel) SetDataModelId(v string) *DataModel {
	s.DataModelId = &v
	return s
}

func (s *DataModel) SetDataModelName(v string) *DataModel {
	s.DataModelName = &v
	return s
}

func (s *DataModel) SetDataModel(v string) *DataModel {
	s.DataModel = &v
	return s
}

func (s *DataModel) SetBizType(v string) *DataModel {
	s.BizType = &v
	return s
}

func (s *DataModel) SetCustomerVersion(v string) *DataModel {
	s.CustomerVersion = &v
	return s
}

func (s *DataModel) SetDataDemo(v string) *DataModel {
	s.DataDemo = &v
	return s
}

// 溯源防伪码生成请求的响应数据
type BaiQrcodeGenerateRespData struct {
	// 二维码的base64字符串
	// example:
	//
	// /9j/4QyXRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEa......
	GenerateResult *string `json:"generate_result,omitempty" xml:"generate_result,omitempty" require:"true"`
	// 生成结果码
	// example:
	//
	// 200
	GenerateCode *string `json:"generate_code,omitempty" xml:"generate_code,omitempty" require:"true"`
	// 用于异常场景下细化错误信息
	// example:
	//
	// 码值不正确
	GenerateMessage *string `json:"generate_message,omitempty" xml:"generate_message,omitempty" require:"true"`
	// 生成失败时的解决方案，用于异常场景下细化错误信息
	// example:
	//
	// 请调整码值重试
	UnableGenerateSolution *string `json:"unable_generate_solution,omitempty" xml:"unable_generate_solution,omitempty" require:"true"`
}

func (s BaiQrcodeGenerateRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeGenerateRespData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeGenerateRespData) SetGenerateResult(v string) *BaiQrcodeGenerateRespData {
	s.GenerateResult = &v
	return s
}

func (s *BaiQrcodeGenerateRespData) SetGenerateCode(v string) *BaiQrcodeGenerateRespData {
	s.GenerateCode = &v
	return s
}

func (s *BaiQrcodeGenerateRespData) SetGenerateMessage(v string) *BaiQrcodeGenerateRespData {
	s.GenerateMessage = &v
	return s
}

func (s *BaiQrcodeGenerateRespData) SetUnableGenerateSolution(v string) *BaiQrcodeGenerateRespData {
	s.UnableGenerateSolution = &v
	return s
}

// xr通行证批量创建成功列表
type XrTicketPoolSuccessList struct {
	// 租户id
	// example:
	//
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 资源id
	// example:
	//
	// 资源id
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty" require:"true"`
	// 有效期
	// example:
	//
	// 2022-10-02
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" require:"true"`
	// 体验时长
	// example:
	//
	// 60(单位分)
	TestTime *int64 `json:"test_time,omitempty" xml:"test_time,omitempty" require:"true"`
	// vr设备集合
	// example:
	//
	// json或数组
	XrApps *string `json:"xr_apps,omitempty" xml:"xr_apps,omitempty"`
	// 券池最大数
	// example:
	//
	// 200
	MaxPoolCount *int64 `json:"max_pool_count,omitempty" xml:"max_pool_count,omitempty" require:"true"`
	// 券池名称
	// example:
	//
	// 券池名称
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty" require:"true"`
}

func (s XrTicketPoolSuccessList) String() string {
	return tea.Prettify(s)
}

func (s XrTicketPoolSuccessList) GoString() string {
	return s.String()
}

func (s *XrTicketPoolSuccessList) SetTenantId(v string) *XrTicketPoolSuccessList {
	s.TenantId = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetResourceId(v string) *XrTicketPoolSuccessList {
	s.ResourceId = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetValidTime(v string) *XrTicketPoolSuccessList {
	s.ValidTime = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetTestTime(v int64) *XrTicketPoolSuccessList {
	s.TestTime = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetXrApps(v string) *XrTicketPoolSuccessList {
	s.XrApps = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetMaxPoolCount(v int64) *XrTicketPoolSuccessList {
	s.MaxPoolCount = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetXrTicketPoolName(v string) *XrTicketPoolSuccessList {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrTicketPoolSuccessList) SetXrVerificationType(v string) *XrTicketPoolSuccessList {
	s.XrVerificationType = &v
	return s
}

// 智能体信息视图对象
type AgentInfoVO struct {
	// 智能体ID
	// example:
	//
	// 7265889323732762624
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 智能体名称
	// example:
	//
	// 小蚁
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 语言编码
	// example:
	//
	// zh
	LangCode *string `json:"lang_code,omitempty" xml:"lang_code,omitempty" require:"true"`
	// 音色ID
	// example:
	//
	// longjing_v2
	TtsVoiceId *string `json:"tts_voice_id,omitempty" xml:"tts_voice_id,omitempty" require:"true"`
	// 系统提示词
	// example:
	//
	// 你是一个某某智能体
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty" require:"true"`
	// 可选模型列表
	// example:
	//
	// [{"label":"qwen-plus","value":"qwen-plus"},{"label":"glm4.7","value":"glm4.7"},{"label":"glm5","value":"glm5"}]
	LlmModelList []*DictionaryInfoBO `json:"llm_model_list,omitempty" xml:"llm_model_list,omitempty" type:"Repeated"`
	// 可选音色列表
	// example:
	//
	// [{"label":"甜甜（女声普通话）","value":"Tina"},{"label":"拉迪奥·戈尔（男声葡萄牙语）","value":"Radio Gol"}]
	TtsVoiceList []*DictionaryInfoBO `json:"tts_voice_list,omitempty" xml:"tts_voice_list,omitempty" type:"Repeated"`
	// 可选语言列表
	// example:
	//
	// [{"label": "中文","value": "zh"},{"label": "英文","value": "en"}]
	LanguageList []*DictionaryInfoBO `json:"language_list,omitempty" xml:"language_list,omitempty" type:"Repeated"`
	// 父模板智能体名称
	// example:
	//
	// 小蚁模板
	ParentTemplateAgentName *string `json:"parent_template_agent_name,omitempty" xml:"parent_template_agent_name,omitempty"`
}

func (s AgentInfoVO) String() string {
	return tea.Prettify(s)
}

func (s AgentInfoVO) GoString() string {
	return s.String()
}

func (s *AgentInfoVO) SetAgentId(v string) *AgentInfoVO {
	s.AgentId = &v
	return s
}

func (s *AgentInfoVO) SetAgentName(v string) *AgentInfoVO {
	s.AgentName = &v
	return s
}

func (s *AgentInfoVO) SetLangCode(v string) *AgentInfoVO {
	s.LangCode = &v
	return s
}

func (s *AgentInfoVO) SetTtsVoiceId(v string) *AgentInfoVO {
	s.TtsVoiceId = &v
	return s
}

func (s *AgentInfoVO) SetSystemPrompt(v string) *AgentInfoVO {
	s.SystemPrompt = &v
	return s
}

func (s *AgentInfoVO) SetLlmModelList(v []*DictionaryInfoBO) *AgentInfoVO {
	s.LlmModelList = v
	return s
}

func (s *AgentInfoVO) SetTtsVoiceList(v []*DictionaryInfoBO) *AgentInfoVO {
	s.TtsVoiceList = v
	return s
}

func (s *AgentInfoVO) SetLanguageList(v []*DictionaryInfoBO) *AgentInfoVO {
	s.LanguageList = v
	return s
}

func (s *AgentInfoVO) SetParentTemplateAgentName(v string) *AgentInfoVO {
	s.ParentTemplateAgentName = &v
	return s
}

// AiAgentThingModelData
type AiAgentThingModelData struct {
	DataId     *string `json:"data_id,omitempty" xml:"data_id,omitempty" require:"true"`
	UserId     *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	DeviceId   *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	FeatureId  *string `json:"feature_id,omitempty" xml:"feature_id,omitempty" require:"true"`
	ReportTime *string `json:"report_time,omitempty" xml:"report_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	Content    *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
}

func (s AiAgentThingModelData) String() string {
	return tea.Prettify(s)
}

func (s AiAgentThingModelData) GoString() string {
	return s.String()
}

func (s *AiAgentThingModelData) SetDataId(v string) *AiAgentThingModelData {
	s.DataId = &v
	return s
}

func (s *AiAgentThingModelData) SetUserId(v string) *AiAgentThingModelData {
	s.UserId = &v
	return s
}

func (s *AiAgentThingModelData) SetDeviceId(v string) *AiAgentThingModelData {
	s.DeviceId = &v
	return s
}

func (s *AiAgentThingModelData) SetFeatureId(v string) *AiAgentThingModelData {
	s.FeatureId = &v
	return s
}

func (s *AiAgentThingModelData) SetReportTime(v string) *AiAgentThingModelData {
	s.ReportTime = &v
	return s
}

func (s *AiAgentThingModelData) SetContent(v string) *AiAgentThingModelData {
	s.Content = &v
	return s
}

// 要素关系信息
type AssetElementRelationInfo struct {
	// 来源要素ID
	// example:
	//
	// 112233
	SourceElementId *string `json:"source_element_id,omitempty" xml:"source_element_id,omitempty" require:"true"`
	// 目标要素ID
	// example:
	//
	// 112233
	TargetElementId *string `json:"target_element_id,omitempty" xml:"target_element_id,omitempty" require:"true"`
	// 关联类型
	// example:
	//
	// 1
	RelationType *int64 `json:"relation_type,omitempty" xml:"relation_type,omitempty" require:"true"`
	// 关联依据类型
	// example:
	//
	// NORMAL
	RelationDependencyType *string `json:"relation_dependency_type,omitempty" xml:"relation_dependency_type,omitempty"`
	// 关联依据
	// example:
	//
	// {...}
	RelationDependency *string `json:"relation_dependency,omitempty" xml:"relation_dependency,omitempty"`
	// 项目ID
	// example:
	//
	// 112233
	ProjectId *string `json:"project_id,omitempty" xml:"project_id,omitempty" require:"true"`
	// 来源要素名称
	// example:
	//
	// 来源要素
	SourceElementName *string `json:"source_element_name,omitempty" xml:"source_element_name,omitempty" require:"true"`
	// 目标要素名称
	// example:
	//
	// 目标要素
	TargetElementName *string `json:"target_element_name,omitempty" xml:"target_element_name,omitempty" require:"true"`
}

func (s AssetElementRelationInfo) String() string {
	return tea.Prettify(s)
}

func (s AssetElementRelationInfo) GoString() string {
	return s.String()
}

func (s *AssetElementRelationInfo) SetSourceElementId(v string) *AssetElementRelationInfo {
	s.SourceElementId = &v
	return s
}

func (s *AssetElementRelationInfo) SetTargetElementId(v string) *AssetElementRelationInfo {
	s.TargetElementId = &v
	return s
}

func (s *AssetElementRelationInfo) SetRelationType(v int64) *AssetElementRelationInfo {
	s.RelationType = &v
	return s
}

func (s *AssetElementRelationInfo) SetRelationDependencyType(v string) *AssetElementRelationInfo {
	s.RelationDependencyType = &v
	return s
}

func (s *AssetElementRelationInfo) SetRelationDependency(v string) *AssetElementRelationInfo {
	s.RelationDependency = &v
	return s
}

func (s *AssetElementRelationInfo) SetProjectId(v string) *AssetElementRelationInfo {
	s.ProjectId = &v
	return s
}

func (s *AssetElementRelationInfo) SetSourceElementName(v string) *AssetElementRelationInfo {
	s.SourceElementName = &v
	return s
}

func (s *AssetElementRelationInfo) SetTargetElementName(v string) *AssetElementRelationInfo {
	s.TargetElementName = &v
	return s
}

// 设备注册失败对象
type IotBasicDeviceRegisterFail struct {
	// 设备名称
	// example:
	//
	// 12321321
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// 2088xx
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 错误编码
	// example:
	//
	// code
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 错误描述
	// example:
	//
	// message
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

func (s IotBasicDeviceRegisterFail) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceRegisterFail) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceRegisterFail) SetDeviceName(v string) *IotBasicDeviceRegisterFail {
	s.DeviceName = &v
	return s
}

func (s *IotBasicDeviceRegisterFail) SetDeviceSn(v string) *IotBasicDeviceRegisterFail {
	s.DeviceSn = &v
	return s
}

func (s *IotBasicDeviceRegisterFail) SetCode(v string) *IotBasicDeviceRegisterFail {
	s.Code = &v
	return s
}

func (s *IotBasicDeviceRegisterFail) SetMessage(v string) *IotBasicDeviceRegisterFail {
	s.Message = &v
	return s
}

// 设备信息
type Device struct {
	// 设备ID，一般是设备的出厂编码或业务上的资产ID
	// example:
	//
	// 123ABC
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 数据模型Id
	// example:
	//
	// 112233
	DeviceDataModelId *string `json:"device_data_model_id,omitempty" xml:"device_data_model_id,omitempty" require:"true"`
	// 场景码
	// example:
	//
	// SCENE1
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// imei号
	// example:
	//
	// 223344
	DeviceImei *string `json:"device_imei,omitempty" xml:"device_imei,omitempty" require:"true"`
	// 设备名称
	// example:
	//
	// 设备1号
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// 设备厂商名称
	// example:
	//
	// 浙江一厂
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty"`
	// 设备ICCID
	//
	//
	// example:
	//
	// a1234
	DeviceIccid *string `json:"device_iccid,omitempty" xml:"device_iccid,omitempty"`
	// 设备扩展信息
	// example:
	//
	// {“”:""}
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
	// 设备链上Id
	// example:
	//
	// 223344
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty" require:"true"`
	// 上链哈希
	// example:
	//
	// 3344
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 上链时间
	// example:
	//
	// 224455
	TxTime *int64 `json:"tx_time,omitempty" xml:"tx_time,omitempty" require:"true"`
	// 设备类型编码，必填，对应资管平台中的设备类型
	//
	// 枚举值：
	//
	// 车辆 1000
	// 车辆 四轮车 1001
	// 车辆 四轮车 纯电四轮车 1002
	// 车辆 四轮车 混动四轮车 1003
	// 车辆 四轮车 燃油四轮车 1004
	// 车辆 两轮车 1011
	// 车辆 两轮车 两轮单车 1012
	// 车辆 两轮车 两轮助力车 1013
	//
	// 换电柜 2000
	// 换电柜 二轮车换电柜 2001
	//
	// 电池 3000
	// 电池 磷酸铁电池 3001
	// 电池 三元锂电池 3002
	//
	// 回收设备 4000
	//
	// 垃圾分类回收 4001
	//
	// 洗车机 5000
	// example:
	//
	// 5000
	DeviceTypeCode *int64 `json:"device_type_code,omitempty" xml:"device_type_code,omitempty" require:"true"`
	// 单价
	// example:
	//
	// 1000
	InitialPrice *int64 `json:"initial_price,omitempty" xml:"initial_price,omitempty" require:"true"`
	// 投放时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 出厂时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	FactoryTime *string `json:"factory_time,omitempty" xml:"factory_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 设备状态，取值范围：NORMAL、OFFLINE、UNREGISTER
	// example:
	//
	// NORMAL
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty"`
	// 可信设备ID
	// example:
	//
	// 7006071575276187649
	TrustiotDeviceId *int64 `json:"trustiot_device_id,omitempty" xml:"trustiot_device_id,omitempty" require:"true"`
}

func (s Device) String() string {
	return tea.Prettify(s)
}

func (s Device) GoString() string {
	return s.String()
}

func (s *Device) SetDeviceId(v string) *Device {
	s.DeviceId = &v
	return s
}

func (s *Device) SetDeviceDataModelId(v string) *Device {
	s.DeviceDataModelId = &v
	return s
}

func (s *Device) SetScene(v string) *Device {
	s.Scene = &v
	return s
}

func (s *Device) SetDeviceImei(v string) *Device {
	s.DeviceImei = &v
	return s
}

func (s *Device) SetDeviceName(v string) *Device {
	s.DeviceName = &v
	return s
}

func (s *Device) SetCorpName(v string) *Device {
	s.CorpName = &v
	return s
}

func (s *Device) SetDeviceIccid(v string) *Device {
	s.DeviceIccid = &v
	return s
}

func (s *Device) SetExtraInfo(v string) *Device {
	s.ExtraInfo = &v
	return s
}

func (s *Device) SetChainDeviceId(v string) *Device {
	s.ChainDeviceId = &v
	return s
}

func (s *Device) SetTxHash(v string) *Device {
	s.TxHash = &v
	return s
}

func (s *Device) SetTxTime(v int64) *Device {
	s.TxTime = &v
	return s
}

func (s *Device) SetDeviceTypeCode(v int64) *Device {
	s.DeviceTypeCode = &v
	return s
}

func (s *Device) SetInitialPrice(v int64) *Device {
	s.InitialPrice = &v
	return s
}

func (s *Device) SetReleaseTime(v string) *Device {
	s.ReleaseTime = &v
	return s
}

func (s *Device) SetFactoryTime(v string) *Device {
	s.FactoryTime = &v
	return s
}

func (s *Device) SetDeviceStatus(v string) *Device {
	s.DeviceStatus = &v
	return s
}

func (s *Device) SetTrustiotDeviceId(v int64) *Device {
	s.TrustiotDeviceId = &v
	return s
}

// 一次真实模型调用的结算明细
type TurnUsageModelCall struct {
	// 模型调用唯一标识，用于对账
	// example:
	//
	// undefined
	ModelCallId *string `json:"model_call_id,omitempty" xml:"model_call_id,omitempty" require:"true"`
	// 模型名
	// example:
	//
	// undefined
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// 调用执行状态：COMPLETED/FAILED/CANCELLED/UNKNOWN，不决定是否计费
	// example:
	//
	// undefined
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 输入 token
	// example:
	//
	// undefined
	InputTokens *int64 `json:"input_tokens,omitempty" xml:"input_tokens,omitempty"`
	// 输出 token
	// example:
	//
	// undefined
	OutputTokens *int64 `json:"output_tokens,omitempty" xml:"output_tokens,omitempty"`
	// token 总量
	// example:
	//
	// undefined
	TotalTokens *int64 `json:"total_tokens,omitempty" xml:"total_tokens,omitempty"`
	// 推理 token；未知不返回
	// example:
	//
	// undefined
	ReasoningTokens *int64 `json:"reasoning_tokens,omitempty" xml:"reasoning_tokens,omitempty"`
	// 缓存命中 token；未知不返回
	// example:
	//
	// undefined
	CachedReadTokens *int64 `json:"cached_read_tokens,omitempty" xml:"cached_read_tokens,omitempty"`
	// 缓存写入 token；未知不返回
	// example:
	//
	// undefined
	CachedWriteTokens *int64 `json:"cached_write_tokens,omitempty" xml:"cached_write_tokens,omitempty"`
	// 本次模型调用耗时（毫秒）
	// example:
	//
	// undefined
	ModelDurationMs *int64 `json:"model_duration_ms,omitempty" xml:"model_duration_ms,omitempty"`
}

func (s TurnUsageModelCall) String() string {
	return tea.Prettify(s)
}

func (s TurnUsageModelCall) GoString() string {
	return s.String()
}

func (s *TurnUsageModelCall) SetModelCallId(v string) *TurnUsageModelCall {
	s.ModelCallId = &v
	return s
}

func (s *TurnUsageModelCall) SetModel(v string) *TurnUsageModelCall {
	s.Model = &v
	return s
}

func (s *TurnUsageModelCall) SetStatus(v string) *TurnUsageModelCall {
	s.Status = &v
	return s
}

func (s *TurnUsageModelCall) SetInputTokens(v int64) *TurnUsageModelCall {
	s.InputTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetOutputTokens(v int64) *TurnUsageModelCall {
	s.OutputTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetTotalTokens(v int64) *TurnUsageModelCall {
	s.TotalTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetReasoningTokens(v int64) *TurnUsageModelCall {
	s.ReasoningTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetCachedReadTokens(v int64) *TurnUsageModelCall {
	s.CachedReadTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetCachedWriteTokens(v int64) *TurnUsageModelCall {
	s.CachedWriteTokens = &v
	return s
}

func (s *TurnUsageModelCall) SetModelDurationMs(v int64) *TurnUsageModelCall {
	s.ModelDurationMs = &v
	return s
}

// 额度消耗聚合项（I-0133）
type OpenApiQuotaConsumptionItem struct {
	// example:
	//
	// 2026-11-17T00:00:00+08:00
	PeriodStart *string `json:"period_start,omitempty" xml:"period_start,omitempty" require:"true"`
	// example:
	//
	// 2026-11-17T00:00:00+08:00
	PeriodEnd *string `json:"period_end,omitempty" xml:"period_end,omitempty" require:"true"`
	// 实际可靠统计区间起点；未覆盖为null
	// example:
	//
	// undefined
	CountedFrom *string `json:"counted_from,omitempty" xml:"counted_from,omitempty" require:"true"`
	// 实际可靠统计区间终点，不晚于asOf；未覆盖为null
	// example:
	//
	// undefined
	CountedTo *string `json:"counted_to,omitempty" xml:"counted_to,omitempty" require:"true"`
	// 整个周期的已提交扣款流水有可靠覆盖；不代表所有运行消费已发送结算
	// example:
	//
	// undefined
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty" require:"true"`
	// CONSUME毛消费；部分覆盖仅统计countedFrom/to，无可靠覆盖为null，不补0
	// example:
	//
	// undefined
	Used *int64 `json:"used,omitempty" xml:"used,omitempty" require:"true"`
	// 枚举:QUOTA_POINT
	// example:
	//
	// undefined
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty" require:"true"`
}

func (s OpenApiQuotaConsumptionItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiQuotaConsumptionItem) GoString() string {
	return s.String()
}

func (s *OpenApiQuotaConsumptionItem) SetPeriodStart(v string) *OpenApiQuotaConsumptionItem {
	s.PeriodStart = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetPeriodEnd(v string) *OpenApiQuotaConsumptionItem {
	s.PeriodEnd = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetCountedFrom(v string) *OpenApiQuotaConsumptionItem {
	s.CountedFrom = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetCountedTo(v string) *OpenApiQuotaConsumptionItem {
	s.CountedTo = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetComplete(v bool) *OpenApiQuotaConsumptionItem {
	s.Complete = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetUsed(v int64) *OpenApiQuotaConsumptionItem {
	s.Used = &v
	return s
}

func (s *OpenApiQuotaConsumptionItem) SetUnit(v string) *OpenApiQuotaConsumptionItem {
	s.Unit = &v
	return s
}

// 统一物联产品响应
type IotxProductResponse struct {
	// 主键id
	// example:
	//
	// 636804107650338816
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 租户id
	// example:
	//
	// POPVPRVV
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 行业id
	// example:
	//
	// 607848084638142464
	IndustryId *string `json:"industry_id,omitempty" xml:"industry_id,omitempty"`
	// 行业名称
	// example:
	//
	// 行业名称
	IndustryName *string `json:"industry_name,omitempty" xml:"industry_name,omitempty"`
	// 品类id
	// example:
	//
	// 607848648444874752
	CategoryId *string `json:"category_id,omitempty" xml:"category_id,omitempty"`
	// 品类名称
	// example:
	//
	// 品类名称
	CategoryName *string `json:"category_name,omitempty" xml:"category_name,omitempty"`
	// 可信物联唯一产品标识
	// example:
	//
	// B7uwSpw2dAaxhZ8nJt
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 三方物联网平台产品productKey
	// example:
	//
	// k03iddJl20m
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// 产品秘钥
	// example:
	//
	// 1wugvASuxxxxxxxxxx
	ProductSecret *string `json:"product_secret,omitempty" xml:"product_secret,omitempty"`
	// 节点类型：0-直连设备、1-网关设备、2-网关子设备
	// example:
	//
	// 0
	NodeType *int64 `json:"node_type,omitempty" xml:"node_type,omitempty"`
	// 联网方式：0-wifi、1-蜂窝、2-以太网、3-蓝牙、4-蓝牙+蜂窝网络
	// example:
	//
	// 0
	NetType *int64 `json:"net_type,omitempty" xml:"net_type,omitempty"`
	// 产品协议：MQTT\CoAP
	// example:
	//
	// MQTT
	ProductProtocol *string `json:"product_protocol,omitempty" xml:"product_protocol,omitempty"`
	// 接入网关协议:0-ZigBee协议、1-BLE协议、2-Modbus
	// example:
	//
	// 0
	ProtocolType *string `json:"protocol_type,omitempty" xml:"protocol_type,omitempty"`
	// 数据格式：0-Alink Json、1-自定义透传
	// example:
	//
	// 0
	DataFormat *string `json:"data_format,omitempty" xml:"data_format,omitempty"`
	// 认证类型：默认不认证
	// example:
	//
	// 0
	AuthType *int64 `json:"auth_type,omitempty" xml:"auth_type,omitempty"`
	// 数据校验级别：0-免校验、1-弱校验
	// example:
	//
	// 0
	ValidateType *int64 `json:"validate_type,omitempty" xml:"validate_type,omitempty"`
	// 发布状态：0-未发布、1-已发布
	// example:
	//
	// 0
	PublishStatus *int64 `json:"publish_status,omitempty" xml:"publish_status,omitempty"`
	// 业务来源：ekyt-数字钥匙、trust-可信上链、ai_hardware-AI硬件
	// example:
	//
	// ekyt
	BizSource *string `json:"biz_source,omitempty" xml:"biz_source,omitempty"`
	// 产品的状态：0-开发中、1-已发布
	// example:
	//
	// 0
	ProductStatus *int64 `json:"product_status,omitempty" xml:"product_status,omitempty"`
	// 关联客户id
	// example:
	//
	// SAIGE
	CustomerId *string `json:"customer_id,omitempty" xml:"customer_id,omitempty"`
	// 可信物联实例Id
	// example:
	//
	// 8ws7jeelei
	TrustInstanceId *string `json:"trust_instance_id,omitempty" xml:"trust_instance_id,omitempty"`
	// 平台类型：0-alicloud、1-tuyaAli、2-自管
	// example:
	//
	// 1
	IotPlatform *int64 `json:"iot_platform,omitempty" xml:"iot_platform,omitempty"`
	// 产品描述
	// example:
	//
	// 产品描述
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 产品物模型
	// example:
	//
	// 产品物模型
	ThingModel *string `json:"thing_model,omitempty" xml:"thing_model,omitempty"`
	// 是否启用动态注册：0-关闭动态注册、1-启用动态注册(仅支持涂鸦平台)
	// example:
	//
	// 0
	EnableDynReg *int64 `json:"enable_dyn_reg,omitempty" xml:"enable_dyn_reg,omitempty"`
	// 创建时间
	// example:
	//
	// 1783389225000
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 1783389225000
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 租户名称
	// example:
	//
	// 租户名称
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty"`
}

func (s IotxProductResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxProductResponse) GoString() string {
	return s.String()
}

func (s *IotxProductResponse) SetId(v string) *IotxProductResponse {
	s.Id = &v
	return s
}

func (s *IotxProductResponse) SetTenantId(v string) *IotxProductResponse {
	s.TenantId = &v
	return s
}

func (s *IotxProductResponse) SetIndustryId(v string) *IotxProductResponse {
	s.IndustryId = &v
	return s
}

func (s *IotxProductResponse) SetIndustryName(v string) *IotxProductResponse {
	s.IndustryName = &v
	return s
}

func (s *IotxProductResponse) SetCategoryId(v string) *IotxProductResponse {
	s.CategoryId = &v
	return s
}

func (s *IotxProductResponse) SetCategoryName(v string) *IotxProductResponse {
	s.CategoryName = &v
	return s
}

func (s *IotxProductResponse) SetTrustProductKey(v string) *IotxProductResponse {
	s.TrustProductKey = &v
	return s
}

func (s *IotxProductResponse) SetProductKey(v string) *IotxProductResponse {
	s.ProductKey = &v
	return s
}

func (s *IotxProductResponse) SetProductName(v string) *IotxProductResponse {
	s.ProductName = &v
	return s
}

func (s *IotxProductResponse) SetProductSecret(v string) *IotxProductResponse {
	s.ProductSecret = &v
	return s
}

func (s *IotxProductResponse) SetNodeType(v int64) *IotxProductResponse {
	s.NodeType = &v
	return s
}

func (s *IotxProductResponse) SetNetType(v int64) *IotxProductResponse {
	s.NetType = &v
	return s
}

func (s *IotxProductResponse) SetProductProtocol(v string) *IotxProductResponse {
	s.ProductProtocol = &v
	return s
}

func (s *IotxProductResponse) SetProtocolType(v string) *IotxProductResponse {
	s.ProtocolType = &v
	return s
}

func (s *IotxProductResponse) SetDataFormat(v string) *IotxProductResponse {
	s.DataFormat = &v
	return s
}

func (s *IotxProductResponse) SetAuthType(v int64) *IotxProductResponse {
	s.AuthType = &v
	return s
}

func (s *IotxProductResponse) SetValidateType(v int64) *IotxProductResponse {
	s.ValidateType = &v
	return s
}

func (s *IotxProductResponse) SetPublishStatus(v int64) *IotxProductResponse {
	s.PublishStatus = &v
	return s
}

func (s *IotxProductResponse) SetBizSource(v string) *IotxProductResponse {
	s.BizSource = &v
	return s
}

func (s *IotxProductResponse) SetProductStatus(v int64) *IotxProductResponse {
	s.ProductStatus = &v
	return s
}

func (s *IotxProductResponse) SetCustomerId(v string) *IotxProductResponse {
	s.CustomerId = &v
	return s
}

func (s *IotxProductResponse) SetTrustInstanceId(v string) *IotxProductResponse {
	s.TrustInstanceId = &v
	return s
}

func (s *IotxProductResponse) SetIotPlatform(v int64) *IotxProductResponse {
	s.IotPlatform = &v
	return s
}

func (s *IotxProductResponse) SetDescription(v string) *IotxProductResponse {
	s.Description = &v
	return s
}

func (s *IotxProductResponse) SetThingModel(v string) *IotxProductResponse {
	s.ThingModel = &v
	return s
}

func (s *IotxProductResponse) SetEnableDynReg(v int64) *IotxProductResponse {
	s.EnableDynReg = &v
	return s
}

func (s *IotxProductResponse) SetGmtCreate(v string) *IotxProductResponse {
	s.GmtCreate = &v
	return s
}

func (s *IotxProductResponse) SetGmtModified(v string) *IotxProductResponse {
	s.GmtModified = &v
	return s
}

func (s *IotxProductResponse) SetTenantName(v string) *IotxProductResponse {
	s.TenantName = &v
	return s
}

// 菜鸟设备监控信息获取请求体
type ScfLeaseEqpInfoQueryRequest struct {
	// 设备识别号
	// example:
	//
	// 10010100101
	DeviceNo *string `json:"device_no,omitempty" xml:"device_no,omitempty" require:"true"`
	// 运营日期
	// example:
	//
	// 2021-07-20 11:34:00
	OperationDate *string `json:"operation_date,omitempty" xml:"operation_date,omitempty" require:"true"`
}

func (s ScfLeaseEqpInfoQueryRequest) String() string {
	return tea.Prettify(s)
}

func (s ScfLeaseEqpInfoQueryRequest) GoString() string {
	return s.String()
}

func (s *ScfLeaseEqpInfoQueryRequest) SetDeviceNo(v string) *ScfLeaseEqpInfoQueryRequest {
	s.DeviceNo = &v
	return s
}

func (s *ScfLeaseEqpInfoQueryRequest) SetOperationDate(v string) *ScfLeaseEqpInfoQueryRequest {
	s.OperationDate = &v
	return s
}

// 用户通行证详情
type XrUserTicketDetail struct {
	// 业务类型
	// example:
	//
	// XR_LEASE
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true"`
	// 所属客户
	// example:
	//
	// QWERTYUI
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 用户通行证编码
	// example:
	//
	// 8613356
	XrTicketCode *string `json:"xr_ticket_code,omitempty" xml:"xr_ticket_code,omitempty" require:"true"`
	// xr通行证资源池名称
	// example:
	//
	// 资源池001
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 用户id
	// example:
	//
	// 2088**
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 资源id
	// example:
	//
	// xsadds
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty" require:"true"`
	// 资源名称
	// example:
	//
	// 资源001
	ResourceName *string `json:"resource_name,omitempty" xml:"resource_name,omitempty" require:"true"`
	// 用户通行证状态
	// example:
	//
	// 待核销
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 有效期
	// example:
	//
	// 2023-03-28
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" require:"true"`
	// 实例id
	// example:
	//
	// 86871
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
	// 核销时间
	// example:
	//
	// 2018-10-10 10:10:00
	XrVerificationTime *string `json:"xr_verification_time,omitempty" xml:"xr_verification_time,omitempty"`
	// 体验开始时间
	// example:
	//
	// 2018-10-10 10:10:00
	SampleStartTime *string `json:"sample_start_time,omitempty" xml:"sample_start_time,omitempty"`
	// 体验结束时间
	// example:
	//
	// 2018-10-10 10:10:00
	SampleEndTime *string `json:"sample_end_time,omitempty" xml:"sample_end_time,omitempty"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty" require:"true"`
	// 实例名称
	// example:
	//
	// 实例001
	InstanceName *string `json:"instance_name,omitempty" xml:"instance_name,omitempty"`
	// 体验时长，分
	// example:
	//
	// 60
	TestTime *int64 `json:"test_time,omitempty" xml:"test_time,omitempty" require:"true"`
	// vr应用集合
	// example:
	//
	// vr应用集合
	XrApps *string `json:"xr_apps,omitempty" xml:"xr_apps,omitempty"`
}

func (s XrUserTicketDetail) String() string {
	return tea.Prettify(s)
}

func (s XrUserTicketDetail) GoString() string {
	return s.String()
}

func (s *XrUserTicketDetail) SetBizScene(v string) *XrUserTicketDetail {
	s.BizScene = &v
	return s
}

func (s *XrUserTicketDetail) SetTenantId(v string) *XrUserTicketDetail {
	s.TenantId = &v
	return s
}

func (s *XrUserTicketDetail) SetXrTicketCode(v string) *XrUserTicketDetail {
	s.XrTicketCode = &v
	return s
}

func (s *XrUserTicketDetail) SetXrTicketPoolName(v string) *XrUserTicketDetail {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrUserTicketDetail) SetUserId(v string) *XrUserTicketDetail {
	s.UserId = &v
	return s
}

func (s *XrUserTicketDetail) SetResourceId(v string) *XrUserTicketDetail {
	s.ResourceId = &v
	return s
}

func (s *XrUserTicketDetail) SetResourceName(v string) *XrUserTicketDetail {
	s.ResourceName = &v
	return s
}

func (s *XrUserTicketDetail) SetStatus(v string) *XrUserTicketDetail {
	s.Status = &v
	return s
}

func (s *XrUserTicketDetail) SetValidTime(v string) *XrUserTicketDetail {
	s.ValidTime = &v
	return s
}

func (s *XrUserTicketDetail) SetInstanceId(v string) *XrUserTicketDetail {
	s.InstanceId = &v
	return s
}

func (s *XrUserTicketDetail) SetXrVerificationTime(v string) *XrUserTicketDetail {
	s.XrVerificationTime = &v
	return s
}

func (s *XrUserTicketDetail) SetSampleStartTime(v string) *XrUserTicketDetail {
	s.SampleStartTime = &v
	return s
}

func (s *XrUserTicketDetail) SetSampleEndTime(v string) *XrUserTicketDetail {
	s.SampleEndTime = &v
	return s
}

func (s *XrUserTicketDetail) SetXrVerificationType(v string) *XrUserTicketDetail {
	s.XrVerificationType = &v
	return s
}

func (s *XrUserTicketDetail) SetInstanceName(v string) *XrUserTicketDetail {
	s.InstanceName = &v
	return s
}

func (s *XrUserTicketDetail) SetTestTime(v int64) *XrUserTicketDetail {
	s.TestTime = &v
	return s
}

func (s *XrUserTicketDetail) SetXrApps(v string) *XrUserTicketDetail {
	s.XrApps = &v
	return s
}

// 附件信息
type FileInfo struct {
	// 文件名称
	// example:
	//
	// 文件名称
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 文件类型
	// example:
	//
	// 文件类型
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// oss地址
	// example:
	//
	// oss地址
	Url *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	// 创建时间
	// example:
	//
	// 11223344556778899
	CreatedAt *int64 `json:"created_at,omitempty" xml:"created_at,omitempty" require:"true"`
	// id
	// example:
	//
	// 11223344556778899
	Id *string `json:"id,omitempty" xml:"id,omitempty" require:"true"`
}

func (s FileInfo) String() string {
	return tea.Prettify(s)
}

func (s FileInfo) GoString() string {
	return s.String()
}

func (s *FileInfo) SetName(v string) *FileInfo {
	s.Name = &v
	return s
}

func (s *FileInfo) SetType(v string) *FileInfo {
	s.Type = &v
	return s
}

func (s *FileInfo) SetUrl(v string) *FileInfo {
	s.Url = &v
	return s
}

func (s *FileInfo) SetCreatedAt(v int64) *FileInfo {
	s.CreatedAt = &v
	return s
}

func (s *FileInfo) SetId(v string) *FileInfo {
	s.Id = &v
	return s
}

// 商品鉴定返回结果
type BaiGoodsComparisonResponse struct {
	// 鉴定结果（REAL：为真   FAKE：为假   UNABLE_IDENTIFY：无法鉴定）
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
	// 鉴定补充信息
	// example:
	//
	// 鉴定成功
	IdentificationMessage *string `json:"identification_message,omitempty" xml:"identification_message,omitempty"`
	// 鉴定信息code
	// example:
	//
	// 200
	IdentificationCode *string `json:"identification_code,omitempty" xml:"identification_code,omitempty"`
}

func (s BaiGoodsComparisonResponse) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsComparisonResponse) GoString() string {
	return s.String()
}

func (s *BaiGoodsComparisonResponse) SetIdentificationResult(v string) *BaiGoodsComparisonResponse {
	s.IdentificationResult = &v
	return s
}

func (s *BaiGoodsComparisonResponse) SetIdentificationMessage(v string) *BaiGoodsComparisonResponse {
	s.IdentificationMessage = &v
	return s
}

func (s *BaiGoodsComparisonResponse) SetIdentificationCode(v string) *BaiGoodsComparisonResponse {
	s.IdentificationCode = &v
	return s
}

// 发行数据包
type DistributeDataPackage struct {
	// 原始数据
	DataList []*RawData `json:"data_list,omitempty" xml:"data_list,omitempty" require:"true" type:"Repeated"`
	// 发行设备Id
	// example:
	//
	// 244
	DistributeDeviceId *string `json:"distribute_device_id,omitempty" xml:"distribute_device_id,omitempty" require:"true"`
	// 打包时间
	PackageTime *int64 `json:"package_time,omitempty" xml:"package_time,omitempty" require:"true"`
}

func (s DistributeDataPackage) String() string {
	return tea.Prettify(s)
}

func (s DistributeDataPackage) GoString() string {
	return s.String()
}

func (s *DistributeDataPackage) SetDataList(v []*RawData) *DistributeDataPackage {
	s.DataList = v
	return s
}

func (s *DistributeDataPackage) SetDistributeDeviceId(v string) *DistributeDataPackage {
	s.DistributeDeviceId = &v
	return s
}

func (s *DistributeDataPackage) SetPackageTime(v int64) *DistributeDataPackage {
	s.PackageTime = &v
	return s
}

// iotbasic项目品类行业场景内容
type IotbasicCategoryIndustrySceneInfo struct {
	// 行业
	// example:
	//
	// 工业
	Industry *string `json:"industry,omitempty" xml:"industry,omitempty" require:"true"`
	// 场景
	// example:
	//
	// 智能工业
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
}

func (s IotbasicCategoryIndustrySceneInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicCategoryIndustrySceneInfo) GoString() string {
	return s.String()
}

func (s *IotbasicCategoryIndustrySceneInfo) SetIndustry(v string) *IotbasicCategoryIndustrySceneInfo {
	s.Industry = &v
	return s
}

func (s *IotbasicCategoryIndustrySceneInfo) SetScene(v string) *IotbasicCategoryIndustrySceneInfo {
	s.Scene = &v
	return s
}

// iotbasic设备模型固定属性
type IotbasicDeviceModelFixedAttributeInfo struct {
	// 属性说明
	// example:
	//
	// name
	AttributeName *string `json:"attribute_name,omitempty" xml:"attribute_name,omitempty" require:"true"`
	// 属性名称
	// example:
	//
	// value
	AttributeValue *string `json:"attribute_value,omitempty" xml:"attribute_value,omitempty" require:"true"`
	// 数据值类型
	// 字符串：string
	// 数字：long
	// example:
	//
	// string
	DataType *string `json:"data_type,omitempty" xml:"data_type,omitempty" require:"true"`
	// dataType为string时，表示数据长度最小值
	// dataType为long时，表示数据范围最小值
	DataRangeMin *int64 `json:"data_range_min,omitempty" xml:"data_range_min,omitempty" require:"true"`
	// dataType为string时，表示数据长度最大值
	// dataType为long时，表示数据范围最大值
	DataRangeMax *int64 `json:"data_range_max,omitempty" xml:"data_range_max,omitempty" require:"true"`
}

func (s IotbasicDeviceModelFixedAttributeInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDeviceModelFixedAttributeInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDeviceModelFixedAttributeInfo) SetAttributeName(v string) *IotbasicDeviceModelFixedAttributeInfo {
	s.AttributeName = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeInfo) SetAttributeValue(v string) *IotbasicDeviceModelFixedAttributeInfo {
	s.AttributeValue = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeInfo) SetDataType(v string) *IotbasicDeviceModelFixedAttributeInfo {
	s.DataType = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeInfo) SetDataRangeMin(v int64) *IotbasicDeviceModelFixedAttributeInfo {
	s.DataRangeMin = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeInfo) SetDataRangeMax(v int64) *IotbasicDeviceModelFixedAttributeInfo {
	s.DataRangeMax = &v
	return s
}

// 批量定时控车 批次详情
type BatchJobDetail struct {
	// 批次Id
	// example:
	//
	// ""
	BatchId *string `json:"batch_id,omitempty" xml:"batch_id,omitempty"`
	// 批次名称
	// example:
	//
	// ""
	BatchName *string `json:"batch_name,omitempty" xml:"batch_name,omitempty"`
	// 批次状态
	// example:
	//
	// ""
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 租户Id
	// example:
	//
	// ""
	TenantId *int64 `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 触发模式
	// example:
	//
	// ""
	TriggerMode *string `json:"trigger_mode,omitempty" xml:"trigger_mode,omitempty"`
	// 定时执行时间戳
	// example:
	//
	// 1765794345159
	ScheduledTime *int64 `json:"scheduled_time,omitempty" xml:"scheduled_time,omitempty"`
	// 实际开始时间戳
	// example:
	//
	// 1765794345159
	ActualStartTime *int64 `json:"actual_start_time,omitempty" xml:"actual_start_time,omitempty"`
	// 实际结束时间戳
	// example:
	//
	// 1765794345159
	ActualEndTime *int64 `json:"actual_end_time,omitempty" xml:"actual_end_time,omitempty"`
	// 总设备数
	// example:
	//
	// 1
	TotalCount *int64 `json:"total_count,omitempty" xml:"total_count,omitempty"`
	// 成功数
	// example:
	//
	// 1
	SuccessCount *int64 `json:"success_count,omitempty" xml:"success_count,omitempty"`
	// 失败数
	// example:
	//
	// 1
	FailedCount *int64 `json:"failed_count,omitempty" xml:"failed_count,omitempty"`
	// 操作人
	// example:
	//
	// ""
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
}

func (s BatchJobDetail) String() string {
	return tea.Prettify(s)
}

func (s BatchJobDetail) GoString() string {
	return s.String()
}

func (s *BatchJobDetail) SetBatchId(v string) *BatchJobDetail {
	s.BatchId = &v
	return s
}

func (s *BatchJobDetail) SetBatchName(v string) *BatchJobDetail {
	s.BatchName = &v
	return s
}

func (s *BatchJobDetail) SetStatus(v string) *BatchJobDetail {
	s.Status = &v
	return s
}

func (s *BatchJobDetail) SetTenantId(v int64) *BatchJobDetail {
	s.TenantId = &v
	return s
}

func (s *BatchJobDetail) SetTriggerMode(v string) *BatchJobDetail {
	s.TriggerMode = &v
	return s
}

func (s *BatchJobDetail) SetScheduledTime(v int64) *BatchJobDetail {
	s.ScheduledTime = &v
	return s
}

func (s *BatchJobDetail) SetActualStartTime(v int64) *BatchJobDetail {
	s.ActualStartTime = &v
	return s
}

func (s *BatchJobDetail) SetActualEndTime(v int64) *BatchJobDetail {
	s.ActualEndTime = &v
	return s
}

func (s *BatchJobDetail) SetTotalCount(v int64) *BatchJobDetail {
	s.TotalCount = &v
	return s
}

func (s *BatchJobDetail) SetSuccessCount(v int64) *BatchJobDetail {
	s.SuccessCount = &v
	return s
}

func (s *BatchJobDetail) SetFailedCount(v int64) *BatchJobDetail {
	s.FailedCount = &v
	return s
}

func (s *BatchJobDetail) SetOperator(v string) *BatchJobDetail {
	s.Operator = &v
	return s
}

// 统一物联OTA固件信息响应
type IotxOTAFirmwareResponse struct {
	// 主键id
	// example:
	//
	// 632909854293495808
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 创建时间
	// example:
	//
	// 1783934538000
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 1783934538000
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 租户id
	// example:
	//
	// POPVPRVV
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 可信物联唯一产品标识
	// example:
	//
	// FuPsO4bwFbyLSrQIiL
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// 固件包id
	// example:
	//
	// kzDuv4OzIInE0VH5z2x5030100
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// OTA升级包名称
	// example:
	//
	// OTA升级包名称
	FirmwareName *string `json:"firmware_name,omitempty" xml:"firmware_name,omitempty"`
	// 固件包URL
	// example:
	//
	// two_wheel_car/ota/GdzHGreIr4yBhJYHEg/jf_V1.0.65_hws-26-04-23_636999bb.bin
	FirmwareUrl *string `json:"firmware_url,omitempty" xml:"firmware_url,omitempty"`
	// 当前OTA升级包版本号
	// example:
	//
	// 1.0.0
	DestVersion *string `json:"dest_version,omitempty" xml:"dest_version,omitempty"`
	// OTA升级包内容的签名值
	// example:
	//
	// -
	FirmwareSign *string `json:"firmware_sign,omitempty" xml:"firmware_sign,omitempty"`
	// 升级包签名方法
	// example:
	//
	// MD5
	SignMethod *string `json:"sign_method,omitempty" xml:"sign_method,omitempty"`
	// OTA升级包描述信息
	// example:
	//
	// OTA升级包描述信息
	FirmwareDesc *string `json:"firmware_desc,omitempty" xml:"firmware_desc,omitempty"`
	// 升级包文件大小
	// example:
	//
	// 2204591
	FirmwareSize *int64 `json:"firmware_size,omitempty" xml:"firmware_size,omitempty"`
	// 升级包类型  0：整包升级包, 1: 差分升级包
	// example:
	//
	// 0
	FirmwareType *int64 `json:"firmware_type,omitempty" xml:"firmware_type,omitempty"`
	// 待升级OTA模块版本号
	// example:
	//
	// 1.0.0
	SrcVersion *string `json:"src_version,omitempty" xml:"src_version,omitempty"`
	// OTA模块名称
	// example:
	//
	// CAT1_OTA
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty"`
	// 是否需要在创建批量升级任务前通过升级包验证：0-不需要；1-需要
	// example:
	//
	// 0
	NeedToVerify *int64 `json:"need_to_verify,omitempty" xml:"need_to_verify,omitempty"`
	// 推送给设备的自定义信息
	// example:
	//
	// 推送给设备的自定义信息
	Udi *string `json:"udi,omitempty" xml:"udi,omitempty"`
	// 升级包验证状态：0-未验证、1-已验证
	// example:
	//
	// 1
	VerifyStatus *int64 `json:"verify_status,omitempty" xml:"verify_status,omitempty"`
	// 发布状态：0-未发布、1-已发布
	// example:
	//
	// 1
	PublishStatus *int64 `json:"publish_status,omitempty" xml:"publish_status,omitempty"`
	// 固件包支持通道列表
	// example:
	//
	// undefined
	SupportChannels []*string `json:"support_channels,omitempty" xml:"support_channels,omitempty" type:"Repeated"`
}

func (s IotxOTAFirmwareResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxOTAFirmwareResponse) GoString() string {
	return s.String()
}

func (s *IotxOTAFirmwareResponse) SetId(v string) *IotxOTAFirmwareResponse {
	s.Id = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetGmtCreate(v string) *IotxOTAFirmwareResponse {
	s.GmtCreate = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetGmtModified(v string) *IotxOTAFirmwareResponse {
	s.GmtModified = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetTenantId(v string) *IotxOTAFirmwareResponse {
	s.TenantId = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetTrustProductKey(v string) *IotxOTAFirmwareResponse {
	s.TrustProductKey = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetProductName(v string) *IotxOTAFirmwareResponse {
	s.ProductName = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareId(v string) *IotxOTAFirmwareResponse {
	s.FirmwareId = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareName(v string) *IotxOTAFirmwareResponse {
	s.FirmwareName = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareUrl(v string) *IotxOTAFirmwareResponse {
	s.FirmwareUrl = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetDestVersion(v string) *IotxOTAFirmwareResponse {
	s.DestVersion = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareSign(v string) *IotxOTAFirmwareResponse {
	s.FirmwareSign = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetSignMethod(v string) *IotxOTAFirmwareResponse {
	s.SignMethod = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareDesc(v string) *IotxOTAFirmwareResponse {
	s.FirmwareDesc = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareSize(v int64) *IotxOTAFirmwareResponse {
	s.FirmwareSize = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetFirmwareType(v int64) *IotxOTAFirmwareResponse {
	s.FirmwareType = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetSrcVersion(v string) *IotxOTAFirmwareResponse {
	s.SrcVersion = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetModuleName(v string) *IotxOTAFirmwareResponse {
	s.ModuleName = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetNeedToVerify(v int64) *IotxOTAFirmwareResponse {
	s.NeedToVerify = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetUdi(v string) *IotxOTAFirmwareResponse {
	s.Udi = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetVerifyStatus(v int64) *IotxOTAFirmwareResponse {
	s.VerifyStatus = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetPublishStatus(v int64) *IotxOTAFirmwareResponse {
	s.PublishStatus = &v
	return s
}

func (s *IotxOTAFirmwareResponse) SetSupportChannels(v []*string) *IotxOTAFirmwareResponse {
	s.SupportChannels = v
	return s
}

// 溯源防伪码质检请求的请求数据
type BaiQrcodeVerifyReqData struct {
	// 二维码图片url
	// example:
	//
	// http://xxxxxx
	QueryImageUrl *string `json:"query_image_url,omitempty" xml:"query_image_url,omitempty" require:"true"`
}

func (s BaiQrcodeVerifyReqData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeVerifyReqData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeVerifyReqData) SetQueryImageUrl(v string) *BaiQrcodeVerifyReqData {
	s.QueryImageUrl = &v
	return s
}

// 线下场设备元素
type XrVerificationModelVo struct {
	// 核销资源生成的实例，xr设备对应设备did
	// example:
	//
	// qsdfskjes
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 生成的实例名称，xr设备就的对应的具体设备sn
	// example:
	//
	// 设备sn
	InstanceName *string `json:"instance_name,omitempty" xml:"instance_name,omitempty" require:"true"`
	// 线下场有效期
	// example:
	//
	// 2022-10-02 09:10:09
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" require:"true"`
	// 服务状态：INIT初始化、SERVICING服务中、PAUSED已暂停、EXPIRED停用
	// example:
	//
	// INIT
	SeviceStatus *string `json:"sevice_status,omitempty" xml:"sevice_status,omitempty" require:"true"`
	// 设备状态：INIT 初始化、ONLINE 在线、OFFLINE 离线、FAULT 故障、ACTIVATED 激活
	// example:
	//
	// ONLINE
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty" require:"true"`
	// 唯一ID，对应线下场code
	// example:
	//
	// 唯一ID，对应线下场code
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty" require:"true"`
	// 对应线下场名称
	// example:
	//
	// 对应线下场名称
	ResourceName *string `json:"resource_name,omitempty" xml:"resource_name,omitempty" require:"true"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
}

func (s XrVerificationModelVo) String() string {
	return tea.Prettify(s)
}

func (s XrVerificationModelVo) GoString() string {
	return s.String()
}

func (s *XrVerificationModelVo) SetInstanceId(v string) *XrVerificationModelVo {
	s.InstanceId = &v
	return s
}

func (s *XrVerificationModelVo) SetInstanceName(v string) *XrVerificationModelVo {
	s.InstanceName = &v
	return s
}

func (s *XrVerificationModelVo) SetValidTime(v string) *XrVerificationModelVo {
	s.ValidTime = &v
	return s
}

func (s *XrVerificationModelVo) SetSeviceStatus(v string) *XrVerificationModelVo {
	s.SeviceStatus = &v
	return s
}

func (s *XrVerificationModelVo) SetDeviceStatus(v string) *XrVerificationModelVo {
	s.DeviceStatus = &v
	return s
}

func (s *XrVerificationModelVo) SetResourceId(v string) *XrVerificationModelVo {
	s.ResourceId = &v
	return s
}

func (s *XrVerificationModelVo) SetResourceName(v string) *XrVerificationModelVo {
	s.ResourceName = &v
	return s
}

func (s *XrVerificationModelVo) SetType(v string) *XrVerificationModelVo {
	s.Type = &v
	return s
}

// 智能问数据返回
type AskdataJobResult struct {
	// 任务ID
	// example:
	//
	// 97F385D2D8595AA4DC262C72965507
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty" require:"true"`
	// 唯一标识
	// example:
	//
	// 97F385D2D8595AA4DC262C72965507
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty" require:"true"`
}

func (s AskdataJobResult) String() string {
	return tea.Prettify(s)
}

func (s AskdataJobResult) GoString() string {
	return s.String()
}

func (s *AskdataJobResult) SetJobId(v string) *AskdataJobResult {
	s.JobId = &v
	return s
}

func (s *AskdataJobResult) SetRequestId(v string) *AskdataJobResult {
	s.RequestId = &v
	return s
}

// 实体身份注册请求结构体
type ThingsDidRegisterReq struct {
	// 业务编码，暂时保留，不需传入
	// example:
	//
	// null
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 信物链实体的所有者的分布式身份
	// example:
	//
	// "did:mychain:xxxxx"
	OwnerTenantDid *string `json:"owner_tenant_did,omitempty" xml:"owner_tenant_did,omitempty"`
	// 信物链实体附加信息 不同实体身份，有不同的json组织格式...
	// 参考
	// DeviceRegisterReqModel，
	// SpaceRegisterReqModel，
	// CorporateReqModel，
	// WarehouseReqModel，
	//
	// example:
	//
	// "附加信息"
	ThingExtraParams *string `json:"thing_extra_params,omitempty" xml:"thing_extra_params,omitempty"`
	// 原始id，租户内同一类型实体唯一
	// example:
	//
	// "租户下唯一ID"
	ThingOriginId *string `json:"thing_origin_id,omitempty" xml:"thing_origin_id,omitempty" require:"true"`
	// 实体原始名称
	// example:
	//
	// "摄像头a"
	ThingOriginName *string `json:"thing_origin_name,omitempty" xml:"thing_origin_name,omitempty" require:"true"`
	// 信物链实体身份
	// DID_TYPE_DEVICE_ALIYUN(0): 阿里云设备
	// DID_TYPE_DEVICE_PEGASUS(1): 链机设备
	// DID_TYPE_DEVICE_MCU(2): MCU设备
	// DID_TYPE_DEVICE_INTEL(3): intel设备
	// DID_TYPE_DEVICE_DEVICE(16384): 默认设备 ...
	// DID_TYPE_CORPORATE(65536): 组织实体
	// DID_TYPE_WAREHOUSE(131072)：仓库实体
	// DID_TYPE_SPACE(196608)： 空间实体
	// example:
	//
	// 0
	ThingType *int64 `json:"thing_type,omitempty" xml:"thing_type,omitempty" require:"true"`
	// 实体版本
	// example:
	//
	// "1.0.0"
	ThingVersion *string `json:"thing_version,omitempty" xml:"thing_version,omitempty" require:"true"`
	// 信物链实体的使用方的分布式身份列表
	// example:
	//
	// ["did:mychain:xxxx1","did:mychain:xxxx2"]
	UserDid []*string `json:"user_did,omitempty" xml:"user_did,omitempty" type:"Repeated"`
}

func (s ThingsDidRegisterReq) String() string {
	return tea.Prettify(s)
}

func (s ThingsDidRegisterReq) GoString() string {
	return s.String()
}

func (s *ThingsDidRegisterReq) SetBizType(v string) *ThingsDidRegisterReq {
	s.BizType = &v
	return s
}

func (s *ThingsDidRegisterReq) SetOwnerTenantDid(v string) *ThingsDidRegisterReq {
	s.OwnerTenantDid = &v
	return s
}

func (s *ThingsDidRegisterReq) SetThingExtraParams(v string) *ThingsDidRegisterReq {
	s.ThingExtraParams = &v
	return s
}

func (s *ThingsDidRegisterReq) SetThingOriginId(v string) *ThingsDidRegisterReq {
	s.ThingOriginId = &v
	return s
}

func (s *ThingsDidRegisterReq) SetThingOriginName(v string) *ThingsDidRegisterReq {
	s.ThingOriginName = &v
	return s
}

func (s *ThingsDidRegisterReq) SetThingType(v int64) *ThingsDidRegisterReq {
	s.ThingType = &v
	return s
}

func (s *ThingsDidRegisterReq) SetThingVersion(v string) *ThingsDidRegisterReq {
	s.ThingVersion = &v
	return s
}

func (s *ThingsDidRegisterReq) SetUserDid(v []*string) *ThingsDidRegisterReq {
	s.UserDid = v
	return s
}

// 统一物联OTA升级任务响应
type IotxOTATaskResponse struct {
	// 任务ID
	// example:
	//
	// 785c56486ff14f72aa53c0aff20b1760
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 设备名称
	// example:
	//
	// FF9999995FF10202603252F71EC54393
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// OTA批次ID
	// example:
	//
	// cef4fc962ee7456985d011d30d3f448f
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty"`
	// 固件ID
	// example:
	//
	// 84a1f449422946d2a4e87c1c23503f6b
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// 可信物联唯一产品标识
	// example:
	//
	// A7njznJkBrCCDdeIKl
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// 源版本
	// example:
	//
	// -
	SrcVersion *string `json:"src_version,omitempty" xml:"src_version,omitempty"`
	// 目标版本
	// example:
	//
	// 1.0.0
	DestVersion *string `json:"dest_version,omitempty" xml:"dest_version,omitempty"`
	// 任务状态：CONFIRM, QUEUED, NOTIFIED, IN_PROGRESS, SUCCEEDED, FAILED, CANCELED
	// example:
	//
	// CONFIRM
	TaskStatus *string `json:"task_status,omitempty" xml:"task_status,omitempty"`
	// 升级进度
	// example:
	//
	// 10
	Progress *string `json:"progress,omitempty" xml:"progress,omitempty"`
	// 任务描述
	// example:
	//
	// 任务描述
	TaskDesc *string `json:"task_desc,omitempty" xml:"task_desc,omitempty"`
	// 超时时间
	// example:
	//
	// 10
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty"`
	// 创建时间
	// example:
	//
	// 1783948258774
	UtcCreate *string `json:"utc_create,omitempty" xml:"utc_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 修改时间
	// example:
	//
	// 1783948258774
	UtcModified *string `json:"utc_modified,omitempty" xml:"utc_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 任务当前有效状态；历史任务统一为已失效；
	// example:
	//
	// PERMANENT_CANCELED
	EffectiveStatus *string `json:"effective_status,omitempty" xml:"effective_status,omitempty"`
	// 与任务当前有效状态对应的展示描述；历史成功任务不返回描述。
	// example:
	//
	// 与任务当前有效状态对应的展示描述；历史成功任务不返回描述。
	EffectiveTaskDesc *string `json:"effective_task_desc,omitempty" xml:"effective_task_desc,omitempty"`
}

func (s IotxOTATaskResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxOTATaskResponse) GoString() string {
	return s.String()
}

func (s *IotxOTATaskResponse) SetTaskId(v string) *IotxOTATaskResponse {
	s.TaskId = &v
	return s
}

func (s *IotxOTATaskResponse) SetDeviceName(v string) *IotxOTATaskResponse {
	s.DeviceName = &v
	return s
}

func (s *IotxOTATaskResponse) SetJobId(v string) *IotxOTATaskResponse {
	s.JobId = &v
	return s
}

func (s *IotxOTATaskResponse) SetFirmwareId(v string) *IotxOTATaskResponse {
	s.FirmwareId = &v
	return s
}

func (s *IotxOTATaskResponse) SetTrustProductKey(v string) *IotxOTATaskResponse {
	s.TrustProductKey = &v
	return s
}

func (s *IotxOTATaskResponse) SetProductName(v string) *IotxOTATaskResponse {
	s.ProductName = &v
	return s
}

func (s *IotxOTATaskResponse) SetSrcVersion(v string) *IotxOTATaskResponse {
	s.SrcVersion = &v
	return s
}

func (s *IotxOTATaskResponse) SetDestVersion(v string) *IotxOTATaskResponse {
	s.DestVersion = &v
	return s
}

func (s *IotxOTATaskResponse) SetTaskStatus(v string) *IotxOTATaskResponse {
	s.TaskStatus = &v
	return s
}

func (s *IotxOTATaskResponse) SetProgress(v string) *IotxOTATaskResponse {
	s.Progress = &v
	return s
}

func (s *IotxOTATaskResponse) SetTaskDesc(v string) *IotxOTATaskResponse {
	s.TaskDesc = &v
	return s
}

func (s *IotxOTATaskResponse) SetTimeout(v string) *IotxOTATaskResponse {
	s.Timeout = &v
	return s
}

func (s *IotxOTATaskResponse) SetUtcCreate(v string) *IotxOTATaskResponse {
	s.UtcCreate = &v
	return s
}

func (s *IotxOTATaskResponse) SetUtcModified(v string) *IotxOTATaskResponse {
	s.UtcModified = &v
	return s
}

func (s *IotxOTATaskResponse) SetEffectiveStatus(v string) *IotxOTATaskResponse {
	s.EffectiveStatus = &v
	return s
}

func (s *IotxOTATaskResponse) SetEffectiveTaskDesc(v string) *IotxOTATaskResponse {
	s.EffectiveTaskDesc = &v
	return s
}

// 数据上链失败结果
type DeviceCollectFail struct {
	// 上链数据采集ID
	// example:
	//
	// 81htq898
	CollectId *string `json:"collect_id,omitempty" xml:"collect_id,omitempty" require:"true"`
	// 错误码
	// example:
	//
	// bad_param
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 错误信息
	// example:
	//
	// 参数错误
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

func (s DeviceCollectFail) String() string {
	return tea.Prettify(s)
}

func (s DeviceCollectFail) GoString() string {
	return s.String()
}

func (s *DeviceCollectFail) SetCollectId(v string) *DeviceCollectFail {
	s.CollectId = &v
	return s
}

func (s *DeviceCollectFail) SetCode(v string) *DeviceCollectFail {
	s.Code = &v
	return s
}

func (s *DeviceCollectFail) SetMessage(v string) *DeviceCollectFail {
	s.Message = &v
	return s
}

// iotx行程统计
type TripStatistics struct {
	// 总里程
	// example:
	//
	// 23
	TotalMileage *string `json:"total_mileage,omitempty" xml:"total_mileage,omitempty" require:"true"`
	// 时间体
	// example:
	//
	// "totalDuration":{ "value":"79", "unit":"h" }
	TotalDuration *TripDuration `json:"total_duration,omitempty" xml:"total_duration,omitempty" require:"true"`
	// 总次数
	// example:
	//
	// 12
	TotalCount *int64 `json:"total_count,omitempty" xml:"total_count,omitempty" require:"true"`
	// 时期码
	// example:
	//
	// 2
	PeriodCode *int64 `json:"period_code,omitempty" xml:"period_code,omitempty" require:"true"`
}

func (s TripStatistics) String() string {
	return tea.Prettify(s)
}

func (s TripStatistics) GoString() string {
	return s.String()
}

func (s *TripStatistics) SetTotalMileage(v string) *TripStatistics {
	s.TotalMileage = &v
	return s
}

func (s *TripStatistics) SetTotalDuration(v *TripDuration) *TripStatistics {
	s.TotalDuration = v
	return s
}

func (s *TripStatistics) SetTotalCount(v int64) *TripStatistics {
	s.TotalCount = &v
	return s
}

func (s *TripStatistics) SetPeriodCode(v int64) *TripStatistics {
	s.PeriodCode = &v
	return s
}

// 预览文件信息
type PreviewFileInfo struct {
	Name     *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Type     *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	Url      *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	ExpireAt *int64  `json:"expire_at,omitempty" xml:"expire_at,omitempty" require:"true"`
	Id       *string `json:"id,omitempty" xml:"id,omitempty" require:"true"`
}

func (s PreviewFileInfo) String() string {
	return tea.Prettify(s)
}

func (s PreviewFileInfo) GoString() string {
	return s.String()
}

func (s *PreviewFileInfo) SetName(v string) *PreviewFileInfo {
	s.Name = &v
	return s
}

func (s *PreviewFileInfo) SetType(v string) *PreviewFileInfo {
	s.Type = &v
	return s
}

func (s *PreviewFileInfo) SetUrl(v string) *PreviewFileInfo {
	s.Url = &v
	return s
}

func (s *PreviewFileInfo) SetExpireAt(v int64) *PreviewFileInfo {
	s.ExpireAt = &v
	return s
}

func (s *PreviewFileInfo) SetId(v string) *PreviewFileInfo {
	s.Id = &v
	return s
}

// 事件数据领域参数
type EventSpecs struct {
	// 物模型事件ID
	// example:
	//
	// 7084744398341955584
	EventModelId *string `json:"event_model_id,omitempty" xml:"event_model_id,omitempty" require:"true"`
	// 是否返回上链HASH，缺省值按false处理
	// example:
	//
	// true, false
	ReturnHash *bool `json:"return_hash,omitempty" xml:"return_hash,omitempty"`
	// 业务数据标识
	// example:
	//
	// ORDER
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 提交日期
	// example:
	//
	// 2024-08-15
	SubmitDate *string `json:"submit_date,omitempty" xml:"submit_date,omitempty"`
	// 是否是补数据内容
	// example:
	//
	// true, false
	IsRepaired *bool `json:"is_repaired,omitempty" xml:"is_repaired,omitempty"`
}

func (s EventSpecs) String() string {
	return tea.Prettify(s)
}

func (s EventSpecs) GoString() string {
	return s.String()
}

func (s *EventSpecs) SetEventModelId(v string) *EventSpecs {
	s.EventModelId = &v
	return s
}

func (s *EventSpecs) SetReturnHash(v bool) *EventSpecs {
	s.ReturnHash = &v
	return s
}

func (s *EventSpecs) SetBizType(v string) *EventSpecs {
	s.BizType = &v
	return s
}

func (s *EventSpecs) SetSubmitDate(v string) *EventSpecs {
	s.SubmitDate = &v
	return s
}

func (s *EventSpecs) SetIsRepaired(v bool) *EventSpecs {
	s.IsRepaired = &v
	return s
}

// 数据校验失败分页查询结果
type DataVerifyFailureDataPageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*DataVerifyFailureData `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s DataVerifyFailureDataPageResponse) String() string {
	return tea.Prettify(s)
}

func (s DataVerifyFailureDataPageResponse) GoString() string {
	return s.String()
}

func (s *DataVerifyFailureDataPageResponse) SetPageIndex(v int64) *DataVerifyFailureDataPageResponse {
	s.PageIndex = &v
	return s
}

func (s *DataVerifyFailureDataPageResponse) SetPageSize(v int64) *DataVerifyFailureDataPageResponse {
	s.PageSize = &v
	return s
}

func (s *DataVerifyFailureDataPageResponse) SetTotalSize(v int64) *DataVerifyFailureDataPageResponse {
	s.TotalSize = &v
	return s
}

func (s *DataVerifyFailureDataPageResponse) SetTotalPages(v int64) *DataVerifyFailureDataPageResponse {
	s.TotalPages = &v
	return s
}

func (s *DataVerifyFailureDataPageResponse) SetPageData(v []*DataVerifyFailureData) *DataVerifyFailureDataPageResponse {
	s.PageData = v
	return s
}

// 通过设备注册发行时的设备参数 （与RegByDeviceIdParam的区别在于设备端有无植入蚂蚁SDK或模组）
type RegByDeviceParm struct {
	// 一般是业务上唯一的设备ID/资产编码
	//
	// example:
	//
	// 1122
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 数据模型ID
	// example:
	//
	// 7033986596836630528
	DeviceDataModelId *string `json:"device_data_model_id,omitempty" xml:"device_data_model_id,omitempty"`
	// 设备端经过蚂蚁SDK或模组初始化得到的注册信息
	// example:
	//
	// 73546f6b656e323031323131313332393235303230303033
	DeviceRegContent *string `json:"device_reg_content,omitempty" xml:"device_reg_content,omitempty" require:"true"`
	// 蚂蚁侧SDK或模组对device_reg_content的签名
	// example:
	//
	// a573546f6b656e323031323131313332393235303230303033
	DeviceRegSignature *string `json:"device_reg_signature,omitempty" xml:"device_reg_signature,omitempty" require:"true"`
	// sdk版本号，由蚂蚁侧提供
	// example:
	//
	// ma1-t1-0.1.1-00.04.54
	SdkId *string `json:"sdk_id,omitempty" xml:"sdk_id,omitempty" require:"true"`
	// 设备类型编码，联系蚂蚁侧获取设备类型编码
	//
	// example:
	//
	// 1001
	DeviceTypeCode *int64 `json:"device_type_code,omitempty" xml:"device_type_code,omitempty" require:"true"`
	// 设备单价 单位：分
	//
	// example:
	//
	// 1000
	InitialPrice *int64 `json:"initial_price,omitempty" xml:"initial_price,omitempty"`
	// 出厂时间
	//
	// example:
	//
	// 2018-10-10T10:10:00Z
	FactoryTime *string `json:"factory_time,omitempty" xml:"factory_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 投放时间
	//
	// example:
	//
	// 2018-10-10T10:10:00Z
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 额外信息，联系蚂蚁侧获取参数格式
	//
	// example:
	//
	// {...}
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
	// 资产所有人标识（统一社会信用代码）
	//
	// example:
	//
	// 91310101MA1FPCXA3G
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// 资产所有人名称
	// example:
	//
	// 蚂蚁区块链科技（上海）有限公司
	OwnerName *string `json:"owner_name,omitempty" xml:"owner_name,omitempty"`
	// 设备名称/型号
	// example:
	//
	// 64.0V30AH
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// 设备IMEI
	// example:
	//
	// 823456712312345
	DeviceImei *string `json:"device_imei,omitempty" xml:"device_imei,omitempty"`
}

func (s RegByDeviceParm) String() string {
	return tea.Prettify(s)
}

func (s RegByDeviceParm) GoString() string {
	return s.String()
}

func (s *RegByDeviceParm) SetDeviceId(v string) *RegByDeviceParm {
	s.DeviceId = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceDataModelId(v string) *RegByDeviceParm {
	s.DeviceDataModelId = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceRegContent(v string) *RegByDeviceParm {
	s.DeviceRegContent = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceRegSignature(v string) *RegByDeviceParm {
	s.DeviceRegSignature = &v
	return s
}

func (s *RegByDeviceParm) SetSdkId(v string) *RegByDeviceParm {
	s.SdkId = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceTypeCode(v int64) *RegByDeviceParm {
	s.DeviceTypeCode = &v
	return s
}

func (s *RegByDeviceParm) SetInitialPrice(v int64) *RegByDeviceParm {
	s.InitialPrice = &v
	return s
}

func (s *RegByDeviceParm) SetFactoryTime(v string) *RegByDeviceParm {
	s.FactoryTime = &v
	return s
}

func (s *RegByDeviceParm) SetReleaseTime(v string) *RegByDeviceParm {
	s.ReleaseTime = &v
	return s
}

func (s *RegByDeviceParm) SetExtraInfo(v string) *RegByDeviceParm {
	s.ExtraInfo = &v
	return s
}

func (s *RegByDeviceParm) SetOwner(v string) *RegByDeviceParm {
	s.Owner = &v
	return s
}

func (s *RegByDeviceParm) SetOwnerName(v string) *RegByDeviceParm {
	s.OwnerName = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceName(v string) *RegByDeviceParm {
	s.DeviceName = &v
	return s
}

func (s *RegByDeviceParm) SetDeviceImei(v string) *RegByDeviceParm {
	s.DeviceImei = &v
	return s
}

// xr通行证券池分页返回
type XrTicketPoolItem struct {
	// 业务类型
	// example:
	//
	// XR_LEASE
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty"`
	// 通行证名称
	// example:
	//
	// 通行证名称
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty"`
	// 资源id
	// example:
	//
	// 1
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty"`
	// 有效期
	// example:
	//
	// 2022-10-02
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty"`
	// 体验时长
	// example:
	//
	// 15(单位分钟)
	TestTime *int64 `json:"test_time,omitempty" xml:"test_time,omitempty"`
	// 通行证状态：EXPIRED：已过期  VALID：有效  SALED：已出售
	// example:
	//
	// 通行证状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 判断已发放数量>0(USED：已使用)  判断已发放数量=0(NOT_USED：未使用)
	// example:
	//
	// USED
	UseStatus *string `json:"use_status,omitempty" xml:"use_status,omitempty"`
	// 资源名称
	// example:
	//
	// 资源名称
	ResourceName *string `json:"resource_name,omitempty" xml:"resource_name,omitempty"`
	// 设备集合
	// example:
	//
	// json 或数组
	XrApps *string `json:"xr_apps,omitempty" xml:"xr_apps,omitempty"`
	// 券池最大票数
	// example:
	//
	// 133
	MaxPoolCount *int64 `json:"max_pool_count,omitempty" xml:"max_pool_count,omitempty"`
	// 租户id
	// example:
	//
	// ADSAERDS
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty"`
	// 剩余可用券数量
	// example:
	//
	// 100
	SurplusCount *int64 `json:"surplus_count,omitempty" xml:"surplus_count,omitempty"`
	// 已发放数量 （总数-剩余数量）
	// example:
	//
	// 12
	IssuedCount *int64 `json:"issued_count,omitempty" xml:"issued_count,omitempty"`
}

func (s XrTicketPoolItem) String() string {
	return tea.Prettify(s)
}

func (s XrTicketPoolItem) GoString() string {
	return s.String()
}

func (s *XrTicketPoolItem) SetBizScene(v string) *XrTicketPoolItem {
	s.BizScene = &v
	return s
}

func (s *XrTicketPoolItem) SetXrTicketPoolName(v string) *XrTicketPoolItem {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrTicketPoolItem) SetResourceId(v string) *XrTicketPoolItem {
	s.ResourceId = &v
	return s
}

func (s *XrTicketPoolItem) SetValidTime(v string) *XrTicketPoolItem {
	s.ValidTime = &v
	return s
}

func (s *XrTicketPoolItem) SetTestTime(v int64) *XrTicketPoolItem {
	s.TestTime = &v
	return s
}

func (s *XrTicketPoolItem) SetStatus(v string) *XrTicketPoolItem {
	s.Status = &v
	return s
}

func (s *XrTicketPoolItem) SetUseStatus(v string) *XrTicketPoolItem {
	s.UseStatus = &v
	return s
}

func (s *XrTicketPoolItem) SetResourceName(v string) *XrTicketPoolItem {
	s.ResourceName = &v
	return s
}

func (s *XrTicketPoolItem) SetXrApps(v string) *XrTicketPoolItem {
	s.XrApps = &v
	return s
}

func (s *XrTicketPoolItem) SetMaxPoolCount(v int64) *XrTicketPoolItem {
	s.MaxPoolCount = &v
	return s
}

func (s *XrTicketPoolItem) SetTenantId(v string) *XrTicketPoolItem {
	s.TenantId = &v
	return s
}

func (s *XrTicketPoolItem) SetXrVerificationType(v string) *XrTicketPoolItem {
	s.XrVerificationType = &v
	return s
}

func (s *XrTicketPoolItem) SetSurplusCount(v int64) *XrTicketPoolItem {
	s.SurplusCount = &v
	return s
}

func (s *XrTicketPoolItem) SetIssuedCount(v int64) *XrTicketPoolItem {
	s.IssuedCount = &v
	return s
}

// 行程列表
type TripView struct {
	// 开始时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	TripBeginTime *string `json:"trip_begin_time,omitempty" xml:"trip_begin_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 结束时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	TripEndTime *string `json:"trip_end_time,omitempty" xml:"trip_end_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 行驶公里数
	// example:
	//
	// 22
	TripTotalDistance *int64 `json:"trip_total_distance,omitempty" xml:"trip_total_distance,omitempty" require:"true"`
	// 用时
	TripTime *int64 `json:"trip_time,omitempty" xml:"trip_time,omitempty" require:"true"`
}

func (s TripView) String() string {
	return tea.Prettify(s)
}

func (s TripView) GoString() string {
	return s.String()
}

func (s *TripView) SetTripBeginTime(v string) *TripView {
	s.TripBeginTime = &v
	return s
}

func (s *TripView) SetTripEndTime(v string) *TripView {
	s.TripEndTime = &v
	return s
}

func (s *TripView) SetTripTotalDistance(v int64) *TripView {
	s.TripTotalDistance = &v
	return s
}

func (s *TripView) SetTripTime(v int64) *TripView {
	s.TripTime = &v
	return s
}

// tlsnotary文件认证成功后上传到oss的文件链接列表
type TlsnotaryUploadOssLinks struct {
	// 证书链摘要文件的oss链接
	// example:
	//
	// tlsnotary/{taskId}.json
	CertChainDigestLink *string `json:"cert_chain_digest_link,omitempty" xml:"cert_chain_digest_link,omitempty" require:"true"`
	// 邮件eml文件的oss链接
	// example:
	//
	// tlsnotary/{taskId}.eml
	EmlFileLink *string `json:"eml_file_link,omitempty" xml:"eml_file_link,omitempty" require:"true"`
}

func (s TlsnotaryUploadOssLinks) String() string {
	return tea.Prettify(s)
}

func (s TlsnotaryUploadOssLinks) GoString() string {
	return s.String()
}

func (s *TlsnotaryUploadOssLinks) SetCertChainDigestLink(v string) *TlsnotaryUploadOssLinks {
	s.CertChainDigestLink = &v
	return s
}

func (s *TlsnotaryUploadOssLinks) SetEmlFileLink(v string) *TlsnotaryUploadOssLinks {
	s.EmlFileLink = &v
	return s
}

// 实体身份更新请求结构体，设备/仓库/空间/组织
type ThingsDidUpdateReq struct {
	// 业务类型，默认空
	// example:
	//
	// null
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 待更新的实体did
	// example:
	//
	// "did:iot:xxxxx"
	ThingDid *string `json:"thing_did,omitempty" xml:"thing_did,omitempty" require:"true"`
	// 更新内容，参考更新请求不同实体类型结构体，对应不同实体类型不一样
	// 信物链实体附加信息 不同实体身份，有不同的json组织格式，
	// 参考 DeviceRegisterReqModel， SpaceRegisterReqModel， CorporateReqModel， WarehouseReqModel，
	// example:
	//
	// 参考结构体
	ThingExtraParams *string `json:"thing_extra_params,omitempty" xml:"thing_extra_params,omitempty"`
	// 更新后的实体版本
	// example:
	//
	// "1.0.1"
	ThingVersion *string `json:"thing_version,omitempty" xml:"thing_version,omitempty" require:"true"`
}

func (s ThingsDidUpdateReq) String() string {
	return tea.Prettify(s)
}

func (s ThingsDidUpdateReq) GoString() string {
	return s.String()
}

func (s *ThingsDidUpdateReq) SetBizType(v string) *ThingsDidUpdateReq {
	s.BizType = &v
	return s
}

func (s *ThingsDidUpdateReq) SetThingDid(v string) *ThingsDidUpdateReq {
	s.ThingDid = &v
	return s
}

func (s *ThingsDidUpdateReq) SetThingExtraParams(v string) *ThingsDidUpdateReq {
	s.ThingExtraParams = &v
	return s
}

func (s *ThingsDidUpdateReq) SetThingVersion(v string) *ThingsDidUpdateReq {
	s.ThingVersion = &v
	return s
}

// iotbasic数控设备信息
type IotbasicDigitalKeyDeviceInfo struct {
	// 设备id
	// example:
	//
	// 125839
	Devid *string `json:"devid,omitempty" xml:"devid,omitempty" require:"true"`
	// 设备名称
	// example:
	//
	// 867186033894659
	DevName *string `json:"dev_name,omitempty" xml:"dev_name,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// 9726001010008SC30N96
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty" require:"true"`
	// Ccid
	// example:
	//
	// 898602B1191870002179
	Ccid *string `json:"ccid,omitempty" xml:"ccid,omitempty" require:"true"`
	// Msisdn
	// example:
	//
	// 1064818313682
	Msisdn *string `json:"msisdn,omitempty" xml:"msisdn,omitempty" require:"true"`
	// tbox固件版本号(16进制)
	// example:
	//
	// 80000109
	Ver *string `json:"ver,omitempty" xml:"ver,omitempty" require:"true"`
}

func (s IotbasicDigitalKeyDeviceInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDigitalKeyDeviceInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDigitalKeyDeviceInfo) SetDevid(v string) *IotbasicDigitalKeyDeviceInfo {
	s.Devid = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceInfo) SetDevName(v string) *IotbasicDigitalKeyDeviceInfo {
	s.DevName = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceInfo) SetSn(v string) *IotbasicDigitalKeyDeviceInfo {
	s.Sn = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceInfo) SetCcid(v string) *IotbasicDigitalKeyDeviceInfo {
	s.Ccid = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceInfo) SetMsisdn(v string) *IotbasicDigitalKeyDeviceInfo {
	s.Msisdn = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceInfo) SetVer(v string) *IotbasicDigitalKeyDeviceInfo {
	s.Ver = &v
	return s
}

// 二维码识别请求
type BaiQrcodeParseReqData struct {
	// 待识别图片的url
	// example:
	//
	// http://testImage.com/xxxxx
	ImageUrl *string `json:"image_url,omitempty" xml:"image_url,omitempty" require:"true"`
}

func (s BaiQrcodeParseReqData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeParseReqData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeParseReqData) SetImageUrl(v string) *BaiQrcodeParseReqData {
	s.ImageUrl = &v
	return s
}

// 部标设备信息
type JtDevice struct {
	// 设备ID
	// example:
	//
	// STRING 123ABC
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 场景码
	// example:
	//
	// 123ABC
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 可信设备ID
	// example:
	//
	// 7006071575276187649
	TrustiotDeviceId *int64 `json:"trustiot_device_id,omitempty" xml:"trustiot_device_id,omitempty" require:"true"`
	// 设备注册时间
	// example:
	//
	// 1686497064968
	GmtCreate *int64 `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true"`
	// 设备是否在线
	// example:
	//
	// true, false
	Online *bool `json:"online,omitempty" xml:"online,omitempty" require:"true"`
	// 设备型号
	// example:
	//
	// 丰图T8
	DeviceModel *string `json:"device_model,omitempty" xml:"device_model,omitempty"`
	// 终端型号
	// example:
	//
	// 型号A
	TerminalType *string `json:"terminal_type,omitempty" xml:"terminal_type,omitempty"`
}

func (s JtDevice) String() string {
	return tea.Prettify(s)
}

func (s JtDevice) GoString() string {
	return s.String()
}

func (s *JtDevice) SetDeviceId(v string) *JtDevice {
	s.DeviceId = &v
	return s
}

func (s *JtDevice) SetScene(v string) *JtDevice {
	s.Scene = &v
	return s
}

func (s *JtDevice) SetTrustiotDeviceId(v int64) *JtDevice {
	s.TrustiotDeviceId = &v
	return s
}

func (s *JtDevice) SetGmtCreate(v int64) *JtDevice {
	s.GmtCreate = &v
	return s
}

func (s *JtDevice) SetOnline(v bool) *JtDevice {
	s.Online = &v
	return s
}

func (s *JtDevice) SetDeviceModel(v string) *JtDevice {
	s.DeviceModel = &v
	return s
}

func (s *JtDevice) SetTerminalType(v string) *JtDevice {
	s.TerminalType = &v
	return s
}

// iotbasic ota模块信息
type IotbasicOtaModuleInfo struct {
	// OTA模块名称
	// example:
	//
	// barcodeScanner
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty" require:"true"`
	// 最新版本号
	// example:
	//
	// 1.1.1
	LastVersion *string `json:"last_version,omitempty" xml:"last_version,omitempty"`
}

func (s IotbasicOtaModuleInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicOtaModuleInfo) GoString() string {
	return s.String()
}

func (s *IotbasicOtaModuleInfo) SetModuleName(v string) *IotbasicOtaModuleInfo {
	s.ModuleName = &v
	return s
}

func (s *IotbasicOtaModuleInfo) SetLastVersion(v string) *IotbasicOtaModuleInfo {
	s.LastVersion = &v
	return s
}

// 信物链存证查询请求结构体
type EvidenceQueryInfoReq struct {
	// 暂时保留
	// example:
	//
	// null
	DeviceSignature *string `json:"device_signature,omitempty" xml:"device_signature,omitempty"`
	// 暂时保留
	// example:
	//
	// null
	DeviceUid *string `json:"device_uid,omitempty" xml:"device_uid,omitempty"`
	// 不同上链方式
	// "CZ": 普通存证
	// "IOTPAY": 支付存证
	// "RAW": 文本上链
	// "TTTS": 溯源存证
	// example:
	//
	// "CZ"
	QueryType *string `json:"query_type,omitempty" xml:"query_type,omitempty" require:"true"`
	// 查询的链上交易txHash
	// example:
	//
	// "516e981c8b62c6ef08dc99b5f5165ab2a8592b5a116298788f95bbd45d0cc499"
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
}

func (s EvidenceQueryInfoReq) String() string {
	return tea.Prettify(s)
}

func (s EvidenceQueryInfoReq) GoString() string {
	return s.String()
}

func (s *EvidenceQueryInfoReq) SetDeviceSignature(v string) *EvidenceQueryInfoReq {
	s.DeviceSignature = &v
	return s
}

func (s *EvidenceQueryInfoReq) SetDeviceUid(v string) *EvidenceQueryInfoReq {
	s.DeviceUid = &v
	return s
}

func (s *EvidenceQueryInfoReq) SetQueryType(v string) *EvidenceQueryInfoReq {
	s.QueryType = &v
	return s
}

func (s *EvidenceQueryInfoReq) SetTxHash(v string) *EvidenceQueryInfoReq {
	s.TxHash = &v
	return s
}

// OTA 未完成升级任务展示对象
type UnfinishedUpgradeTaskVO struct {
	// OTA 任务所属通道：TUYA_4G / EKYT_BLE / IOT_AGENT_BLE
	// example:
	//
	// TUYA_4G
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// OTA 任务 ID
	// example:
	//
	// fc5068e629284b3a8c4424b109583705
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 任务对应的设备展示标识
	// example:
	//
	// undefined
	DeviceIdentity *DeviceIdentity `json:"device_identity,omitempty" xml:"device_identity,omitempty"`
	// 任务对应的 OTA 模块定位信息
	// example:
	//
	// undefined
	ModuleLocator *ModuleLocator `json:"module_locator,omitempty" xml:"module_locator,omitempty"`
	// 任务源版本号
	// example:
	//
	// 1.0.0
	SrcVersion *string `json:"src_version,omitempty" xml:"src_version,omitempty"`
	// 任务目标版本号
	// example:
	//
	// 1.0.0
	DestVersion *string `json:"dest_version,omitempty" xml:"dest_version,omitempty"`
	// 设备当前模块版本号
	// example:
	//
	// 1.0.0
	CurVersion *string `json:"cur_version,omitempty" xml:"cur_version,omitempty"`
	// 固件包 ID
	// example:
	//
	// 25c3f69752244678a84f663e4d48a56a
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// OTA 批次 ID
	// example:
	//
	// 3a1fd361e7984e15afca3450d9b0df8b
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty"`
	// 升级提示文案
	// example:
	//
	// 升级提示文案
	UpgradeDesc *string `json:"upgrade_desc,omitempty" xml:"upgrade_desc,omitempty"`
	// 升级模式：CHECK -检测升级 / REMIND - 提醒升级/ FORCE - 强制升级
	// example:
	//
	// CHECK
	UpgradeMode *string `json:"upgrade_mode,omitempty" xml:"upgrade_mode,omitempty"`
	// 任务状态：CONFIRM / QUEUED / NOTIFIED / IN_PROGRESS / FAILED / CANCELED 等
	// example:
	//
	// CONFIRM
	TaskStatus *string `json:"task_status,omitempty" xml:"task_status,omitempty"`
	// 任务创建时间
	// example:
	//
	// 1782973123964
	UtcCreate *string `json:"utc_create,omitempty" xml:"utc_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 任务最后更新时间
	// example:
	//
	// 1782973123964
	UtcModified *string `json:"utc_modified,omitempty" xml:"utc_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s UnfinishedUpgradeTaskVO) String() string {
	return tea.Prettify(s)
}

func (s UnfinishedUpgradeTaskVO) GoString() string {
	return s.String()
}

func (s *UnfinishedUpgradeTaskVO) SetChannel(v string) *UnfinishedUpgradeTaskVO {
	s.Channel = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetTaskId(v string) *UnfinishedUpgradeTaskVO {
	s.TaskId = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetDeviceIdentity(v *DeviceIdentity) *UnfinishedUpgradeTaskVO {
	s.DeviceIdentity = v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetModuleLocator(v *ModuleLocator) *UnfinishedUpgradeTaskVO {
	s.ModuleLocator = v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetSrcVersion(v string) *UnfinishedUpgradeTaskVO {
	s.SrcVersion = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetDestVersion(v string) *UnfinishedUpgradeTaskVO {
	s.DestVersion = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetCurVersion(v string) *UnfinishedUpgradeTaskVO {
	s.CurVersion = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetFirmwareId(v string) *UnfinishedUpgradeTaskVO {
	s.FirmwareId = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetJobId(v string) *UnfinishedUpgradeTaskVO {
	s.JobId = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetUpgradeDesc(v string) *UnfinishedUpgradeTaskVO {
	s.UpgradeDesc = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetUpgradeMode(v string) *UnfinishedUpgradeTaskVO {
	s.UpgradeMode = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetTaskStatus(v string) *UnfinishedUpgradeTaskVO {
	s.TaskStatus = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetUtcCreate(v string) *UnfinishedUpgradeTaskVO {
	s.UtcCreate = &v
	return s
}

func (s *UnfinishedUpgradeTaskVO) SetUtcModified(v string) *UnfinishedUpgradeTaskVO {
	s.UtcModified = &v
	return s
}

// 二轮车操作日志分页查询结果
type EBikeOperationLogPageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*EBikeOperationLog `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s EBikeOperationLogPageResponse) String() string {
	return tea.Prettify(s)
}

func (s EBikeOperationLogPageResponse) GoString() string {
	return s.String()
}

func (s *EBikeOperationLogPageResponse) SetPageIndex(v int64) *EBikeOperationLogPageResponse {
	s.PageIndex = &v
	return s
}

func (s *EBikeOperationLogPageResponse) SetPageSize(v int64) *EBikeOperationLogPageResponse {
	s.PageSize = &v
	return s
}

func (s *EBikeOperationLogPageResponse) SetTotalSize(v int64) *EBikeOperationLogPageResponse {
	s.TotalSize = &v
	return s
}

func (s *EBikeOperationLogPageResponse) SetTotalPages(v int64) *EBikeOperationLogPageResponse {
	s.TotalPages = &v
	return s
}

func (s *EBikeOperationLogPageResponse) SetPageData(v []*EBikeOperationLog) *EBikeOperationLogPageResponse {
	s.PageData = v
	return s
}

// iotbasic设备升级列表信息
type IotbasicReleaseDeviceInfo struct {
	// 应用名称
	// example:
	//
	// 应用名称
	ApkName *string `json:"apk_name,omitempty" xml:"apk_name,omitempty" require:"true"`
	// 应用版本号
	// example:
	//
	// apkVersion
	ApkVersion *string `json:"apk_version,omitempty" xml:"apk_version,omitempty" require:"true"`
	// 工单id
	// example:
	//
	// orderId
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 工单名称
	// example:
	//
	// orderName
	OrderName *string `json:"order_name,omitempty" xml:"order_name,omitempty" require:"true"`
	// 任务id
	// example:
	//
	// taskId
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 设备升级任务唯一id
	// example:
	//
	// orderDetailId
	OrderDetailId *string `json:"order_detail_id,omitempty" xml:"order_detail_id,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// deviceSn
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备id
	// example:
	//
	// deviceId
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 设备升级状态
	// 待确认：CONFIRM
	// 待推送：QUEUED
	// 已推送：NOTIFIED
	// 升级中：IN_PROGRESS
	// 升级成功：SUCCEEDED
	// 升级失败：FAILED
	// 已取消：CANCELED
	// 升级超时：TIMEOUT
	// example:
	//
	// QUEUED
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 发布时间
	// example:
	//
	// 2024-06-06 11:11:11
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty"`
	// 升级完成时间
	// example:
	//
	// 2024-06-06 11:11:11
	UpgradeTime *string `json:"upgrade_time,omitempty" xml:"upgrade_time,omitempty"`
}

func (s IotbasicReleaseDeviceInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicReleaseDeviceInfo) GoString() string {
	return s.String()
}

func (s *IotbasicReleaseDeviceInfo) SetApkName(v string) *IotbasicReleaseDeviceInfo {
	s.ApkName = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetApkVersion(v string) *IotbasicReleaseDeviceInfo {
	s.ApkVersion = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetOrderId(v string) *IotbasicReleaseDeviceInfo {
	s.OrderId = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetOrderName(v string) *IotbasicReleaseDeviceInfo {
	s.OrderName = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetTaskId(v string) *IotbasicReleaseDeviceInfo {
	s.TaskId = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetOrderDetailId(v string) *IotbasicReleaseDeviceInfo {
	s.OrderDetailId = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetDeviceSn(v string) *IotbasicReleaseDeviceInfo {
	s.DeviceSn = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetDeviceId(v string) *IotbasicReleaseDeviceInfo {
	s.DeviceId = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetStatus(v string) *IotbasicReleaseDeviceInfo {
	s.Status = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetReleaseTime(v string) *IotbasicReleaseDeviceInfo {
	s.ReleaseTime = &v
	return s
}

func (s *IotbasicReleaseDeviceInfo) SetUpgradeTime(v string) *IotbasicReleaseDeviceInfo {
	s.UpgradeTime = &v
	return s
}

// 设备硬件模块信息体
type IotBasicDeviceHardWareModule struct {
	// 所属规格
	// example:
	//
	// 12321321
	SpecsId *int64 `json:"specs_id,omitempty" xml:"specs_id,omitempty" require:"true"`
	// 硬件模块ID
	// example:
	//
	// 12321321
	HardwareModuleId *int64 `json:"hardware_module_id,omitempty" xml:"hardware_module_id,omitempty" require:"true"`
	// 模块名称
	// example:
	//
	// 反扫头
	HardwareModuleName *string `json:"hardware_module_name,omitempty" xml:"hardware_module_name,omitempty" require:"true"`
	// 模块编码
	// example:
	//
	// REVERSE_SCANNING_HEAD
	HardwareModuleValue *string `json:"hardware_module_value,omitempty" xml:"hardware_module_value,omitempty" require:"true"`
	// 模块参数
	// example:
	//
	// {"size":102}
	HardwareModuleParam *string `json:"hardware_module_param,omitempty" xml:"hardware_module_param,omitempty" require:"true"`
}

func (s IotBasicDeviceHardWareModule) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceHardWareModule) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceHardWareModule) SetSpecsId(v int64) *IotBasicDeviceHardWareModule {
	s.SpecsId = &v
	return s
}

func (s *IotBasicDeviceHardWareModule) SetHardwareModuleId(v int64) *IotBasicDeviceHardWareModule {
	s.HardwareModuleId = &v
	return s
}

func (s *IotBasicDeviceHardWareModule) SetHardwareModuleName(v string) *IotBasicDeviceHardWareModule {
	s.HardwareModuleName = &v
	return s
}

func (s *IotBasicDeviceHardWareModule) SetHardwareModuleValue(v string) *IotBasicDeviceHardWareModule {
	s.HardwareModuleValue = &v
	return s
}

func (s *IotBasicDeviceHardWareModule) SetHardwareModuleParam(v string) *IotBasicDeviceHardWareModule {
	s.HardwareModuleParam = &v
	return s
}

// 行程统计概览
type TripStatisticsView struct {
	// 过去七天内所有行驶记录的总里程	，单位km
	// example:
	//
	// 20km
	TotalDistance *string `json:"total_distance,omitempty" xml:"total_distance,omitempty" require:"true"`
	// 行驶总用时
	// example:
	//
	// 3
	TotalDuration *string `json:"total_duration,omitempty" xml:"total_duration,omitempty" require:"true"`
	// 骑行次数
	// example:
	//
	// 2
	TripCount *string `json:"trip_count,omitempty" xml:"trip_count,omitempty" require:"true"`
	// 最近一次行驶的里程
	// example:
	//
	// 2
	LastTripDistance *string `json:"last_trip_distance,omitempty" xml:"last_trip_distance,omitempty" require:"true"`
	// 最近一次行驶的平均速度	，单位  km/h
	// example:
	//
	// 45
	LastTripAvgSpeed *string `json:"last_trip_avg_speed,omitempty" xml:"last_trip_avg_speed,omitempty" require:"true"`
	// 最近一次行驶的最大速度
	// example:
	//
	// 50
	LastTripMaxSpeed *string `json:"last_trip_max_speed,omitempty" xml:"last_trip_max_speed,omitempty" require:"true"`
	// 最后一次行驶用时
	// example:
	//
	// 8
	LastTripSpendTime *string `json:"last_trip_spend_time,omitempty" xml:"last_trip_spend_time,omitempty" require:"true"`
}

func (s TripStatisticsView) String() string {
	return tea.Prettify(s)
}

func (s TripStatisticsView) GoString() string {
	return s.String()
}

func (s *TripStatisticsView) SetTotalDistance(v string) *TripStatisticsView {
	s.TotalDistance = &v
	return s
}

func (s *TripStatisticsView) SetTotalDuration(v string) *TripStatisticsView {
	s.TotalDuration = &v
	return s
}

func (s *TripStatisticsView) SetTripCount(v string) *TripStatisticsView {
	s.TripCount = &v
	return s
}

func (s *TripStatisticsView) SetLastTripDistance(v string) *TripStatisticsView {
	s.LastTripDistance = &v
	return s
}

func (s *TripStatisticsView) SetLastTripAvgSpeed(v string) *TripStatisticsView {
	s.LastTripAvgSpeed = &v
	return s
}

func (s *TripStatisticsView) SetLastTripMaxSpeed(v string) *TripStatisticsView {
	s.LastTripMaxSpeed = &v
	return s
}

func (s *TripStatisticsView) SetLastTripSpendTime(v string) *TripStatisticsView {
	s.LastTripSpendTime = &v
	return s
}

// 订单同步失败结果
type DeviceOrderFail struct {
	// 订单id
	// example:
	//
	// 90
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 设备did
	// example:
	//
	// asdfg
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 返回code
	// example:
	//
	// Fail
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 失败
	// example:
	//
	// 返回信息
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

func (s DeviceOrderFail) String() string {
	return tea.Prettify(s)
}

func (s DeviceOrderFail) GoString() string {
	return s.String()
}

func (s *DeviceOrderFail) SetOrderId(v string) *DeviceOrderFail {
	s.OrderId = &v
	return s
}

func (s *DeviceOrderFail) SetDeviceDid(v string) *DeviceOrderFail {
	s.DeviceDid = &v
	return s
}

func (s *DeviceOrderFail) SetCode(v string) *DeviceOrderFail {
	s.Code = &v
	return s
}

func (s *DeviceOrderFail) SetMessage(v string) *DeviceOrderFail {
	s.Message = &v
	return s
}

// 二维码验真接口返回值
type BaiQrcodeComparisonRespData struct {
	// 识别结果（REAL：真   FAKE：假   UNABLE_IDENTIFY：无法识别）
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
	// 辅助识别结果码
	// example:
	//
	// 200
	IdentificationCode *string `json:"identification_code,omitempty" xml:"identification_code,omitempty"`
	// 辅助识别信息
	// example:
	//
	// 识别成功
	IdentificationMessage *string `json:"identification_message,omitempty" xml:"identification_message,omitempty"`
	// 无法识别时提示的解决方案
	// example:
	//
	// 调整焦距
	UnableIdentifySolution *string `json:"unable_identify_solution,omitempty" xml:"unable_identify_solution,omitempty"`
}

func (s BaiQrcodeComparisonRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeComparisonRespData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeComparisonRespData) SetIdentificationResult(v string) *BaiQrcodeComparisonRespData {
	s.IdentificationResult = &v
	return s
}

func (s *BaiQrcodeComparisonRespData) SetIdentificationCode(v string) *BaiQrcodeComparisonRespData {
	s.IdentificationCode = &v
	return s
}

func (s *BaiQrcodeComparisonRespData) SetIdentificationMessage(v string) *BaiQrcodeComparisonRespData {
	s.IdentificationMessage = &v
	return s
}

func (s *BaiQrcodeComparisonRespData) SetUnableIdentifySolution(v string) *BaiQrcodeComparisonRespData {
	s.UnableIdentifySolution = &v
	return s
}

// 智能体信息
type AgentInfo struct {
	// 智能体id
	// example:
	//
	// 11223344556778899
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 智能体名字
	// example:
	//
	// 碳矩阵智能体
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 系统提示词
	// example:
	//
	// 你是碳矩阵智能助手
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty" require:"true"`
	// 模型提供方
	// example:
	//
	// aliyun
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 模型
	// example:
	//
	// 11223344556778899
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// skills信息
	// example:
	//
	// undefined
	Skills []*SkillInfo `json:"skills,omitempty" xml:"skills,omitempty" require:"true" type:"Repeated"`
	// mcp信息
	// example:
	//
	// undefined
	Mcps []*McpInfo `json:"mcps,omitempty" xml:"mcps,omitempty" require:"true" type:"Repeated"`
	// 子智能体id
	// example:
	//
	// undefined
	SubAgents []*string `json:"sub_agents,omitempty" xml:"sub_agents,omitempty" type:"Repeated"`
	// 子智能体详情
	// example:
	//
	// undefined
	SubAgentInfoList []*SubAgentInfo `json:"sub_agent_info_list,omitempty" xml:"sub_agent_info_list,omitempty" type:"Repeated"`
	// 实例id
	// example:
	//
	// 11223344556778899
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
}

func (s AgentInfo) String() string {
	return tea.Prettify(s)
}

func (s AgentInfo) GoString() string {
	return s.String()
}

func (s *AgentInfo) SetAgentId(v string) *AgentInfo {
	s.AgentId = &v
	return s
}

func (s *AgentInfo) SetAgentName(v string) *AgentInfo {
	s.AgentName = &v
	return s
}

func (s *AgentInfo) SetSystemPrompt(v string) *AgentInfo {
	s.SystemPrompt = &v
	return s
}

func (s *AgentInfo) SetModelProvider(v string) *AgentInfo {
	s.ModelProvider = &v
	return s
}

func (s *AgentInfo) SetModelId(v string) *AgentInfo {
	s.ModelId = &v
	return s
}

func (s *AgentInfo) SetSkills(v []*SkillInfo) *AgentInfo {
	s.Skills = v
	return s
}

func (s *AgentInfo) SetMcps(v []*McpInfo) *AgentInfo {
	s.Mcps = v
	return s
}

func (s *AgentInfo) SetSubAgents(v []*string) *AgentInfo {
	s.SubAgents = v
	return s
}

func (s *AgentInfo) SetSubAgentInfoList(v []*SubAgentInfo) *AgentInfo {
	s.SubAgentInfoList = v
	return s
}

func (s *AgentInfo) SetInstanceId(v string) *AgentInfo {
	s.InstanceId = &v
	return s
}

// 可信设备ID及其关联的设备ID
type TrustiotDeviceIdMap struct {
	// 可信设备ID
	// example:
	//
	// 7006413673662394390
	TrustiotDeviceId *int64 `json:"trustiot_device_id,omitempty" xml:"trustiot_device_id,omitempty" require:"true"`
	// 设备ID
	// example:
	//
	// 1122
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 设备注册的上链哈希
	// example:
	//
	// ba9de337190b017ea6255bffa226ea5ed91cbb03babb42e5a35d652ca30cdce1
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty" require:"true"`
}

func (s TrustiotDeviceIdMap) String() string {
	return tea.Prettify(s)
}

func (s TrustiotDeviceIdMap) GoString() string {
	return s.String()
}

func (s *TrustiotDeviceIdMap) SetTrustiotDeviceId(v int64) *TrustiotDeviceIdMap {
	s.TrustiotDeviceId = &v
	return s
}

func (s *TrustiotDeviceIdMap) SetDeviceId(v string) *TrustiotDeviceIdMap {
	s.DeviceId = &v
	return s
}

func (s *TrustiotDeviceIdMap) SetChainDeviceId(v string) *TrustiotDeviceIdMap {
	s.ChainDeviceId = &v
	return s
}

// 统一物联OTA任务查询响应
type IotxOTAJobResponse struct {
	// 批次id
	// example:
	//
	// 2c692f39bbaf43b08590d6daede5895f
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty"`
	// 任务状态：PLANNED：计划中；IN_PROGRESS：执行中；COMPLETED：已完成；CANCELED：已取消；
	// example:
	//
	// PLANNED
	JobStatus *string `json:"job_status,omitempty" xml:"job_status,omitempty"`
	// 任务类型：VERIFY：升级包验证批次。 STATIC_UPGRADE：批量升级批次。
	// example:
	//
	// STATIC_UPGRADE
	JobType *string `json:"job_type,omitempty" xml:"job_type,omitempty"`
	// 产品唯一标识
	// example:
	//
	// FuPsO4bwFbyLSrQIiL
	TrustOroductKey *string `json:"trust_oroduct_key,omitempty" xml:"trust_oroduct_key,omitempty"`
	// OTA固件包ID
	// example:
	//
	// 563785f86a6144e2838b3bd1f077f652
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// 升级目标版本号
	// example:
	//
	// 1.0.0
	DestVersion *string `json:"dest_version,omitempty" xml:"dest_version,omitempty"`
	// 下载协议
	// example:
	//
	// -
	DownloadProtocol *string `json:"download_protocol,omitempty" xml:"download_protocol,omitempty"`
	// 升级批次描述
	// example:
	//
	// 升级批次描述
	JobDesc *string `json:"job_desc,omitempty" xml:"job_desc,omitempty"`
	// 升级策略：VERIFY、STATIC
	// example:
	//
	// STATIC
	SelectionType *string `json:"selection_type,omitempty" xml:"selection_type,omitempty"`
	// 升级范围 ALL：全量升级、SPECIFIC：定向升级
	// example:
	//
	// ALL
	TargetSelection *string `json:"target_selection,omitempty" xml:"target_selection,omitempty"`
	// 待升级版本号列表
	SrcVersion []*string `json:"src_version,omitempty" xml:"src_version,omitempty" type:"Repeated"`
	// 升级失败后自动重试间隔：0：立即重试、10：10分钟后重试、30：30分钟后重试、60：60分钟（即1小时）后重试、1440：1,440分钟（即24小时）后重试。不传入此参数，则表示不重试。
	// example:
	//
	// 10
	RetryInterval *int64 `json:"retry_interval,omitempty" xml:"retry_interval,omitempty"`
	// 自动重试次数：1：1次、2：2次、5：5次。如果传入RetryInterval参数，则需传入该参数
	// example:
	//
	// 1
	RetryCount *int64 `json:"retry_count,omitempty" xml:"retry_count,omitempty"`
	// 升级超时时间：0-1440
	// example:
	//
	// 10
	TimeoutInMinutes *int64 `json:"timeout_in_minutes,omitempty" xml:"timeout_in_minutes,omitempty"`
	// 定向升级的设备名称列表
	// example:
	//
	// undefined
	TargetDeviceName []*string `json:"target_device_name,omitempty" xml:"target_device_name,omitempty" type:"Repeated"`
	// 是否需App确认升级
	// example:
	//
	// true
	NeedConfirm *bool `json:"need_confirm,omitempty" xml:"need_confirm,omitempty"`
	// 创建时间
	// example:
	//
	// 1783948258716
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 1783948258716
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 批次实际执行通道：TUYA_4G、EKYT_BLE
	// example:
	//
	// TUYA_4G
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// 同设备同模块覆盖策略
	// example:
	//
	// OVERRIDE
	OverrideMode *string `json:"override_mode,omitempty" xml:"override_mode,omitempty"`
	// 多模块并发策略
	// example:
	//
	// ALLOW
	MultiModuleMode *string `json:"multi_module_mode,omitempty" xml:"multi_module_mode,omitempty"`
	// 批次升级方式
	// example:
	//
	// REMIND
	UpgradeMode *string `json:"upgrade_mode,omitempty" xml:"upgrade_mode,omitempty"`
}

func (s IotxOTAJobResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxOTAJobResponse) GoString() string {
	return s.String()
}

func (s *IotxOTAJobResponse) SetJobId(v string) *IotxOTAJobResponse {
	s.JobId = &v
	return s
}

func (s *IotxOTAJobResponse) SetJobStatus(v string) *IotxOTAJobResponse {
	s.JobStatus = &v
	return s
}

func (s *IotxOTAJobResponse) SetJobType(v string) *IotxOTAJobResponse {
	s.JobType = &v
	return s
}

func (s *IotxOTAJobResponse) SetTrustOroductKey(v string) *IotxOTAJobResponse {
	s.TrustOroductKey = &v
	return s
}

func (s *IotxOTAJobResponse) SetFirmwareId(v string) *IotxOTAJobResponse {
	s.FirmwareId = &v
	return s
}

func (s *IotxOTAJobResponse) SetDestVersion(v string) *IotxOTAJobResponse {
	s.DestVersion = &v
	return s
}

func (s *IotxOTAJobResponse) SetDownloadProtocol(v string) *IotxOTAJobResponse {
	s.DownloadProtocol = &v
	return s
}

func (s *IotxOTAJobResponse) SetJobDesc(v string) *IotxOTAJobResponse {
	s.JobDesc = &v
	return s
}

func (s *IotxOTAJobResponse) SetSelectionType(v string) *IotxOTAJobResponse {
	s.SelectionType = &v
	return s
}

func (s *IotxOTAJobResponse) SetTargetSelection(v string) *IotxOTAJobResponse {
	s.TargetSelection = &v
	return s
}

func (s *IotxOTAJobResponse) SetSrcVersion(v []*string) *IotxOTAJobResponse {
	s.SrcVersion = v
	return s
}

func (s *IotxOTAJobResponse) SetRetryInterval(v int64) *IotxOTAJobResponse {
	s.RetryInterval = &v
	return s
}

func (s *IotxOTAJobResponse) SetRetryCount(v int64) *IotxOTAJobResponse {
	s.RetryCount = &v
	return s
}

func (s *IotxOTAJobResponse) SetTimeoutInMinutes(v int64) *IotxOTAJobResponse {
	s.TimeoutInMinutes = &v
	return s
}

func (s *IotxOTAJobResponse) SetTargetDeviceName(v []*string) *IotxOTAJobResponse {
	s.TargetDeviceName = v
	return s
}

func (s *IotxOTAJobResponse) SetNeedConfirm(v bool) *IotxOTAJobResponse {
	s.NeedConfirm = &v
	return s
}

func (s *IotxOTAJobResponse) SetGmtCreate(v string) *IotxOTAJobResponse {
	s.GmtCreate = &v
	return s
}

func (s *IotxOTAJobResponse) SetGmtModified(v string) *IotxOTAJobResponse {
	s.GmtModified = &v
	return s
}

func (s *IotxOTAJobResponse) SetChannel(v string) *IotxOTAJobResponse {
	s.Channel = &v
	return s
}

func (s *IotxOTAJobResponse) SetOverrideMode(v string) *IotxOTAJobResponse {
	s.OverrideMode = &v
	return s
}

func (s *IotxOTAJobResponse) SetMultiModuleMode(v string) *IotxOTAJobResponse {
	s.MultiModuleMode = &v
	return s
}

func (s *IotxOTAJobResponse) SetUpgradeMode(v string) *IotxOTAJobResponse {
	s.UpgradeMode = &v
	return s
}

// ProductKey分页查询结果
type ProductKeyPageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*ProductKeyModel `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s ProductKeyPageResponse) String() string {
	return tea.Prettify(s)
}

func (s ProductKeyPageResponse) GoString() string {
	return s.String()
}

func (s *ProductKeyPageResponse) SetPageIndex(v int64) *ProductKeyPageResponse {
	s.PageIndex = &v
	return s
}

func (s *ProductKeyPageResponse) SetPageSize(v int64) *ProductKeyPageResponse {
	s.PageSize = &v
	return s
}

func (s *ProductKeyPageResponse) SetTotalSize(v int64) *ProductKeyPageResponse {
	s.TotalSize = &v
	return s
}

func (s *ProductKeyPageResponse) SetTotalPages(v int64) *ProductKeyPageResponse {
	s.TotalPages = &v
	return s
}

func (s *ProductKeyPageResponse) SetPageData(v []*ProductKeyModel) *ProductKeyPageResponse {
	s.PageData = v
	return s
}

// 二级商户信息
type SubMerchantParams struct {
	// 子商户的商户id
	// example:
	//
	// 2088123412341234
	SubMerchantId *string `json:"sub_merchant_id,omitempty" xml:"sub_merchant_id,omitempty" require:"true"`
	// 子商户的商户名称
	// example:
	//
	// 滴滴出行
	SubMerchantName *string `json:"sub_merchant_name,omitempty" xml:"sub_merchant_name,omitempty" require:"true"`
	// 子商户的服务名称
	// example:
	//
	// 滴滴出行免密支付
	SubMerchantServiceName *string `json:"sub_merchant_service_name,omitempty" xml:"sub_merchant_service_name,omitempty" require:"true"`
	// 子商户的服务描述
	// example:
	//
	// 免密付车费，单次最高500
	SubMerchantServiceDescription *string `json:"sub_merchant_service_description,omitempty" xml:"sub_merchant_service_description,omitempty" require:"true"`
}

func (s SubMerchantParams) String() string {
	return tea.Prettify(s)
}

func (s SubMerchantParams) GoString() string {
	return s.String()
}

func (s *SubMerchantParams) SetSubMerchantId(v string) *SubMerchantParams {
	s.SubMerchantId = &v
	return s
}

func (s *SubMerchantParams) SetSubMerchantName(v string) *SubMerchantParams {
	s.SubMerchantName = &v
	return s
}

func (s *SubMerchantParams) SetSubMerchantServiceName(v string) *SubMerchantParams {
	s.SubMerchantServiceName = &v
	return s
}

func (s *SubMerchantParams) SetSubMerchantServiceDescription(v string) *SubMerchantParams {
	s.SubMerchantServiceDescription = &v
	return s
}

// xr用户通行证分页结果信息
type XrUserTicketPageInfo struct {
	// 用户id
	// example:
	//
	// 2088**
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 用户通行证编码
	// example:
	//
	// 2739875205
	XrTicketCode *string `json:"xr_ticket_code,omitempty" xml:"xr_ticket_code,omitempty" require:"true"`
	// xr通行证资源池名称
	// example:
	//
	// 资源池001
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 资源名称
	// example:
	//
	// 资源001
	ResourceName *string `json:"resource_name,omitempty" xml:"resource_name,omitempty" require:"true"`
	// 用户通行证状态
	// example:
	//
	// VALID
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 有效期
	// example:
	//
	// 2023-04-06
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" require:"true"`
	// 所属业务
	// example:
	//
	// XR_LEASE
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// QWERTYUI
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty" require:"true"`
}

func (s XrUserTicketPageInfo) String() string {
	return tea.Prettify(s)
}

func (s XrUserTicketPageInfo) GoString() string {
	return s.String()
}

func (s *XrUserTicketPageInfo) SetUserId(v string) *XrUserTicketPageInfo {
	s.UserId = &v
	return s
}

func (s *XrUserTicketPageInfo) SetXrTicketCode(v string) *XrUserTicketPageInfo {
	s.XrTicketCode = &v
	return s
}

func (s *XrUserTicketPageInfo) SetXrTicketPoolName(v string) *XrUserTicketPageInfo {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrUserTicketPageInfo) SetResourceName(v string) *XrUserTicketPageInfo {
	s.ResourceName = &v
	return s
}

func (s *XrUserTicketPageInfo) SetStatus(v string) *XrUserTicketPageInfo {
	s.Status = &v
	return s
}

func (s *XrUserTicketPageInfo) SetValidTime(v string) *XrUserTicketPageInfo {
	s.ValidTime = &v
	return s
}

func (s *XrUserTicketPageInfo) SetBizScene(v string) *XrUserTicketPageInfo {
	s.BizScene = &v
	return s
}

func (s *XrUserTicketPageInfo) SetTenantId(v string) *XrUserTicketPageInfo {
	s.TenantId = &v
	return s
}

func (s *XrUserTicketPageInfo) SetXrVerificationType(v string) *XrUserTicketPageInfo {
	s.XrVerificationType = &v
	return s
}

// 标签流转历史
type LabelTrace struct {
	// 操作内容
	// example:
	//
	// XXXXX
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 链上哈希
	// example:
	//
	// XXXXX
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 上链时间
	// example:
	//
	// XXXXX
	TxTime *string `json:"tx_time,omitempty" xml:"tx_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 上链失败的错误码
	// example:
	//
	// XXXXX
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 上链失败的错误信息
	// example:
	//
	// XXXXX
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty"`
	// 是否上链成功
	// example:
	//
	// true, false
	IsSuccess *bool `json:"is_success,omitempty" xml:"is_success,omitempty"`
	// 标签对应资产版本号
	// example:
	//
	// 1
	Version *int64 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s LabelTrace) String() string {
	return tea.Prettify(s)
}

func (s LabelTrace) GoString() string {
	return s.String()
}

func (s *LabelTrace) SetContent(v string) *LabelTrace {
	s.Content = &v
	return s
}

func (s *LabelTrace) SetTxHash(v string) *LabelTrace {
	s.TxHash = &v
	return s
}

func (s *LabelTrace) SetTxTime(v string) *LabelTrace {
	s.TxTime = &v
	return s
}

func (s *LabelTrace) SetErrorCode(v string) *LabelTrace {
	s.ErrorCode = &v
	return s
}

func (s *LabelTrace) SetErrorMsg(v string) *LabelTrace {
	s.ErrorMsg = &v
	return s
}

func (s *LabelTrace) SetIsSuccess(v bool) *LabelTrace {
	s.IsSuccess = &v
	return s
}

func (s *LabelTrace) SetVersion(v int64) *LabelTrace {
	s.Version = &v
	return s
}

// 召回测试命中片段（I-0133）
type OpenApiRecallItem struct {
	// example:
	//
	// undefined
	Text *string `json:"text,omitempty" xml:"text,omitempty" require:"true"`
	// example:
	//
	// undefined
	SourceFile *string `json:"source_file,omitempty" xml:"source_file,omitempty" require:"true"`
	// 现有召回引擎原始相关性分数，不假定0到1
	// example:
	//
	// undefined
	Score *int64 `json:"score,omitempty" xml:"score,omitempty" require:"true"`
}

func (s OpenApiRecallItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiRecallItem) GoString() string {
	return s.String()
}

func (s *OpenApiRecallItem) SetText(v string) *OpenApiRecallItem {
	s.Text = &v
	return s
}

func (s *OpenApiRecallItem) SetSourceFile(v string) *OpenApiRecallItem {
	s.SourceFile = &v
	return s
}

func (s *OpenApiRecallItem) SetScore(v int64) *OpenApiRecallItem {
	s.Score = &v
	return s
}

// 证书授权信息查询结果
type SkuGrantStockInfoResp struct {
	// 产品型号
	// example:
	//
	// TEST-MODEL-0001
	ProductModel *string `json:"product_model,omitempty" xml:"product_model,omitempty"`
	// 产品形式，取值范围： SOFTWARE_HARDWARE：软硬一体（SE方案）, SOFTWARE：纯软（非SE方案）
	// example:
	//
	// SOFTWARE_HARDWARE
	ProductForm *string `json:"product_form,omitempty" xml:"product_form,omitempty"`
	// 凭证种类列表，取值范围： ["PAYMENT"]：支付码， ["PAYMENT","TRANSIT"]：支付码+乘车码
	// example:
	//
	// ["PAYMENT"]
	Features []*string `json:"features,omitempty" xml:"features,omitempty" type:"Repeated"`
	// 授权数量(指当前证书凭证种类下未消耗的证书数量)
	// example:
	//
	// 10
	CertNum *int64 `json:"cert_num,omitempty" xml:"cert_num,omitempty"`
}

func (s SkuGrantStockInfoResp) String() string {
	return tea.Prettify(s)
}

func (s SkuGrantStockInfoResp) GoString() string {
	return s.String()
}

func (s *SkuGrantStockInfoResp) SetProductModel(v string) *SkuGrantStockInfoResp {
	s.ProductModel = &v
	return s
}

func (s *SkuGrantStockInfoResp) SetProductForm(v string) *SkuGrantStockInfoResp {
	s.ProductForm = &v
	return s
}

func (s *SkuGrantStockInfoResp) SetFeatures(v []*string) *SkuGrantStockInfoResp {
	s.Features = v
	return s
}

func (s *SkuGrantStockInfoResp) SetCertNum(v int64) *SkuGrantStockInfoResp {
	s.CertNum = &v
	return s
}

// iotbasic设备模型属性
type IotbasicDeviceModelAttributeInfo struct {
	// 型号
	// example:
	//
	// A2
	ModelValue *string `json:"model_value,omitempty" xml:"model_value,omitempty" require:"true"`
	// 规格列表
	// 为空表示使用标准规格
	SpecsList []*string `json:"specs_list,omitempty" xml:"specs_list,omitempty" type:"Repeated"`
}

func (s IotbasicDeviceModelAttributeInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDeviceModelAttributeInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDeviceModelAttributeInfo) SetModelValue(v string) *IotbasicDeviceModelAttributeInfo {
	s.ModelValue = &v
	return s
}

func (s *IotbasicDeviceModelAttributeInfo) SetSpecsList(v []*string) *IotbasicDeviceModelAttributeInfo {
	s.SpecsList = v
	return s
}

// 设备注册状态项（I-0133）
type OpenApiDeviceImportStatusItem struct {
	// MAC输入
	// example:
	//
	// undefined
	Uid *string `json:"uid,omitempty" xml:"uid,omitempty" require:"true"`
	// 现有设备记录业务ID
	// example:
	//
	// undefined
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// NOT_FOUND是查询未找到记录；其他三态原样映射AiDeviceStatusEnum；枚举:NOT_FOUND,REGISTERING,REGISTERED,REGISTER_FAILED
	// example:
	//
	// undefined
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 设备绑定的智能体ID；可用于对话等后续操作；NOT_FOUND时为null
	// example:
	//
	// undefined
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 设备别名（若已设置）；NOT_FOUND时为null
	// example:
	//
	// undefined
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty" require:"true"`
}

func (s OpenApiDeviceImportStatusItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiDeviceImportStatusItem) GoString() string {
	return s.String()
}

func (s *OpenApiDeviceImportStatusItem) SetUid(v string) *OpenApiDeviceImportStatusItem {
	s.Uid = &v
	return s
}

func (s *OpenApiDeviceImportStatusItem) SetDeviceId(v string) *OpenApiDeviceImportStatusItem {
	s.DeviceId = &v
	return s
}

func (s *OpenApiDeviceImportStatusItem) SetStatus(v string) *OpenApiDeviceImportStatusItem {
	s.Status = &v
	return s
}

func (s *OpenApiDeviceImportStatusItem) SetAgentId(v string) *OpenApiDeviceImportStatusItem {
	s.AgentId = &v
	return s
}

func (s *OpenApiDeviceImportStatusItem) SetAlias(v string) *OpenApiDeviceImportStatusItem {
	s.Alias = &v
	return s
}

// 告警策略分页查询结果
type AlertStrategyPageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*AlertStrategy `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s AlertStrategyPageResponse) String() string {
	return tea.Prettify(s)
}

func (s AlertStrategyPageResponse) GoString() string {
	return s.String()
}

func (s *AlertStrategyPageResponse) SetPageIndex(v int64) *AlertStrategyPageResponse {
	s.PageIndex = &v
	return s
}

func (s *AlertStrategyPageResponse) SetPageSize(v int64) *AlertStrategyPageResponse {
	s.PageSize = &v
	return s
}

func (s *AlertStrategyPageResponse) SetTotalSize(v int64) *AlertStrategyPageResponse {
	s.TotalSize = &v
	return s
}

func (s *AlertStrategyPageResponse) SetTotalPages(v int64) *AlertStrategyPageResponse {
	s.TotalPages = &v
	return s
}

func (s *AlertStrategyPageResponse) SetPageData(v []*AlertStrategy) *AlertStrategyPageResponse {
	s.PageData = v
	return s
}

// 场景分页查询结果
type ScenePageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*SceneModel `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s ScenePageResponse) String() string {
	return tea.Prettify(s)
}

func (s ScenePageResponse) GoString() string {
	return s.String()
}

func (s *ScenePageResponse) SetPageIndex(v int64) *ScenePageResponse {
	s.PageIndex = &v
	return s
}

func (s *ScenePageResponse) SetPageSize(v int64) *ScenePageResponse {
	s.PageSize = &v
	return s
}

func (s *ScenePageResponse) SetTotalSize(v int64) *ScenePageResponse {
	s.TotalSize = &v
	return s
}

func (s *ScenePageResponse) SetTotalPages(v int64) *ScenePageResponse {
	s.TotalPages = &v
	return s
}

func (s *ScenePageResponse) SetPageData(v []*SceneModel) *ScenePageResponse {
	s.PageData = v
	return s
}

// 信物链实体查询返回的数据结构，对应数据表字段
type DidBaseQueryResp struct {
	// 授权水平，0-默认关联授权
	// example:
	//
	// 0
	AuthLevel *int64 `json:"auth_level,omitempty" xml:"auth_level,omitempty"`
	// 证书公钥，特定实体可查询
	// example:
	//
	// ""
	CertPublicKey *string `json:"cert_public_key,omitempty" xml:"cert_public_key,omitempty"`
	// 证书文本，特定实体可以查询
	// example:
	//
	// “”
	CertText *string `json:"cert_text,omitempty" xml:"cert_text,omitempty"`
	// DID扩展，设备/企业组织/仓库/空间的解析同ThingExtraParams
	// example:
	//
	// ""
	DidExtension *string `json:"did_extension,omitempty" xml:"did_extension,omitempty"`
	// did公钥，特定w3c did实体可查询
	// example:
	//
	// ""
	DidPublicKey *string `json:"did_public_key,omitempty" xml:"did_public_key,omitempty"`
	// DID用户名，w3c did实体可查询
	// example:
	//
	// ""
	DidUsername *string `json:"did_username,omitempty" xml:"did_username,omitempty"`
	// 所有者DID
	// example:
	//
	// "did:iot:xxxxx"
	OwnerDid *string `json:"owner_did,omitempty" xml:"owner_did,omitempty"`
	// 实体附属空间列表，例如仓库下属库位，设备关联库位等
	// example:
	//
	// ["",""]
	SpacesAttached []*string `json:"spaces_attached,omitempty" xml:"spaces_attached,omitempty" type:"Repeated"`
	// 实体附属实体列表，例如空间关联设备列表
	// example:
	//
	// ["",""]
	ThingsAttached []*string `json:"things_attached,omitempty" xml:"things_attached,omitempty" type:"Repeated"`
	// 实体属性，在阿里云iot设备，对应三元组
	// example:
	//
	// ",,"
	ThingAttribute *string `json:"thing_attribute,omitempty" xml:"thing_attribute,omitempty"`
	// 原始ID
	// example:
	//
	// "原始ID"
	ThingId *string `json:"thing_id,omitempty" xml:"thing_id,omitempty"`
	// 实体物模型id
	// example:
	//
	// ""
	ThingModelId *string `json:"thing_model_id,omitempty" xml:"thing_model_id,omitempty"`
	// 服务端点，可实现w3c service endpoint
	// example:
	//
	// ""
	ThingServiceEndpoint *string `json:"thing_service_endpoint,omitempty" xml:"thing_service_endpoint,omitempty"`
	// 设备状态需要是通过 updateStatus api更新，
	// 其他状态通过updateThingsDid api更新
	// example:
	//
	// 实体状态
	ThingStatus *string `json:"thing_status,omitempty" xml:"thing_status,omitempty"`
	// 实体类型，注册时候的类型
	// 0: 阿里云设备
	// 1: 链机设备
	// 2: MCU设备
	// 3: INTEL设备
	// 16384:  默认设备
	// 65536: 组织身份
	// 131072: 仓库身份
	// 196608: 空间身份
	// example:
	//
	// 0
	ThingType *int64 `json:"thing_type,omitempty" xml:"thing_type,omitempty"`
	// 实体版本
	// example:
	//
	// "1.0.0"
	ThingVersion *string `json:"thing_version,omitempty" xml:"thing_version,omitempty"`
	// 使用者DID列表
	// example:
	//
	// ["did:iot:xxxxx","did:iot:yyyyy"]
	UserDidList []*string `json:"user_did_list,omitempty" xml:"user_did_list,omitempty" type:"Repeated"`
	// 查询的did
	// example:
	//
	// "did:iot:xxxx"
	Did *string `json:"did,omitempty" xml:"did,omitempty"`
}

func (s DidBaseQueryResp) String() string {
	return tea.Prettify(s)
}

func (s DidBaseQueryResp) GoString() string {
	return s.String()
}

func (s *DidBaseQueryResp) SetAuthLevel(v int64) *DidBaseQueryResp {
	s.AuthLevel = &v
	return s
}

func (s *DidBaseQueryResp) SetCertPublicKey(v string) *DidBaseQueryResp {
	s.CertPublicKey = &v
	return s
}

func (s *DidBaseQueryResp) SetCertText(v string) *DidBaseQueryResp {
	s.CertText = &v
	return s
}

func (s *DidBaseQueryResp) SetDidExtension(v string) *DidBaseQueryResp {
	s.DidExtension = &v
	return s
}

func (s *DidBaseQueryResp) SetDidPublicKey(v string) *DidBaseQueryResp {
	s.DidPublicKey = &v
	return s
}

func (s *DidBaseQueryResp) SetDidUsername(v string) *DidBaseQueryResp {
	s.DidUsername = &v
	return s
}

func (s *DidBaseQueryResp) SetOwnerDid(v string) *DidBaseQueryResp {
	s.OwnerDid = &v
	return s
}

func (s *DidBaseQueryResp) SetSpacesAttached(v []*string) *DidBaseQueryResp {
	s.SpacesAttached = v
	return s
}

func (s *DidBaseQueryResp) SetThingsAttached(v []*string) *DidBaseQueryResp {
	s.ThingsAttached = v
	return s
}

func (s *DidBaseQueryResp) SetThingAttribute(v string) *DidBaseQueryResp {
	s.ThingAttribute = &v
	return s
}

func (s *DidBaseQueryResp) SetThingId(v string) *DidBaseQueryResp {
	s.ThingId = &v
	return s
}

func (s *DidBaseQueryResp) SetThingModelId(v string) *DidBaseQueryResp {
	s.ThingModelId = &v
	return s
}

func (s *DidBaseQueryResp) SetThingServiceEndpoint(v string) *DidBaseQueryResp {
	s.ThingServiceEndpoint = &v
	return s
}

func (s *DidBaseQueryResp) SetThingStatus(v string) *DidBaseQueryResp {
	s.ThingStatus = &v
	return s
}

func (s *DidBaseQueryResp) SetThingType(v int64) *DidBaseQueryResp {
	s.ThingType = &v
	return s
}

func (s *DidBaseQueryResp) SetThingVersion(v string) *DidBaseQueryResp {
	s.ThingVersion = &v
	return s
}

func (s *DidBaseQueryResp) SetUserDidList(v []*string) *DidBaseQueryResp {
	s.UserDidList = v
	return s
}

func (s *DidBaseQueryResp) SetDid(v string) *DidBaseQueryResp {
	s.Did = &v
	return s
}

// 要素信息
type AssetElementInfo struct {
	// 项目ID
	// example:
	//
	// 112233
	ProjectId *string `json:"project_id,omitempty" xml:"project_id,omitempty" require:"true"`
	// 要素ID
	// example:
	//
	// 112233
	ElementId *string `json:"element_id,omitempty" xml:"element_id,omitempty" require:"true"`
	// 要素名称
	// example:
	//
	// 注册要素
	ElementName *string `json:"element_name,omitempty" xml:"element_name,omitempty"`
	// 要素类型
	// example:
	//
	// 资产要素
	ElementType *string `json:"element_type,omitempty" xml:"element_type,omitempty" require:"true"`
	// 数据来源渠道， 物理要素非必填；数据要素必填；
	// example:
	//
	// MAAS
	FromType *string `json:"from_type,omitempty" xml:"from_type,omitempty"`
	// 平台领域类型， 物理要素非必填；数据要素必填；
	// example:
	//
	// COLLECT_BIZ_DATA
	DataElementType *string `json:"data_element_type,omitempty" xml:"data_element_type,omitempty"`
	// 属性列表， 物理要素非必填；数据要素必填；
	// example:
	//
	// [{...},{...}]
	PropertyList *string `json:"property_list,omitempty" xml:"property_list,omitempty"`
	// 数据上报频率
	// example:
	//
	// {...}
	Frequency *string `json:"frequency,omitempty" xml:"frequency,omitempty"`
	// 物理要素类型码，包含iot和资管的
	// example:
	//
	// {"iot":[23001], "tap":[1201]}
	PhysicsElementTypeCode *string `json:"physics_element_type_code,omitempty" xml:"physics_element_type_code,omitempty" require:"true"`
	// 业务类型
	// example:
	//
	// ORDER
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 该要素的存储位置， index代表数据流转顺序，location为库表/logstore名称，remark备注
	// example:
	//
	// {...}
	PersistentLocation *string `json:"persistent_location,omitempty" xml:"persistent_location,omitempty"`
	// 要素实例信息，用于捞取最小闭环数据
	// example:
	//
	// {"scene": "XXX", "entityId": ["XXX"], "featureId": "XXX", "startTime": "XXX", "endTime": "XXX"}
	ElementInstanceConfig *string `json:"element_instance_config,omitempty" xml:"element_instance_config,omitempty"`
	// 要素实例
	// example:
	//
	// {...}
	ElementInstanceInfo *string `json:"element_instance_info,omitempty" xml:"element_instance_info,omitempty"`
	// 属性列表来源平台 1.IOT 2.DM
	// example:
	//
	// 1
	PropertySourceType *int64 `json:"property_source_type,omitempty" xml:"property_source_type,omitempty"`
	// 拉取数据字段code请求值
	// example:
	//
	// xxx
	PropertySourceId *string `json:"property_source_id,omitempty" xml:"property_source_id,omitempty"`
	// 要素主键字段信息
	// example:
	//
	// identifier
	PrimaryKeyInfo *string `json:"primary_key_info,omitempty" xml:"primary_key_info,omitempty"`
	// 备注
	// example:
	//
	// xxx
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
}

func (s AssetElementInfo) String() string {
	return tea.Prettify(s)
}

func (s AssetElementInfo) GoString() string {
	return s.String()
}

func (s *AssetElementInfo) SetProjectId(v string) *AssetElementInfo {
	s.ProjectId = &v
	return s
}

func (s *AssetElementInfo) SetElementId(v string) *AssetElementInfo {
	s.ElementId = &v
	return s
}

func (s *AssetElementInfo) SetElementName(v string) *AssetElementInfo {
	s.ElementName = &v
	return s
}

func (s *AssetElementInfo) SetElementType(v string) *AssetElementInfo {
	s.ElementType = &v
	return s
}

func (s *AssetElementInfo) SetFromType(v string) *AssetElementInfo {
	s.FromType = &v
	return s
}

func (s *AssetElementInfo) SetDataElementType(v string) *AssetElementInfo {
	s.DataElementType = &v
	return s
}

func (s *AssetElementInfo) SetPropertyList(v string) *AssetElementInfo {
	s.PropertyList = &v
	return s
}

func (s *AssetElementInfo) SetFrequency(v string) *AssetElementInfo {
	s.Frequency = &v
	return s
}

func (s *AssetElementInfo) SetPhysicsElementTypeCode(v string) *AssetElementInfo {
	s.PhysicsElementTypeCode = &v
	return s
}

func (s *AssetElementInfo) SetBizType(v string) *AssetElementInfo {
	s.BizType = &v
	return s
}

func (s *AssetElementInfo) SetPersistentLocation(v string) *AssetElementInfo {
	s.PersistentLocation = &v
	return s
}

func (s *AssetElementInfo) SetElementInstanceConfig(v string) *AssetElementInfo {
	s.ElementInstanceConfig = &v
	return s
}

func (s *AssetElementInfo) SetElementInstanceInfo(v string) *AssetElementInfo {
	s.ElementInstanceInfo = &v
	return s
}

func (s *AssetElementInfo) SetPropertySourceType(v int64) *AssetElementInfo {
	s.PropertySourceType = &v
	return s
}

func (s *AssetElementInfo) SetPropertySourceId(v string) *AssetElementInfo {
	s.PropertySourceId = &v
	return s
}

func (s *AssetElementInfo) SetPrimaryKeyInfo(v string) *AssetElementInfo {
	s.PrimaryKeyInfo = &v
	return s
}

func (s *AssetElementInfo) SetRemark(v string) *AssetElementInfo {
	s.Remark = &v
	return s
}

// 支付芯白名单条目
type SnWhiteListItem struct {
	// 场景码（APPID)
	// example:
	//
	// TEST-0001
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 设备 SN
	// example:
	//
	// 9912191
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
}

func (s SnWhiteListItem) String() string {
	return tea.Prettify(s)
}

func (s SnWhiteListItem) GoString() string {
	return s.String()
}

func (s *SnWhiteListItem) SetScene(v string) *SnWhiteListItem {
	s.Scene = &v
	return s
}

func (s *SnWhiteListItem) SetDeviceId(v string) *SnWhiteListItem {
	s.DeviceId = &v
	return s
}

// 用户操作集合
type IotBasicUserRequest struct {
	// 租户ID
	// example:
	//
	// XRE2DAS
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 金融云用户id
	// example:
	//
	// 12321321
	CloudUserId *string `json:"cloud_user_id,omitempty" xml:"cloud_user_id,omitempty"`
	// 登录名
	// example:
	//
	// test@alibaba-inc.com
	LoginName *string `json:"login_name,omitempty" xml:"login_name,omitempty"`
}

func (s IotBasicUserRequest) String() string {
	return tea.Prettify(s)
}

func (s IotBasicUserRequest) GoString() string {
	return s.String()
}

func (s *IotBasicUserRequest) SetTenantId(v string) *IotBasicUserRequest {
	s.TenantId = &v
	return s
}

func (s *IotBasicUserRequest) SetCloudUserId(v string) *IotBasicUserRequest {
	s.CloudUserId = &v
	return s
}

func (s *IotBasicUserRequest) SetLoginName(v string) *IotBasicUserRequest {
	s.LoginName = &v
	return s
}

// 设备业务数据
type BizContentGroup struct {
	// 设备链上ID（与scene参数、可信设备ID至少有一个参数不为空）
	// example:
	//
	// txhash123
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty"`
	// 可信设备ID（与scene参数、设备链上ID至少有一个参数不为空）
	// example:
	//
	// 7006071575519457281
	TrustiotDeviceId *int64 `json:"trustiot_device_id,omitempty" xml:"trustiot_device_id,omitempty"`
	// 业务Id
	//
	//
	// example:
	//
	// 123123
	BizId *string `json:"biz_id,omitempty" xml:"biz_id,omitempty" require:"true"`
	// 业务类型
	//
	//
	// example:
	//
	// 123123
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true"`
	// 数据内容 JSON字符串
	//
	//
	// example:
	//
	// {"":"",""}
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
}

func (s BizContentGroup) String() string {
	return tea.Prettify(s)
}

func (s BizContentGroup) GoString() string {
	return s.String()
}

func (s *BizContentGroup) SetChainDeviceId(v string) *BizContentGroup {
	s.ChainDeviceId = &v
	return s
}

func (s *BizContentGroup) SetTrustiotDeviceId(v int64) *BizContentGroup {
	s.TrustiotDeviceId = &v
	return s
}

func (s *BizContentGroup) SetBizId(v string) *BizContentGroup {
	s.BizId = &v
	return s
}

func (s *BizContentGroup) SetBizType(v string) *BizContentGroup {
	s.BizType = &v
	return s
}

func (s *BizContentGroup) SetContent(v string) *BizContentGroup {
	s.Content = &v
	return s
}

// 行程详情
type TripTrace struct {
	// 定位数据
	// example:
	//
	// 113.784416,22.747500
	DeviceLocation *string `json:"device_location,omitempty" xml:"device_location,omitempty" require:"true"`
}

func (s TripTrace) String() string {
	return tea.Prettify(s)
}

func (s TripTrace) GoString() string {
	return s.String()
}

func (s *TripTrace) SetDeviceLocation(v string) *TripTrace {
	s.DeviceLocation = &v
	return s
}

// OTA 任务永久取消项
type IotxOtaTaskPermanentCancelItem struct {
	// OTA 执行通道：TUYA_4G / EKYT_BLE / IOT_AGENT_BLE
	// example:
	//
	// TUYA_4G
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty" require:"true"`
	// OTA 批次 ID
	// example:
	//
	// HudGu1xGv6n69AD3bWt8020200
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty" require:"true"`
	// OTA 任务 ID
	// example:
	//
	// 11117c96d904415fa1570736703d3f0c
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 固件包 ID
	// example:
	//
	// c5755816b95e4bc9b67c49a6a03eefc8
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty" require:"true"`
	// OTA 模块名，用于日志和取消标记补充
	// example:
	//
	// BLE
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty" require:"true"`
}

func (s IotxOtaTaskPermanentCancelItem) String() string {
	return tea.Prettify(s)
}

func (s IotxOtaTaskPermanentCancelItem) GoString() string {
	return s.String()
}

func (s *IotxOtaTaskPermanentCancelItem) SetChannel(v string) *IotxOtaTaskPermanentCancelItem {
	s.Channel = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelItem) SetJobId(v string) *IotxOtaTaskPermanentCancelItem {
	s.JobId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelItem) SetTaskId(v string) *IotxOtaTaskPermanentCancelItem {
	s.TaskId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelItem) SetFirmwareId(v string) *IotxOtaTaskPermanentCancelItem {
	s.FirmwareId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelItem) SetModuleName(v string) *IotxOtaTaskPermanentCancelItem {
	s.ModuleName = &v
	return s
}

// 查询设备交易结果对象数据
type QueryDeviceTransactionResultData struct {
	// 设备所属厂商
	// example:
	//
	// corp
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty" require:"true"`
	// 场景码,所属项目
	// example:
	//
	// SMART_CAR_KEY
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// IMEI
	// example:
	//
	// IMEI
	DeviceImei *string `json:"device_imei,omitempty" xml:"device_imei,omitempty"`
	// 设备sn
	// example:
	//
	// 设备sn123
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备金额
	// example:
	//
	// 1.05
	Price *string `json:"price,omitempty" xml:"price,omitempty"`
	// 设备分布式身份did
	// example:
	//
	// did1223
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 设备终端唯一ID
	// example:
	//
	// tuid123
	DeviceTuid *string `json:"device_tuid,omitempty" xml:"device_tuid,omitempty"`
	// 设备参数:品类+型号+规格
	// example:
	//
	// 123
	DeviceSpecs *string `json:"device_specs,omitempty" xml:"device_specs,omitempty" require:"true"`
	// 所属租户
	// example:
	//
	// QWERTYUU
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 所属账号
	// example:
	//
	// 123
	AccountName *string `json:"account_name,omitempty" xml:"account_name,omitempty" require:"true"`
}

func (s QueryDeviceTransactionResultData) String() string {
	return tea.Prettify(s)
}

func (s QueryDeviceTransactionResultData) GoString() string {
	return s.String()
}

func (s *QueryDeviceTransactionResultData) SetCorpName(v string) *QueryDeviceTransactionResultData {
	s.CorpName = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetScene(v string) *QueryDeviceTransactionResultData {
	s.Scene = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetDeviceImei(v string) *QueryDeviceTransactionResultData {
	s.DeviceImei = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetDeviceSn(v string) *QueryDeviceTransactionResultData {
	s.DeviceSn = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetPrice(v string) *QueryDeviceTransactionResultData {
	s.Price = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetDeviceDid(v string) *QueryDeviceTransactionResultData {
	s.DeviceDid = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetDeviceTuid(v string) *QueryDeviceTransactionResultData {
	s.DeviceTuid = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetDeviceSpecs(v string) *QueryDeviceTransactionResultData {
	s.DeviceSpecs = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetTenantId(v string) *QueryDeviceTransactionResultData {
	s.TenantId = &v
	return s
}

func (s *QueryDeviceTransactionResultData) SetAccountName(v string) *QueryDeviceTransactionResultData {
	s.AccountName = &v
	return s
}

// 商品数字指纹注册用户信息
type GoodsDigitalFingerprintUserInfo struct {
	// 平台注册用户id
	// example:
	//
	// 12207
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 用户角色
	// example:
	//
	// 渠道商/平台
	UserRole *string `json:"user_role,omitempty" xml:"user_role,omitempty" require:"true"`
	// 用户登录id来源
	// example:
	//
	// 用户登录id来源
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty" require:"true"`
	// 作为平台使用方，提供对应的渠道用户id列表
	// example:
	//
	// ["1001","1002"]
	RelationUserIdList []*string `json:"relation_user_id_list,omitempty" xml:"relation_user_id_list,omitempty" type:"Repeated"`
}

func (s GoodsDigitalFingerprintUserInfo) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintUserInfo) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintUserInfo) SetUserId(v string) *GoodsDigitalFingerprintUserInfo {
	s.UserId = &v
	return s
}

func (s *GoodsDigitalFingerprintUserInfo) SetUserRole(v string) *GoodsDigitalFingerprintUserInfo {
	s.UserRole = &v
	return s
}

func (s *GoodsDigitalFingerprintUserInfo) SetChannel(v string) *GoodsDigitalFingerprintUserInfo {
	s.Channel = &v
	return s
}

func (s *GoodsDigitalFingerprintUserInfo) SetRelationUserIdList(v []*string) *GoodsDigitalFingerprintUserInfo {
	s.RelationUserIdList = v
	return s
}

// 收集标签数据（元数据，无签名）
type CollectLabelRawContent struct {
	// 1.设备端上报数据内容 2.与设备上报的数据一致，服务端不可修改 3.解析后需与DataModel匹配 4.映射 Label 对象结构化存储 5.转为JSON后如果是JSONObject 映射单个 Label 6.转为JSON后如果是JSONArray 映射多个 Label
	// example:
	//
	// XXXXX
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// 数据模型ID
	// example:
	//
	// 001202103171566166669
	DataModelId *string `json:"data_model_id,omitempty" xml:"data_model_id,omitempty" require:"true"`
}

func (s CollectLabelRawContent) String() string {
	return tea.Prettify(s)
}

func (s CollectLabelRawContent) GoString() string {
	return s.String()
}

func (s *CollectLabelRawContent) SetContent(v string) *CollectLabelRawContent {
	s.Content = &v
	return s
}

func (s *CollectLabelRawContent) SetDataModelId(v string) *CollectLabelRawContent {
	s.DataModelId = &v
	return s
}

// 租户级 OTA 连续推送完整配置响应
type ContinuousOtaConfigResponse struct {
	// 当前配置所属租户 ID
	// example:
	//
	// XQBKTRQV
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 租户名称；跨租户管理视图中可能为空
	// example:
	//
	// 租户名称
	TenantName *string `json:"tenant_name,omitempty" xml:"tenant_name,omitempty"`
	// 租户级连续推送总开关
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// 同设备同固件的去重窗口，单位分钟
	// example:
	//
	// 1
	DedupExpireMinutes *int64 `json:"dedup_expire_minutes,omitempty" xml:"dedup_expire_minutes,omitempty"`
	// 租户级设置锁版本，以字符串返回，更新设置时作为 expectedLockVersion 回传
	// example:
	//
	// 1
	LockVersion *string `json:"lock_version,omitempty" xml:"lock_version,omitempty"`
	// 产品策略列表
	// example:
	//
	// undefined
	ProductConfigs []*ContinuousOtaOpenApiPolicyResponse `json:"product_configs,omitempty" xml:"product_configs,omitempty" type:"Repeated"`
}

func (s ContinuousOtaConfigResponse) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaConfigResponse) GoString() string {
	return s.String()
}

func (s *ContinuousOtaConfigResponse) SetTenantId(v string) *ContinuousOtaConfigResponse {
	s.TenantId = &v
	return s
}

func (s *ContinuousOtaConfigResponse) SetTenantName(v string) *ContinuousOtaConfigResponse {
	s.TenantName = &v
	return s
}

func (s *ContinuousOtaConfigResponse) SetEnabled(v bool) *ContinuousOtaConfigResponse {
	s.Enabled = &v
	return s
}

func (s *ContinuousOtaConfigResponse) SetDedupExpireMinutes(v int64) *ContinuousOtaConfigResponse {
	s.DedupExpireMinutes = &v
	return s
}

func (s *ContinuousOtaConfigResponse) SetLockVersion(v string) *ContinuousOtaConfigResponse {
	s.LockVersion = &v
	return s
}

func (s *ContinuousOtaConfigResponse) SetProductConfigs(v []*ContinuousOtaOpenApiPolicyResponse) *ContinuousOtaConfigResponse {
	s.ProductConfigs = v
	return s
}

// 发行设备
type DistributeDevice struct {
	// 链上设备Id  （deviceType=DEVICE 时有值)
	// example:
	//
	// 4533
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty"`
	// 设备id
	// example:
	//
	// 1122
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 发行设备Id
	// example:
	//
	// 4455
	DistributeDeviceId *string `json:"distribute_device_id,omitempty" xml:"distribute_device_id,omitempty" require:"true"`
	// 场景码
	// example:
	//
	// SCENE
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 设备类型 DEVICE : 设备 、PERIPHERAL : 外围设备
	// example:
	//
	// PERIPHERAL
	DeviceType *string `json:"device_type,omitempty" xml:"device_type,omitempty" require:"true"`
	// 链上外围设备Id（deviceType=PERIPHERAL 时有值)
	// example:
	//
	// 123123
	ChainPeripheralId *string `json:"chain_peripheral_id,omitempty" xml:"chain_peripheral_id,omitempty"`
	// 设备状态，取值范围：NORMAL、OFFLINE、UNREGISTER
	// example:
	//
	// NORMAL
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty"`
}

func (s DistributeDevice) String() string {
	return tea.Prettify(s)
}

func (s DistributeDevice) GoString() string {
	return s.String()
}

func (s *DistributeDevice) SetChainDeviceId(v string) *DistributeDevice {
	s.ChainDeviceId = &v
	return s
}

func (s *DistributeDevice) SetDeviceId(v string) *DistributeDevice {
	s.DeviceId = &v
	return s
}

func (s *DistributeDevice) SetDistributeDeviceId(v string) *DistributeDevice {
	s.DistributeDeviceId = &v
	return s
}

func (s *DistributeDevice) SetScene(v string) *DistributeDevice {
	s.Scene = &v
	return s
}

func (s *DistributeDevice) SetDeviceType(v string) *DistributeDevice {
	s.DeviceType = &v
	return s
}

func (s *DistributeDevice) SetChainPeripheralId(v string) *DistributeDevice {
	s.ChainPeripheralId = &v
	return s
}

func (s *DistributeDevice) SetDeviceStatus(v string) *DistributeDevice {
	s.DeviceStatus = &v
	return s
}

// 设备概览统计信息
type DeviceOverViewResponse struct {
	// 设备品类名称
	// example:
	//
	// test_category
	DeviceCategoryName *string `json:"device_category_name,omitempty" xml:"device_category_name,omitempty" require:"true"`
	// 设备总数
	// example:
	//
	// 2000
	DeviceTotal *int64 `json:"device_total,omitempty" xml:"device_total,omitempty" require:"true"`
}

func (s DeviceOverViewResponse) String() string {
	return tea.Prettify(s)
}

func (s DeviceOverViewResponse) GoString() string {
	return s.String()
}

func (s *DeviceOverViewResponse) SetDeviceCategoryName(v string) *DeviceOverViewResponse {
	s.DeviceCategoryName = &v
	return s
}

func (s *DeviceOverViewResponse) SetDeviceTotal(v int64) *DeviceOverViewResponse {
	s.DeviceTotal = &v
	return s
}

// 手机型号信息
type PhoneInfo struct {
	// 颜色
	// example:
	//
	// 红色
	Colour *string `json:"colour,omitempty" xml:"colour,omitempty" require:"true"`
	// 色值
	// example:
	//
	// #BA0F2F
	ColourNumber *string `json:"colour_number,omitempty" xml:"colour_number,omitempty" require:"true"`
	// 内存大小
	// example:
	//
	// 128GB
	Memory *string `json:"memory,omitempty" xml:"memory,omitempty" require:"true"`
}

func (s PhoneInfo) String() string {
	return tea.Prettify(s)
}

func (s PhoneInfo) GoString() string {
	return s.String()
}

func (s *PhoneInfo) SetColour(v string) *PhoneInfo {
	s.Colour = &v
	return s
}

func (s *PhoneInfo) SetColourNumber(v string) *PhoneInfo {
	s.ColourNumber = &v
	return s
}

func (s *PhoneInfo) SetMemory(v string) *PhoneInfo {
	s.Memory = &v
	return s
}

// 商品数字指纹信息
type GoodsDigitalFingerprintInfo struct {
	// 品类
	// example:
	//
	// 奢侈品
	Category *string `json:"category,omitempty" xml:"category,omitempty" require:"true"`
	// 品牌
	// example:
	//
	// GUCCI
	Brand *string `json:"brand,omitempty" xml:"brand,omitempty" require:"true"`
	// 款式
	// example:
	//
	// Gucci Diana
	Style *string `json:"style,omitempty" xml:"style,omitempty" require:"true"`
	// 商品数字指纹鉴定点列表
	// example:
	//
	// [{"sub_point_name":"正面","image_url":"http://xxxx1001"},{"sub_point_name":"背面","image_url":"http://xxxx1002"}]
	GoodsPoints []*GoodsDigitalFingerprintPoint `json:"goods_points,omitempty" xml:"goods_points,omitempty" require:"true" type:"Repeated"`
	// 商品id
	// example:
	//
	// goodsId
	GoodsId *string `json:"goods_id,omitempty" xml:"goods_id,omitempty" require:"true" maxLength:"128"`
}

func (s GoodsDigitalFingerprintInfo) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintInfo) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintInfo) SetCategory(v string) *GoodsDigitalFingerprintInfo {
	s.Category = &v
	return s
}

func (s *GoodsDigitalFingerprintInfo) SetBrand(v string) *GoodsDigitalFingerprintInfo {
	s.Brand = &v
	return s
}

func (s *GoodsDigitalFingerprintInfo) SetStyle(v string) *GoodsDigitalFingerprintInfo {
	s.Style = &v
	return s
}

func (s *GoodsDigitalFingerprintInfo) SetGoodsPoints(v []*GoodsDigitalFingerprintPoint) *GoodsDigitalFingerprintInfo {
	s.GoodsPoints = v
	return s
}

func (s *GoodsDigitalFingerprintInfo) SetGoodsId(v string) *GoodsDigitalFingerprintInfo {
	s.GoodsId = &v
	return s
}

// 具备实体权限访问者更新请求
type DidUpdateTenantReq struct {
	// 待更新实体身份did
	// example:
	//
	// "did:iot_xxxxx"
	ThingDid *string `json:"thing_did,omitempty" xml:"thing_did,omitempty" require:"true"`
	// 待更新访问者列表
	// example:
	//
	// ["",""]
	TenantList []*string `json:"tenant_list,omitempty" xml:"tenant_list,omitempty" require:"true" type:"Repeated"`
	// 权限角色
	// TENANT_ROLE_OWNER
	// TENANT_ROLE_USER
	// TENANT_ROLE_OBSERVER
	// example:
	//
	// TENANT_ROLE_OWNER
	TenantRole *string `json:"tenant_role,omitempty" xml:"tenant_role,omitempty" require:"true"`
	// 增加权限：THINGS_OP_MODE_ADD
	// 删除权限：THINGS_OP_MODE_REMOVE
	// example:
	//
	// THINGS_OP_MODE_ADD
	OpMode *string `json:"op_mode,omitempty" xml:"op_mode,omitempty" require:"true"`
}

func (s DidUpdateTenantReq) String() string {
	return tea.Prettify(s)
}

func (s DidUpdateTenantReq) GoString() string {
	return s.String()
}

func (s *DidUpdateTenantReq) SetThingDid(v string) *DidUpdateTenantReq {
	s.ThingDid = &v
	return s
}

func (s *DidUpdateTenantReq) SetTenantList(v []*string) *DidUpdateTenantReq {
	s.TenantList = v
	return s
}

func (s *DidUpdateTenantReq) SetTenantRole(v string) *DidUpdateTenantReq {
	s.TenantRole = &v
	return s
}

func (s *DidUpdateTenantReq) SetOpMode(v string) *DidUpdateTenantReq {
	s.OpMode = &v
	return s
}

// 上链数据
type CollectInfo struct {
	// 资产ID
	// example:
	//
	// 56165431
	AssetId *string `json:"asset_id,omitempty" xml:"asset_id,omitempty" require:"true"`
	// 数据资产类型
	// example:
	//
	// LOCK
	DataScene *string `json:"data_scene,omitempty" xml:"data_scene,omitempty" require:"true"`
	// 资产数据内容，业务要上链的数据JSON格式
	// example:
	//
	// {"a":xx,"b":xx}
	AssetData *string `json:"asset_data,omitempty" xml:"asset_data,omitempty" require:"true"`
	// 上链数据采集id
	// example:
	//
	// 289hj98u
	CollectId *string `json:"collect_id,omitempty" xml:"collect_id,omitempty" require:"true"`
}

func (s CollectInfo) String() string {
	return tea.Prettify(s)
}

func (s CollectInfo) GoString() string {
	return s.String()
}

func (s *CollectInfo) SetAssetId(v string) *CollectInfo {
	s.AssetId = &v
	return s
}

func (s *CollectInfo) SetDataScene(v string) *CollectInfo {
	s.DataScene = &v
	return s
}

func (s *CollectInfo) SetAssetData(v string) *CollectInfo {
	s.AssetData = &v
	return s
}

func (s *CollectInfo) SetCollectId(v string) *CollectInfo {
	s.CollectId = &v
	return s
}

// id,name
type IdListView struct {
	// 数据id
	// example:
	//
	// 10
	DataId *int64 `json:"data_id,omitempty" xml:"data_id,omitempty" require:"true"`
	// 数据名称
	// example:
	//
	// name
	DataName *string `json:"data_name,omitempty" xml:"data_name,omitempty" require:"true"`
}

func (s IdListView) String() string {
	return tea.Prettify(s)
}

func (s IdListView) GoString() string {
	return s.String()
}

func (s *IdListView) SetDataId(v int64) *IdListView {
	s.DataId = &v
	return s
}

func (s *IdListView) SetDataName(v string) *IdListView {
	s.DataName = &v
	return s
}

// 商品数字指纹鉴定结果
type GoodsDigitalFingerprintIdentifyResultData struct {
	// 鉴定结果
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
	// 鉴定结果描述
	// example:
	//
	// 描述
	Description *string `json:"description,omitempty" xml:"description,omitempty" require:"true"`
	// 商品数字指纹鉴定点鉴定结果列表
	// example:
	//
	// {"sub_point_name":"正面","result":"REAL","grade":"0.92"}
	PointIdentificationResults []*GoodsDigitalFingerprintPointIdentificationResult `json:"point_identification_results,omitempty" xml:"point_identification_results,omitempty" require:"true" type:"Repeated"`
}

func (s GoodsDigitalFingerprintIdentifyResultData) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintIdentifyResultData) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintIdentifyResultData) SetIdentificationResult(v string) *GoodsDigitalFingerprintIdentifyResultData {
	s.IdentificationResult = &v
	return s
}

func (s *GoodsDigitalFingerprintIdentifyResultData) SetDescription(v string) *GoodsDigitalFingerprintIdentifyResultData {
	s.Description = &v
	return s
}

func (s *GoodsDigitalFingerprintIdentifyResultData) SetPointIdentificationResults(v []*GoodsDigitalFingerprintPointIdentificationResult) *GoodsDigitalFingerprintIdentifyResultData {
	s.PointIdentificationResults = v
	return s
}

// 部标设备数据
type JtData struct {
	// 数据的可信平台唯一ID
	// example:
	//
	// 123
	TrustiotId *int64 `json:"trustiot_id,omitempty" xml:"trustiot_id,omitempty" require:"true"`
	// IoT可信平台设备唯一ID
	// example:
	//
	// 123
	TrustiotEntityId *int64 `json:"trustiot_entity_id,omitempty" xml:"trustiot_entity_id,omitempty" require:"true"`
	// 上报原文解析处理之后的数据
	// example:
	//
	// processed_content
	ProcessedContent *string `json:"processed_content,omitempty" xml:"processed_content,omitempty" require:"true"`
	// 和上一次上报数据里程对比，新增的里程数
	// example:
	//
	// 123
	DeltaMileage *int64 `json:"delta_mileage,omitempty" xml:"delta_mileage,omitempty"`
	// 正常位置信息：LOCATION
	// 告警信息：ALARM_BASIC、 ALARM_ADAS、 ALARM_DSM、 ALARM_ACCELEROMETER
	// example:
	//
	// 数据标识
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true"`
	// 告警子类型
	// //ADAS
	// 10001: 前向碰撞报警
	// 10002: 车辆偏离报警
	// 10003: 车距过近报警
	// 10004: 行人碰撞报警
	// 10005: 频繁变道报警
	// 10006: 道路标识超限报警
	// 10007: 障碍物报警 //10008~10015 保留
	// 10016: 道路标志识别事件
	// 10017: 主动抓拍事件 //10018~10031 保留
	// //DSM
	// 10101: 疲劳驾驶报警
	// 10102: 接打电话报警
	// 10103: 抽烟报警报警
	// 10104: 分神驾驶报警
	// 10105: 驾驶员异常报警 //10106~10115 保留
	// 10116: 自动抓拍事件
	// 10117: 驾驶员变更事件 //10118~10031 保留
	// //加速度
	// 11701: 急加速
	// 11702: 急减速
	// 11703: 急转弯
	// example:
	//
	// 10001
	AlarmSubType *int64 `json:"alarm_sub_type,omitempty" xml:"alarm_sub_type,omitempty"`
	// 关联设备唯一ID
	// example:
	//
	// 123
	RelatedTrustEntityId *string `json:"related_trust_entity_id,omitempty" xml:"related_trust_entity_id,omitempty"`
	// 日报日期
	// example:
	//
	// 2023-12-01
	ReportDate *string `json:"report_date,omitempty" xml:"report_date,omitempty"`
}

func (s JtData) String() string {
	return tea.Prettify(s)
}

func (s JtData) GoString() string {
	return s.String()
}

func (s *JtData) SetTrustiotId(v int64) *JtData {
	s.TrustiotId = &v
	return s
}

func (s *JtData) SetTrustiotEntityId(v int64) *JtData {
	s.TrustiotEntityId = &v
	return s
}

func (s *JtData) SetProcessedContent(v string) *JtData {
	s.ProcessedContent = &v
	return s
}

func (s *JtData) SetDeltaMileage(v int64) *JtData {
	s.DeltaMileage = &v
	return s
}

func (s *JtData) SetBizType(v string) *JtData {
	s.BizType = &v
	return s
}

func (s *JtData) SetAlarmSubType(v int64) *JtData {
	s.AlarmSubType = &v
	return s
}

func (s *JtData) SetRelatedTrustEntityId(v string) *JtData {
	s.RelatedTrustEntityId = &v
	return s
}

func (s *JtData) SetReportDate(v string) *JtData {
	s.ReportDate = &v
	return s
}

// 通过设备ID注册发行时的设备参数
type RegByDeviceIdParm struct {
	// 一般是业务上唯一的设备ID/资产编码
	// example:
	//
	// 1122
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 数据模型ID
	// example:
	//
	// 7033986596836630528
	DeviceDataModelId *string `json:"device_data_model_id,omitempty" xml:"device_data_model_id,omitempty"`
	// 固定填写RAW_DATA
	// example:
	//
	// RAW_DATA
	DeviceFeature *string `json:"device_feature,omitempty" xml:"device_feature,omitempty"`
	// true : 设备ID已存在时返回存在的设备关联字段;
	// false : 设备ID已存在时直接抛出异常；
	// example:
	//
	// true, false
	WithExistDeviceId *bool `json:"with_exist_device_id,omitempty" xml:"with_exist_device_id,omitempty"`
	// 设备类型编码，联系蚂蚁侧获取设备类型编码
	DeviceTypeCode *int64 `json:"device_type_code,omitempty" xml:"device_type_code,omitempty" require:"true"`
	// 设备单价 单位：分
	// example:
	//
	// 1000
	InitialPrice *int64 `json:"initial_price,omitempty" xml:"initial_price,omitempty"`
	// 出厂时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	FactoryTime *string `json:"factory_time,omitempty" xml:"factory_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 投放时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 额外信息，联系蚂蚁侧获取参数格式
	// example:
	//
	// {...}
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
	// 资产所有人标识（统一社会信用代码）
	// example:
	//
	// 91310101MA1FPCXA3G
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// 资产所有人名称
	// example:
	//
	// 蚂蚁区块链科技（上海）有限公司
	OwnerName *string `json:"owner_name,omitempty" xml:"owner_name,omitempty"`
	// 设备IMEI
	// example:
	//
	// 861037055012207
	DeviceImei *string `json:"device_imei,omitempty" xml:"device_imei,omitempty"`
	// 设备名称/设备型号
	// example:
	//
	// 64.0V30AH
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// 生产厂商名
	// example:
	//
	// 浙江一厂
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty"`
}

func (s RegByDeviceIdParm) String() string {
	return tea.Prettify(s)
}

func (s RegByDeviceIdParm) GoString() string {
	return s.String()
}

func (s *RegByDeviceIdParm) SetDeviceId(v string) *RegByDeviceIdParm {
	s.DeviceId = &v
	return s
}

func (s *RegByDeviceIdParm) SetDeviceDataModelId(v string) *RegByDeviceIdParm {
	s.DeviceDataModelId = &v
	return s
}

func (s *RegByDeviceIdParm) SetDeviceFeature(v string) *RegByDeviceIdParm {
	s.DeviceFeature = &v
	return s
}

func (s *RegByDeviceIdParm) SetWithExistDeviceId(v bool) *RegByDeviceIdParm {
	s.WithExistDeviceId = &v
	return s
}

func (s *RegByDeviceIdParm) SetDeviceTypeCode(v int64) *RegByDeviceIdParm {
	s.DeviceTypeCode = &v
	return s
}

func (s *RegByDeviceIdParm) SetInitialPrice(v int64) *RegByDeviceIdParm {
	s.InitialPrice = &v
	return s
}

func (s *RegByDeviceIdParm) SetFactoryTime(v string) *RegByDeviceIdParm {
	s.FactoryTime = &v
	return s
}

func (s *RegByDeviceIdParm) SetReleaseTime(v string) *RegByDeviceIdParm {
	s.ReleaseTime = &v
	return s
}

func (s *RegByDeviceIdParm) SetExtraInfo(v string) *RegByDeviceIdParm {
	s.ExtraInfo = &v
	return s
}

func (s *RegByDeviceIdParm) SetOwner(v string) *RegByDeviceIdParm {
	s.Owner = &v
	return s
}

func (s *RegByDeviceIdParm) SetOwnerName(v string) *RegByDeviceIdParm {
	s.OwnerName = &v
	return s
}

func (s *RegByDeviceIdParm) SetDeviceImei(v string) *RegByDeviceIdParm {
	s.DeviceImei = &v
	return s
}

func (s *RegByDeviceIdParm) SetDeviceName(v string) *RegByDeviceIdParm {
	s.DeviceName = &v
	return s
}

func (s *RegByDeviceIdParm) SetCorpName(v string) *RegByDeviceIdParm {
	s.CorpName = &v
	return s
}

// Sdk分页查询结果
type SdkPageResponse struct {
	// 页数
	//
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	//
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	//
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*SdkModel `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s SdkPageResponse) String() string {
	return tea.Prettify(s)
}

func (s SdkPageResponse) GoString() string {
	return s.String()
}

func (s *SdkPageResponse) SetPageIndex(v int64) *SdkPageResponse {
	s.PageIndex = &v
	return s
}

func (s *SdkPageResponse) SetPageSize(v int64) *SdkPageResponse {
	s.PageSize = &v
	return s
}

func (s *SdkPageResponse) SetTotalSize(v int64) *SdkPageResponse {
	s.TotalSize = &v
	return s
}

func (s *SdkPageResponse) SetTotalPages(v int64) *SdkPageResponse {
	s.TotalPages = &v
	return s
}

func (s *SdkPageResponse) SetPageData(v []*SdkModel) *SdkPageResponse {
	s.PageData = v
	return s
}

// iotbasic-应用列表信息
type IotbasicAppManagerPageInfo struct {
	// 应用类型
	// example:
	//
	// apk
	FileFormat *string `json:"file_format,omitempty" xml:"file_format,omitempty" require:"true"`
	// 应用大小
	FileSize *int64 `json:"file_size,omitempty" xml:"file_size,omitempty" require:"true"`
	// 应用模块名称
	// example:
	//
	// 温控设备客户端
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty" require:"true"`
	// 设备品类code
	// example:
	//
	// code
	DeviceCategory *string `json:"device_category,omitempty" xml:"device_category,omitempty" require:"true"`
	// 设备品类名称
	// example:
	//
	// name
	DeviceCategoryName *string `json:"device_category_name,omitempty" xml:"device_category_name,omitempty" require:"true"`
	// 应用模块包名
	// example:
	//
	// packageName
	PackageName *string `json:"package_name,omitempty" xml:"package_name,omitempty" require:"true"`
	// 应用描述
	// example:
	//
	// desc
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
	// 应用版本号
	// example:
	//
	// 1.0
	ApkVersion *string `json:"apk_version,omitempty" xml:"apk_version,omitempty" require:"true"`
	// 应用包类型（整包：0/差分：1）
	// example:
	//
	// 0
	ApkType *int64 `json:"apk_type,omitempty" xml:"apk_type,omitempty" require:"true"`
	// 应用名称
	// example:
	//
	// apkName
	ApkName *string `json:"apk_name,omitempty" xml:"apk_name,omitempty" require:"true"`
	// 应用包id
	// example:
	//
	// apkId
	ApkId *string `json:"apk_id,omitempty" xml:"apk_id,omitempty" require:"true"`
	// 下载次数
	// example:
	//
	// 0
	DownloadCount *int64 `json:"download_count,omitempty" xml:"download_count,omitempty" require:"true"`
	// 安装次数
	// example:
	//
	// 0
	InstallCount *int64 `json:"install_count,omitempty" xml:"install_count,omitempty" require:"true"`
	// 设备型号
	// example:
	//
	// model
	DeviceModel *string `json:"device_model,omitempty" xml:"device_model,omitempty"`
}

func (s IotbasicAppManagerPageInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicAppManagerPageInfo) GoString() string {
	return s.String()
}

func (s *IotbasicAppManagerPageInfo) SetFileFormat(v string) *IotbasicAppManagerPageInfo {
	s.FileFormat = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetFileSize(v int64) *IotbasicAppManagerPageInfo {
	s.FileSize = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetModuleName(v string) *IotbasicAppManagerPageInfo {
	s.ModuleName = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetDeviceCategory(v string) *IotbasicAppManagerPageInfo {
	s.DeviceCategory = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetDeviceCategoryName(v string) *IotbasicAppManagerPageInfo {
	s.DeviceCategoryName = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetPackageName(v string) *IotbasicAppManagerPageInfo {
	s.PackageName = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetRemark(v string) *IotbasicAppManagerPageInfo {
	s.Remark = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetApkVersion(v string) *IotbasicAppManagerPageInfo {
	s.ApkVersion = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetApkType(v int64) *IotbasicAppManagerPageInfo {
	s.ApkType = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetApkName(v string) *IotbasicAppManagerPageInfo {
	s.ApkName = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetApkId(v string) *IotbasicAppManagerPageInfo {
	s.ApkId = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetDownloadCount(v int64) *IotbasicAppManagerPageInfo {
	s.DownloadCount = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetInstallCount(v int64) *IotbasicAppManagerPageInfo {
	s.InstallCount = &v
	return s
}

func (s *IotbasicAppManagerPageInfo) SetDeviceModel(v string) *IotbasicAppManagerPageInfo {
	s.DeviceModel = &v
	return s
}

// 模块版本树形节点
type ModuleVersionTreeNode struct {
	// 模块名称
	// example:
	//
	// BLE
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty"`
	// 版本号列表
	// example:
	//
	// undefined
	Versions []*string `json:"versions,omitempty" xml:"versions,omitempty" type:"Repeated"`
}

func (s ModuleVersionTreeNode) String() string {
	return tea.Prettify(s)
}

func (s ModuleVersionTreeNode) GoString() string {
	return s.String()
}

func (s *ModuleVersionTreeNode) SetModuleName(v string) *ModuleVersionTreeNode {
	s.ModuleName = &v
	return s
}

func (s *ModuleVersionTreeNode) SetVersions(v []*string) *ModuleVersionTreeNode {
	s.Versions = v
	return s
}

// 授权设备清单
type DeviceScopeItem struct {
	// 场景码
	// example:
	//
	// SCENE_001
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 客户侧 deviceId 列表
	// example:
	//
	// DEV001
	DeviceList []*string `json:"device_list,omitempty" xml:"device_list,omitempty" require:"true" type:"Repeated"`
}

func (s DeviceScopeItem) String() string {
	return tea.Prettify(s)
}

func (s DeviceScopeItem) GoString() string {
	return s.String()
}

func (s *DeviceScopeItem) SetScene(v string) *DeviceScopeItem {
	s.Scene = &v
	return s
}

func (s *DeviceScopeItem) SetDeviceList(v []*string) *DeviceScopeItem {
	s.DeviceList = v
	return s
}

// 四轮车驾驶事件
type FourWheelerCarEvent struct {
	// 驾驶事件的类型，如正常驾驶、碰撞、急转弯、启动熄火等。
	// example:
	//
	// 1
	EventType *string `json:"event_type,omitempty" xml:"event_type,omitempty" require:"true"`
	// 驾驶事件的结束时间
	// example:
	//
	// 1736152040551
	EndTime *int64 `json:"end_time,omitempty" xml:"end_time,omitempty" require:"true"`
	// 驾驶事件发生地点的经度坐标
	// example:
	//
	// 121.4737
	Lng *string `json:"lng,omitempty" xml:"lng,omitempty" require:"true"`
	// 驾驶事件发生地点的纬度坐标
	// example:
	//
	// 31.2304
	Lat *string `json:"lat,omitempty" xml:"lat,omitempty" require:"true"`
	// 驾驶事件开始的速度
	// example:
	//
	// 60
	StartSpeed *string `json:"start_speed,omitempty" xml:"start_speed,omitempty"`
	// 驾驶事件结束时的速度
	// example:
	//
	// 45
	EndSpeed *string `json:"end_speed,omitempty" xml:"end_speed,omitempty"`
	// 驾驶过程中的平均速度
	// example:
	//
	// 52.5
	AverageSpeed *string `json:"average_speed,omitempty" xml:"average_speed,omitempty"`
	// 驾驶过程中车辆的转弯角度
	// example:
	//
	// 90
	TurningAngle *string `json:"turning_angle,omitempty" xml:"turning_angle,omitempty"`
	// 驾驶事件的持续时间（以秒为单位)
	// example:
	//
	// 10
	Duration *string `json:"duration,omitempty" xml:"duration,omitempty"`
}

func (s FourWheelerCarEvent) String() string {
	return tea.Prettify(s)
}

func (s FourWheelerCarEvent) GoString() string {
	return s.String()
}

func (s *FourWheelerCarEvent) SetEventType(v string) *FourWheelerCarEvent {
	s.EventType = &v
	return s
}

func (s *FourWheelerCarEvent) SetEndTime(v int64) *FourWheelerCarEvent {
	s.EndTime = &v
	return s
}

func (s *FourWheelerCarEvent) SetLng(v string) *FourWheelerCarEvent {
	s.Lng = &v
	return s
}

func (s *FourWheelerCarEvent) SetLat(v string) *FourWheelerCarEvent {
	s.Lat = &v
	return s
}

func (s *FourWheelerCarEvent) SetStartSpeed(v string) *FourWheelerCarEvent {
	s.StartSpeed = &v
	return s
}

func (s *FourWheelerCarEvent) SetEndSpeed(v string) *FourWheelerCarEvent {
	s.EndSpeed = &v
	return s
}

func (s *FourWheelerCarEvent) SetAverageSpeed(v string) *FourWheelerCarEvent {
	s.AverageSpeed = &v
	return s
}

func (s *FourWheelerCarEvent) SetTurningAngle(v string) *FourWheelerCarEvent {
	s.TurningAngle = &v
	return s
}

func (s *FourWheelerCarEvent) SetDuration(v string) *FourWheelerCarEvent {
	s.Duration = &v
	return s
}

// 查询设备列表结构体
type IotBasicDeviceQueryResponse struct {
	// 设备名称
	//
	// example:
	//
	// 智能防疫一体机
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty" require:"true"`
	// 设备序列号
	// example:
	//
	// CN12300x
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备品类名称
	// example:
	//
	// 智能防疫机
	DeviceCategoryName *string `json:"device_category_name,omitempty" xml:"device_category_name,omitempty" require:"true"`
	// 设备型号
	// example:
	//
	// PL10
	DeviceModel *string `json:"device_model,omitempty" xml:"device_model,omitempty" require:"true"`
	// 设备状态
	// example:
	//
	// online
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty"`
	// 设备安装位置
	// example:
	//
	// 浙江省杭州市西湖区
	Location *string `json:"location,omitempty" xml:"location,omitempty"`
	// 设备注册时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	RegisterTime *string `json:"register_time,omitempty" xml:"register_time,omitempty" require:"true"`
	// 设备厂商
	// example:
	//
	// 蚂蚁数科
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty" require:"true"`
	// 租户ID
	// example:
	//
	// 2088xx
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 客户名称
	// example:
	//
	// 测试客户xx
	CustomerName *string `json:"customer_name,omitempty" xml:"customer_name,omitempty" require:"true"`
	// 异常错误码
	// example:
	//
	// SMILE_INIT_ERROR
	AbnormalCode *string `json:"abnormal_code,omitempty" xml:"abnormal_code,omitempty"`
	// 设备唯一身份id
	// example:
	//
	// did:private:12dsadadadf
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty"`
	// 账号ID
	// example:
	//
	// 12321321
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty" require:"true"`
	// 账户名称
	// example:
	//
	// 张三
	AccountName *string `json:"account_name,omitempty" xml:"account_name,omitempty" require:"true"`
	// 设备服务状态
	// example:
	//
	// INIT
	ServiceStatus *string `json:"service_status,omitempty" xml:"service_status,omitempty" require:"true"`
	// 应用版本号
	// example:
	//
	// 1.1.13
	AppVersion *string `json:"app_version,omitempty" xml:"app_version,omitempty" require:"true"`
	// 服务有效期
	// example:
	//
	// 2024-4-01
	ValidityTime *string `json:"validity_time,omitempty" xml:"validity_time,omitempty"`
}

func (s IotBasicDeviceQueryResponse) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceQueryResponse) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceQueryResponse) SetDeviceName(v string) *IotBasicDeviceQueryResponse {
	s.DeviceName = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetDeviceSn(v string) *IotBasicDeviceQueryResponse {
	s.DeviceSn = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetDeviceCategoryName(v string) *IotBasicDeviceQueryResponse {
	s.DeviceCategoryName = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetDeviceModel(v string) *IotBasicDeviceQueryResponse {
	s.DeviceModel = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetDeviceStatus(v string) *IotBasicDeviceQueryResponse {
	s.DeviceStatus = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetLocation(v string) *IotBasicDeviceQueryResponse {
	s.Location = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetRegisterTime(v string) *IotBasicDeviceQueryResponse {
	s.RegisterTime = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetCorpName(v string) *IotBasicDeviceQueryResponse {
	s.CorpName = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetTenantId(v string) *IotBasicDeviceQueryResponse {
	s.TenantId = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetCustomerName(v string) *IotBasicDeviceQueryResponse {
	s.CustomerName = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetAbnormalCode(v string) *IotBasicDeviceQueryResponse {
	s.AbnormalCode = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetDeviceDid(v string) *IotBasicDeviceQueryResponse {
	s.DeviceDid = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetAccountId(v string) *IotBasicDeviceQueryResponse {
	s.AccountId = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetAccountName(v string) *IotBasicDeviceQueryResponse {
	s.AccountName = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetServiceStatus(v string) *IotBasicDeviceQueryResponse {
	s.ServiceStatus = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetAppVersion(v string) *IotBasicDeviceQueryResponse {
	s.AppVersion = &v
	return s
}

func (s *IotBasicDeviceQueryResponse) SetValidityTime(v string) *IotBasicDeviceQueryResponse {
	s.ValidityTime = &v
	return s
}

// 租户关联信息请求结构体
type TenantBindInfoReq struct {
	// 租户关联扩展信息
	// example:
	//
	// "CN,北京"
	Extension *string `json:"extension,omitempty" xml:"extension,omitempty"`
	// 业务类型，默认空
	// example:
	//
	// null
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 组织机构代码，可为中文
	// example:
	//
	// "12345"
	TenantUid *string `json:"tenant_uid,omitempty" xml:"tenant_uid,omitempty" require:"true"`
	// 组织结构名称
	// example:
	//
	// "xx公司xx部门"
	UserName *string `json:"user_name,omitempty" xml:"user_name,omitempty" require:"true"`
}

func (s TenantBindInfoReq) String() string {
	return tea.Prettify(s)
}

func (s TenantBindInfoReq) GoString() string {
	return s.String()
}

func (s *TenantBindInfoReq) SetExtension(v string) *TenantBindInfoReq {
	s.Extension = &v
	return s
}

func (s *TenantBindInfoReq) SetBizType(v string) *TenantBindInfoReq {
	s.BizType = &v
	return s
}

func (s *TenantBindInfoReq) SetTenantUid(v string) *TenantBindInfoReq {
	s.TenantUid = &v
	return s
}

func (s *TenantBindInfoReq) SetUserName(v string) *TenantBindInfoReq {
	s.UserName = &v
	return s
}

// iotbasic设备模型固定属性失败内容
type IotbasicDeviceModelFixedAttributeFailInfo struct {
	// 属性说明
	// example:
	//
	// name
	AttributeName *string `json:"attribute_name,omitempty" xml:"attribute_name,omitempty" require:"true"`
	// 属性名称
	// example:
	//
	// value
	AttributeValue *string `json:"attribute_value,omitempty" xml:"attribute_value,omitempty" require:"true"`
	// 数据值类型 字符串：string 数字：long
	// example:
	//
	// string
	DataType *string `json:"data_type,omitempty" xml:"data_type,omitempty" require:"true"`
	// dataType为string时，表示数据长度最小值 dataType为long时，表示数据范围最小值
	DataRangeMin *int64 `json:"data_range_min,omitempty" xml:"data_range_min,omitempty" require:"true"`
	// dataType为string时，表示数据长度最大值 dataType为long时，表示数据范围最大值
	DataRangeMax *int64 `json:"data_range_max,omitempty" xml:"data_range_max,omitempty" require:"true"`
	// 失败code
	// example:
	//
	// code
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty" require:"true"`
	// 失败消息
	// example:
	//
	// message
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty" require:"true"`
}

func (s IotbasicDeviceModelFixedAttributeFailInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDeviceModelFixedAttributeFailInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetAttributeName(v string) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.AttributeName = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetAttributeValue(v string) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.AttributeValue = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetDataType(v string) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.DataType = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetDataRangeMin(v int64) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.DataRangeMin = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetDataRangeMax(v int64) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.DataRangeMax = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetErrorCode(v string) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.ErrorCode = &v
	return s
}

func (s *IotbasicDeviceModelFixedAttributeFailInfo) SetErrorMessage(v string) *IotbasicDeviceModelFixedAttributeFailInfo {
	s.ErrorMessage = &v
	return s
}

// 溯源码比对请求体
type BaiQrcodeComparisonReqData struct {
	// 扫码操作id，多次请求的trace_id相同代表短时间内在扫同一个码
	// example:
	//
	// trace_id_001
	TraceId *string `json:"trace_id,omitempty" xml:"trace_id,omitempty" require:"true" maxLength:"128"`
	// query图片定位信息
	QueryImageLocation *BaiResourceLocation `json:"query_image_location,omitempty" xml:"query_image_location,omitempty" require:"true"`
	// gallery图片定位信息
	GalleryImageLocation *BaiResourceLocation `json:"gallery_image_location,omitempty" xml:"gallery_image_location,omitempty" require:"true"`
	// 是否允许降级
	// example:
	//
	// true, false
	Downgrade *bool `json:"downgrade,omitempty" xml:"downgrade,omitempty" require:"true"`
}

func (s BaiQrcodeComparisonReqData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeComparisonReqData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeComparisonReqData) SetTraceId(v string) *BaiQrcodeComparisonReqData {
	s.TraceId = &v
	return s
}

func (s *BaiQrcodeComparisonReqData) SetQueryImageLocation(v *BaiResourceLocation) *BaiQrcodeComparisonReqData {
	s.QueryImageLocation = v
	return s
}

func (s *BaiQrcodeComparisonReqData) SetGalleryImageLocation(v *BaiResourceLocation) *BaiQrcodeComparisonReqData {
	s.GalleryImageLocation = v
	return s
}

func (s *BaiQrcodeComparisonReqData) SetDowngrade(v bool) *BaiQrcodeComparisonReqData {
	s.Downgrade = &v
	return s
}

// 仓库实体身份附加参数请求结构体，应用在注册/更新API的ThingExtraParams
type WarehouseReqModel struct {
	// 详细地址
	// example:
	//
	// 北京海淀区
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// 面积 平方米单位*1e4
	// example:
	//
	// 1000000
	Area *int64 `json:"area,omitempty" xml:"area,omitempty"`
	// 海拔 米单位*1e2
	// example:
	//
	// 0
	Elevation *int64 `json:"elevation,omitempty" xml:"elevation,omitempty"`
	// 仓库高度 米单位*1e2
	// example:
	//
	// 1000
	Height *int64 `json:"height,omitempty" xml:"height,omitempty"`
	// 纬度 度数单位*1e9
	// example:
	//
	// 0
	Latitude *int64 `json:"latitude,omitempty" xml:"latitude,omitempty"`
	// 经度 度数单位*1e9
	// example:
	//
	// 35000000000
	Longitude *int64 `json:"longitude,omitempty" xml:"longitude,omitempty"`
	// 所在国家，中国
	// example:
	//
	// 中国
	Nation *string `json:"nation,omitempty" xml:"nation,omitempty"`
	// 其他信息
	// example:
	//
	// "自定义"
	OtherInfo *string `json:"other_info,omitempty" xml:"other_info,omitempty"`
	// 仓库状态, AVAILABLE, IN_USE, DELETED, 自定义
	// example:
	//
	// "AVAILABLE"
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 仓库类型
	// example:
	//
	// "自定义"
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s WarehouseReqModel) String() string {
	return tea.Prettify(s)
}

func (s WarehouseReqModel) GoString() string {
	return s.String()
}

func (s *WarehouseReqModel) SetAddress(v string) *WarehouseReqModel {
	s.Address = &v
	return s
}

func (s *WarehouseReqModel) SetArea(v int64) *WarehouseReqModel {
	s.Area = &v
	return s
}

func (s *WarehouseReqModel) SetElevation(v int64) *WarehouseReqModel {
	s.Elevation = &v
	return s
}

func (s *WarehouseReqModel) SetHeight(v int64) *WarehouseReqModel {
	s.Height = &v
	return s
}

func (s *WarehouseReqModel) SetLatitude(v int64) *WarehouseReqModel {
	s.Latitude = &v
	return s
}

func (s *WarehouseReqModel) SetLongitude(v int64) *WarehouseReqModel {
	s.Longitude = &v
	return s
}

func (s *WarehouseReqModel) SetNation(v string) *WarehouseReqModel {
	s.Nation = &v
	return s
}

func (s *WarehouseReqModel) SetOtherInfo(v string) *WarehouseReqModel {
	s.OtherInfo = &v
	return s
}

func (s *WarehouseReqModel) SetStatus(v string) *WarehouseReqModel {
	s.Status = &v
	return s
}

func (s *WarehouseReqModel) SetType(v string) *WarehouseReqModel {
	s.Type = &v
	return s
}

// 统一物联设备响应体
type IotxDeviceResponse struct {
	// 主键id
	// example:
	//
	// 656431049086242816
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 创建时间
	// example:
	//
	// 2026-07-14 15:54:45
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 2026-07-14 15:54:45
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 租户id
	// example:
	//
	// XQBKTRQV
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 使用租户id
	// example:
	//
	// XQBKTRQV
	UsageTenantId *string `json:"usage_tenant_id,omitempty" xml:"usage_tenant_id,omitempty"`
	// 设备名称
	// example:
	//
	// FF9999995FF1020260409B6305762869
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// 产品key
	// example:
	//
	// iiH0DAhcM46xR1Bm
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// 设备昵称
	// example:
	//
	// 604C6472CDA911149D5F88D869452848
	NickName *string `json:"nick_name,omitempty" xml:"nick_name,omitempty"`
	// 设备秘钥
	// example:
	//
	// 7f0f205e13d2a3fbe6e2117dc0771745
	DeviceSecret *string `json:"device_secret,omitempty" xml:"device_secret,omitempty"`
	// 设备状态
	// example:
	//
	// ONLINE
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty"`
	// 禁用状态：0-未禁用；1-已禁用
	// example:
	//
	// 0
	DisableStatus *string `json:"disable_status,omitempty" xml:"disable_status,omitempty"`
	// ekyt设备唯一标识
	// example:
	//
	// FF9999995FF1020260409A0C53CC331F
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty"`
	// 可信产品唯一标识
	// example:
	//
	// rSJhq6L0DcALjUlEW0
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 可信物联唯一设备标识
	// example:
	//
	// device_7447891005096624128
	TrustDeviceId *string `json:"trust_device_id,omitempty" xml:"trust_device_id,omitempty"`
	// ota固件版本号
	// example:
	//
	// {"CAT1_OTA":"1.0.4","BLE":"1.0.2"}
	OtaVersion *string `json:"ota_version,omitempty" xml:"ota_version,omitempty"`
	// 设备注册时间
	// example:
	//
	// 2026-04-09 14:21:14
	RegistTime *string `json:"regist_time,omitempty" xml:"regist_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 设备激活时间
	// example:
	//
	// 2026-04-14 12:40:24
	ActiveTime *string `json:"active_time,omitempty" xml:"active_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 最近在线时间
	// example:
	//
	// 2026-04-15 09:51:48
	LastOnlineTime *string `json:"last_online_time,omitempty" xml:"last_online_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 最近离线时间
	// example:
	//
	// 2026-04-15 09:51:49
	LastOfflineTime *string `json:"last_offline_time,omitempty" xml:"last_offline_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 最近通讯时间
	// example:
	//
	// 2026-04-15 09:51:47
	LastCommunicationTime *string `json:"last_communication_time,omitempty" xml:"last_communication_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s IotxDeviceResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxDeviceResponse) GoString() string {
	return s.String()
}

func (s *IotxDeviceResponse) SetId(v string) *IotxDeviceResponse {
	s.Id = &v
	return s
}

func (s *IotxDeviceResponse) SetGmtCreate(v string) *IotxDeviceResponse {
	s.GmtCreate = &v
	return s
}

func (s *IotxDeviceResponse) SetGmtModified(v string) *IotxDeviceResponse {
	s.GmtModified = &v
	return s
}

func (s *IotxDeviceResponse) SetTenantId(v string) *IotxDeviceResponse {
	s.TenantId = &v
	return s
}

func (s *IotxDeviceResponse) SetUsageTenantId(v string) *IotxDeviceResponse {
	s.UsageTenantId = &v
	return s
}

func (s *IotxDeviceResponse) SetDeviceName(v string) *IotxDeviceResponse {
	s.DeviceName = &v
	return s
}

func (s *IotxDeviceResponse) SetProductKey(v string) *IotxDeviceResponse {
	s.ProductKey = &v
	return s
}

func (s *IotxDeviceResponse) SetProductName(v string) *IotxDeviceResponse {
	s.ProductName = &v
	return s
}

func (s *IotxDeviceResponse) SetNickName(v string) *IotxDeviceResponse {
	s.NickName = &v
	return s
}

func (s *IotxDeviceResponse) SetDeviceSecret(v string) *IotxDeviceResponse {
	s.DeviceSecret = &v
	return s
}

func (s *IotxDeviceResponse) SetDeviceStatus(v string) *IotxDeviceResponse {
	s.DeviceStatus = &v
	return s
}

func (s *IotxDeviceResponse) SetDisableStatus(v string) *IotxDeviceResponse {
	s.DisableStatus = &v
	return s
}

func (s *IotxDeviceResponse) SetTuid(v string) *IotxDeviceResponse {
	s.Tuid = &v
	return s
}

func (s *IotxDeviceResponse) SetTrustProductKey(v string) *IotxDeviceResponse {
	s.TrustProductKey = &v
	return s
}

func (s *IotxDeviceResponse) SetTrustDeviceId(v string) *IotxDeviceResponse {
	s.TrustDeviceId = &v
	return s
}

func (s *IotxDeviceResponse) SetOtaVersion(v string) *IotxDeviceResponse {
	s.OtaVersion = &v
	return s
}

func (s *IotxDeviceResponse) SetRegistTime(v string) *IotxDeviceResponse {
	s.RegistTime = &v
	return s
}

func (s *IotxDeviceResponse) SetActiveTime(v string) *IotxDeviceResponse {
	s.ActiveTime = &v
	return s
}

func (s *IotxDeviceResponse) SetLastOnlineTime(v string) *IotxDeviceResponse {
	s.LastOnlineTime = &v
	return s
}

func (s *IotxDeviceResponse) SetLastOfflineTime(v string) *IotxDeviceResponse {
	s.LastOfflineTime = &v
	return s
}

func (s *IotxDeviceResponse) SetLastCommunicationTime(v string) *IotxDeviceResponse {
	s.LastCommunicationTime = &v
	return s
}

// 实例信息列表
type InstanceInfo struct {
	// 实例id
	// example:
	//
	// 设备001
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 实例名称
	// example:
	//
	// 12313
	InstanceName *string `json:"instance_name,omitempty" xml:"instance_name,omitempty" require:"true"`
}

func (s InstanceInfo) String() string {
	return tea.Prettify(s)
}

func (s InstanceInfo) GoString() string {
	return s.String()
}

func (s *InstanceInfo) SetInstanceId(v string) *InstanceInfo {
	s.InstanceId = &v
	return s
}

func (s *InstanceInfo) SetInstanceName(v string) *InstanceInfo {
	s.InstanceName = &v
	return s
}

// 设备不可操作标识类
type DeviceDisableData struct {
	// 设备sn号
	// example:
	//
	// sn123
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 厂商
	// example:
	//
	// telpo
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty" require:"true"`
}

func (s DeviceDisableData) String() string {
	return tea.Prettify(s)
}

func (s DeviceDisableData) GoString() string {
	return s.String()
}

func (s *DeviceDisableData) SetDeviceSn(v string) *DeviceDisableData {
	s.DeviceSn = &v
	return s
}

func (s *DeviceDisableData) SetCorpName(v string) *DeviceDisableData {
	s.CorpName = &v
	return s
}

// 设备属性关系对象
type IotDeviceAttributeRelationshipData struct {
	// id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty"`
	// 设备品类名称
	// example:
	//
	// 智能防疫机一体机
	DeviceCategory *string `json:"device_category,omitempty" xml:"device_category,omitempty" require:"true"`
	// 关系类型
	// example:
	//
	// CORP
	RelationType *string `json:"relation_type,omitempty" xml:"relation_type,omitempty" require:"true"`
	// 厂商名称
	// example:
	//
	// 天波
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty"`
	// 设备型号
	// example:
	//
	// TPS980
	DeviceModel *string `json:"device_model,omitempty" xml:"device_model,omitempty"`
	// 设备规格
	// example:
	//
	// 安卓标准版
	DeviceSpecs *string `json:"device_specs,omitempty" xml:"device_specs,omitempty"`
	// 硬件模块
	// example:
	//
	// 测温头
	HardwareModule *string `json:"hardware_module,omitempty" xml:"hardware_module,omitempty"`
}

func (s IotDeviceAttributeRelationshipData) String() string {
	return tea.Prettify(s)
}

func (s IotDeviceAttributeRelationshipData) GoString() string {
	return s.String()
}

func (s *IotDeviceAttributeRelationshipData) SetId(v int64) *IotDeviceAttributeRelationshipData {
	s.Id = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetDeviceCategory(v string) *IotDeviceAttributeRelationshipData {
	s.DeviceCategory = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetRelationType(v string) *IotDeviceAttributeRelationshipData {
	s.RelationType = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetCorpName(v string) *IotDeviceAttributeRelationshipData {
	s.CorpName = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetDeviceModel(v string) *IotDeviceAttributeRelationshipData {
	s.DeviceModel = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetDeviceSpecs(v string) *IotDeviceAttributeRelationshipData {
	s.DeviceSpecs = &v
	return s
}

func (s *IotDeviceAttributeRelationshipData) SetHardwareModule(v string) *IotDeviceAttributeRelationshipData {
	s.HardwareModule = &v
	return s
}

// 创建订单失败的返回结构体
type InsertPurchaseOrderFailInfo struct {
	// 订单ID
	// example:
	//
	// safsafafafa
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 订单保存失败的原因
	// example:
	//
	// fasfasfasfa
	FailReason *string `json:"fail_reason,omitempty" xml:"fail_reason,omitempty" require:"true"`
}

func (s InsertPurchaseOrderFailInfo) String() string {
	return tea.Prettify(s)
}

func (s InsertPurchaseOrderFailInfo) GoString() string {
	return s.String()
}

func (s *InsertPurchaseOrderFailInfo) SetOrderId(v string) *InsertPurchaseOrderFailInfo {
	s.OrderId = &v
	return s
}

func (s *InsertPurchaseOrderFailInfo) SetFailReason(v string) *InsertPurchaseOrderFailInfo {
	s.FailReason = &v
	return s
}

// 菜鸟分拣机设备监控信息
type ScfLeaseEqpInfo struct {
	// 设备类型
	// example:
	//
	// 分拣机
	DeviceType *string `json:"device_type,omitempty" xml:"device_type,omitempty"`
	// 运营日期
	// example:
	//
	// 20210720
	OperationDate *string `json:"operation_date,omitempty" xml:"operation_date,omitempty"`
	// 修改时间
	// example:
	//
	// 2021-07-20 14:08:17
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty"`
	// 维修金比例
	// example:
	//
	// 50
	MaintenanceMoney *string `json:"maintenance_money,omitempty" xml:"maintenance_money,omitempty"`
	// 当日设备维修记录
	// example:
	//
	// error
	MaintainRecord *string `json:"maintain_record,omitempty" xml:"maintain_record,omitempty"`
	// 设备识别号
	// example:
	//
	// 10010100101
	DeviceNo *string `json:"device_no,omitempty" xml:"device_no,omitempty"`
	// 创建时间
	// example:
	//
	// 2021-07-20 14:08:17
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty"`
	// 当日分拣单数
	// example:
	//
	// 131222
	SortingNum *string `json:"sorting_num,omitempty" xml:"sorting_num,omitempty"`
	// 当日运营时长,单位分钟
	// example:
	//
	// 1231321
	OperationMinute *string `json:"operation_minute,omitempty" xml:"operation_minute,omitempty"`
	// 04:00-16:00分拣单数/（派件分拣单数）
	// example:
	//
	// 130012
	AmNum *string `json:"am_num,omitempty" xml:"am_num,omitempty"`
	// 16:00-04:00分拣单数/ （揽件分拣单数)
	// example:
	//
	// 1210
	PmNum *string `json:"pm_num,omitempty" xml:"pm_num,omitempty"`
	// id
	// example:
	//
	// 3
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 设备验收日期
	// example:
	//
	// 2021-07-20 11:33:59
	DeviceAcceptanceDate *string `json:"device_acceptance_date,omitempty" xml:"device_acceptance_date,omitempty"`
	// 数据更新时间
	// example:
	//
	// 2021-07-20 11:32:35
	DataUpdateTime *string `json:"data_update_time,omitempty" xml:"data_update_time,omitempty"`
}

func (s ScfLeaseEqpInfo) String() string {
	return tea.Prettify(s)
}

func (s ScfLeaseEqpInfo) GoString() string {
	return s.String()
}

func (s *ScfLeaseEqpInfo) SetDeviceType(v string) *ScfLeaseEqpInfo {
	s.DeviceType = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetOperationDate(v string) *ScfLeaseEqpInfo {
	s.OperationDate = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetGmtModified(v string) *ScfLeaseEqpInfo {
	s.GmtModified = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetMaintenanceMoney(v string) *ScfLeaseEqpInfo {
	s.MaintenanceMoney = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetMaintainRecord(v string) *ScfLeaseEqpInfo {
	s.MaintainRecord = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetDeviceNo(v string) *ScfLeaseEqpInfo {
	s.DeviceNo = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetGmtCreate(v string) *ScfLeaseEqpInfo {
	s.GmtCreate = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetSortingNum(v string) *ScfLeaseEqpInfo {
	s.SortingNum = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetOperationMinute(v string) *ScfLeaseEqpInfo {
	s.OperationMinute = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetAmNum(v string) *ScfLeaseEqpInfo {
	s.AmNum = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetPmNum(v string) *ScfLeaseEqpInfo {
	s.PmNum = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetId(v string) *ScfLeaseEqpInfo {
	s.Id = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetDeviceAcceptanceDate(v string) *ScfLeaseEqpInfo {
	s.DeviceAcceptanceDate = &v
	return s
}

func (s *ScfLeaseEqpInfo) SetDataUpdateTime(v string) *ScfLeaseEqpInfo {
	s.DataUpdateTime = &v
	return s
}

// 定时任务项（IoTAgent task.list 响应 items 元素）
type OpenApiTaskItem struct {
	// 任务 ID
	// example:
	//
	// task-8f3a2c
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 业务幂等键；同一指令重复发起不重复注册
	// example:
	//
	// remind-medicine-0800
	BusinessKey *string `json:"business_key,omitempty" xml:"business_key,omitempty"`
	// 任务标题
	// example:
	//
	// 吃药提醒
	Title *string `json:"title,omitempty" xml:"title,omitempty" require:"true"`
	// 任务类型（对话内注册的提醒类为 SCHEDULE_REMINDER）
	// example:
	//
	// SCHEDULE_REMINDER
	TaskType *string `json:"task_type,omitempty" xml:"task_type,omitempty" require:"true"`
	// 任务状态：ACTIVE/PAUSED/CANCELLED
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 触发类型：CRON 周期 / AT 一次性
	// example:
	//
	// CRON
	TriggerType *string `json:"trigger_type,omitempty" xml:"trigger_type,omitempty" require:"true"`
	// cron 表达式（CRON 任务，6 位 quartz 格式；AT 任务为空）
	// example:
	//
	// 0 0 20 	- 	- ?
	CronExpr *string `json:"cron_expr,omitempty" xml:"cron_expr,omitempty"`
	// 一次性触发时间（AT 任务，ISO-8601；CRON 任务为空）
	// example:
	//
	// 2026-11-28T08:00:00+08:00
	FireAt *string `json:"fire_at,omitempty" xml:"fire_at,omitempty"`
	// 下次触发时间（ISO-8601；已暂停/取消为空）
	// example:
	//
	// 2026-11-27T20:00:00+08:00
	NextFireAt *string `json:"next_fire_at,omitempty" xml:"next_fire_at,omitempty"`
	// 任务过期时间（ISO-8601，可空）
	// example:
	//
	// 2026-12-31T23:59:59+08:00
	ExpireAt *string `json:"expire_at,omitempty" xml:"expire_at,omitempty"`
}

func (s OpenApiTaskItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiTaskItem) GoString() string {
	return s.String()
}

func (s *OpenApiTaskItem) SetTaskId(v string) *OpenApiTaskItem {
	s.TaskId = &v
	return s
}

func (s *OpenApiTaskItem) SetBusinessKey(v string) *OpenApiTaskItem {
	s.BusinessKey = &v
	return s
}

func (s *OpenApiTaskItem) SetTitle(v string) *OpenApiTaskItem {
	s.Title = &v
	return s
}

func (s *OpenApiTaskItem) SetTaskType(v string) *OpenApiTaskItem {
	s.TaskType = &v
	return s
}

func (s *OpenApiTaskItem) SetStatus(v string) *OpenApiTaskItem {
	s.Status = &v
	return s
}

func (s *OpenApiTaskItem) SetTriggerType(v string) *OpenApiTaskItem {
	s.TriggerType = &v
	return s
}

func (s *OpenApiTaskItem) SetCronExpr(v string) *OpenApiTaskItem {
	s.CronExpr = &v
	return s
}

func (s *OpenApiTaskItem) SetFireAt(v string) *OpenApiTaskItem {
	s.FireAt = &v
	return s
}

func (s *OpenApiTaskItem) SetNextFireAt(v string) *OpenApiTaskItem {
	s.NextFireAt = &v
	return s
}

func (s *OpenApiTaskItem) SetExpireAt(v string) *OpenApiTaskItem {
	s.ExpireAt = &v
	return s
}

// 房源信息同步实体类
type HouseInfo struct {
	// 房源唯一ID
	// example:
	//
	// a87
	HouseId *string `json:"house_id,omitempty" xml:"house_id,omitempty" require:"true"`
	// 租赁模式
	// example:
	//
	// 合租
	LeaseMode *string `json:"lease_mode,omitempty" xml:"lease_mode,omitempty"`
	// 面积平方
	// example:
	//
	// 120㎡
	Acreage *string `json:"acreage,omitempty" xml:"acreage,omitempty"`
	// 房源类型：0住宅、1别墅、
	// 2商铺、3写字楼
	// example:
	//
	// 0
	Structure *int64 `json:"structure,omitempty" xml:"structure,omitempty" require:"true"`
	// 房屋地址
	// example:
	//
	// hz
	Addr *string `json:"addr,omitempty" xml:"addr,omitempty"`
	// 门锁设备DID
	// example:
	//
	// L91923
	LockId *string `json:"lock_id,omitempty" xml:"lock_id,omitempty"`
	// 电表设备DID
	// example:
	//
	// A87345
	AmmeterId *string `json:"ammeter_id,omitempty" xml:"ammeter_id,omitempty"`
}

func (s HouseInfo) String() string {
	return tea.Prettify(s)
}

func (s HouseInfo) GoString() string {
	return s.String()
}

func (s *HouseInfo) SetHouseId(v string) *HouseInfo {
	s.HouseId = &v
	return s
}

func (s *HouseInfo) SetLeaseMode(v string) *HouseInfo {
	s.LeaseMode = &v
	return s
}

func (s *HouseInfo) SetAcreage(v string) *HouseInfo {
	s.Acreage = &v
	return s
}

func (s *HouseInfo) SetStructure(v int64) *HouseInfo {
	s.Structure = &v
	return s
}

func (s *HouseInfo) SetAddr(v string) *HouseInfo {
	s.Addr = &v
	return s
}

func (s *HouseInfo) SetLockId(v string) *HouseInfo {
	s.LockId = &v
	return s
}

func (s *HouseInfo) SetAmmeterId(v string) *HouseInfo {
	s.AmmeterId = &v
	return s
}

// 全局模型目录条目（IoTAgent model.list 响应 items 元素）；思考等级为受控选项，未声明思考策略的模型不输出 thinking_policy/supported_efforts/default_effort
type OpenApiModelItem struct {
	// 模型目录稳定键（chat model_key 提交该值）
	// example:
	//
	// dtmaas/deepseek-v4.1-flash
	ModelKey *string `json:"model_key,omitempty" xml:"model_key,omitempty" require:"true"`
	// 模型供应商
	// example:
	//
	// dtmaas-default
	SupplierId *string `json:"supplier_id,omitempty" xml:"supplier_id,omitempty" require:"true"`
	// 上游模型标识
	// example:
	//
	// deepseek-v4.1-flash-1017
	UpstreamModelId *string `json:"upstream_model_id,omitempty" xml:"upstream_model_id,omitempty" require:"true"`
	// 展示显示名
	// example:
	//
	// DeepSeek V4.1 Flash (DTMaaS)
	DisplayName *string `json:"display_name,omitempty" xml:"display_name,omitempty" require:"true"`
	// 能力位列表（TEXT/VISION/OMNI/ASR/TTS/EMBEDDING/IMAGE_GEN/VOICE_CLONE）
	// example:
	//
	// undefined
	Capabilities []*string `json:"capabilities,omitempty" xml:"capabilities,omitempty" require:"true" type:"Repeated"`
	// 是否该能力位的平台默认模型
	// example:
	//
	// false
	IsDefault *bool `json:"is_default,omitempty" xml:"is_default,omitempty" require:"true"`
	// 启用状态（ACTIVE）
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 思考策略（受控选项，未声明不输出）
	// example:
	//
	// OPENAI_REASONING_EFFORT
	ThinkingPolicy *string `json:"thinking_policy,omitempty" xml:"thinking_policy,omitempty"`
	// 支持的思考等级（受控选项，未声明不输出）
	// example:
	//
	// undefined
	SupportedEfforts []*string `json:"supported_efforts,omitempty" xml:"supported_efforts,omitempty" type:"Repeated"`
	// 默认思考等级（受控选项，未声明不输出）
	// example:
	//
	// low
	DefaultEffort *string `json:"default_effort,omitempty" xml:"default_effort,omitempty"`
	// 上下文窗口 token 数
	// example:
	//
	// 1000000
	ContextWindow *int64 `json:"context_window,omitempty" xml:"context_window,omitempty" require:"true"`
	// 最大输出 token 数
	// example:
	//
	// 16384
	MaxOutputTokens *int64 `json:"max_output_tokens,omitempty" xml:"max_output_tokens,omitempty" require:"true"`
}

func (s OpenApiModelItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiModelItem) GoString() string {
	return s.String()
}

func (s *OpenApiModelItem) SetModelKey(v string) *OpenApiModelItem {
	s.ModelKey = &v
	return s
}

func (s *OpenApiModelItem) SetSupplierId(v string) *OpenApiModelItem {
	s.SupplierId = &v
	return s
}

func (s *OpenApiModelItem) SetUpstreamModelId(v string) *OpenApiModelItem {
	s.UpstreamModelId = &v
	return s
}

func (s *OpenApiModelItem) SetDisplayName(v string) *OpenApiModelItem {
	s.DisplayName = &v
	return s
}

func (s *OpenApiModelItem) SetCapabilities(v []*string) *OpenApiModelItem {
	s.Capabilities = v
	return s
}

func (s *OpenApiModelItem) SetIsDefault(v bool) *OpenApiModelItem {
	s.IsDefault = &v
	return s
}

func (s *OpenApiModelItem) SetStatus(v string) *OpenApiModelItem {
	s.Status = &v
	return s
}

func (s *OpenApiModelItem) SetThinkingPolicy(v string) *OpenApiModelItem {
	s.ThinkingPolicy = &v
	return s
}

func (s *OpenApiModelItem) SetSupportedEfforts(v []*string) *OpenApiModelItem {
	s.SupportedEfforts = v
	return s
}

func (s *OpenApiModelItem) SetDefaultEffort(v string) *OpenApiModelItem {
	s.DefaultEffort = &v
	return s
}

func (s *OpenApiModelItem) SetContextWindow(v int64) *OpenApiModelItem {
	s.ContextWindow = &v
	return s
}

func (s *OpenApiModelItem) SetMaxOutputTokens(v int64) *OpenApiModelItem {
	s.MaxOutputTokens = &v
	return s
}

// 收集信息
type CollectContent struct {
	// 链上设备ID（与可信设备ID至少填一项）
	// example:
	//
	// 1122
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty"`
	// 可信设备ID（与链上设备ID至少填一项）
	// example:
	//
	// 7006071575519457281
	TrustiotDeviceId *int64 `json:"trustiot_device_id,omitempty" xml:"trustiot_device_id,omitempty"`
	// 收集的内容
	// example:
	//
	// {"name","1"}
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// 对内容的签名
	// example:
	//
	// wwexe02j
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty" require:"true"`
	// 服务端发送的扩展数据（非可信设备直接产生的数据）
	// example:
	//
	// {"extraKey":"extraValue"}
	ExtraData *string `json:"extra_data,omitempty" xml:"extra_data,omitempty"`
	// 数据模型Id
	// example:
	//
	// 00000001
	DataModelId *string `json:"data_model_id,omitempty" xml:"data_model_id,omitempty"`
}

func (s CollectContent) String() string {
	return tea.Prettify(s)
}

func (s CollectContent) GoString() string {
	return s.String()
}

func (s *CollectContent) SetChainDeviceId(v string) *CollectContent {
	s.ChainDeviceId = &v
	return s
}

func (s *CollectContent) SetTrustiotDeviceId(v int64) *CollectContent {
	s.TrustiotDeviceId = &v
	return s
}

func (s *CollectContent) SetContent(v string) *CollectContent {
	s.Content = &v
	return s
}

func (s *CollectContent) SetSignature(v string) *CollectContent {
	s.Signature = &v
	return s
}

func (s *CollectContent) SetExtraData(v string) *CollectContent {
	s.ExtraData = &v
	return s
}

func (s *CollectContent) SetDataModelId(v string) *CollectContent {
	s.DataModelId = &v
	return s
}

// 租期信息
type RentBillItem struct {
	// 租约分期ID
	// example:
	//
	// 12321321
	BillItemId *string `json:"bill_item_id,omitempty" xml:"bill_item_id,omitempty" require:"true"`
	// 租约分期名称
	// example:
	//
	// 第几期
	BillItemName *string `json:"bill_item_name,omitempty" xml:"bill_item_name,omitempty"`
	// 租期开始日期
	// example:
	//
	// 2006-01-02 15:04:05
	BillItemBegin *string `json:"bill_item_begin,omitempty" xml:"bill_item_begin,omitempty" require:"true"`
	// 租期结束日期
	// example:
	//
	// 2006-02-02 15:04:05
	BillItemEnd *string `json:"bill_item_end,omitempty" xml:"bill_item_end,omitempty" require:"true"`
	// 租约金额
	// example:
	//
	// 5000
	BillItemMoney *string `json:"bill_item_money,omitempty" xml:"bill_item_money,omitempty" require:"true"`
	// 租约支付状态
	// example:
	//
	// 待支付，已支付，支付失败
	PaymentState *string `json:"payment_state,omitempty" xml:"payment_state,omitempty"`
}

func (s RentBillItem) String() string {
	return tea.Prettify(s)
}

func (s RentBillItem) GoString() string {
	return s.String()
}

func (s *RentBillItem) SetBillItemId(v string) *RentBillItem {
	s.BillItemId = &v
	return s
}

func (s *RentBillItem) SetBillItemName(v string) *RentBillItem {
	s.BillItemName = &v
	return s
}

func (s *RentBillItem) SetBillItemBegin(v string) *RentBillItem {
	s.BillItemBegin = &v
	return s
}

func (s *RentBillItem) SetBillItemEnd(v string) *RentBillItem {
	s.BillItemEnd = &v
	return s
}

func (s *RentBillItem) SetBillItemMoney(v string) *RentBillItem {
	s.BillItemMoney = &v
	return s
}

func (s *RentBillItem) SetPaymentState(v string) *RentBillItem {
	s.PaymentState = &v
	return s
}

// 上下文占用分析
type ContextOccupancy struct {
	// 最后一次模型调用的模型名
	// example:
	//
	// deepseek-flash
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// 当前上下文占用token数
	// example:
	//
	// 5000
	EstimatedInputTokens *int64 `json:"estimated_input_tokens,omitempty" xml:"estimated_input_tokens,omitempty"`
	// 模型上下文窗口上限
	// example:
	//
	// 128000
	ContextWindowTokens *int64 `json:"context_window_tokens,omitempty" xml:"context_window_tokens,omitempty"`
	// 上下文占用比率
	// example:
	//
	// 0.039
	InputWindowRatio *int64 `json:"input_window_ratio,omitempty" xml:"input_window_ratio,omitempty"`
	// 剩余上下文预算token数
	// example:
	//
	// 123000
	RemainingInputBudgetTokens *int64 `json:"remaining_input_budget_tokens,omitempty" xml:"remaining_input_budget_tokens,omitempty"`
	// 告警级别
	// example:
	//
	// NORMAL
	Warning *string `json:"warning,omitempty" xml:"warning,omitempty"`
	// 上下文占用分项明细（估算值）：system_prompt=系统提示词, skills=Skill/插件提示词, tool_definitions=工具定义, conversation=对话历史
	// example:
	//
	// undefined
	ContextBreakdown *ContextBreakdown `json:"context_breakdown,omitempty" xml:"context_breakdown,omitempty"`
}

func (s ContextOccupancy) String() string {
	return tea.Prettify(s)
}

func (s ContextOccupancy) GoString() string {
	return s.String()
}

func (s *ContextOccupancy) SetModel(v string) *ContextOccupancy {
	s.Model = &v
	return s
}

func (s *ContextOccupancy) SetEstimatedInputTokens(v int64) *ContextOccupancy {
	s.EstimatedInputTokens = &v
	return s
}

func (s *ContextOccupancy) SetContextWindowTokens(v int64) *ContextOccupancy {
	s.ContextWindowTokens = &v
	return s
}

func (s *ContextOccupancy) SetInputWindowRatio(v int64) *ContextOccupancy {
	s.InputWindowRatio = &v
	return s
}

func (s *ContextOccupancy) SetRemainingInputBudgetTokens(v int64) *ContextOccupancy {
	s.RemainingInputBudgetTokens = &v
	return s
}

func (s *ContextOccupancy) SetWarning(v string) *ContextOccupancy {
	s.Warning = &v
	return s
}

func (s *ContextOccupancy) SetContextBreakdown(v *ContextBreakdown) *ContextOccupancy {
	s.ContextBreakdown = v
	return s
}

// 溯源二维码生成请求的请求数据
type BaiQrcodeGenerateReqData struct {
	// 二维码的码值
	// example:
	//
	// TEST1234567890
	QrcodeContent *string `json:"qrcode_content,omitempty" xml:"qrcode_content,omitempty" require:"true"`
}

func (s BaiQrcodeGenerateReqData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeGenerateReqData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeGenerateReqData) SetQrcodeContent(v string) *BaiQrcodeGenerateReqData {
	s.QrcodeContent = &v
	return s
}

// 充电明细信息
type ChargeDetail struct {
	// 开始时间
	// example:
	//
	// 2018-10-10 10:10:00
	DetailStartTime *string `json:"detail_start_time,omitempty" xml:"detail_start_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 结束时间
	// example:
	//
	// 2018-10-10 10:10:00
	DetailEndTime *string `json:"detail_end_time,omitempty" xml:"detail_end_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 时段电价，小数点后4位
	// example:
	//
	// 10.1010
	ElecPrice *string `json:"elec_price,omitempty" xml:"elec_price,omitempty"`
	// 时段服务费价格，小数点后4位
	// example:
	//
	// 12.6222
	ServicePrice *string `json:"service_price,omitempty" xml:"service_price,omitempty"`
	// 时段充电量，单位：度，小数点后2位
	// example:
	//
	// 12.12
	DetailPower *string `json:"detail_power,omitempty" xml:"detail_power,omitempty" require:"true"`
	// 时段电费，小数点后2位
	// example:
	//
	// 10.10
	DetailElecMoney *string `json:"detail_elec_money,omitempty" xml:"detail_elec_money,omitempty"`
	// 时段服务费，小数点后2位
	// example:
	//
	// 10.10
	DetailServiceMoney *string `json:"detail_service_money,omitempty" xml:"detail_service_money,omitempty"`
}

func (s ChargeDetail) String() string {
	return tea.Prettify(s)
}

func (s ChargeDetail) GoString() string {
	return s.String()
}

func (s *ChargeDetail) SetDetailStartTime(v string) *ChargeDetail {
	s.DetailStartTime = &v
	return s
}

func (s *ChargeDetail) SetDetailEndTime(v string) *ChargeDetail {
	s.DetailEndTime = &v
	return s
}

func (s *ChargeDetail) SetElecPrice(v string) *ChargeDetail {
	s.ElecPrice = &v
	return s
}

func (s *ChargeDetail) SetServicePrice(v string) *ChargeDetail {
	s.ServicePrice = &v
	return s
}

func (s *ChargeDetail) SetDetailPower(v string) *ChargeDetail {
	s.DetailPower = &v
	return s
}

func (s *ChargeDetail) SetDetailElecMoney(v string) *ChargeDetail {
	s.DetailElecMoney = &v
	return s
}

func (s *ChargeDetail) SetDetailServiceMoney(v string) *ChargeDetail {
	s.DetailServiceMoney = &v
	return s
}

// 可选模型项（I-0133）
type OpenApiModelInfo struct {
	// example:
	//
	// undefined
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// example:
	//
	// undefined
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// undefined
	Region *string `json:"region,omitempty" xml:"region,omitempty" require:"true"`
}

func (s OpenApiModelInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiModelInfo) GoString() string {
	return s.String()
}

func (s *OpenApiModelInfo) SetModelId(v string) *OpenApiModelInfo {
	s.ModelId = &v
	return s
}

func (s *OpenApiModelInfo) SetName(v string) *OpenApiModelInfo {
	s.Name = &v
	return s
}

func (s *OpenApiModelInfo) SetRegion(v string) *OpenApiModelInfo {
	s.Region = &v
	return s
}

// 更新设备和空间关联请求结构体
type UpdateDeviceSpaceReq struct {
	// API要更新的设备DID
	// example:
	//
	// "did:iot:xxxxx"
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 0-全部更新 (暂不支持)
	// 1-添加
	// 2-删除
	//
	// example:
	//
	// 1
	UpdateMode *int64 `json:"update_mode,omitempty" xml:"update_mode,omitempty" require:"true"`
	// API要更新的设备部署库位
	// example:
	//
	// ["did:iot:xxxx","did:iot:xxxxx"]
	DeviceSpace []*string `json:"device_space,omitempty" xml:"device_space,omitempty" require:"true" type:"Repeated"`
}

func (s UpdateDeviceSpaceReq) String() string {
	return tea.Prettify(s)
}

func (s UpdateDeviceSpaceReq) GoString() string {
	return s.String()
}

func (s *UpdateDeviceSpaceReq) SetDeviceDid(v string) *UpdateDeviceSpaceReq {
	s.DeviceDid = &v
	return s
}

func (s *UpdateDeviceSpaceReq) SetUpdateMode(v int64) *UpdateDeviceSpaceReq {
	s.UpdateMode = &v
	return s
}

func (s *UpdateDeviceSpaceReq) SetDeviceSpace(v []*string) *UpdateDeviceSpaceReq {
	s.DeviceSpace = v
	return s
}

// 新增厂商字典时需要传的产品信息
type AddProductInfo struct {
	// 产品名称
	// example:
	//
	// 防疫一体机
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty" require:"true"`
	// 产品code
	// example:
	//
	// face_smart
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty" require:"true"`
	// 产品描述
	// example:
	//
	// 智能防疫机
	Remark *string `json:"remark,omitempty" xml:"remark,omitempty"`
}

func (s AddProductInfo) String() string {
	return tea.Prettify(s)
}

func (s AddProductInfo) GoString() string {
	return s.String()
}

func (s *AddProductInfo) SetProductName(v string) *AddProductInfo {
	s.ProductName = &v
	return s
}

func (s *AddProductInfo) SetProductCode(v string) *AddProductInfo {
	s.ProductCode = &v
	return s
}

func (s *AddProductInfo) SetRemark(v string) *AddProductInfo {
	s.Remark = &v
	return s
}

// 设备实体请求结构体，应用在注册/更新API的ThingsExtraParams
type DeviceRegisterReqModel struct {
	// 保留
	// example:
	//
	// 0
	AuthLevel *int64 `json:"auth_level,omitempty" xml:"auth_level,omitempty"`
	// 设备属性字符串，
	// 阿里云设备类型，填入三元组
	// example:
	//
	// "设备属性"
	DeviceAttribute *string `json:"device_attribute,omitempty" xml:"device_attribute,omitempty"`
	// 物模型ID，参考其他文档
	// example:
	//
	// "模型ID"
	DeviceModelId *string `json:"device_model_id,omitempty" xml:"device_model_id,omitempty"`
	// 可传入自定义信息
	// example:
	//
	// "自定义字段"
	OtherInfo *string `json:"other_info,omitempty" xml:"other_info,omitempty"`
	// 业务自定义，可以传入该实体的w3c服务节点
	// example:
	//
	// "服务端点"
	ServiceEndpoint *string `json:"service_endpoint,omitempty" xml:"service_endpoint,omitempty"`
	// 保留，默认
	//     STATUS_REGISTERED(3)
	// example:
	//
	// null
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s DeviceRegisterReqModel) String() string {
	return tea.Prettify(s)
}

func (s DeviceRegisterReqModel) GoString() string {
	return s.String()
}

func (s *DeviceRegisterReqModel) SetAuthLevel(v int64) *DeviceRegisterReqModel {
	s.AuthLevel = &v
	return s
}

func (s *DeviceRegisterReqModel) SetDeviceAttribute(v string) *DeviceRegisterReqModel {
	s.DeviceAttribute = &v
	return s
}

func (s *DeviceRegisterReqModel) SetDeviceModelId(v string) *DeviceRegisterReqModel {
	s.DeviceModelId = &v
	return s
}

func (s *DeviceRegisterReqModel) SetOtherInfo(v string) *DeviceRegisterReqModel {
	s.OtherInfo = &v
	return s
}

func (s *DeviceRegisterReqModel) SetServiceEndpoint(v string) *DeviceRegisterReqModel {
	s.ServiceEndpoint = &v
	return s
}

func (s *DeviceRegisterReqModel) SetStatus(v string) *DeviceRegisterReqModel {
	s.Status = &v
	return s
}

// 设备远程操作对象
type DeviceOperateInfo struct {
	// 蚂蚁链iot平台设备ID
	// example:
	//
	// 213
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 设备签名
	// example:
	//
	// sua8e
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty" require:"true"`
}

func (s DeviceOperateInfo) String() string {
	return tea.Prettify(s)
}

func (s DeviceOperateInfo) GoString() string {
	return s.String()
}

func (s *DeviceOperateInfo) SetDeviceDid(v string) *DeviceOperateInfo {
	s.DeviceDid = &v
	return s
}

func (s *DeviceOperateInfo) SetSignature(v string) *DeviceOperateInfo {
	s.Signature = &v
	return s
}

// 会话用量信息
type SessionUsage struct {
	// 输入Token
	// example:
	//
	// 1024
	InputTokens *int64 `json:"input_tokens,omitempty" xml:"input_tokens,omitempty" require:"true"`
	// 输出token
	// example:
	//
	// 1024
	OutputTokens *int64 `json:"output_tokens,omitempty" xml:"output_tokens,omitempty" require:"true"`
	// 总Token
	// example:
	//
	// 1024
	TotalTokens *int64 `json:"total_tokens,omitempty" xml:"total_tokens,omitempty" require:"true"`
	// 模型调用次数
	// example:
	//
	// 1024
	ModelCallCount *int64 `json:"model_call_count,omitempty" xml:"model_call_count,omitempty" require:"true"`
	// 是否完成
	// example:
	//
	// true
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty" require:"true"`
	// 当前轮次请求耗时
	// example:
	//
	// 1000
	TurnDurationMs *int64 `json:"turn_duration_ms,omitempty" xml:"turn_duration_ms,omitempty" require:"true"`
}

func (s SessionUsage) String() string {
	return tea.Prettify(s)
}

func (s SessionUsage) GoString() string {
	return s.String()
}

func (s *SessionUsage) SetInputTokens(v int64) *SessionUsage {
	s.InputTokens = &v
	return s
}

func (s *SessionUsage) SetOutputTokens(v int64) *SessionUsage {
	s.OutputTokens = &v
	return s
}

func (s *SessionUsage) SetTotalTokens(v int64) *SessionUsage {
	s.TotalTokens = &v
	return s
}

func (s *SessionUsage) SetModelCallCount(v int64) *SessionUsage {
	s.ModelCallCount = &v
	return s
}

func (s *SessionUsage) SetComplete(v bool) *SessionUsage {
	s.Complete = &v
	return s
}

func (s *SessionUsage) SetTurnDurationMs(v int64) *SessionUsage {
	s.TurnDurationMs = &v
	return s
}

// 信物链查询实体身份请求结构体
type DidBaseQueryReq struct {
	// * "thingId"       原始ID
	// * "certText"      证书文本
	// * "certPublicKey"证书公钥
	// * "didPublicKey" DID公钥
	// * "didExtension"  DID扩展，设备/企业组织/仓库/空间的解析同thingsExtraParams
	// * "didUsername"   DID用户名
	// * "ownerDid"      所有者DID
	// * "userDid"       使用者DID
	// * "thingType"     实体类型，设备/企业组织/仓库/空间等
	// * "thingStatus"   实体状态
	// * "thingModelId" 实体物模型类型
	// * "thingAttribute"实体属性
	// * "thingVersion"  实体版本
	// * "spacesAttached"关联空间列表
	// * "thingsAttached"关联实体列表（例：库位关联设备）
	// * "authLevel"     授权等级
	// * "thingServiceEndpoint" 服务列表
	// example:
	//
	// ["如下1","如下2"]
	DataFilter []*string `json:"data_filter,omitempty" xml:"data_filter,omitempty" require:"true" type:"Repeated"`
	// 是否从链上查询，从链上查询将返回txHash值
	// example:
	//
	// false
	OnChain *bool `json:"on_chain,omitempty" xml:"on_chain,omitempty" require:"true"`
	// 需要查询的实体Did列表，同一次查询的Did须为相同类型
	// example:
	//
	// ["did:iot:xxxx","did:iot:yyyyy"]
	ThingsDidList []*string `json:"things_did_list,omitempty" xml:"things_did_list,omitempty" require:"true" type:"Repeated"`
}

func (s DidBaseQueryReq) String() string {
	return tea.Prettify(s)
}

func (s DidBaseQueryReq) GoString() string {
	return s.String()
}

func (s *DidBaseQueryReq) SetDataFilter(v []*string) *DidBaseQueryReq {
	s.DataFilter = v
	return s
}

func (s *DidBaseQueryReq) SetOnChain(v bool) *DidBaseQueryReq {
	s.OnChain = &v
	return s
}

func (s *DidBaseQueryReq) SetThingsDidList(v []*string) *DidBaseQueryReq {
	s.ThingsDidList = v
	return s
}

// 设备信息
type DeviceInfos struct {
	// tuid
	// example:
	//
	// ""
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty"`
	// 设备状态
	// example:
	//
	// online
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty"`
	// ota version
	// example:
	//
	// ""
	DeviceOtaVersion *string `json:"device_ota_version,omitempty" xml:"device_ota_version,omitempty"`
}

func (s DeviceInfos) String() string {
	return tea.Prettify(s)
}

func (s DeviceInfos) GoString() string {
	return s.String()
}

func (s *DeviceInfos) SetTuid(v string) *DeviceInfos {
	s.Tuid = &v
	return s
}

func (s *DeviceInfos) SetDeviceStatus(v string) *DeviceInfos {
	s.DeviceStatus = &v
	return s
}

func (s *DeviceInfos) SetDeviceOtaVersion(v string) *DeviceInfos {
	s.DeviceOtaVersion = &v
	return s
}

// 会话内容
type AiAgentChatHistoryBO struct {
	// 客户端ID
	// example:
	//
	// 00:ba:cc
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
	// 客户端类型
	// example:
	//
	// ESP32
	ClientType *string `json:"client_type,omitempty" xml:"client_type,omitempty" require:"true"`
	// 对话内容
	// example:
	//
	// ...对话内容
	ConversationContent *string `json:"conversation_content,omitempty" xml:"conversation_content,omitempty" require:"true"`
	// 对话类型
	// example:
	//
	// request
	ConversationType *string `json:"conversation_type,omitempty" xml:"conversation_type,omitempty" require:"true"`
	// 会话ID
	// example:
	//
	// 7468486322254688256
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 对话时间（格式化后的时间）
	// example:
	//
	// 2026-06-24 21:32:59
	Time *string `json:"time,omitempty" xml:"time,omitempty" require:"true"`
}

func (s AiAgentChatHistoryBO) String() string {
	return tea.Prettify(s)
}

func (s AiAgentChatHistoryBO) GoString() string {
	return s.String()
}

func (s *AiAgentChatHistoryBO) SetClientId(v string) *AiAgentChatHistoryBO {
	s.ClientId = &v
	return s
}

func (s *AiAgentChatHistoryBO) SetClientType(v string) *AiAgentChatHistoryBO {
	s.ClientType = &v
	return s
}

func (s *AiAgentChatHistoryBO) SetConversationContent(v string) *AiAgentChatHistoryBO {
	s.ConversationContent = &v
	return s
}

func (s *AiAgentChatHistoryBO) SetConversationType(v string) *AiAgentChatHistoryBO {
	s.ConversationType = &v
	return s
}

func (s *AiAgentChatHistoryBO) SetSessionId(v string) *AiAgentChatHistoryBO {
	s.SessionId = &v
	return s
}

func (s *AiAgentChatHistoryBO) SetTime(v string) *AiAgentChatHistoryBO {
	s.Time = &v
	return s
}

// 租户分页查询结果
type PermissionedTenantPageResponse struct {
	// 页数
	// example:
	//
	// 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页码
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 总记录数
	// example:
	//
	// 100
	TotalSize *int64 `json:"total_size,omitempty" xml:"total_size,omitempty" require:"true"`
	// 总页数
	// example:
	//
	// 10
	TotalPages *int64 `json:"total_pages,omitempty" xml:"total_pages,omitempty" require:"true"`
	// 数据
	// example:
	//
	// {...}
	PageData []*PermissionedTenantModel `json:"page_data,omitempty" xml:"page_data,omitempty" require:"true" type:"Repeated"`
}

func (s PermissionedTenantPageResponse) String() string {
	return tea.Prettify(s)
}

func (s PermissionedTenantPageResponse) GoString() string {
	return s.String()
}

func (s *PermissionedTenantPageResponse) SetPageIndex(v int64) *PermissionedTenantPageResponse {
	s.PageIndex = &v
	return s
}

func (s *PermissionedTenantPageResponse) SetPageSize(v int64) *PermissionedTenantPageResponse {
	s.PageSize = &v
	return s
}

func (s *PermissionedTenantPageResponse) SetTotalSize(v int64) *PermissionedTenantPageResponse {
	s.TotalSize = &v
	return s
}

func (s *PermissionedTenantPageResponse) SetTotalPages(v int64) *PermissionedTenantPageResponse {
	s.TotalPages = &v
	return s
}

func (s *PermissionedTenantPageResponse) SetPageData(v []*PermissionedTenantModel) *PermissionedTenantPageResponse {
	s.PageData = v
	return s
}

// 任务信息
type TaskInfo struct {
	// 升级计划Id
	// example:
	//
	// 234
	PlanId *int64 `json:"plan_id,omitempty" xml:"plan_id,omitempty" minimum:"0"`
	// 刷库计划步骤id
	// example:
	//
	// 234
	PlanStepId *int64 `json:"plan_step_id,omitempty" xml:"plan_step_id,omitempty" minimum:"0"`
	// 任务id
	// example:
	//
	// 234
	TaskId *int64 `json:"task_id,omitempty" xml:"task_id,omitempty" minimum:"0"`
	// action_id
	// example:
	//
	// 234
	ActionId *int64 `json:"action_id,omitempty" xml:"action_id,omitempty" minimum:"0"`
	// 任务类型
	// example:
	//
	// 升级，溯源
	TaskType *string `json:"task_type,omitempty" xml:"task_type,omitempty" require:"true"`
}

func (s TaskInfo) String() string {
	return tea.Prettify(s)
}

func (s TaskInfo) GoString() string {
	return s.String()
}

func (s *TaskInfo) SetPlanId(v int64) *TaskInfo {
	s.PlanId = &v
	return s
}

func (s *TaskInfo) SetPlanStepId(v int64) *TaskInfo {
	s.PlanStepId = &v
	return s
}

func (s *TaskInfo) SetTaskId(v int64) *TaskInfo {
	s.TaskId = &v
	return s
}

func (s *TaskInfo) SetActionId(v int64) *TaskInfo {
	s.ActionId = &v
	return s
}

func (s *TaskInfo) SetTaskType(v string) *TaskInfo {
	s.TaskType = &v
	return s
}

// 商品鉴定返回结果
type BaiGoodsIdentificationRespData struct {
	// 鉴定结果
	// REAL：鉴定为真
	// FAKE：鉴定为假
	// UNABLE_IDENTIFY：无法鉴定
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
	// 整体鉴定分数
	// example:
	//
	// 0.99
	Grade *string `json:"grade,omitempty" xml:"grade,omitempty" require:"true"`
	// 整体鉴定报告描述
	// example:
	//
	// AI鉴定成功
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 鉴定点鉴定结果列表
	PointIdentificationResults []*BaiGoodsPointIdentificationResult `json:"point_identification_results,omitempty" xml:"point_identification_results,omitempty" require:"true" type:"Repeated"`
	// 鉴定评价
	// example:
	//
	// 完全同一，趋于同一，和不同一
	AppraiseMessage *string `json:"appraise_message,omitempty" xml:"appraise_message,omitempty"`
	// 用户自定义字符串，系统不做处理，会在响应体中带回
	// example:
	//
	// state
	OutState *string `json:"out_state,omitempty" xml:"out_state,omitempty"`
}

func (s BaiGoodsIdentificationRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsIdentificationRespData) GoString() string {
	return s.String()
}

func (s *BaiGoodsIdentificationRespData) SetIdentificationResult(v string) *BaiGoodsIdentificationRespData {
	s.IdentificationResult = &v
	return s
}

func (s *BaiGoodsIdentificationRespData) SetGrade(v string) *BaiGoodsIdentificationRespData {
	s.Grade = &v
	return s
}

func (s *BaiGoodsIdentificationRespData) SetDescription(v string) *BaiGoodsIdentificationRespData {
	s.Description = &v
	return s
}

func (s *BaiGoodsIdentificationRespData) SetPointIdentificationResults(v []*BaiGoodsPointIdentificationResult) *BaiGoodsIdentificationRespData {
	s.PointIdentificationResults = v
	return s
}

func (s *BaiGoodsIdentificationRespData) SetAppraiseMessage(v string) *BaiGoodsIdentificationRespData {
	s.AppraiseMessage = &v
	return s
}

func (s *BaiGoodsIdentificationRespData) SetOutState(v string) *BaiGoodsIdentificationRespData {
	s.OutState = &v
	return s
}

// iot平台用户信息
type IotBasicUserInfo struct {
	// 租户ID
	// example:
	//
	// DWWS2D
	Tenant *string `json:"tenant,omitempty" xml:"tenant,omitempty" require:"true"`
	// 金融云用户Id
	//
	// example:
	//
	// 12321321
	CloudUserId *string `json:"cloud_user_id,omitempty" xml:"cloud_user_id,omitempty" require:"true"`
	// 金融云平台的登录名
	//
	// example:
	//
	// xxx@alitest.com
	LoginName *string `json:"login_name,omitempty" xml:"login_name,omitempty" require:"true"`
	// 权限集合
	PermissionList []*IotBasicRolePermission `json:"permission_list,omitempty" xml:"permission_list,omitempty" require:"true" type:"Repeated"`
}

func (s IotBasicUserInfo) String() string {
	return tea.Prettify(s)
}

func (s IotBasicUserInfo) GoString() string {
	return s.String()
}

func (s *IotBasicUserInfo) SetTenant(v string) *IotBasicUserInfo {
	s.Tenant = &v
	return s
}

func (s *IotBasicUserInfo) SetCloudUserId(v string) *IotBasicUserInfo {
	s.CloudUserId = &v
	return s
}

func (s *IotBasicUserInfo) SetLoginName(v string) *IotBasicUserInfo {
	s.LoginName = &v
	return s
}

func (s *IotBasicUserInfo) SetPermissionList(v []*IotBasicRolePermission) *IotBasicUserInfo {
	s.PermissionList = v
	return s
}

// 设备物模型行程统计信息
type DeviceTripProperties struct {
	// 上报时间
	// example:
	//
	// 1765794345159
	ReportTime *string `json:"report_time,omitempty" xml:"report_time,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	PowerStatus *string `json:"power_status,omitempty" xml:"power_status,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	EnduranceMileage *string `json:"endurance_mileage,omitempty" xml:"endurance_mileage,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	TotalMileage *string `json:"total_mileage,omitempty" xml:"total_mileage,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Speed *string `json:"speed,omitempty" xml:"speed,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Coord *string `json:"coord,omitempty" xml:"coord,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Location *string `json:"location,omitempty" xml:"location,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Rein *string `json:"rein,omitempty" xml:"rein,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	SpdBd *string `json:"spd_bd,omitempty" xml:"spd_bd,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Cs *string `json:"cs,omitempty" xml:"cs,omitempty" require:"true"`
	// 1
	// example:
	//
	// 1
	Eqst *string `json:"eqst,omitempty" xml:"eqst,omitempty" require:"true"`
}

func (s DeviceTripProperties) String() string {
	return tea.Prettify(s)
}

func (s DeviceTripProperties) GoString() string {
	return s.String()
}

func (s *DeviceTripProperties) SetReportTime(v string) *DeviceTripProperties {
	s.ReportTime = &v
	return s
}

func (s *DeviceTripProperties) SetPowerStatus(v string) *DeviceTripProperties {
	s.PowerStatus = &v
	return s
}

func (s *DeviceTripProperties) SetEnduranceMileage(v string) *DeviceTripProperties {
	s.EnduranceMileage = &v
	return s
}

func (s *DeviceTripProperties) SetTotalMileage(v string) *DeviceTripProperties {
	s.TotalMileage = &v
	return s
}

func (s *DeviceTripProperties) SetSpeed(v string) *DeviceTripProperties {
	s.Speed = &v
	return s
}

func (s *DeviceTripProperties) SetCoord(v string) *DeviceTripProperties {
	s.Coord = &v
	return s
}

func (s *DeviceTripProperties) SetLocation(v string) *DeviceTripProperties {
	s.Location = &v
	return s
}

func (s *DeviceTripProperties) SetRein(v string) *DeviceTripProperties {
	s.Rein = &v
	return s
}

func (s *DeviceTripProperties) SetSpdBd(v string) *DeviceTripProperties {
	s.SpdBd = &v
	return s
}

func (s *DeviceTripProperties) SetCs(v string) *DeviceTripProperties {
	s.Cs = &v
	return s
}

func (s *DeviceTripProperties) SetEqst(v string) *DeviceTripProperties {
	s.Eqst = &v
	return s
}

// ThingModelFeatureResponse
type ThingModelFeatureResponse struct {
	FeatureId       *string `json:"feature_id,omitempty" xml:"feature_id,omitempty" require:"true"`
	Identifier      *string `json:"identifier,omitempty" xml:"identifier,omitempty" require:"true"`
	Name            *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	EventProperties *string `json:"event_properties,omitempty" xml:"event_properties,omitempty" require:"true"`
}

func (s ThingModelFeatureResponse) String() string {
	return tea.Prettify(s)
}

func (s ThingModelFeatureResponse) GoString() string {
	return s.String()
}

func (s *ThingModelFeatureResponse) SetFeatureId(v string) *ThingModelFeatureResponse {
	s.FeatureId = &v
	return s
}

func (s *ThingModelFeatureResponse) SetIdentifier(v string) *ThingModelFeatureResponse {
	s.Identifier = &v
	return s
}

func (s *ThingModelFeatureResponse) SetName(v string) *ThingModelFeatureResponse {
	s.Name = &v
	return s
}

func (s *ThingModelFeatureResponse) SetEventProperties(v string) *ThingModelFeatureResponse {
	s.EventProperties = &v
	return s
}

// 行程详情
type TripDetail struct {
	// 行程id
	// example:
	//
	// T20251210140000001
	TripId *string `json:"trip_id,omitempty" xml:"trip_id,omitempty" require:"true"`
	// 开始时间
	// example:
	//
	// 1765794345159
	StartTime *int64 `json:"start_time,omitempty" xml:"start_time,omitempty" require:"true"`
	// 结束时间
	// example:
	//
	// 1765794345159
	EndTime *int64 `json:"end_time,omitempty" xml:"end_time,omitempty" require:"true"`
	// 行驶里程
	// example:
	//
	// 36.9
	Mileage *string `json:"mileage,omitempty" xml:"mileage,omitempty" require:"true"`
	// 单次用时
	// example:
	//
	// "duration":{ "value":"79", "unit":"h" },
	Duration *TripDuration `json:"duration,omitempty" xml:"duration,omitempty" require:"true"`
	// 最高速度
	// example:
	//
	// 86
	MaxSpeed *string `json:"max_speed,omitempty" xml:"max_speed,omitempty" require:"true"`
	// 平均速度
	// example:
	//
	// 32
	AvgSpeed *string `json:"avg_speed,omitempty" xml:"avg_speed,omitempty" require:"true"`
	// 开始地址
	// example:
	//
	// 上海市浦东新区张江高科技园区博云路
	FirstAddress *string `json:"first_address,omitempty" xml:"first_address,omitempty" require:"true"`
	// 结束地址
	// example:
	//
	// 上海市浦东新区张江高科技园区博云路
	LastAddress *string `json:"last_address,omitempty" xml:"last_address,omitempty" require:"true"`
	// 最开始定位时间
	// example:
	//
	// 1733841605000
	FirstLocationTime *int64 `json:"first_location_time,omitempty" xml:"first_location_time,omitempty" require:"true"`
	// 最后结束定位时间
	// example:
	//
	// 1733845195000
	LastLocationTime *int64 `json:"last_location_time,omitempty" xml:"last_location_time,omitempty" require:"true"`
}

func (s TripDetail) String() string {
	return tea.Prettify(s)
}

func (s TripDetail) GoString() string {
	return s.String()
}

func (s *TripDetail) SetTripId(v string) *TripDetail {
	s.TripId = &v
	return s
}

func (s *TripDetail) SetStartTime(v int64) *TripDetail {
	s.StartTime = &v
	return s
}

func (s *TripDetail) SetEndTime(v int64) *TripDetail {
	s.EndTime = &v
	return s
}

func (s *TripDetail) SetMileage(v string) *TripDetail {
	s.Mileage = &v
	return s
}

func (s *TripDetail) SetDuration(v *TripDuration) *TripDetail {
	s.Duration = v
	return s
}

func (s *TripDetail) SetMaxSpeed(v string) *TripDetail {
	s.MaxSpeed = &v
	return s
}

func (s *TripDetail) SetAvgSpeed(v string) *TripDetail {
	s.AvgSpeed = &v
	return s
}

func (s *TripDetail) SetFirstAddress(v string) *TripDetail {
	s.FirstAddress = &v
	return s
}

func (s *TripDetail) SetLastAddress(v string) *TripDetail {
	s.LastAddress = &v
	return s
}

func (s *TripDetail) SetFirstLocationTime(v int64) *TripDetail {
	s.FirstLocationTime = &v
	return s
}

func (s *TripDetail) SetLastLocationTime(v int64) *TripDetail {
	s.LastLocationTime = &v
	return s
}

// 通行证批量创建失败列表
type XrTicketPoolFailList struct {
	// 券名称
	// example:
	//
	// 券名称
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 资源id
	// example:
	//
	// 资源id
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty" require:"true"`
	// 错误码
	// example:
	//
	// ok
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 错误信息
	// example:
	//
	// 错误信息
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty" require:"true"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty" require:"true"`
}

func (s XrTicketPoolFailList) String() string {
	return tea.Prettify(s)
}

func (s XrTicketPoolFailList) GoString() string {
	return s.String()
}

func (s *XrTicketPoolFailList) SetXrTicketPoolName(v string) *XrTicketPoolFailList {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrTicketPoolFailList) SetResourceId(v string) *XrTicketPoolFailList {
	s.ResourceId = &v
	return s
}

func (s *XrTicketPoolFailList) SetErrorCode(v string) *XrTicketPoolFailList {
	s.ErrorCode = &v
	return s
}

func (s *XrTicketPoolFailList) SetTenantId(v string) *XrTicketPoolFailList {
	s.TenantId = &v
	return s
}

func (s *XrTicketPoolFailList) SetErrorMsg(v string) *XrTicketPoolFailList {
	s.ErrorMsg = &v
	return s
}

func (s *XrTicketPoolFailList) SetXrVerificationType(v string) *XrTicketPoolFailList {
	s.XrVerificationType = &v
	return s
}

// BAI提供的OCR接口返回值
type BaiOcrResponse struct {
	// 返回的结果体
	// example:
	//
	// {"backResult":{"issue":"XXXX","endDate":"20231010","startDate":"20131010"}}
	Data *string `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

func (s BaiOcrResponse) String() string {
	return tea.Prettify(s)
}

func (s BaiOcrResponse) GoString() string {
	return s.String()
}

func (s *BaiOcrResponse) SetData(v string) *BaiOcrResponse {
	s.Data = &v
	return s
}

// 获取设备授权返回信息
type EmpowerDeviceInfo struct {
	// 设备ID
	// example:
	//
	// 00000001
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// ACCEPTED(接受)/REVOKED(撤销)
	// example:
	//
	// ACCEPTED
	AuthStatus *string `json:"auth_status,omitempty" xml:"auth_status,omitempty" require:"true"`
	// 移除授权时间，毫秒级时间戳
	// example:
	//
	// 1781690409
	RemoveTime *int64 `json:"remove_time,omitempty" xml:"remove_time,omitempty"`
}

func (s EmpowerDeviceInfo) String() string {
	return tea.Prettify(s)
}

func (s EmpowerDeviceInfo) GoString() string {
	return s.String()
}

func (s *EmpowerDeviceInfo) SetDeviceId(v string) *EmpowerDeviceInfo {
	s.DeviceId = &v
	return s
}

func (s *EmpowerDeviceInfo) SetAuthStatus(v string) *EmpowerDeviceInfo {
	s.AuthStatus = &v
	return s
}

func (s *EmpowerDeviceInfo) SetRemoveTime(v int64) *EmpowerDeviceInfo {
	s.RemoveTime = &v
	return s
}

// 产品模块最新已发布固件包响应
type IotxLatestPublishedFirmwareResponse struct {
	// 可信产品唯一标识
	// example:
	//
	// 可信产品唯一标识
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// OTA 模块名称
	// example:
	//
	// OTA 模块名称
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty"`
	// OTA 固件包唯一标识
	// example:
	//
	// OTA 固件包唯一标识
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty"`
	// OTA 固件包名称
	// example:
	//
	// OTA 固件包名称
	FirmwareName *string `json:"firmware_name,omitempty" xml:"firmware_name,omitempty"`
	// OTA 固件包下载地址
	// example:
	//
	// OTA 固件包下载地址
	FirmwareUrl *string `json:"firmware_url,omitempty" xml:"firmware_url,omitempty"`
	// 目标版本号
	// example:
	//
	// 目标版本号
	DestVersion *string `json:"dest_version,omitempty" xml:"dest_version,omitempty"`
	// OTA 固件包内容签名
	// example:
	//
	// OTA 固件包内容签名
	FirmwareSign *string `json:"firmware_sign,omitempty" xml:"firmware_sign,omitempty"`
	// 签名算法
	// example:
	//
	// 签名算法
	SignMethod *string `json:"sign_method,omitempty" xml:"sign_method,omitempty"`
	// OTA 固件包描述
	// example:
	//
	// OTA 固件包描述
	FirmwareDesc *string `json:"firmware_desc,omitempty" xml:"firmware_desc,omitempty"`
	// 固件包文件大小，单位为字节
	// example:
	//
	// 固件包文件大小，单位为字节
	FirmwareSize *string `json:"firmware_size,omitempty" xml:"firmware_size,omitempty"`
	// 固件包类型编码
	// example:
	//
	// 固件包类型编码
	FirmwareType *string `json:"firmware_type,omitempty" xml:"firmware_type,omitempty"`
	// 差分固件源版本号
	// example:
	//
	// 差分固件源版本号
	SrcVersion *string `json:"src_version,omitempty" xml:"src_version,omitempty"`
	// 是否需要验证，0 表示不需要，1 表示需要
	// example:
	//
	// 是否需要验证，0 表示不需要，1 表示需要
	NeedToVerify *string `json:"need_to_verify,omitempty" xml:"need_to_verify,omitempty"`
	// 固件包验证状态编码
	// example:
	//
	// 固件包验证状态编码
	VerifyStatus *string `json:"verify_status,omitempty" xml:"verify_status,omitempty"`
	// 推送给设备的自定义信息
	// example:
	//
	// 推送给设备的自定义信息
	Udi *string `json:"udi,omitempty" xml:"udi,omitempty"`
	// 发布状态，固定为 1
	// example:
	//
	// 发布状态，固定为 1
	PublishStatus *string `json:"publish_status,omitempty" xml:"publish_status,omitempty"`
	// 固件包支持的升级通道列表
	// example:
	//
	// undefined
	SupportChannels []*string `json:"support_channels,omitempty" xml:"support_channels,omitempty" type:"Repeated"`
}

func (s IotxLatestPublishedFirmwareResponse) String() string {
	return tea.Prettify(s)
}

func (s IotxLatestPublishedFirmwareResponse) GoString() string {
	return s.String()
}

func (s *IotxLatestPublishedFirmwareResponse) SetTrustProductKey(v string) *IotxLatestPublishedFirmwareResponse {
	s.TrustProductKey = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetProductName(v string) *IotxLatestPublishedFirmwareResponse {
	s.ProductName = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetModuleName(v string) *IotxLatestPublishedFirmwareResponse {
	s.ModuleName = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareId(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareId = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareName(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareName = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareUrl(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareUrl = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetDestVersion(v string) *IotxLatestPublishedFirmwareResponse {
	s.DestVersion = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareSign(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareSign = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetSignMethod(v string) *IotxLatestPublishedFirmwareResponse {
	s.SignMethod = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareDesc(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareDesc = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareSize(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareSize = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetFirmwareType(v string) *IotxLatestPublishedFirmwareResponse {
	s.FirmwareType = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetSrcVersion(v string) *IotxLatestPublishedFirmwareResponse {
	s.SrcVersion = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetNeedToVerify(v string) *IotxLatestPublishedFirmwareResponse {
	s.NeedToVerify = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetVerifyStatus(v string) *IotxLatestPublishedFirmwareResponse {
	s.VerifyStatus = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetUdi(v string) *IotxLatestPublishedFirmwareResponse {
	s.Udi = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetPublishStatus(v string) *IotxLatestPublishedFirmwareResponse {
	s.PublishStatus = &v
	return s
}

func (s *IotxLatestPublishedFirmwareResponse) SetSupportChannels(v []*string) *IotxLatestPublishedFirmwareResponse {
	s.SupportChannels = v
	return s
}

// 业务状态信息
type BizStatusInfoOp struct {
	// 业务状态类型
	// example:
	//
	// SMART_CAR_KEY
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true"`
	// 业务状态
	// example:
	//
	// unbound
	BizStatus *string `json:"biz_status,omitempty" xml:"biz_status,omitempty" require:"true"`
	// 时间
	// example:
	//
	// 2018-10-10 10:10:00
	OpTime *string `json:"op_time,omitempty" xml:"op_time,omitempty" require:"true"`
}

func (s BizStatusInfoOp) String() string {
	return tea.Prettify(s)
}

func (s BizStatusInfoOp) GoString() string {
	return s.String()
}

func (s *BizStatusInfoOp) SetBizType(v string) *BizStatusInfoOp {
	s.BizType = &v
	return s
}

func (s *BizStatusInfoOp) SetBizStatus(v string) *BizStatusInfoOp {
	s.BizStatus = &v
	return s
}

func (s *BizStatusInfoOp) SetOpTime(v string) *BizStatusInfoOp {
	s.OpTime = &v
	return s
}

// OTA 任务永久取消结果项
type IotxOtaTaskPermanentCancelResult struct {
	// 通道
	// example:
	//
	// EKYT_BLE
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
	// OTA批次id
	// example:
	//
	// 7d715afe5a374179892078a9a11f16ab
	JobId *string `json:"job_id,omitempty" xml:"job_id,omitempty"`
	// OTA任务ID
	// example:
	//
	// 11117c96d904415fa1570736703d3f0c
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// OTA固件包ID
	// example:
	//
	// 25c3f69752244678a84f663e4d48a56a
	FirmwareId *string `json:"firmware_id,omitempty" xml:"firmware_id,omitempty" require:"true"`
	// 是否成功
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// 失败错误码
	// example:
	//
	// SYSTEM_ERROR
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 错误信息
	// example:
	//
	// 错误信息
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s IotxOtaTaskPermanentCancelResult) String() string {
	return tea.Prettify(s)
}

func (s IotxOtaTaskPermanentCancelResult) GoString() string {
	return s.String()
}

func (s *IotxOtaTaskPermanentCancelResult) SetChannel(v string) *IotxOtaTaskPermanentCancelResult {
	s.Channel = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetJobId(v string) *IotxOtaTaskPermanentCancelResult {
	s.JobId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetTaskId(v string) *IotxOtaTaskPermanentCancelResult {
	s.TaskId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetFirmwareId(v string) *IotxOtaTaskPermanentCancelResult {
	s.FirmwareId = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetSuccess(v bool) *IotxOtaTaskPermanentCancelResult {
	s.Success = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetErrorCode(v string) *IotxOtaTaskPermanentCancelResult {
	s.ErrorCode = &v
	return s
}

func (s *IotxOtaTaskPermanentCancelResult) SetErrorMessage(v string) *IotxOtaTaskPermanentCancelResult {
	s.ErrorMessage = &v
	return s
}

// 轮次模型用量
type TurnUsage struct {
	// 对话轮次ID
	// example:
	//
	// 7468486322254688256
	TurnId *string `json:"turn_id,omitempty" xml:"turn_id,omitempty" require:"true"`
	// 该轮用量是否完整
	// example:
	//
	// true
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty" require:"true"`
	// 模型调用明细
	// example:
	//
	// [{},{}]
	ModelCalls []*TurnModelCallsUsages `json:"model_calls,omitempty" xml:"model_calls,omitempty" require:"true" type:"Repeated"`
}

func (s TurnUsage) String() string {
	return tea.Prettify(s)
}

func (s TurnUsage) GoString() string {
	return s.String()
}

func (s *TurnUsage) SetTurnId(v string) *TurnUsage {
	s.TurnId = &v
	return s
}

func (s *TurnUsage) SetComplete(v bool) *TurnUsage {
	s.Complete = &v
	return s
}

func (s *TurnUsage) SetModelCalls(v []*TurnModelCallsUsages) *TurnUsage {
	s.ModelCalls = v
	return s
}

// 商品鉴定点鉴定响应体
type BaiGoodsPointQueryRespData struct {
	// 识别结果
	// true：识别到鉴定点
	// false：未识别到鉴定点
	// example:
	//
	// true
	Detection *bool `json:"detection,omitempty" xml:"detection,omitempty" require:"true"`
	// 鉴定结果
	// REAL：鉴定为真
	// FAKE：鉴定为假
	// UNABLE_IDENTIFY：无法鉴定
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
}

func (s BaiGoodsPointQueryRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsPointQueryRespData) GoString() string {
	return s.String()
}

func (s *BaiGoodsPointQueryRespData) SetDetection(v bool) *BaiGoodsPointQueryRespData {
	s.Detection = &v
	return s
}

func (s *BaiGoodsPointQueryRespData) SetIdentificationResult(v string) *BaiGoodsPointQueryRespData {
	s.IdentificationResult = &v
	return s
}

// 溯源防伪码质检响应数据
type BaiQrcodeVerifyRespData struct {
	// 鉴定结果
	// REAL：通过
	// UNABLE_IDENTIFY：无法鉴定
	// example:
	//
	// REAL
	IdentificationResult *string `json:"identification_result,omitempty" xml:"identification_result,omitempty" require:"true"`
	// 辅助识别结果码
	// example:
	//
	// 700
	IdentificationCode *string `json:"identification_code,omitempty" xml:"identification_code,omitempty" require:"true"`
	// 辅助识别信息
	// example:
	//
	// 二维码不符合标准
	IdentificationMessage *string `json:"identification_message,omitempty" xml:"identification_message,omitempty" require:"true"`
	// 无法鉴定时的解决方案
	// example:
	//
	// 请重新印刷
	UnableIdentifySolution *string `json:"unable_identify_solution,omitempty" xml:"unable_identify_solution,omitempty" require:"true"`
}

func (s BaiQrcodeVerifyRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeVerifyRespData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeVerifyRespData) SetIdentificationResult(v string) *BaiQrcodeVerifyRespData {
	s.IdentificationResult = &v
	return s
}

func (s *BaiQrcodeVerifyRespData) SetIdentificationCode(v string) *BaiQrcodeVerifyRespData {
	s.IdentificationCode = &v
	return s
}

func (s *BaiQrcodeVerifyRespData) SetIdentificationMessage(v string) *BaiQrcodeVerifyRespData {
	s.IdentificationMessage = &v
	return s
}

func (s *BaiQrcodeVerifyRespData) SetUnableIdentifySolution(v string) *BaiQrcodeVerifyRespData {
	s.UnableIdentifySolution = &v
	return s
}

// 多媒体文件
type JtMedia struct {
	// 多媒体ID
	// example:
	//
	// 123
	MediaId *string `json:"media_id,omitempty" xml:"media_id,omitempty" require:"true"`
	// 文件名称
	// example:
	//
	// xxxx.jpg
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 可访问的url
	// example:
	//
	// https://oss.com/53/85855.jpg?sign=xxx
	Url *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	// 上传时间
	// example:
	//
	// 1687859592688
	GmtCreate *int64 `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true"`
	// 多媒体类型枚举：IMAGE 图像；AUDIO 音频；VIDEO视频； UN_KNOW  未知；
	// example:
	//
	// IMAGE
	MediaType *string `json:"media_type,omitempty" xml:"media_type,omitempty" require:"true"`
}

func (s JtMedia) String() string {
	return tea.Prettify(s)
}

func (s JtMedia) GoString() string {
	return s.String()
}

func (s *JtMedia) SetMediaId(v string) *JtMedia {
	s.MediaId = &v
	return s
}

func (s *JtMedia) SetName(v string) *JtMedia {
	s.Name = &v
	return s
}

func (s *JtMedia) SetUrl(v string) *JtMedia {
	s.Url = &v
	return s
}

func (s *JtMedia) SetGmtCreate(v int64) *JtMedia {
	s.GmtCreate = &v
	return s
}

func (s *JtMedia) SetMediaType(v string) *JtMedia {
	s.MediaType = &v
	return s
}

// 商品鉴定点检测接口响应数据
type BaiGoodsPointCheckRespData struct {
	// 图片是否有效，无效则需要提示重拍
	// example:
	//
	// true, false
	Valid *bool `json:"valid,omitempty" xml:"valid,omitempty" require:"true"`
}

func (s BaiGoodsPointCheckRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsPointCheckRespData) GoString() string {
	return s.String()
}

func (s *BaiGoodsPointCheckRespData) SetValid(v bool) *BaiGoodsPointCheckRespData {
	s.Valid = &v
	return s
}

// 批量定时任务详情
type TaskDetail struct {
	// 批次id
	// example:
	//
	// ""
	BatchId *string `json:"batch_id,omitempty" xml:"batch_id,omitempty"`
	// tuid
	// example:
	//
	// ""
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty"`
	// device_name
	// example:
	//
	// ""
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
	// 状态
	// example:
	//
	// ""
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 调用时间
	// example:
	//
	// 1765794345159
	InvokeTime *int64 `json:"invoke_time,omitempty" xml:"invoke_time,omitempty"`
	// 错误信息
	// example:
	//
	// ""
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty"`
	// 重试次数
	// example:
	//
	// 1
	RetryCount *int64 `json:"retry_count,omitempty" xml:"retry_count,omitempty"`
}

func (s TaskDetail) String() string {
	return tea.Prettify(s)
}

func (s TaskDetail) GoString() string {
	return s.String()
}

func (s *TaskDetail) SetBatchId(v string) *TaskDetail {
	s.BatchId = &v
	return s
}

func (s *TaskDetail) SetTuid(v string) *TaskDetail {
	s.Tuid = &v
	return s
}

func (s *TaskDetail) SetDeviceName(v string) *TaskDetail {
	s.DeviceName = &v
	return s
}

func (s *TaskDetail) SetStatus(v string) *TaskDetail {
	s.Status = &v
	return s
}

func (s *TaskDetail) SetInvokeTime(v int64) *TaskDetail {
	s.InvokeTime = &v
	return s
}

func (s *TaskDetail) SetErrorMsg(v string) *TaskDetail {
	s.ErrorMsg = &v
	return s
}

func (s *TaskDetail) SetRetryCount(v int64) *TaskDetail {
	s.RetryCount = &v
	return s
}

// TSM CommonCmd
type TsmCommonCmd struct {
	// private byte cla;
	// example:
	//
	// 00
	Cla *int64 `json:"cla,omitempty" xml:"cla,omitempty" require:"true"`
	//  host challenge data.
	// example:
	//
	// [0,0]
	Data []*int64 `json:"data,omitempty" xml:"data,omitempty" require:"true" type:"Repeated"`
	// private byte ins;
	// example:
	//
	// 00
	Ins *int64 `json:"ins,omitempty" xml:"ins,omitempty" require:"true"`
	//  private byte lc;
	// example:
	//
	// lc
	Lc *int64 `json:"lc,omitempty" xml:"lc,omitempty" require:"true"`
	// private byte le = (byte) 0x00;
	// example:
	//
	// 0
	Le *int64 `json:"le,omitempty" xml:"le,omitempty"`
	// private Boolean needSecurityHandle = Boolean.TRUE;
	// example:
	//
	// true, false
	NeedSecurityHandle *bool `json:"need_security_handle,omitempty" xml:"need_security_handle,omitempty"`
	// private byte p1;
	// example:
	//
	// 00
	P1 *int64 `json:"p1,omitempty" xml:"p1,omitempty" require:"true"`
	// private byte p2 = (byte) 0x00;
	// example:
	//
	// 00
	P2 *int64 `json:"p2,omitempty" xml:"p2,omitempty" require:"true"`
}

func (s TsmCommonCmd) String() string {
	return tea.Prettify(s)
}

func (s TsmCommonCmd) GoString() string {
	return s.String()
}

func (s *TsmCommonCmd) SetCla(v int64) *TsmCommonCmd {
	s.Cla = &v
	return s
}

func (s *TsmCommonCmd) SetData(v []*int64) *TsmCommonCmd {
	s.Data = v
	return s
}

func (s *TsmCommonCmd) SetIns(v int64) *TsmCommonCmd {
	s.Ins = &v
	return s
}

func (s *TsmCommonCmd) SetLc(v int64) *TsmCommonCmd {
	s.Lc = &v
	return s
}

func (s *TsmCommonCmd) SetLe(v int64) *TsmCommonCmd {
	s.Le = &v
	return s
}

func (s *TsmCommonCmd) SetNeedSecurityHandle(v bool) *TsmCommonCmd {
	s.NeedSecurityHandle = &v
	return s
}

func (s *TsmCommonCmd) SetP1(v int64) *TsmCommonCmd {
	s.P1 = &v
	return s
}

func (s *TsmCommonCmd) SetP2(v int64) *TsmCommonCmd {
	s.P2 = &v
	return s
}

// xr通行证批量创建请求
type XrTicketPoolBatchReq struct {
	// 资源id
	// example:
	//
	// 资源id
	ResourceId *string `json:"resource_id,omitempty" xml:"resource_id,omitempty" require:"true"`
	// 通行证有效期
	// example:
	//
	// 通行证有效期
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" require:"true"`
	// 体验时长
	// example:
	//
	// 60(单位分)
	TestTime *int64 `json:"test_time,omitempty" xml:"test_time,omitempty" require:"true"`
	// vr设备集合
	// example:
	//
	// json或数组
	XrApps *string `json:"xr_apps,omitempty" xml:"xr_apps,omitempty"`
	// 券池最大出票数
	// example:
	//
	// 100
	MaxPoolCount *int64 `json:"max_pool_count,omitempty" xml:"max_pool_count,omitempty" require:"true"`
	// 通行证名称
	// example:
	//
	// 通行证名称
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 核销类型
	// example:
	//
	// XR_DEVICE
	XrVerificationType *string `json:"xr_verification_type,omitempty" xml:"xr_verification_type,omitempty" require:"true"`
}

func (s XrTicketPoolBatchReq) String() string {
	return tea.Prettify(s)
}

func (s XrTicketPoolBatchReq) GoString() string {
	return s.String()
}

func (s *XrTicketPoolBatchReq) SetResourceId(v string) *XrTicketPoolBatchReq {
	s.ResourceId = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetValidTime(v string) *XrTicketPoolBatchReq {
	s.ValidTime = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetTestTime(v int64) *XrTicketPoolBatchReq {
	s.TestTime = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetXrApps(v string) *XrTicketPoolBatchReq {
	s.XrApps = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetMaxPoolCount(v int64) *XrTicketPoolBatchReq {
	s.MaxPoolCount = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetXrTicketPoolName(v string) *XrTicketPoolBatchReq {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrTicketPoolBatchReq) SetXrVerificationType(v string) *XrTicketPoolBatchReq {
	s.XrVerificationType = &v
	return s
}

// 设备管控 失败对象
type DeviceControlFail struct {
	// 设备did
	// example:
	//
	// 123
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 操作失败code
	// example:
	//
	// bad_param
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 操作失败信息
	// example:
	//
	// 参数错误
	Message *string `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

func (s DeviceControlFail) String() string {
	return tea.Prettify(s)
}

func (s DeviceControlFail) GoString() string {
	return s.String()
}

func (s *DeviceControlFail) SetDeviceDid(v string) *DeviceControlFail {
	s.DeviceDid = &v
	return s
}

func (s *DeviceControlFail) SetCode(v string) *DeviceControlFail {
	s.Code = &v
	return s
}

func (s *DeviceControlFail) SetMessage(v string) *DeviceControlFail {
	s.Message = &v
	return s
}

// 产品级 OTA 连续推送策略响应
type ContinuousOtaPolicyResponse struct {
	// 策略所属租户 ID
	// example:
	//
	// 策略所属租户 ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 策略所属产品可信标识
	// example:
	//
	// 策略所属产品可信标识
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品策略主键
	// example:
	//
	// 产品策略主键
	PolicyId *string `json:"policy_id,omitempty" xml:"policy_id,omitempty"`
	// 产品下规则集合版本
	// example:
	//
	// 产品下规则集合版本
	RulesVersion *string `json:"rules_version,omitempty" xml:"rules_version,omitempty"`
	// 产品全局白名单版本
	// example:
	//
	// 产品全局白名单版本
	WhitelistVersion *string `json:"whitelist_version,omitempty" xml:"whitelist_version,omitempty"`
	// 当前有效白名单成员数量
	// example:
	//
	// 当前有效白名单成员数量
	WhitelistCount *string `json:"whitelist_count,omitempty" xml:"whitelist_count,omitempty"`
	// 当前产品配置是否允许整体删除
	// example:
	//
	// true
	Deletable *bool `json:"deletable,omitempty" xml:"deletable,omitempty"`
	// 当前产品配置不可删除的稳定原因编码集合
	// example:
	//
	// undefined
	DeleteBlockedReasons []*string `json:"delete_blocked_reasons,omitempty" xml:"delete_blocked_reasons,omitempty" type:"Repeated"`
	// 产品当前生效的连续推送规则集合
	// example:
	//
	// undefined
	Rules []*ContinuousOtaRuleResponse `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
}

func (s ContinuousOtaPolicyResponse) String() string {
	return tea.Prettify(s)
}

func (s ContinuousOtaPolicyResponse) GoString() string {
	return s.String()
}

func (s *ContinuousOtaPolicyResponse) SetTenantId(v string) *ContinuousOtaPolicyResponse {
	s.TenantId = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetTrustProductKey(v string) *ContinuousOtaPolicyResponse {
	s.TrustProductKey = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetPolicyId(v string) *ContinuousOtaPolicyResponse {
	s.PolicyId = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetRulesVersion(v string) *ContinuousOtaPolicyResponse {
	s.RulesVersion = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetWhitelistVersion(v string) *ContinuousOtaPolicyResponse {
	s.WhitelistVersion = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetWhitelistCount(v string) *ContinuousOtaPolicyResponse {
	s.WhitelistCount = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetDeletable(v bool) *ContinuousOtaPolicyResponse {
	s.Deletable = &v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetDeleteBlockedReasons(v []*string) *ContinuousOtaPolicyResponse {
	s.DeleteBlockedReasons = v
	return s
}

func (s *ContinuousOtaPolicyResponse) SetRules(v []*ContinuousOtaRuleResponse) *ContinuousOtaPolicyResponse {
	s.Rules = v
	return s
}

// kyt 凭证申请参数
type KytApplyParams struct {
	// 设备类型
	// example:
	//
	// tw_car
	DeviceType *string `json:"device_type,omitempty" xml:"device_type,omitempty"`
	// 凭证类型
	// example:
	//
	// mcu_dk_cred
	CredType *string `json:"cred_type,omitempty" xml:"cred_type,omitempty"`
	// 品牌
	// example:
	//
	// JL
	BrandId *string `json:"brand_id,omitempty" xml:"brand_id,omitempty" require:"true"`
	// 凭证内容
	// example:
	//
	// []
	GenerateCode *string `json:"generate_code,omitempty" xml:"generate_code,omitempty"`
	// 协议类型
	// example:
	//
	// ble
	ProtocolType *string `json:"protocol_type,omitempty" xml:"protocol_type,omitempty" require:"true"`
	// 无感参数
	// example:
	//
	// 1
	KeyLess *string `json:"key_less,omitempty" xml:"key_less,omitempty" require:"true"`
	// mac
	// example:
	//
	// F8:5F:56:F6:05:BC
	Mac *string `json:"mac,omitempty" xml:"mac,omitempty" require:"true"`
	// ble_name
	// example:
	//
	// ble_
	BleName *string `json:"ble_name,omitempty" xml:"ble_name,omitempty" require:"true"`
	// 通道
	// example:
	//
	// DT
	Channel *string `json:"channel,omitempty" xml:"channel,omitempty"`
}

func (s KytApplyParams) String() string {
	return tea.Prettify(s)
}

func (s KytApplyParams) GoString() string {
	return s.String()
}

func (s *KytApplyParams) SetDeviceType(v string) *KytApplyParams {
	s.DeviceType = &v
	return s
}

func (s *KytApplyParams) SetCredType(v string) *KytApplyParams {
	s.CredType = &v
	return s
}

func (s *KytApplyParams) SetBrandId(v string) *KytApplyParams {
	s.BrandId = &v
	return s
}

func (s *KytApplyParams) SetGenerateCode(v string) *KytApplyParams {
	s.GenerateCode = &v
	return s
}

func (s *KytApplyParams) SetProtocolType(v string) *KytApplyParams {
	s.ProtocolType = &v
	return s
}

func (s *KytApplyParams) SetKeyLess(v string) *KytApplyParams {
	s.KeyLess = &v
	return s
}

func (s *KytApplyParams) SetMac(v string) *KytApplyParams {
	s.Mac = &v
	return s
}

func (s *KytApplyParams) SetBleName(v string) *KytApplyParams {
	s.BleName = &v
	return s
}

func (s *KytApplyParams) SetChannel(v string) *KytApplyParams {
	s.Channel = &v
	return s
}

// 信物链证据基本组成结构体
type EvidenceBaseModel struct {
	// 业务数据
	// example:
	//
	// [{"content":"{业务数据}","label":"CRYPTO","timestamp":0}]
	BizData *string `json:"biz_data,omitempty" xml:"biz_data,omitempty"`
	// 证据哈希值
	// example:
	//
	// "证据哈希值"
	Hash *string `json:"hash,omitempty" xml:"hash,omitempty"`
	// 证据附属信息字段
	// example:
	//
	// "证据附属信息"
	MetaJson *string `json:"meta_json,omitempty" xml:"meta_json,omitempty"`
}

func (s EvidenceBaseModel) String() string {
	return tea.Prettify(s)
}

func (s EvidenceBaseModel) GoString() string {
	return s.String()
}

func (s *EvidenceBaseModel) SetBizData(v string) *EvidenceBaseModel {
	s.BizData = &v
	return s
}

func (s *EvidenceBaseModel) SetHash(v string) *EvidenceBaseModel {
	s.Hash = &v
	return s
}

func (s *EvidenceBaseModel) SetMetaJson(v string) *EvidenceBaseModel {
	s.MetaJson = &v
	return s
}

// 行程统计详情
type TripTraceView struct {
	// 开始时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	BeginTime *string `json:"begin_time,omitempty" xml:"begin_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 结束时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	EndTime *string `json:"end_time,omitempty" xml:"end_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 平均速度
	AvgSpeed *int64 `json:"avg_speed,omitempty" xml:"avg_speed,omitempty" require:"true"`
	// 最大速度
	MaxSpeed *int64 `json:"max_speed,omitempty" xml:"max_speed,omitempty" require:"true"`
	// 最后定位时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	LastLocationTime *string `json:"last_location_time,omitempty" xml:"last_location_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 最后定位地址
	// example:
	//
	// 河南省郑州市
	LastLocation *string `json:"last_location,omitempty" xml:"last_location,omitempty" require:"true"`
}

func (s TripTraceView) String() string {
	return tea.Prettify(s)
}

func (s TripTraceView) GoString() string {
	return s.String()
}

func (s *TripTraceView) SetBeginTime(v string) *TripTraceView {
	s.BeginTime = &v
	return s
}

func (s *TripTraceView) SetEndTime(v string) *TripTraceView {
	s.EndTime = &v
	return s
}

func (s *TripTraceView) SetAvgSpeed(v int64) *TripTraceView {
	s.AvgSpeed = &v
	return s
}

func (s *TripTraceView) SetMaxSpeed(v int64) *TripTraceView {
	s.MaxSpeed = &v
	return s
}

func (s *TripTraceView) SetLastLocationTime(v string) *TripTraceView {
	s.LastLocationTime = &v
	return s
}

func (s *TripTraceView) SetLastLocation(v string) *TripTraceView {
	s.LastLocation = &v
	return s
}

// 设备定位信息
type DeviceLocator struct {
	// 设备唯一标识定位方式：TUID / TRUST_DEVICE_ID / TRUST_PRODUCT_DEVICE
	// example:
	//
	// TUID
	LocatorType *string `json:"locator_type,omitempty" xml:"locator_type,omitempty" require:"true"`
	// EKYT 全局唯一设备 ID
	// example:
	//
	// FF9999995FF1020260610262F9D641B9
	Tuid *string `json:"tuid,omitempty" xml:"tuid,omitempty"`
	// 可信物联设备唯一标识
	// example:
	//
	// device_7470008018051342336
	TrustDeviceId *string `json:"trust_device_id,omitempty" xml:"trust_device_id,omitempty"`
	// 可信物联产品唯一标识
	// example:
	//
	// 5C7ku13XSCK1a7AKzR
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 设备名称
	// example:
	//
	// 863091061327685
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty"`
}

func (s DeviceLocator) String() string {
	return tea.Prettify(s)
}

func (s DeviceLocator) GoString() string {
	return s.String()
}

func (s *DeviceLocator) SetLocatorType(v string) *DeviceLocator {
	s.LocatorType = &v
	return s
}

func (s *DeviceLocator) SetTuid(v string) *DeviceLocator {
	s.Tuid = &v
	return s
}

func (s *DeviceLocator) SetTrustDeviceId(v string) *DeviceLocator {
	s.TrustDeviceId = &v
	return s
}

func (s *DeviceLocator) SetTrustProductKey(v string) *DeviceLocator {
	s.TrustProductKey = &v
	return s
}

func (s *DeviceLocator) SetDeviceName(v string) *DeviceLocator {
	s.DeviceName = &v
	return s
}

// 二维码识别响应结构体
type BaiQrcodeParseRespData struct {
	// 二维码内容
	// example:
	//
	// 1234567890
	CodeValue []*string `json:"code_value,omitempty" xml:"code_value,omitempty" require:"true" type:"Repeated"`
}

func (s BaiQrcodeParseRespData) String() string {
	return tea.Prettify(s)
}

func (s BaiQrcodeParseRespData) GoString() string {
	return s.String()
}

func (s *BaiQrcodeParseRespData) SetCodeValue(v []*string) *BaiQrcodeParseRespData {
	s.CodeValue = v
	return s
}

// License信息（I-0133）
type OpenApiLicenseItem struct {
	// 仅认证租户可见，不记日志
	// example:
	//
	// undefined
	LicenseCode *string `json:"license_code,omitempty" xml:"license_code,omitempty" require:"true"`
	// 枚举:INACTIVE,ACTIVE,EXPIRED
	// example:
	//
	// undefined
	ActivationState *string `json:"activation_state,omitempty" xml:"activation_state,omitempty" require:"true"`
	// example:
	//
	// undefined
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty" require:"true"`
	// 枚举:AGENT_REQUEST
	// example:
	//
	// undefined
	ResourceType *string `json:"resource_type,omitempty" xml:"resource_type,omitempty" require:"true"`
	// 枚举:QUOTA_POINT
	// example:
	//
	// undefined
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty" require:"true"`
	// example:
	//
	// undefined
	Used *int64 `json:"used,omitempty" xml:"used,omitempty" require:"true"`
	// total-used，保留负值
	// example:
	//
	// undefined
	Remaining *int64 `json:"remaining,omitempty" xml:"remaining,omitempty" require:"true"`
}

func (s OpenApiLicenseItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiLicenseItem) GoString() string {
	return s.String()
}

func (s *OpenApiLicenseItem) SetLicenseCode(v string) *OpenApiLicenseItem {
	s.LicenseCode = &v
	return s
}

func (s *OpenApiLicenseItem) SetActivationState(v string) *OpenApiLicenseItem {
	s.ActivationState = &v
	return s
}

func (s *OpenApiLicenseItem) SetDeviceId(v string) *OpenApiLicenseItem {
	s.DeviceId = &v
	return s
}

func (s *OpenApiLicenseItem) SetResourceType(v string) *OpenApiLicenseItem {
	s.ResourceType = &v
	return s
}

func (s *OpenApiLicenseItem) SetUnit(v string) *OpenApiLicenseItem {
	s.Unit = &v
	return s
}

func (s *OpenApiLicenseItem) SetUsed(v int64) *OpenApiLicenseItem {
	s.Used = &v
	return s
}

func (s *OpenApiLicenseItem) SetRemaining(v int64) *OpenApiLicenseItem {
	s.Remaining = &v
	return s
}

// 产品已绑定插件（I-0133）
type OpenApiBoundPluginInfo struct {
	// example:
	//
	// id_example
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
	// example:
	//
	// undefined
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// 枚举:OFFICIAL,CUSTOM
	// example:
	//
	// undefined
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
	// example:
	//
	// 测试产品
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// 示例说明
	Purpose *string `json:"purpose,omitempty" xml:"purpose,omitempty" require:"true"`
	// 插件公开参数JSON Schema，不含Header值；JSON对象字符串
	// example:
	//
	// undefined
	ParameterDefinitions *string `json:"parameter_definitions,omitempty" xml:"parameter_definitions,omitempty"`
	// 枚举:BOUND,PENDING
	// example:
	//
	// undefined
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// 枚举:NEXT_INTERACTION
	// example:
	//
	// undefined
	EffectiveFor *string `json:"effective_for,omitempty" xml:"effective_for,omitempty"`
}

func (s OpenApiBoundPluginInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiBoundPluginInfo) GoString() string {
	return s.String()
}

func (s *OpenApiBoundPluginInfo) SetPluginId(v string) *OpenApiBoundPluginInfo {
	s.PluginId = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetType(v string) *OpenApiBoundPluginInfo {
	s.Type = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetProvider(v string) *OpenApiBoundPluginInfo {
	s.Provider = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetName(v string) *OpenApiBoundPluginInfo {
	s.Name = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetPurpose(v string) *OpenApiBoundPluginInfo {
	s.Purpose = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetParameterDefinitions(v string) *OpenApiBoundPluginInfo {
	s.ParameterDefinitions = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetState(v string) *OpenApiBoundPluginInfo {
	s.State = &v
	return s
}

func (s *OpenApiBoundPluginInfo) SetEffectiveFor(v string) *OpenApiBoundPluginInfo {
	s.EffectiveFor = &v
	return s
}

// 标签流转上链返回txHash
type LabelChainResult struct {
	// 标签ID
	// example:
	//
	// 86F000001A51C02000000010
	LabelId *string `json:"label_id,omitempty" xml:"label_id,omitempty" require:"true"`
	// 业务资产ID，接入方自行定义
	// example:
	//
	// XXX
	AssetId *string `json:"asset_id,omitempty" xml:"asset_id,omitempty"`
	// 标签最近一次上链的txHash
	// example:
	//
	// 855e7ba37a0f227e384691e250f90bb2240adf11839016cf08506c9aa5c11cef
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 错误码
	// example:
	//
	// XXXX
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 错误信息
	// example:
	//
	// xxxxx
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty" require:"true"`
}

func (s LabelChainResult) String() string {
	return tea.Prettify(s)
}

func (s LabelChainResult) GoString() string {
	return s.String()
}

func (s *LabelChainResult) SetLabelId(v string) *LabelChainResult {
	s.LabelId = &v
	return s
}

func (s *LabelChainResult) SetAssetId(v string) *LabelChainResult {
	s.AssetId = &v
	return s
}

func (s *LabelChainResult) SetTxHash(v string) *LabelChainResult {
	s.TxHash = &v
	return s
}

func (s *LabelChainResult) SetErrorCode(v string) *LabelChainResult {
	s.ErrorCode = &v
	return s
}

func (s *LabelChainResult) SetErrorMsg(v string) *LabelChainResult {
	s.ErrorMsg = &v
	return s
}

// 可选音色项（I-0133）
type OpenApiVoiceInfo struct {
	// example:
	//
	// undefined
	VoiceId *string `json:"voice_id,omitempty" xml:"voice_id,omitempty" require:"true"`
	// example:
	//
	// undefined
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// undefined
	Languages []*string `json:"languages,omitempty" xml:"languages,omitempty" require:"true" type:"Repeated"`
	// 由实际TTS适配器能力产生；不支持的显式参数拒绝，不接受后静默丢弃；枚举:speed,pitch,volume
	// example:
	//
	// undefined
	SupportedFields []*string `json:"supported_fields,omitempty" xml:"supported_fields,omitempty" require:"true" type:"Repeated"`
}

func (s OpenApiVoiceInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiVoiceInfo) GoString() string {
	return s.String()
}

func (s *OpenApiVoiceInfo) SetVoiceId(v string) *OpenApiVoiceInfo {
	s.VoiceId = &v
	return s
}

func (s *OpenApiVoiceInfo) SetName(v string) *OpenApiVoiceInfo {
	s.Name = &v
	return s
}

func (s *OpenApiVoiceInfo) SetLanguages(v []*string) *OpenApiVoiceInfo {
	s.Languages = v
	return s
}

func (s *OpenApiVoiceInfo) SetSupportedFields(v []*string) *OpenApiVoiceInfo {
	s.SupportedFields = v
	return s
}

// 电脑型号信息
type ComputerInfo struct {
	// 颜色
	// example:
	//
	// 红色
	Colour *string `json:"colour,omitempty" xml:"colour,omitempty"`
	// 色值
	// example:
	//
	// #BA0F2F
	ColourNumber *string `json:"colour_number,omitempty" xml:"colour_number,omitempty"`
	// 电脑型号
	// example:
	//
	// X100
	ComputerModel *string `json:"computer_model,omitempty" xml:"computer_model,omitempty"`
	// 配置参数
	// example:
	//
	// {""}
	ConfigParam *string `json:"config_param,omitempty" xml:"config_param,omitempty"`
	// 显卡
	// example:
	//
	// GTX3080
	VideoCard *string `json:"video_card,omitempty" xml:"video_card,omitempty"`
	// 屏幕
	// example:
	//
	// 27
	ScreenSize *string `json:"screen_size,omitempty" xml:"screen_size,omitempty"`
	// 电脑CPU
	// example:
	//
	// i9
	Cpu *string `json:"cpu,omitempty" xml:"cpu,omitempty" require:"true"`
	// 电脑内存
	// example:
	//
	// 16GB
	Memory *string `json:"memory,omitempty" xml:"memory,omitempty" require:"true"`
	// 电脑硬盘
	// example:
	//
	// 500GB
	DiskSize *string `json:"disk_size,omitempty" xml:"disk_size,omitempty" require:"true"`
}

func (s ComputerInfo) String() string {
	return tea.Prettify(s)
}

func (s ComputerInfo) GoString() string {
	return s.String()
}

func (s *ComputerInfo) SetColour(v string) *ComputerInfo {
	s.Colour = &v
	return s
}

func (s *ComputerInfo) SetColourNumber(v string) *ComputerInfo {
	s.ColourNumber = &v
	return s
}

func (s *ComputerInfo) SetComputerModel(v string) *ComputerInfo {
	s.ComputerModel = &v
	return s
}

func (s *ComputerInfo) SetConfigParam(v string) *ComputerInfo {
	s.ConfigParam = &v
	return s
}

func (s *ComputerInfo) SetVideoCard(v string) *ComputerInfo {
	s.VideoCard = &v
	return s
}

func (s *ComputerInfo) SetScreenSize(v string) *ComputerInfo {
	s.ScreenSize = &v
	return s
}

func (s *ComputerInfo) SetCpu(v string) *ComputerInfo {
	s.Cpu = &v
	return s
}

func (s *ComputerInfo) SetMemory(v string) *ComputerInfo {
	s.Memory = &v
	return s
}

func (s *ComputerInfo) SetDiskSize(v string) *ComputerInfo {
	s.DiskSize = &v
	return s
}

// AI商品鉴定请求信息
type BaiGoodsComparisonReqData struct {
	// 品类
	// example:
	//
	// 奢侈品
	Category *string `json:"category,omitempty" xml:"category,omitempty" require:"true"`
	// 品牌
	// example:
	//
	// GUCCI
	Brand *string `json:"brand,omitempty" xml:"brand,omitempty" require:"true"`
	// 款式
	// example:
	//
	// Gucci Diana
	Style *string `json:"style,omitempty" xml:"style,omitempty" require:"true"`
	// 商品鉴定点列表
	GoodsPoints []*BaiGoodsPoint `json:"goods_points,omitempty" xml:"goods_points,omitempty" require:"true" type:"Repeated"`
	// 用户自定义字符串，系统不做处理，会在响应体中带回
	// example:
	//
	// state
	OutState *string `json:"out_state,omitempty" xml:"out_state,omitempty"`
}

func (s BaiGoodsComparisonReqData) String() string {
	return tea.Prettify(s)
}

func (s BaiGoodsComparisonReqData) GoString() string {
	return s.String()
}

func (s *BaiGoodsComparisonReqData) SetCategory(v string) *BaiGoodsComparisonReqData {
	s.Category = &v
	return s
}

func (s *BaiGoodsComparisonReqData) SetBrand(v string) *BaiGoodsComparisonReqData {
	s.Brand = &v
	return s
}

func (s *BaiGoodsComparisonReqData) SetStyle(v string) *BaiGoodsComparisonReqData {
	s.Style = &v
	return s
}

func (s *BaiGoodsComparisonReqData) SetGoodsPoints(v []*BaiGoodsPoint) *BaiGoodsComparisonReqData {
	s.GoodsPoints = v
	return s
}

func (s *BaiGoodsComparisonReqData) SetOutState(v string) *BaiGoodsComparisonReqData {
	s.OutState = &v
	return s
}

// iotbasic设备模型属性失败结果
type IotbasicDeviceModelAttributeFailInfo struct {
	// 型号
	// example:
	//
	// A2
	ModelValue *string `json:"model_value,omitempty" xml:"model_value,omitempty" require:"true"`
	// 规格列表 为空表示使用标准规格
	SpecsList []*string `json:"specs_list,omitempty" xml:"specs_list,omitempty" type:"Repeated"`
	// 失败code
	// example:
	//
	// code
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty" require:"true"`
	// 失败消息
	// example:
	//
	// message
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty" require:"true"`
}

func (s IotbasicDeviceModelAttributeFailInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDeviceModelAttributeFailInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDeviceModelAttributeFailInfo) SetModelValue(v string) *IotbasicDeviceModelAttributeFailInfo {
	s.ModelValue = &v
	return s
}

func (s *IotbasicDeviceModelAttributeFailInfo) SetSpecsList(v []*string) *IotbasicDeviceModelAttributeFailInfo {
	s.SpecsList = v
	return s
}

func (s *IotbasicDeviceModelAttributeFailInfo) SetErrorCode(v string) *IotbasicDeviceModelAttributeFailInfo {
	s.ErrorCode = &v
	return s
}

func (s *IotbasicDeviceModelAttributeFailInfo) SetErrorMessage(v string) *IotbasicDeviceModelAttributeFailInfo {
	s.ErrorMessage = &v
	return s
}

// 收集数据返回的上链结果
type SendCollectorResult struct {
	// 数据的链上哈希
	// example:
	//
	// 2c952456827828cdedad06afccef75a9f2c2840cbb6b0b659f653da1e5916cb2
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 原入参的数组索引
	// example:
	//
	// 0
	OriginalIndex *int64 `json:"original_index,omitempty" xml:"original_index,omitempty" require:"true"`
	// 失败数据对应的异常码，成功时该字段为空
	// example:
	//
	// params.invalid
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 异常信息
	// example:
	//
	// 可信设备与DEVICE-ID不匹配
	ErrorMsg *string `json:"error_msg,omitempty" xml:"error_msg,omitempty"`
	// 返回的扩展信息
	// example:
	//
	// {"assetId":"Q02GYQGAY5","labelId":"86F000001A51A01000003836"}
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
}

func (s SendCollectorResult) String() string {
	return tea.Prettify(s)
}

func (s SendCollectorResult) GoString() string {
	return s.String()
}

func (s *SendCollectorResult) SetTxHash(v string) *SendCollectorResult {
	s.TxHash = &v
	return s
}

func (s *SendCollectorResult) SetOriginalIndex(v int64) *SendCollectorResult {
	s.OriginalIndex = &v
	return s
}

func (s *SendCollectorResult) SetErrorCode(v string) *SendCollectorResult {
	s.ErrorCode = &v
	return s
}

func (s *SendCollectorResult) SetErrorMsg(v string) *SendCollectorResult {
	s.ErrorMsg = &v
	return s
}

func (s *SendCollectorResult) SetExtraInfo(v string) *SendCollectorResult {
	s.ExtraInfo = &v
	return s
}

// 指纹图片入库是否成功
type GoodsDigitalFingerprintRegisterResultData struct {
	// 指纹图片入库是否成功
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty" require:"true"`
	// 失败原因
	// example:
	//
	// describe
	Describe *string `json:"describe,omitempty" xml:"describe,omitempty"`
}

func (s GoodsDigitalFingerprintRegisterResultData) String() string {
	return tea.Prettify(s)
}

func (s GoodsDigitalFingerprintRegisterResultData) GoString() string {
	return s.String()
}

func (s *GoodsDigitalFingerprintRegisterResultData) SetSuccess(v bool) *GoodsDigitalFingerprintRegisterResultData {
	s.Success = &v
	return s
}

func (s *GoodsDigitalFingerprintRegisterResultData) SetDescribe(v string) *GoodsDigitalFingerprintRegisterResultData {
	s.Describe = &v
	return s
}

// 会话信息列表
type SessionInfo struct {
	// 会话名称
	// example:
	//
	// undefined
	SessionName *string `json:"session_name,omitempty" xml:"session_name,omitempty" require:"true"`
	// 会话id
	// example:
	//
	// undefined
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
}

func (s SessionInfo) String() string {
	return tea.Prettify(s)
}

func (s SessionInfo) GoString() string {
	return s.String()
}

func (s *SessionInfo) SetSessionName(v string) *SessionInfo {
	s.SessionName = &v
	return s
}

func (s *SessionInfo) SetSessionId(v string) *SessionInfo {
	s.SessionId = &v
	return s
}

// 租户项目创建请求结构体模型
type TenantProjectCreateReq struct {
	// 业务类型，默认空
	// example:
	//
	// null
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 可选的，项目关联的区块链类型，1/2/3代表存证/合约等类型
	// example:
	//
	// 1
	BlockchainType *int64 `json:"blockchain_type,omitempty" xml:"blockchain_type,omitempty"`
	// 可选的，项目关联的区块链uid
	// example:
	//
	// 1111111
	BlockchainUid *string `json:"blockchain_uid,omitempty" xml:"blockchain_uid,omitempty"`
	// 租户下唯一项目名称，用以标识项目聚合的存证等信息
	// example:
	//
	// "唯一项目名称"
	ProjectName *string `json:"project_name,omitempty" xml:"project_name,omitempty" require:"true"`
}

func (s TenantProjectCreateReq) String() string {
	return tea.Prettify(s)
}

func (s TenantProjectCreateReq) GoString() string {
	return s.String()
}

func (s *TenantProjectCreateReq) SetBizType(v string) *TenantProjectCreateReq {
	s.BizType = &v
	return s
}

func (s *TenantProjectCreateReq) SetBlockchainType(v int64) *TenantProjectCreateReq {
	s.BlockchainType = &v
	return s
}

func (s *TenantProjectCreateReq) SetBlockchainUid(v string) *TenantProjectCreateReq {
	s.BlockchainUid = &v
	return s
}

func (s *TenantProjectCreateReq) SetProjectName(v string) *TenantProjectCreateReq {
	s.ProjectName = &v
	return s
}

// 收集标签数据
type CollectLabelContent struct {
	// 链上设备ID
	// example:
	//
	// XXXXX
	ChainDeviceId *string `json:"chain_device_id,omitempty" xml:"chain_device_id,omitempty" require:"true"`
	// 1.设备端上报数据内容
	// 2.与设备上报的数据一致，服务端不可修改
	// 3.解析后需与DataModel匹配
	// 4.映射 Label 对象结构化存储
	// 5.转为JSON后如果是JSONObject 映射单个 Label
	// 6.转为JSON后如果是JSONArray 映射多个 Label
	// example:
	//
	// XXXXX
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// content的签名
	// 与设备上报的签名保持一致，服务端不可修改
	// example:
	//
	// XXXXX
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty" require:"true"`
	// 未经设备签名的附加数据JSON String
	// 注意：如果 content 批量解析 ，extraData也会批量复制融入解析后的content
	// example:
	//
	// XXXXX
	ExtraData *string `json:"extra_data,omitempty" xml:"extra_data,omitempty"`
}

func (s CollectLabelContent) String() string {
	return tea.Prettify(s)
}

func (s CollectLabelContent) GoString() string {
	return s.String()
}

func (s *CollectLabelContent) SetChainDeviceId(v string) *CollectLabelContent {
	s.ChainDeviceId = &v
	return s
}

func (s *CollectLabelContent) SetContent(v string) *CollectLabelContent {
	s.Content = &v
	return s
}

func (s *CollectLabelContent) SetSignature(v string) *CollectLabelContent {
	s.Signature = &v
	return s
}

func (s *CollectLabelContent) SetExtraData(v string) *CollectLabelContent {
	s.ExtraData = &v
	return s
}

// Session 视图对象
type AgentSessionVO struct {
	// 会话ID
	// example:
	//
	// 7468486322254688256
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 用户ID
	// example:
	//
	// 7468486322254688256
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 会话创建时间
	// example:
	//
	// 2026-06-24 21:32:59
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 会话修改时间
	// example:
	//
	// 2026-06-24 21:32:59
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 会话名称；会话进行中尚未命名时返回"当前会话"
	// example:
	//
	// 今天天气怎么样
	SessionName *string `json:"session_name,omitempty" xml:"session_name,omitempty"`
	// 会话主题，可能为空
	// example:
	//
	// 天气
	Topic *string `json:"topic,omitempty" xml:"topic,omitempty"`
}

func (s AgentSessionVO) String() string {
	return tea.Prettify(s)
}

func (s AgentSessionVO) GoString() string {
	return s.String()
}

func (s *AgentSessionVO) SetSessionId(v string) *AgentSessionVO {
	s.SessionId = &v
	return s
}

func (s *AgentSessionVO) SetUserId(v string) *AgentSessionVO {
	s.UserId = &v
	return s
}

func (s *AgentSessionVO) SetGmtCreate(v string) *AgentSessionVO {
	s.GmtCreate = &v
	return s
}

func (s *AgentSessionVO) SetGmtModified(v string) *AgentSessionVO {
	s.GmtModified = &v
	return s
}

func (s *AgentSessionVO) SetSessionName(v string) *AgentSessionVO {
	s.SessionName = &v
	return s
}

func (s *AgentSessionVO) SetTopic(v string) *AgentSessionVO {
	s.Topic = &v
	return s
}

// 数据上链成功结果数据
type DeviceCollectResult struct {
	// 上链数据采集ID
	// example:
	//
	// j8o12u38
	CollectId *string `json:"collect_id,omitempty" xml:"collect_id,omitempty" require:"true"`
	// 上链id
	// example:
	//
	// auit98
	AntchainId *string `json:"antchain_id,omitempty" xml:"antchain_id,omitempty"`
}

func (s DeviceCollectResult) String() string {
	return tea.Prettify(s)
}

func (s DeviceCollectResult) GoString() string {
	return s.String()
}

func (s *DeviceCollectResult) SetCollectId(v string) *DeviceCollectResult {
	s.CollectId = &v
	return s
}

func (s *DeviceCollectResult) SetAntchainId(v string) *DeviceCollectResult {
	s.AntchainId = &v
	return s
}

// 音频规格
type AudioSpec struct {
	// 容器，如 WAV
	// example:
	//
	// WAV
	Container *string `json:"container,omitempty" xml:"container,omitempty" require:"true"`
	// 编码，如 PCM_S16LE
	// example:
	//
	// PCM_S16LE
	Codec *string `json:"codec,omitempty" xml:"codec,omitempty" require:"true"`
	// 采样率，单位 Hz，如 16000
	// example:
	//
	// 16000
	SampleRate *int64 `json:"sample_rate,omitempty" xml:"sample_rate,omitempty" require:"true"`
	// 声道数，如 1
	// example:
	//
	// 1
	Channels *int64 `json:"channels,omitempty" xml:"channels,omitempty" require:"true"`
}

func (s AudioSpec) String() string {
	return tea.Prettify(s)
}

func (s AudioSpec) GoString() string {
	return s.String()
}

func (s *AudioSpec) SetContainer(v string) *AudioSpec {
	s.Container = &v
	return s
}

func (s *AudioSpec) SetCodec(v string) *AudioSpec {
	s.Codec = &v
	return s
}

func (s *AudioSpec) SetSampleRate(v int64) *AudioSpec {
	s.SampleRate = &v
	return s
}

func (s *AudioSpec) SetChannels(v int64) *AudioSpec {
	s.Channels = &v
	return s
}

// 代扣服务返回对象
type AntdigitalWithHoldResponse struct {
	// 网关返回码
	// example:
	//
	// 10000
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 网关返回码描述
	// example:
	//
	// Business Failed
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty" require:"true"`
	// 务返回码
	// example:
	//
	// ACQ.TRADE_HAS_SUCCESS
	SubCode *string `json:"sub_code,omitempty" xml:"sub_code,omitempty" require:"true"`
	// 业务返回码描述
	// example:
	//
	// 交易已被支付
	SubMsg *string `json:"sub_msg,omitempty" xml:"sub_msg,omitempty" require:"true"`
	// 结果返回内容
	// example:
	//
	// {__}
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// 响应签名
	// example:
	//
	// DZXh8eeTuAHoYE3w1J+POiPhfDxOYBfUNn1lkeT/V7P4zJdyojWEa6IZs6Hz0yDW5Cp/viufUb5I0/V5WENS3OYR8zRedqo6D+fUTdLHdc+EFyCkiQhBxIzgngPdPdfp1PIS7BdhhzrsZHbRqb7o4k3Dxc+AAnFauu4V6Zdwczo=
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty" require:"true"`
}

func (s AntdigitalWithHoldResponse) String() string {
	return tea.Prettify(s)
}

func (s AntdigitalWithHoldResponse) GoString() string {
	return s.String()
}

func (s *AntdigitalWithHoldResponse) SetCode(v string) *AntdigitalWithHoldResponse {
	s.Code = &v
	return s
}

func (s *AntdigitalWithHoldResponse) SetMsg(v string) *AntdigitalWithHoldResponse {
	s.Msg = &v
	return s
}

func (s *AntdigitalWithHoldResponse) SetSubCode(v string) *AntdigitalWithHoldResponse {
	s.SubCode = &v
	return s
}

func (s *AntdigitalWithHoldResponse) SetSubMsg(v string) *AntdigitalWithHoldResponse {
	s.SubMsg = &v
	return s
}

func (s *AntdigitalWithHoldResponse) SetData(v string) *AntdigitalWithHoldResponse {
	s.Data = &v
	return s
}

func (s *AntdigitalWithHoldResponse) SetSignature(v string) *AntdigitalWithHoldResponse {
	s.Signature = &v
	return s
}

// 上链数据结果集
type ChainModelResult struct {
	// 所属业务
	// example:
	//
	// XR_LEASE
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true"`
	// 资产类型
	// example:
	//
	// LOCK_RECORD
	DataScene *string `json:"data_scene,omitempty" xml:"data_scene,omitempty" require:"true"`
	// 资产id
	// example:
	//
	// 资产id
	AssetId *string `json:"asset_id,omitempty" xml:"asset_id,omitempty" require:"true"`
	// 资产数据内容json
	// example:
	//
	// {}
	AssetData *string `json:"asset_data,omitempty" xml:"asset_data,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// SDFJAG
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 上链时间
	// example:
	//
	// 2022-10-02 09:10:09
	TxTime *string `json:"tx_time,omitempty" xml:"tx_time,omitempty" require:"true"`
	// 业务ID
	// example:
	//
	// 业务ID
	BusinessId *string `json:"business_id,omitempty" xml:"business_id,omitempty" require:"true"`
	// 上链id
	// example:
	//
	// 123
	AntchainId *string `json:"antchain_id,omitempty" xml:"antchain_id,omitempty" require:"true"`
}

func (s ChainModelResult) String() string {
	return tea.Prettify(s)
}

func (s ChainModelResult) GoString() string {
	return s.String()
}

func (s *ChainModelResult) SetBizScene(v string) *ChainModelResult {
	s.BizScene = &v
	return s
}

func (s *ChainModelResult) SetDataScene(v string) *ChainModelResult {
	s.DataScene = &v
	return s
}

func (s *ChainModelResult) SetAssetId(v string) *ChainModelResult {
	s.AssetId = &v
	return s
}

func (s *ChainModelResult) SetAssetData(v string) *ChainModelResult {
	s.AssetData = &v
	return s
}

func (s *ChainModelResult) SetTenantId(v string) *ChainModelResult {
	s.TenantId = &v
	return s
}

func (s *ChainModelResult) SetTxTime(v string) *ChainModelResult {
	s.TxTime = &v
	return s
}

func (s *ChainModelResult) SetBusinessId(v string) *ChainModelResult {
	s.BusinessId = &v
	return s
}

func (s *ChainModelResult) SetAntchainId(v string) *ChainModelResult {
	s.AntchainId = &v
	return s
}

// 空间实体身份附加参数请求结构体，应用在注册/更新API的ThingExtraParams
type SpaceRegisterReqModel struct {
	// 面积 平方米单位*1e4
	// example:
	//
	// 10000
	Area *int64 `json:"area,omitempty" xml:"area,omitempty"`
	// 自定义业务类型，例如选择：危险品/非危险品/食品
	// example:
	//
	// "biz_type"
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 海拔 米单位*1e2
	// example:
	//
	// 0
	Elevation *int64 `json:"elevation,omitempty" xml:"elevation,omitempty"`
	// 高度 米单位*1e2
	// example:
	//
	// 123
	Height *int64 `json:"height,omitempty" xml:"height,omitempty"`
	// 纬度 度数单位*1e9
	// example:
	//
	// 0
	Latitude *int64 `json:"latitude,omitempty" xml:"latitude,omitempty"`
	// 经度 度数单位*1e9
	// example:
	//
	// 35000000000
	Longitude *int64 `json:"longitude,omitempty" xml:"longitude,omitempty"`
	// 自定义其他字段
	// example:
	//
	// "自定义"
	OtherInfo *string `json:"other_info,omitempty" xml:"other_info,omitempty"`
	// 父类型，在业务中自定义关联，例如仓位的父节点是仓库
	// example:
	//
	// “did:iot:xxxx”
	ParentDid *string `json:"parent_did,omitempty" xml:"parent_did,omitempty"`
	// 可填入符合w3c did定义的服务节点
	// example:
	//
	// "xxxx"
	ServiceEndpoint *string `json:"service_endpoint,omitempty" xml:"service_endpoint,omitempty"`
	// 空间状态，自定义
	// example:
	//
	// "IN_USE"
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 空间类型，例如冷藏/冷冻/通道/平面/立体
	// example:
	//
	// “平面“
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s SpaceRegisterReqModel) String() string {
	return tea.Prettify(s)
}

func (s SpaceRegisterReqModel) GoString() string {
	return s.String()
}

func (s *SpaceRegisterReqModel) SetArea(v int64) *SpaceRegisterReqModel {
	s.Area = &v
	return s
}

func (s *SpaceRegisterReqModel) SetBizType(v string) *SpaceRegisterReqModel {
	s.BizType = &v
	return s
}

func (s *SpaceRegisterReqModel) SetElevation(v int64) *SpaceRegisterReqModel {
	s.Elevation = &v
	return s
}

func (s *SpaceRegisterReqModel) SetHeight(v int64) *SpaceRegisterReqModel {
	s.Height = &v
	return s
}

func (s *SpaceRegisterReqModel) SetLatitude(v int64) *SpaceRegisterReqModel {
	s.Latitude = &v
	return s
}

func (s *SpaceRegisterReqModel) SetLongitude(v int64) *SpaceRegisterReqModel {
	s.Longitude = &v
	return s
}

func (s *SpaceRegisterReqModel) SetOtherInfo(v string) *SpaceRegisterReqModel {
	s.OtherInfo = &v
	return s
}

func (s *SpaceRegisterReqModel) SetParentDid(v string) *SpaceRegisterReqModel {
	s.ParentDid = &v
	return s
}

func (s *SpaceRegisterReqModel) SetServiceEndpoint(v string) *SpaceRegisterReqModel {
	s.ServiceEndpoint = &v
	return s
}

func (s *SpaceRegisterReqModel) SetStatus(v string) *SpaceRegisterReqModel {
	s.Status = &v
	return s
}

func (s *SpaceRegisterReqModel) SetType(v string) *SpaceRegisterReqModel {
	s.Type = &v
	return s
}

// 外围设备信息
type Peripheral struct {
	// 外围设备Id
	// example:
	//
	// 123
	PeripheralId *string `json:"peripheral_id,omitempty" xml:"peripheral_id,omitempty" require:"true"`
	// 数据模型id
	//
	// example:
	//
	// 123456
	PeripheralDataModelId *string `json:"peripheral_data_model_id,omitempty" xml:"peripheral_data_model_id,omitempty" require:"true"`
	// 场景码
	//
	// example:
	//
	// scene1
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 外围设备名称
	//
	// example:
	//
	// 锂电池1
	PeripheralName *string `json:"peripheral_name,omitempty" xml:"peripheral_name,omitempty"`
	// 厂商名称
	//
	// example:
	//
	// 宁德时代1
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty"`
	// 链上外围设备Id
	//
	// example:
	//
	// 123123
	ChainPeripheralId *string `json:"chain_peripheral_id,omitempty" xml:"chain_peripheral_id,omitempty" require:"true"`
	// 链上哈希
	// example:
	//
	// txhash123
	TxHash *string `json:"tx_hash,omitempty" xml:"tx_hash,omitempty" require:"true"`
	// 上链时间
	// example:
	//
	// 1605076751000
	TxTime *int64 `json:"tx_time,omitempty" xml:"tx_time,omitempty" require:"true"`
	// 设备类型编码，必填，对应资管平台中的设备类型
	//
	// 枚举值：
	//
	// 车辆 1000
	// 车辆 四轮车 1001
	// 车辆 四轮车 纯电四轮车 1002
	// 车辆 四轮车 混动四轮车 1003
	// 车辆 四轮车 燃油四轮车 1004
	// 车辆 两轮车 1011
	// 车辆 两轮车 两轮单车 1012
	// 车辆 两轮车 两轮助力车 1013
	//
	// 换电柜 2000
	// 换电柜 二轮车换电柜 2001
	//
	// 电池 3000
	// 电池 磷酸铁电池 3001
	// 电池 三元锂电池 3002
	//
	// 回收设备 4000
	//
	// 垃圾分类回收 4001
	//
	// 洗车机 5000
	// example:
	//
	// 3000
	DeviceTypeCode *int64 `json:"device_type_code,omitempty" xml:"device_type_code,omitempty" require:"true"`
	// 单价，单位分
	// example:
	//
	// 1000
	InitialPrice *int64 `json:"initial_price,omitempty" xml:"initial_price,omitempty" require:"true"`
	// 出厂时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	FactoryTime *string `json:"factory_time,omitempty" xml:"factory_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 投放时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	ReleaseTime *string `json:"release_time,omitempty" xml:"release_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s Peripheral) String() string {
	return tea.Prettify(s)
}

func (s Peripheral) GoString() string {
	return s.String()
}

func (s *Peripheral) SetPeripheralId(v string) *Peripheral {
	s.PeripheralId = &v
	return s
}

func (s *Peripheral) SetPeripheralDataModelId(v string) *Peripheral {
	s.PeripheralDataModelId = &v
	return s
}

func (s *Peripheral) SetScene(v string) *Peripheral {
	s.Scene = &v
	return s
}

func (s *Peripheral) SetPeripheralName(v string) *Peripheral {
	s.PeripheralName = &v
	return s
}

func (s *Peripheral) SetCorpName(v string) *Peripheral {
	s.CorpName = &v
	return s
}

func (s *Peripheral) SetChainPeripheralId(v string) *Peripheral {
	s.ChainPeripheralId = &v
	return s
}

func (s *Peripheral) SetTxHash(v string) *Peripheral {
	s.TxHash = &v
	return s
}

func (s *Peripheral) SetTxTime(v int64) *Peripheral {
	s.TxTime = &v
	return s
}

func (s *Peripheral) SetDeviceTypeCode(v int64) *Peripheral {
	s.DeviceTypeCode = &v
	return s
}

func (s *Peripheral) SetInitialPrice(v int64) *Peripheral {
	s.InitialPrice = &v
	return s
}

func (s *Peripheral) SetFactoryTime(v string) *Peripheral {
	s.FactoryTime = &v
	return s
}

func (s *Peripheral) SetReleaseTime(v string) *Peripheral {
	s.ReleaseTime = &v
	return s
}

// 订单计费数据
type OrderPushInfo struct {
	// 订单号
	// example:
	//
	// 208395
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 时间戳，取订单上链timestamp字段
	// example:
	//
	// 1665490037182
	OrderCollectTime *string `json:"order_collect_time,omitempty" xml:"order_collect_time,omitempty" require:"true"`
	// 订单总金额
	// example:
	//
	// 12000.37
	TotalAmount *string `json:"total_amount,omitempty" xml:"total_amount,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// 1
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s OrderPushInfo) String() string {
	return tea.Prettify(s)
}

func (s OrderPushInfo) GoString() string {
	return s.String()
}

func (s *OrderPushInfo) SetOrderId(v string) *OrderPushInfo {
	s.OrderId = &v
	return s
}

func (s *OrderPushInfo) SetOrderCollectTime(v string) *OrderPushInfo {
	s.OrderCollectTime = &v
	return s
}

func (s *OrderPushInfo) SetTotalAmount(v string) *OrderPushInfo {
	s.TotalAmount = &v
	return s
}

func (s *OrderPushInfo) SetTenantId(v string) *OrderPushInfo {
	s.TenantId = &v
	return s
}

// 订单同步成功列表
type DeviceOrderResult struct {
	// 上链id
	// example:
	//
	// amdfgs
	AntchainId *string `json:"antchain_id,omitempty" xml:"antchain_id,omitempty" require:"true"`
	// 订单id
	// example:
	//
	// 34
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s DeviceOrderResult) String() string {
	return tea.Prettify(s)
}

func (s DeviceOrderResult) GoString() string {
	return s.String()
}

func (s *DeviceOrderResult) SetAntchainId(v string) *DeviceOrderResult {
	s.AntchainId = &v
	return s
}

func (s *DeviceOrderResult) SetOrderId(v string) *DeviceOrderResult {
	s.OrderId = &v
	return s
}

// 物模型事件VO
type ThingModelEventVO struct {
	// 名称
	// example:
	//
	// 设备状态数据
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 物模型功能Id
	// example:
	//
	// 7067312861108285440
	FeatureId *string `json:"feature_id,omitempty" xml:"feature_id,omitempty" require:"true"`
	// 业务标识
	// example:
	//
	// LOCATION
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true"`
	// 事件属性列表
	// example:
	//
	// [...]
	EventProperties *string `json:"event_properties,omitempty" xml:"event_properties,omitempty" require:"true"`
}

func (s ThingModelEventVO) String() string {
	return tea.Prettify(s)
}

func (s ThingModelEventVO) GoString() string {
	return s.String()
}

func (s *ThingModelEventVO) SetName(v string) *ThingModelEventVO {
	s.Name = &v
	return s
}

func (s *ThingModelEventVO) SetFeatureId(v string) *ThingModelEventVO {
	s.FeatureId = &v
	return s
}

func (s *ThingModelEventVO) SetBizType(v string) *ThingModelEventVO {
	s.BizType = &v
	return s
}

func (s *ThingModelEventVO) SetEventProperties(v string) *ThingModelEventVO {
	s.EventProperties = &v
	return s
}

// 设备注册结果对象
type IotBasicDeviceRegisterResult struct {
	// 设备did
	// example:
	//
	// did:private:12dsadadadf
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 设备密钥
	// example:
	//
	// 12321321
	PrivateKey *string `json:"private_key,omitempty" xml:"private_key,omitempty" require:"true"`
	// 设备名称
	// example:
	//
	// test
	DeviceName *string `json:"device_name,omitempty" xml:"device_name,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// 12321321
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备认证密钥密文，需要下发安全认证SDK完成设备激活
	// example:
	//
	// 123
	SecKey *string `json:"sec_key,omitempty" xml:"sec_key,omitempty"`
	// 设备认证密钥状态
	// example:
	//
	// servicing
	ServiceStatus *string `json:"service_status,omitempty" xml:"service_status,omitempty"`
}

func (s IotBasicDeviceRegisterResult) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceRegisterResult) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceRegisterResult) SetDeviceDid(v string) *IotBasicDeviceRegisterResult {
	s.DeviceDid = &v
	return s
}

func (s *IotBasicDeviceRegisterResult) SetPrivateKey(v string) *IotBasicDeviceRegisterResult {
	s.PrivateKey = &v
	return s
}

func (s *IotBasicDeviceRegisterResult) SetDeviceName(v string) *IotBasicDeviceRegisterResult {
	s.DeviceName = &v
	return s
}

func (s *IotBasicDeviceRegisterResult) SetDeviceSn(v string) *IotBasicDeviceRegisterResult {
	s.DeviceSn = &v
	return s
}

func (s *IotBasicDeviceRegisterResult) SetSecKey(v string) *IotBasicDeviceRegisterResult {
	s.SecKey = &v
	return s
}

func (s *IotBasicDeviceRegisterResult) SetServiceStatus(v string) *IotBasicDeviceRegisterResult {
	s.ServiceStatus = &v
	return s
}

// 智能体云音乐歌曲
type AgentMusicSong struct {
	// 歌曲 ID
	// example:
	//
	// id123456
	SongId *string `json:"song_id,omitempty" xml:"song_id,omitempty"`
	// 歌名
	// example:
	//
	// 三只松鼠
	SongName *string `json:"song_name,omitempty" xml:"song_name,omitempty"`
	// 歌手（多歌手用 / 分隔）
	// example:
	//
	// 林君杰/周伦
	ArtistName *string `json:"artist_name,omitempty" xml:"artist_name,omitempty"`
	// 时长(ms)
	// example:
	//
	// 208888
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// 是否已添加红心
	// example:
	//
	// true
	IsLiked *bool `json:"is_liked,omitempty" xml:"is_liked,omitempty"`
	// 播放标记，取值范围：0=可播放 / 1=不可播放
	// example:
	//
	// 0
	PlayFlag *int64 `json:"play_flag,omitempty" xml:"play_flag,omitempty"`
	// VIP 播放标记，取值范围：0=免费（非 VIP 限制） / 1=VIP 专享
	// example:
	//
	// 0
	VipPlayFlag *int64 `json:"vip_play_flag,omitempty" xml:"vip_play_flag,omitempty"`
	// VIP 标记（0=否，1=是）
	// example:
	//
	// 0
	VipFlag *int64 `json:"vip_flag,omitempty" xml:"vip_flag,omitempty"`
	// 收费类型，取值范围：0=免费 / 1=VIP / 4=付费专辑 / 8=低质量免费
	// example:
	//
	// 0
	SongFee *int64 `json:"song_fee,omitempty" xml:"song_fee,omitempty"`
	// 封面 URL
	// example:
	//
	// http://p2.music.126.net/t8H-_P4uF567.jpg
	CoverImgUrl *string `json:"cover_img_url,omitempty" xml:"cover_img_url,omitempty"`
	// 可用音质 code 列表，取值范围：vividMusic=Audio Vivid / dolbyMusic=杜比 / skMusic=沉浸环绕声 / jyMasterMusic=超清母带 / jyEffectMusic=高清臻音 / hrMusic=Hi-Res / sqMusic=无损 / hmusic=极高 / mmusic=较高 / lmusic=标准
	// example:
	//
	// ["dolbyMusic","hrMusic"]
	Qualities []*string `json:"qualities,omitempty" xml:"qualities,omitempty" type:"Repeated"`
}

func (s AgentMusicSong) String() string {
	return tea.Prettify(s)
}

func (s AgentMusicSong) GoString() string {
	return s.String()
}

func (s *AgentMusicSong) SetSongId(v string) *AgentMusicSong {
	s.SongId = &v
	return s
}

func (s *AgentMusicSong) SetSongName(v string) *AgentMusicSong {
	s.SongName = &v
	return s
}

func (s *AgentMusicSong) SetArtistName(v string) *AgentMusicSong {
	s.ArtistName = &v
	return s
}

func (s *AgentMusicSong) SetDuration(v int64) *AgentMusicSong {
	s.Duration = &v
	return s
}

func (s *AgentMusicSong) SetIsLiked(v bool) *AgentMusicSong {
	s.IsLiked = &v
	return s
}

func (s *AgentMusicSong) SetPlayFlag(v int64) *AgentMusicSong {
	s.PlayFlag = &v
	return s
}

func (s *AgentMusicSong) SetVipPlayFlag(v int64) *AgentMusicSong {
	s.VipPlayFlag = &v
	return s
}

func (s *AgentMusicSong) SetVipFlag(v int64) *AgentMusicSong {
	s.VipFlag = &v
	return s
}

func (s *AgentMusicSong) SetSongFee(v int64) *AgentMusicSong {
	s.SongFee = &v
	return s
}

func (s *AgentMusicSong) SetCoverImgUrl(v string) *AgentMusicSong {
	s.CoverImgUrl = &v
	return s
}

func (s *AgentMusicSong) SetQualities(v []*string) *AgentMusicSong {
	s.Qualities = v
	return s
}

// 信物链实体身份注册请求结构体
type ThingsDidBaseRegisterRequest struct {
	// 信物链实体的所有者的分布式身份
	// example:
	//
	// "did:mychain:6c9f6cde4f63103d25ab1d9893242547a8518d8f51bff1a9da44e4f8537a9816"
	OwnerTenantDid *string `json:"owner_tenant_did,omitempty" xml:"owner_tenant_did,omitempty"`
	// 信物链实体的使用方的分布式身份列表
	// example:
	//
	// ["did:mychain:xxxx1","did:mychain:xxxx2"]
	UserDid []*string `json:"user_did,omitempty" xml:"user_did,omitempty" type:"Repeated"`
	// 信物链实体身份
	// DID_TYPE_DEVICE_ALIYUN: 阿里云设备
	// DID_TYPE_DEVICE_PEGASUS: 链机设备
	// DID_TYPE_DEVICE_MCU: MCU设备
	// DID_TYPE_DEVICE_INTEL: intel设备
	// DID_TYPE_DEVICE_DEVICE: 默认设备
	// ...
	// DID_TYPE_CORPORATE:  组织实体
	// DID_TYPE_WAREHOUSE：仓库实体
	// DID_TYPE_SPACE： 空间实体
	// example:
	//
	// "DID_TYPE_DEVICE_ALIYUN"
	ThingType *string `json:"thing_type,omitempty" xml:"thing_type,omitempty" require:"true"`
	// 原始id，租户内同一类型实体唯一
	// example:
	//
	// "aaaa123"
	ThingOriginId *string `json:"thing_origin_id,omitempty" xml:"thing_origin_id,omitempty" require:"true"`
	// 实体原始名称
	// example:
	//
	// "摄像头a11"
	ThingOriginName *string `json:"thing_origin_name,omitempty" xml:"thing_origin_name,omitempty" require:"true"`
	// 实体版本
	// example:
	//
	// "1.0.0"
	ThingVersion *string `json:"thing_version,omitempty" xml:"thing_version,omitempty" require:"true"`
	// 业务编码
	// example:
	//
	// null
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 信物链实体附加信息
	// 不同实体身份，有不同的json组织格式，参考另外技术文档
	// example:
	//
	// "附加信息"
	ThingExtraParams *string `json:"thing_extra_params,omitempty" xml:"thing_extra_params,omitempty"`
}

func (s ThingsDidBaseRegisterRequest) String() string {
	return tea.Prettify(s)
}

func (s ThingsDidBaseRegisterRequest) GoString() string {
	return s.String()
}

func (s *ThingsDidBaseRegisterRequest) SetOwnerTenantDid(v string) *ThingsDidBaseRegisterRequest {
	s.OwnerTenantDid = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetUserDid(v []*string) *ThingsDidBaseRegisterRequest {
	s.UserDid = v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetThingType(v string) *ThingsDidBaseRegisterRequest {
	s.ThingType = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetThingOriginId(v string) *ThingsDidBaseRegisterRequest {
	s.ThingOriginId = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetThingOriginName(v string) *ThingsDidBaseRegisterRequest {
	s.ThingOriginName = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetThingVersion(v string) *ThingsDidBaseRegisterRequest {
	s.ThingVersion = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetBizType(v string) *ThingsDidBaseRegisterRequest {
	s.BizType = &v
	return s
}

func (s *ThingsDidBaseRegisterRequest) SetThingExtraParams(v string) *ThingsDidBaseRegisterRequest {
	s.ThingExtraParams = &v
	return s
}

// 产线压测任务对象
type OnlinePressureTestTask struct {
	// DATE
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 修改时间
	//
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 产线场景码
	//
	// example:
	//
	// MAYI-0001
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 压测的目标设备可信信根设备的唯一标识，JSONArray字符串
	//
	// example:
	//
	// [ {"componentId": "864964060327592"} {"componentId": "864964060327592"} ]
	ComponentIdList *string `json:"component_id_list,omitempty" xml:"component_id_list,omitempty" require:"true"`
	// 客户侧的压测报告
	//
	// example:
	//
	// [ { "name":"流量消耗", "consumption":"100KB", "asExpected":true }, { "name":"功耗", "consumption":"25mA", "asExpected":true }, { "name":"OTA升级" "asExpected":true } ] }
	CustomerPtReport *string `json:"customer_pt_report,omitempty" xml:"customer_pt_report,omitempty"`
	// 压测开始时间
	//
	// example:
	//
	// 2018-10-10T10:10:00Z
	PtStartTime *string `json:"pt_start_time,omitempty" xml:"pt_start_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 压测结束时间
	//
	// example:
	//
	// 2018-10-10T10:10:00Z
	PtEndTime *string `json:"pt_end_time,omitempty" xml:"pt_end_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// RUNNING: 正在执行 SUCCESS : 测试通过 FAILED : 测试不通过
	//
	// example:
	//
	// RUNNING
	PtStatus *string `json:"pt_status,omitempty" xml:"pt_status,omitempty" require:"true"`
	// 关联SIT环境的工单ID
	//
	// example:
	//
	// 1122
	WorkOrderId *string `json:"work_order_id,omitempty" xml:"work_order_id,omitempty"`
	// 关联SIT环境的项目ID
	//
	// example:
	//
	// 11223344
	ProjectId *string `json:"project_id,omitempty" xml:"project_id,omitempty" require:"true"`
	// 产线压测任务ID
	// example:
	//
	// 11223344566
	PtTaskId *string `json:"pt_task_id,omitempty" xml:"pt_task_id,omitempty" require:"true"`
	// 压测不通过的原因
	// example:
	//
	// 数据验签失败
	FailureReason *string `json:"failure_reason,omitempty" xml:"failure_reason,omitempty" require:"true"`
	// 拓展信息
	// example:
	//
	// {...}
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
}

func (s OnlinePressureTestTask) String() string {
	return tea.Prettify(s)
}

func (s OnlinePressureTestTask) GoString() string {
	return s.String()
}

func (s *OnlinePressureTestTask) SetGmtCreate(v string) *OnlinePressureTestTask {
	s.GmtCreate = &v
	return s
}

func (s *OnlinePressureTestTask) SetGmtModified(v string) *OnlinePressureTestTask {
	s.GmtModified = &v
	return s
}

func (s *OnlinePressureTestTask) SetScene(v string) *OnlinePressureTestTask {
	s.Scene = &v
	return s
}

func (s *OnlinePressureTestTask) SetComponentIdList(v string) *OnlinePressureTestTask {
	s.ComponentIdList = &v
	return s
}

func (s *OnlinePressureTestTask) SetCustomerPtReport(v string) *OnlinePressureTestTask {
	s.CustomerPtReport = &v
	return s
}

func (s *OnlinePressureTestTask) SetPtStartTime(v string) *OnlinePressureTestTask {
	s.PtStartTime = &v
	return s
}

func (s *OnlinePressureTestTask) SetPtEndTime(v string) *OnlinePressureTestTask {
	s.PtEndTime = &v
	return s
}

func (s *OnlinePressureTestTask) SetPtStatus(v string) *OnlinePressureTestTask {
	s.PtStatus = &v
	return s
}

func (s *OnlinePressureTestTask) SetWorkOrderId(v string) *OnlinePressureTestTask {
	s.WorkOrderId = &v
	return s
}

func (s *OnlinePressureTestTask) SetProjectId(v string) *OnlinePressureTestTask {
	s.ProjectId = &v
	return s
}

func (s *OnlinePressureTestTask) SetPtTaskId(v string) *OnlinePressureTestTask {
	s.PtTaskId = &v
	return s
}

func (s *OnlinePressureTestTask) SetFailureReason(v string) *OnlinePressureTestTask {
	s.FailureReason = &v
	return s
}

func (s *OnlinePressureTestTask) SetExtraInfo(v string) *OnlinePressureTestTask {
	s.ExtraInfo = &v
	return s
}

// 客户对应设备
type CustomerDeviceItem struct {
	// id
	// example:
	//
	// 1
	Id *int64 `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// 租户id
	// example:
	//
	// tenant_id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 账号id
	// example:
	//
	// 账号id
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty" require:"true"`
	//  设备品类-型号-规格
	// example:
	//
	//  设备品类-型号-规格
	DeviceType *string `json:"device_type,omitempty" xml:"device_type,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// SN
	DeviceSn *string `json:"device_sn,omitempty" xml:"device_sn,omitempty" require:"true"`
	// 设备did
	// example:
	//
	// dasdf
	DeviceDid *string `json:"device_did,omitempty" xml:"device_did,omitempty" require:"true"`
	// 服务有效期
	// example:
	//
	// 服务有效期
	ValideTime *string `json:"valide_time,omitempty" xml:"valide_time,omitempty" require:"true"`
	// 设备状态
	// example:
	//
	// INIT
	DeviceStatus *string `json:"device_status,omitempty" xml:"device_status,omitempty" require:"true"`
	// 服务状态
	// example:
	//
	// INIT
	ServiceStatus *string `json:"service_status,omitempty" xml:"service_status,omitempty" require:"true"`
	// 屏幕状态 开屏、锁屏
	// example:
	//
	// 屏幕状态
	ScreenStatus *string `json:"screen_status,omitempty" xml:"screen_status,omitempty"`
}

func (s CustomerDeviceItem) String() string {
	return tea.Prettify(s)
}

func (s CustomerDeviceItem) GoString() string {
	return s.String()
}

func (s *CustomerDeviceItem) SetId(v int64) *CustomerDeviceItem {
	s.Id = &v
	return s
}

func (s *CustomerDeviceItem) SetTenantId(v string) *CustomerDeviceItem {
	s.TenantId = &v
	return s
}

func (s *CustomerDeviceItem) SetAccountId(v string) *CustomerDeviceItem {
	s.AccountId = &v
	return s
}

func (s *CustomerDeviceItem) SetDeviceType(v string) *CustomerDeviceItem {
	s.DeviceType = &v
	return s
}

func (s *CustomerDeviceItem) SetDeviceSn(v string) *CustomerDeviceItem {
	s.DeviceSn = &v
	return s
}

func (s *CustomerDeviceItem) SetDeviceDid(v string) *CustomerDeviceItem {
	s.DeviceDid = &v
	return s
}

func (s *CustomerDeviceItem) SetValideTime(v string) *CustomerDeviceItem {
	s.ValideTime = &v
	return s
}

func (s *CustomerDeviceItem) SetDeviceStatus(v string) *CustomerDeviceItem {
	s.DeviceStatus = &v
	return s
}

func (s *CustomerDeviceItem) SetServiceStatus(v string) *CustomerDeviceItem {
	s.ServiceStatus = &v
	return s
}

func (s *CustomerDeviceItem) SetScreenStatus(v string) *CustomerDeviceItem {
	s.ScreenStatus = &v
	return s
}

// 部标数据查询接口中返回的聚合统计指标结构体
type JtExtraData struct {
	// 查询的时间范围内的行驶总里程
	// example:
	//
	// 312
	DeltaMileage *int64 `json:"delta_mileage,omitempty" xml:"delta_mileage,omitempty" require:"true"`
	// 最大车速
	// example:
	//
	// 60
	MaxSpeed *int64 `json:"max_speed,omitempty" xml:"max_speed,omitempty" require:"true"`
	// 平均车速
	// example:
	//
	// 60
	AvgSpeed *int64 `json:"avg_speed,omitempty" xml:"avg_speed,omitempty" require:"true"`
}

func (s JtExtraData) String() string {
	return tea.Prettify(s)
}

func (s JtExtraData) GoString() string {
	return s.String()
}

func (s *JtExtraData) SetDeltaMileage(v int64) *JtExtraData {
	s.DeltaMileage = &v
	return s
}

func (s *JtExtraData) SetMaxSpeed(v int64) *JtExtraData {
	s.MaxSpeed = &v
	return s
}

func (s *JtExtraData) SetAvgSpeed(v int64) *JtExtraData {
	s.AvgSpeed = &v
	return s
}

// 知识库文档信息（I-0133 K10）
type OpenApiKbDocumentInfo struct {
	// 文档ID（K07 状态查询/K08 删除的入参）
	// example:
	//
	// undefined
	DocId *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
	// 文件名
	// example:
	//
	// undefined
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 文件类型（TXT/MD/JSON/CSV/XLSX/XLS/DOCX/DOC/PDF）
	// example:
	//
	// undefined
	FileType *string `json:"file_type,omitempty" xml:"file_type,omitempty"`
	// 文件大小（字节）
	// example:
	//
	// undefined
	FileSize *string `json:"file_size,omitempty" xml:"file_size,omitempty"`
	// 解析状态：PENDING/PROCESSING/COMPLETED/FAILED
	// example:
	//
	// undefined
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 解析失败原因（脱敏；仅 FAILED 时有值）
	// example:
	//
	// undefined
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
	// 解析任务ID（可能尚未分配）
	// example:
	//
	// undefined
	ParseTaskId *string `json:"parse_task_id,omitempty" xml:"parse_task_id,omitempty"`
	// 创建时间（ISO 8601 带时区）
	// example:
	//
	// undefined
	CreatedAt *string `json:"created_at,omitempty" xml:"created_at,omitempty" require:"true"`
}

func (s OpenApiKbDocumentInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiKbDocumentInfo) GoString() string {
	return s.String()
}

func (s *OpenApiKbDocumentInfo) SetDocId(v string) *OpenApiKbDocumentInfo {
	s.DocId = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetFileName(v string) *OpenApiKbDocumentInfo {
	s.FileName = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetFileType(v string) *OpenApiKbDocumentInfo {
	s.FileType = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetFileSize(v string) *OpenApiKbDocumentInfo {
	s.FileSize = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetStatus(v string) *OpenApiKbDocumentInfo {
	s.Status = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetErrorMessage(v string) *OpenApiKbDocumentInfo {
	s.ErrorMessage = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetParseTaskId(v string) *OpenApiKbDocumentInfo {
	s.ParseTaskId = &v
	return s
}

func (s *OpenApiKbDocumentInfo) SetCreatedAt(v string) *OpenApiKbDocumentInfo {
	s.CreatedAt = &v
	return s
}

// 按计费口径分组的小计；仅存在不同计费口径时返回
type TurnUsageBillingItem struct {
	// 计费项标识
	// example:
	//
	// undefined
	BillingItemId *string `json:"billing_item_id,omitempty" xml:"billing_item_id,omitempty" require:"true"`
	// 模型名
	// example:
	//
	// undefined
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// 该组汇总
	// example:
	//
	// undefined
	TotalUsage *TurnUsageTotal `json:"total_usage,omitempty" xml:"total_usage,omitempty" require:"true"`
}

func (s TurnUsageBillingItem) String() string {
	return tea.Prettify(s)
}

func (s TurnUsageBillingItem) GoString() string {
	return s.String()
}

func (s *TurnUsageBillingItem) SetBillingItemId(v string) *TurnUsageBillingItem {
	s.BillingItemId = &v
	return s
}

func (s *TurnUsageBillingItem) SetModel(v string) *TurnUsageBillingItem {
	s.Model = &v
	return s
}

func (s *TurnUsageBillingItem) SetTotalUsage(v *TurnUsageTotal) *TurnUsageBillingItem {
	s.TotalUsage = v
	return s
}

// 用户通行证创建详情
type XrUserTicketInfo struct {
	// xr通行证资源池名称
	// example:
	//
	// 资源池001
	XrTicketPoolName *string `json:"xr_ticket_pool_name,omitempty" xml:"xr_ticket_pool_name,omitempty" require:"true"`
	// 购买数量
	// example:
	//
	// 10
	Count *int64 `json:"count,omitempty" xml:"count,omitempty" require:"true"`
}

func (s XrUserTicketInfo) String() string {
	return tea.Prettify(s)
}

func (s XrUserTicketInfo) GoString() string {
	return s.String()
}

func (s *XrUserTicketInfo) SetXrTicketPoolName(v string) *XrUserTicketInfo {
	s.XrTicketPoolName = &v
	return s
}

func (s *XrUserTicketInfo) SetCount(v int64) *XrUserTicketInfo {
	s.Count = &v
	return s
}

// Skill项（I-0133）
type OpenApiSkillInfo struct {
	// example:
	//
	// undefined
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// undefined
	Description *string `json:"description,omitempty" xml:"description,omitempty" require:"true"`
}

func (s OpenApiSkillInfo) String() string {
	return tea.Prettify(s)
}

func (s OpenApiSkillInfo) GoString() string {
	return s.String()
}

func (s *OpenApiSkillInfo) SetName(v string) *OpenApiSkillInfo {
	s.Name = &v
	return s
}

func (s *OpenApiSkillInfo) SetDescription(v string) *OpenApiSkillInfo {
	s.Description = &v
	return s
}

// 组织请求注册更新结构体，应用在注册/更新API的ThingExtraParams
type CorporateReqModel struct {
	// 组织地址
	// example:
	//
	// xxxxx
	Address *string `json:"address,omitempty" xml:"address,omitempty"`
	// 运营地址
	// example:
	//
	// ""
	BusinessAddress *string `json:"business_address,omitempty" xml:"business_address,omitempty"`
	// 经营类目
	// example:
	//
	// ""
	BusinessScope *string `json:"business_scope,omitempty" xml:"business_scope,omitempty"`
	// 注册时间，字符串类型
	// example:
	//
	// "注册时间"
	CertifyDate *string `json:"certify_date,omitempty" xml:"certify_date,omitempty"`
	// 营业执照有效期，字符串
	// example:
	//
	// ""
	LicenceExpireDate *string `json:"licence_expire_date,omitempty" xml:"licence_expire_date,omitempty"`
	// 国家
	// example:
	//
	// CN
	Nation *string `json:"nation,omitempty" xml:"nation,omitempty"`
	// 组织类型
	// example:
	//
	// LimitedCompany
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CorporateReqModel) String() string {
	return tea.Prettify(s)
}

func (s CorporateReqModel) GoString() string {
	return s.String()
}

func (s *CorporateReqModel) SetAddress(v string) *CorporateReqModel {
	s.Address = &v
	return s
}

func (s *CorporateReqModel) SetBusinessAddress(v string) *CorporateReqModel {
	s.BusinessAddress = &v
	return s
}

func (s *CorporateReqModel) SetBusinessScope(v string) *CorporateReqModel {
	s.BusinessScope = &v
	return s
}

func (s *CorporateReqModel) SetCertifyDate(v string) *CorporateReqModel {
	s.CertifyDate = &v
	return s
}

func (s *CorporateReqModel) SetLicenceExpireDate(v string) *CorporateReqModel {
	s.LicenceExpireDate = &v
	return s
}

func (s *CorporateReqModel) SetNation(v string) *CorporateReqModel {
	s.Nation = &v
	return s
}

func (s *CorporateReqModel) SetType(v string) *CorporateReqModel {
	s.Type = &v
	return s
}

// 产品信息（I-0133）
type OpenApiProductItem struct {
	// example:
	//
	// id_example
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 产品业务云实例，非网关product_instance_id；由服务端按认证租户和productKey映射
	// example:
	//
	// business_instance_example
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// example:
	//
	// 测试产品
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// example:
	//
	// 示例说明
	Description *string `json:"description,omitempty" xml:"description,omitempty" require:"true"`
	// example:
	//
	// id_example
	CategoryId *string `json:"category_id,omitempty" xml:"category_id,omitempty" require:"true"`
	// example:
	//
	// undefined
	ServiceForm *string `json:"service_form,omitempty" xml:"service_form,omitempty" require:"true"`
	// 枚举:LICENSE,INSTANCE
	// example:
	//
	// LICENSE
	AuthorizationMode *string `json:"authorization_mode,omitempty" xml:"authorization_mode,omitempty" require:"true"`
	// example:
	//
	// undefined
	ActivationType *string `json:"activation_type,omitempty" xml:"activation_type,omitempty" require:"true"`
	// example:
	//
	// undefined
	NetworkMode *string `json:"network_mode,omitempty" xml:"network_mode,omitempty"`
	// example:
	//
	// undefined
	ExternalId *string `json:"external_id,omitempty" xml:"external_id,omitempty"`
	// example:
	//
	// undefined
	LongMemoryEnabled *bool `json:"long_memory_enabled,omitempty" xml:"long_memory_enabled,omitempty" require:"true"`
	// example:
	//
	// 2026-11-17T00:00:00+08:00
	CreatedAt *string `json:"created_at,omitempty" xml:"created_at,omitempty" require:"true"`
	// example:
	//
	// undefined
	DefaultTemplate *OpenApiTemplateInfo `json:"default_template,omitempty" xml:"default_template,omitempty" require:"true"`
	// example:
	//
	// undefined
	Plugins []*OpenApiPluginInfo `json:"plugins,omitempty" xml:"plugins,omitempty" require:"true" type:"Repeated"`
}

func (s OpenApiProductItem) String() string {
	return tea.Prettify(s)
}

func (s OpenApiProductItem) GoString() string {
	return s.String()
}

func (s *OpenApiProductItem) SetProductKey(v string) *OpenApiProductItem {
	s.ProductKey = &v
	return s
}

func (s *OpenApiProductItem) SetInstanceId(v string) *OpenApiProductItem {
	s.InstanceId = &v
	return s
}

func (s *OpenApiProductItem) SetName(v string) *OpenApiProductItem {
	s.Name = &v
	return s
}

func (s *OpenApiProductItem) SetDescription(v string) *OpenApiProductItem {
	s.Description = &v
	return s
}

func (s *OpenApiProductItem) SetCategoryId(v string) *OpenApiProductItem {
	s.CategoryId = &v
	return s
}

func (s *OpenApiProductItem) SetServiceForm(v string) *OpenApiProductItem {
	s.ServiceForm = &v
	return s
}

func (s *OpenApiProductItem) SetAuthorizationMode(v string) *OpenApiProductItem {
	s.AuthorizationMode = &v
	return s
}

func (s *OpenApiProductItem) SetActivationType(v string) *OpenApiProductItem {
	s.ActivationType = &v
	return s
}

func (s *OpenApiProductItem) SetNetworkMode(v string) *OpenApiProductItem {
	s.NetworkMode = &v
	return s
}

func (s *OpenApiProductItem) SetExternalId(v string) *OpenApiProductItem {
	s.ExternalId = &v
	return s
}

func (s *OpenApiProductItem) SetLongMemoryEnabled(v bool) *OpenApiProductItem {
	s.LongMemoryEnabled = &v
	return s
}

func (s *OpenApiProductItem) SetCreatedAt(v string) *OpenApiProductItem {
	s.CreatedAt = &v
	return s
}

func (s *OpenApiProductItem) SetDefaultTemplate(v *OpenApiTemplateInfo) *OpenApiProductItem {
	s.DefaultTemplate = v
	return s
}

func (s *OpenApiProductItem) SetPlugins(v []*OpenApiPluginInfo) *OpenApiProductItem {
	s.Plugins = v
	return s
}

// OTA升级包模块响应
type OTAModuleResponse struct {
	// 主键id
	// example:
	//
	// 636804107650338816
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 租户id
	// example:
	//
	// POPVPRVV
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 可信物联唯一产品标识
	// example:
	//
	// B7uwSpw2dAaxhZ8nJt
	TrustProductKey *string `json:"trust_product_key,omitempty" xml:"trust_product_key,omitempty"`
	// 产品名称
	// example:
	//
	// 产品名称
	ProductName *string `json:"product_name,omitempty" xml:"product_name,omitempty"`
	// 模块名称
	// example:
	//
	// CAT1_OTA
	ModuleName *string `json:"module_name,omitempty" xml:"module_name,omitempty"`
	// 模块别名
	// example:
	//
	// 模块别名
	AliasName *string `json:"alias_name,omitempty" xml:"alias_name,omitempty"`
	// 模块描述
	// example:
	//
	// 模块描述
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// KYT模块唯一标识
	// example:
	//
	// 2bace9c5bdd54b2781a5d325055ada57
	Mid *string `json:"mid,omitempty" xml:"mid,omitempty"`
	// 创建时间
	// example:
	//
	// 1773998631000
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 更新时间
	// example:
	//
	// 1773998631000
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s OTAModuleResponse) String() string {
	return tea.Prettify(s)
}

func (s OTAModuleResponse) GoString() string {
	return s.String()
}

func (s *OTAModuleResponse) SetId(v string) *OTAModuleResponse {
	s.Id = &v
	return s
}

func (s *OTAModuleResponse) SetTenantId(v string) *OTAModuleResponse {
	s.TenantId = &v
	return s
}

func (s *OTAModuleResponse) SetTrustProductKey(v string) *OTAModuleResponse {
	s.TrustProductKey = &v
	return s
}

func (s *OTAModuleResponse) SetProductName(v string) *OTAModuleResponse {
	s.ProductName = &v
	return s
}

func (s *OTAModuleResponse) SetModuleName(v string) *OTAModuleResponse {
	s.ModuleName = &v
	return s
}

func (s *OTAModuleResponse) SetAliasName(v string) *OTAModuleResponse {
	s.AliasName = &v
	return s
}

func (s *OTAModuleResponse) SetDescription(v string) *OTAModuleResponse {
	s.Description = &v
	return s
}

func (s *OTAModuleResponse) SetMid(v string) *OTAModuleResponse {
	s.Mid = &v
	return s
}

func (s *OTAModuleResponse) SetGmtCreate(v string) *OTAModuleResponse {
	s.GmtCreate = &v
	return s
}

func (s *OTAModuleResponse) SetGmtModified(v string) *OTAModuleResponse {
	s.GmtModified = &v
	return s
}

// iotbasic数控设备信息（不包含出库信息）
type IotbasicDigitalKeyDeviceNoShipInfo struct {
	// 设备id
	// example:
	//
	// 125839
	Devid *string `json:"devid,omitempty" xml:"devid,omitempty" require:"true"`
	// 设备sn
	// example:
	//
	// 9726001010008SC30N96
	Sn *string `json:"sn,omitempty" xml:"sn,omitempty" require:"true"`
	// ccid
	// example:
	//
	// 898602B1191870002179
	Ccid *string `json:"ccid,omitempty" xml:"ccid,omitempty" require:"true"`
	// imei
	// example:
	//
	// 866311069827503
	Imei *string `json:"imei,omitempty" xml:"imei,omitempty" require:"true"`
	// tbox固件版本号(16进制)
	// example:
	//
	// 80000109
	Ver *string `json:"ver,omitempty" xml:"ver,omitempty" require:"true"`
	// PEPS系统固件版本号(16进制)
	// example:
	//
	// 81070205
	PepsVer *string `json:"peps_ver,omitempty" xml:"peps_ver,omitempty" require:"true"`
	// 蓝牙固件版本号(16进制)
	// example:
	//
	// 80090204
	BleVer *string `json:"ble_ver,omitempty" xml:"ble_ver,omitempty" require:"true"`
}

func (s IotbasicDigitalKeyDeviceNoShipInfo) String() string {
	return tea.Prettify(s)
}

func (s IotbasicDigitalKeyDeviceNoShipInfo) GoString() string {
	return s.String()
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetDevid(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.Devid = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetSn(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.Sn = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetCcid(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.Ccid = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetImei(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.Imei = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetVer(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.Ver = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetPepsVer(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.PepsVer = &v
	return s
}

func (s *IotbasicDigitalKeyDeviceNoShipInfo) SetBleVer(v string) *IotbasicDigitalKeyDeviceNoShipInfo {
	s.BleVer = &v
	return s
}

// 事件数据
type EventData struct {
	// 数据内容
	// example:
	//
	// { "DEVICE-ID": "ABC123", "IMEI": "868331011992179", "HEART-BEAT-TIME": 1699053387008 }
	Content *string `json:"content,omitempty" xml:"content,omitempty" require:"true"`
	// 可信设备ID
	// example:
	//
	// 7213004826408435712
	TrustIotDeviceId *int64 `json:"trust_iot_device_id,omitempty" xml:"trust_iot_device_id,omitempty"`
	// 业务ID
	// example:
	//
	// 20240815
	BizId *string `json:"biz_id,omitempty" xml:"biz_id,omitempty"`
	// 设备数据签名
	// example:
	//
	// 8e084d95c5ac9198b01b9f6b8040b2daa35a3e2706a472295f52ec0966119383d7654eb2c1f67eb563194ab9d2197fcd8fcb5232308927e708257ebea8ce1cda
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
	// 设备数据间接上报时，服务端补充数据
	// example:
	//
	// {"PRICE":2.2,"NUMBER":3}
	ExtraData *string `json:"extra_data,omitempty" xml:"extra_data,omitempty"`
}

func (s EventData) String() string {
	return tea.Prettify(s)
}

func (s EventData) GoString() string {
	return s.String()
}

func (s *EventData) SetContent(v string) *EventData {
	s.Content = &v
	return s
}

func (s *EventData) SetTrustIotDeviceId(v int64) *EventData {
	s.TrustIotDeviceId = &v
	return s
}

func (s *EventData) SetBizId(v string) *EventData {
	s.BizId = &v
	return s
}

func (s *EventData) SetSignature(v string) *EventData {
	s.Signature = &v
	return s
}

func (s *EventData) SetExtraData(v string) *EventData {
	s.ExtraData = &v
	return s
}

// 设备规格信息体
type IotBasicDeviceSpecs struct {
	// 厂商编码
	// example:
	//
	// telpo
	CorpValue *string `json:"corp_value,omitempty" xml:"corp_value,omitempty" require:"true"`
	// 厂商名称
	// example:
	//
	// 天波
	CorpName *string `json:"corp_name,omitempty" xml:"corp_name,omitempty" require:"true"`
	// 型号名称
	// example:
	//
	// TPS1231
	ModelName *string `json:"model_name,omitempty" xml:"model_name,omitempty" require:"true"`
	// 型号编码
	// example:
	//
	// TPS123
	ModelValue *string `json:"model_value,omitempty" xml:"model_value,omitempty" require:"true"`
	// 防疫机
	// example:
	//
	// 设备品类名称
	CategoryName *string `json:"category_name,omitempty" xml:"category_name,omitempty" require:"true"`
	// 设备品类编码
	// example:
	//
	// antmic
	CategoryCode *string `json:"category_code,omitempty" xml:"category_code,omitempty" require:"true"`
	// 规格ID
	// example:
	//
	// 12321321
	SpecsId *int64 `json:"specs_id,omitempty" xml:"specs_id,omitempty" require:"true"`
	// 规格名称
	// example:
	//
	// 规格名称
	SpecsName *string `json:"specs_name,omitempty" xml:"specs_name,omitempty" require:"true"`
	// 规格编码
	// example:
	//
	// 规格编码
	SpecsValue *string `json:"specs_value,omitempty" xml:"specs_value,omitempty" require:"true"`
	// 规格参数
	// example:
	//
	// 规格参数
	SpecsParam *string `json:"specs_param,omitempty" xml:"specs_param,omitempty" require:"true"`
}

func (s IotBasicDeviceSpecs) String() string {
	return tea.Prettify(s)
}

func (s IotBasicDeviceSpecs) GoString() string {
	return s.String()
}

func (s *IotBasicDeviceSpecs) SetCorpValue(v string) *IotBasicDeviceSpecs {
	s.CorpValue = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetCorpName(v string) *IotBasicDeviceSpecs {
	s.CorpName = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetModelName(v string) *IotBasicDeviceSpecs {
	s.ModelName = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetModelValue(v string) *IotBasicDeviceSpecs {
	s.ModelValue = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetCategoryName(v string) *IotBasicDeviceSpecs {
	s.CategoryName = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetCategoryCode(v string) *IotBasicDeviceSpecs {
	s.CategoryCode = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetSpecsId(v int64) *IotBasicDeviceSpecs {
	s.SpecsId = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetSpecsName(v string) *IotBasicDeviceSpecs {
	s.SpecsName = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetSpecsValue(v string) *IotBasicDeviceSpecs {
	s.SpecsValue = &v
	return s
}

func (s *IotBasicDeviceSpecs) SetSpecsParam(v string) *IotBasicDeviceSpecs {
	s.SpecsParam = &v
	return s
}

// 订单批量同步单个请求体
type DeviceorderRequest struct {
	// 订单id
	// example:
	//
	// 20034932
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 支付状态
	// example:
	//
	// PAID,UNPAID,PAYMENT_FAILED
	OrderStatus *string `json:"order_status,omitempty" xml:"order_status,omitempty" require:"true"`
	// 商家唯一id
	// example:
	//
	// 30099234
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 设备订单元素集合
	OrderDeviceList []*IotBasicDeviceOrderItem `json:"order_device_list,omitempty" xml:"order_device_list,omitempty" require:"true" type:"Repeated"`
	// 订单总金额，精确到小数点后两位
	// example:
	//
	// 22220.98
	TotalAmount *string `json:"total_amount,omitempty" xml:"total_amount,omitempty" require:"true"`
}

func (s DeviceorderRequest) String() string {
	return tea.Prettify(s)
}

func (s DeviceorderRequest) GoString() string {
	return s.String()
}

func (s *DeviceorderRequest) SetOrderId(v string) *DeviceorderRequest {
	s.OrderId = &v
	return s
}

func (s *DeviceorderRequest) SetOrderStatus(v string) *DeviceorderRequest {
	s.OrderStatus = &v
	return s
}

func (s *DeviceorderRequest) SetMerchantId(v string) *DeviceorderRequest {
	s.MerchantId = &v
	return s
}

func (s *DeviceorderRequest) SetOrderDeviceList(v []*IotBasicDeviceOrderItem) *DeviceorderRequest {
	s.OrderDeviceList = v
	return s
}

func (s *DeviceorderRequest) SetTotalAmount(v string) *DeviceorderRequest {
	s.TotalAmount = &v
	return s
}

// 键值对
type XNameValuePair struct {
	// 键名
	// example:
	//
	// key
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 键值
	// example:
	//
	// value
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
}

func (s XNameValuePair) String() string {
	return tea.Prettify(s)
}

func (s XNameValuePair) GoString() string {
	return s.String()
}

func (s *XNameValuePair) SetName(v string) *XNameValuePair {
	s.Name = &v
	return s
}

func (s *XNameValuePair) SetValue(v string) *XNameValuePair {
	s.Value = &v
	return s
}

type QueryBlockchainBotIotagentUseridsRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 客户租户名
	TenantId  *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	PageIndex *int64  `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64  `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentUseridsRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentUseridsRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentUseridsRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentUseridsRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentUseridsRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsRequest) SetTenantId(v string) *QueryBlockchainBotIotagentUseridsRequest {
	s.TenantId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsRequest) SetPageIndex(v int64) *QueryBlockchainBotIotagentUseridsRequest {
	s.PageIndex = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsRequest) SetPageSize(v int64) *QueryBlockchainBotIotagentUseridsRequest {
	s.PageSize = &v
	return s
}

type QueryBlockchainBotIotagentUseridsResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64  `json:"total,omitempty" xml:"total,omitempty"`
	PageSize  *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	PageNum   *int64  `json:"page_num,omitempty" xml:"page_num,omitempty"`
	// user_id 列表
	Pages []*string `json:"pages,omitempty" xml:"pages,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotIotagentUseridsResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentUseridsResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentUseridsResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetResultCode(v string) *QueryBlockchainBotIotagentUseridsResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentUseridsResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetTotal(v int64) *QueryBlockchainBotIotagentUseridsResponse {
	s.Total = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetPageSize(v int64) *QueryBlockchainBotIotagentUseridsResponse {
	s.PageSize = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetPageNum(v int64) *QueryBlockchainBotIotagentUseridsResponse {
	s.PageNum = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridsResponse) SetPages(v []*string) *QueryBlockchainBotIotagentUseridsResponse {
	s.Pages = v
	return s
}

type TestBlockchainBotIotagentPluginRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	PluginId       *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
}

func (s TestBlockchainBotIotagentPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s TestBlockchainBotIotagentPluginRequest) GoString() string {
	return s.String()
}

func (s *TestBlockchainBotIotagentPluginRequest) SetAuthToken(v string) *TestBlockchainBotIotagentPluginRequest {
	s.AuthToken = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginRequest) SetProductInstanceId(v string) *TestBlockchainBotIotagentPluginRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginRequest) SetFileObject(v io.Reader) *TestBlockchainBotIotagentPluginRequest {
	s.FileObject = v
	return s
}

func (s *TestBlockchainBotIotagentPluginRequest) SetFileObjectName(v string) *TestBlockchainBotIotagentPluginRequest {
	s.FileObjectName = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginRequest) SetFileId(v string) *TestBlockchainBotIotagentPluginRequest {
	s.FileId = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginRequest) SetPluginId(v string) *TestBlockchainBotIotagentPluginRequest {
	s.PluginId = &v
	return s
}

type TestBlockchainBotIotagentPluginResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s TestBlockchainBotIotagentPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s TestBlockchainBotIotagentPluginResponse) GoString() string {
	return s.String()
}

func (s *TestBlockchainBotIotagentPluginResponse) SetReqMsgId(v string) *TestBlockchainBotIotagentPluginResponse {
	s.ReqMsgId = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginResponse) SetResultCode(v string) *TestBlockchainBotIotagentPluginResponse {
	s.ResultCode = &v
	return s
}

func (s *TestBlockchainBotIotagentPluginResponse) SetResultMsg(v string) *TestBlockchainBotIotagentPluginResponse {
	s.ResultMsg = &v
	return s
}

type QueryBlockchainBotIoaAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端ID，一般是设备MAC地址，若没有agentId时可传入client_id查询对应的agent_id
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
}

func (s QueryBlockchainBotIoaAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIoaAgentRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIoaAgentRequest) SetAuthToken(v string) *QueryBlockchainBotIoaAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentRequest) SetProductInstanceId(v string) *QueryBlockchainBotIoaAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentRequest) SetAgentId(v string) *QueryBlockchainBotIoaAgentRequest {
	s.AgentId = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentRequest) SetClientId(v string) *QueryBlockchainBotIoaAgentRequest {
	s.ClientId = &v
	return s
}

type QueryBlockchainBotIoaAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体信息视图对象
	AgentInfo *AgentInfoVO `json:"agent_info,omitempty" xml:"agent_info,omitempty"`
}

func (s QueryBlockchainBotIoaAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIoaAgentResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIoaAgentResponse) SetReqMsgId(v string) *QueryBlockchainBotIoaAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentResponse) SetResultCode(v string) *QueryBlockchainBotIoaAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentResponse) SetResultMsg(v string) *QueryBlockchainBotIoaAgentResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIoaAgentResponse) SetAgentInfo(v *AgentInfoVO) *QueryBlockchainBotIoaAgentResponse {
	s.AgentInfo = v
	return s
}

type SaveBlockchainBotIoaAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 智能体名称
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty"`
	// 语言Code
	LangCode *string `json:"lang_code,omitempty" xml:"lang_code,omitempty"`
	// 音色ID
	TtsVoiceId *string `json:"tts_voice_id,omitempty" xml:"tts_voice_id,omitempty"`
	// 系统提示词
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// 父模板智能体ID
	ParentTemplateAgentId *string `json:"parent_template_agent_id,omitempty" xml:"parent_template_agent_id,omitempty"`
}

func (s SaveBlockchainBotIoaAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s SaveBlockchainBotIoaAgentRequest) GoString() string {
	return s.String()
}

func (s *SaveBlockchainBotIoaAgentRequest) SetAuthToken(v string) *SaveBlockchainBotIoaAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetProductInstanceId(v string) *SaveBlockchainBotIoaAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetAgentId(v string) *SaveBlockchainBotIoaAgentRequest {
	s.AgentId = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetAgentName(v string) *SaveBlockchainBotIoaAgentRequest {
	s.AgentName = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetLangCode(v string) *SaveBlockchainBotIoaAgentRequest {
	s.LangCode = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetTtsVoiceId(v string) *SaveBlockchainBotIoaAgentRequest {
	s.TtsVoiceId = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetSystemPrompt(v string) *SaveBlockchainBotIoaAgentRequest {
	s.SystemPrompt = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentRequest) SetParentTemplateAgentId(v string) *SaveBlockchainBotIoaAgentRequest {
	s.ParentTemplateAgentId = &v
	return s
}

type SaveBlockchainBotIoaAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SaveBlockchainBotIoaAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s SaveBlockchainBotIoaAgentResponse) GoString() string {
	return s.String()
}

func (s *SaveBlockchainBotIoaAgentResponse) SetReqMsgId(v string) *SaveBlockchainBotIoaAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentResponse) SetResultCode(v string) *SaveBlockchainBotIoaAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *SaveBlockchainBotIoaAgentResponse) SetResultMsg(v string) *SaveBlockchainBotIoaAgentResponse {
	s.ResultMsg = &v
	return s
}

type QueryBlockchainBotIoaTemplatesRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 客户端ID（如MAC地址）
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIoaTemplatesRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIoaTemplatesRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIoaTemplatesRequest) SetAuthToken(v string) *QueryBlockchainBotIoaTemplatesRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesRequest) SetProductInstanceId(v string) *QueryBlockchainBotIoaTemplatesRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesRequest) SetAgentId(v string) *QueryBlockchainBotIoaTemplatesRequest {
	s.AgentId = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesRequest) SetClientId(v string) *QueryBlockchainBotIoaTemplatesRequest {
	s.ClientId = &v
	return s
}

type QueryBlockchainBotIoaTemplatesResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体模板 VO集合
	TemplateAgentList []*AgentInfoVO `json:"template_agent_list,omitempty" xml:"template_agent_list,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotIoaTemplatesResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIoaTemplatesResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIoaTemplatesResponse) SetReqMsgId(v string) *QueryBlockchainBotIoaTemplatesResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesResponse) SetResultCode(v string) *QueryBlockchainBotIoaTemplatesResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesResponse) SetResultMsg(v string) *QueryBlockchainBotIoaTemplatesResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIoaTemplatesResponse) SetTemplateAgentList(v []*AgentInfoVO) *QueryBlockchainBotIoaTemplatesResponse {
	s.TemplateAgentList = v
	return s
}

type QueryBlockchainBotAgentchatHistoryRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 页码
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 分页大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s QueryBlockchainBotAgentchatHistoryRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentchatHistoryRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentchatHistoryRequest) SetAuthToken(v string) *QueryBlockchainBotAgentchatHistoryRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryRequest) SetProductInstanceId(v string) *QueryBlockchainBotAgentchatHistoryRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryRequest) SetSessionId(v string) *QueryBlockchainBotAgentchatHistoryRequest {
	s.SessionId = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryRequest) SetPageIndex(v int64) *QueryBlockchainBotAgentchatHistoryRequest {
	s.PageIndex = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryRequest) SetPageSize(v int64) *QueryBlockchainBotAgentchatHistoryRequest {
	s.PageSize = &v
	return s
}

type QueryBlockchainBotAgentchatHistoryResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 分页结果总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 当前页码 （从第一页开始）
	PageNum *int64 `json:"page_num,omitempty" xml:"page_num,omitempty"`
	// 每页大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 总页数
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 对话内容集合
	List []*AiAgentChatHistoryBO `json:"list,omitempty" xml:"list,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotAgentchatHistoryResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentchatHistoryResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetReqMsgId(v string) *QueryBlockchainBotAgentchatHistoryResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetResultCode(v string) *QueryBlockchainBotAgentchatHistoryResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetResultMsg(v string) *QueryBlockchainBotAgentchatHistoryResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetTotal(v int64) *QueryBlockchainBotAgentchatHistoryResponse {
	s.Total = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetPageNum(v int64) *QueryBlockchainBotAgentchatHistoryResponse {
	s.PageNum = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetPageSize(v int64) *QueryBlockchainBotAgentchatHistoryResponse {
	s.PageSize = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetPages(v int64) *QueryBlockchainBotAgentchatHistoryResponse {
	s.Pages = &v
	return s
}

func (s *QueryBlockchainBotAgentchatHistoryResponse) SetList(v []*AiAgentChatHistoryBO) *QueryBlockchainBotAgentchatHistoryResponse {
	s.List = v
	return s
}

type QueryBlockchainBotAgentSessionsRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 客户端ID
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 页码
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 分页大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s QueryBlockchainBotAgentSessionsRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentSessionsRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetAuthToken(v string) *QueryBlockchainBotAgentSessionsRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetProductInstanceId(v string) *QueryBlockchainBotAgentSessionsRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetClientId(v string) *QueryBlockchainBotAgentSessionsRequest {
	s.ClientId = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetUserId(v string) *QueryBlockchainBotAgentSessionsRequest {
	s.UserId = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetPageIndex(v int64) *QueryBlockchainBotAgentSessionsRequest {
	s.PageIndex = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsRequest) SetPageSize(v int64) *QueryBlockchainBotAgentSessionsRequest {
	s.PageSize = &v
	return s
}

type QueryBlockchainBotAgentSessionsResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 分页结果总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 当前页码 （从第一页开始）
	PageNum *int64 `json:"page_num,omitempty" xml:"page_num,omitempty"`
	// 每页大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 总页数
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 会话集合
	List []*AgentSessionVO `json:"list,omitempty" xml:"list,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotAgentSessionsResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentSessionsResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetReqMsgId(v string) *QueryBlockchainBotAgentSessionsResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetResultCode(v string) *QueryBlockchainBotAgentSessionsResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetResultMsg(v string) *QueryBlockchainBotAgentSessionsResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetTotal(v int64) *QueryBlockchainBotAgentSessionsResponse {
	s.Total = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetPageNum(v int64) *QueryBlockchainBotAgentSessionsResponse {
	s.PageNum = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetPageSize(v int64) *QueryBlockchainBotAgentSessionsResponse {
	s.PageSize = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetPages(v int64) *QueryBlockchainBotAgentSessionsResponse {
	s.Pages = &v
	return s
}

func (s *QueryBlockchainBotAgentSessionsResponse) SetList(v []*AgentSessionVO) *QueryBlockchainBotAgentSessionsResponse {
	s.List = v
	return s
}

type QueryBlockchainBotIotagentAideviceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 保留字段，暂时不使用
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 客户租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentAideviceRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentAideviceRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentAideviceRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentAideviceRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentAideviceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceRequest) SetDeviceId(v string) *QueryBlockchainBotIotagentAideviceRequest {
	s.DeviceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceRequest) SetUserId(v string) *QueryBlockchainBotIotagentAideviceRequest {
	s.UserId = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceRequest) SetTenantId(v string) *QueryBlockchainBotIotagentAideviceRequest {
	s.TenantId = &v
	return s
}

type QueryBlockchainBotIotagentAideviceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	Status *int64  `json:"status,omitempty" xml:"status,omitempty"`
	// 客户租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
}

func (s QueryBlockchainBotIotagentAideviceResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentAideviceResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentAideviceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetResultCode(v string) *QueryBlockchainBotIotagentAideviceResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentAideviceResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetUserId(v string) *QueryBlockchainBotIotagentAideviceResponse {
	s.UserId = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetStatus(v int64) *QueryBlockchainBotIotagentAideviceResponse {
	s.Status = &v
	return s
}

func (s *QueryBlockchainBotIotagentAideviceResponse) SetTenantId(v string) *QueryBlockchainBotIotagentAideviceResponse {
	s.TenantId = &v
	return s
}

type QueryBlockchainBotIotagentThingmodelrangeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 设备ID，保留字段，暂不使用
	DeviceId  *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	FeatureId *string `json:"feature_id,omitempty" xml:"feature_id,omitempty" require:"true"`
	// 客户租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentThingmodelrangeRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentThingmodelrangeRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetUserId(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.UserId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetDeviceId(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.DeviceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetFeatureId(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.FeatureId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeRequest) SetTenantId(v string) *QueryBlockchainBotIotagentThingmodelrangeRequest {
	s.TenantId = &v
	return s
}

type QueryBlockchainBotIotagentThingmodelrangeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg        *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	HasData          *bool   `json:"has_data,omitempty" xml:"has_data,omitempty"`
	FirstReportTime  *string `json:"first_report_time,omitempty" xml:"first_report_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	LatestReportTime *string `json:"latest_report_time,omitempty" xml:"latest_report_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s QueryBlockchainBotIotagentThingmodelrangeResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentThingmodelrangeResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetResultCode(v string) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetHasData(v bool) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.HasData = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetFirstReportTime(v string) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.FirstReportTime = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodelrangeResponse) SetLatestReportTime(v string) *QueryBlockchainBotIotagentThingmodelrangeResponse {
	s.LatestReportTime = &v
	return s
}

type QueryBlockchainBotIotagentThingmodeldataRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	UserId            *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	FeatureId         *string `json:"feature_id,omitempty" xml:"feature_id,omitempty" require:"true"`
	DeviceId          *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	StartTime         *string `json:"start_time,omitempty" xml:"start_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	EndTime           *string `json:"end_time,omitempty" xml:"end_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentThingmodeldataRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentThingmodeldataRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetUserId(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.UserId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetFeatureId(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.FeatureId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetDeviceId(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.DeviceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetStartTime(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.StartTime = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetEndTime(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.EndTime = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetPageIndex(v int64) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.PageIndex = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetPageSize(v int64) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.PageSize = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataRequest) SetTenantId(v string) *QueryBlockchainBotIotagentThingmodeldataRequest {
	s.TenantId = &v
	return s
}

type QueryBlockchainBotIotagentThingmodeldataResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64  `json:"total,omitempty" xml:"total,omitempty"`
	PageNum   *int64  `json:"page_num,omitempty" xml:"page_num,omitempty"`
	PageSize  *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 总页数
	Pages *int64                   `json:"pages,omitempty" xml:"pages,omitempty"`
	List  []*AiAgentThingModelData `json:"list,omitempty" xml:"list,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotIotagentThingmodeldataResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentThingmodeldataResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetResultCode(v string) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetTotal(v int64) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.Total = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetPageNum(v int64) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.PageNum = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetPageSize(v int64) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.PageSize = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetPages(v int64) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.Pages = &v
	return s
}

func (s *QueryBlockchainBotIotagentThingmodeldataResponse) SetList(v []*AiAgentThingModelData) *QueryBlockchainBotIotagentThingmodeldataResponse {
	s.List = v
	return s
}

type GetsignurlBlockchainBotIotagentPlugincontractRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 插件ID，由蚂蚁侧提供
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 客户端ID，一般是设备 MAC 地址
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
}

func (s GetsignurlBlockchainBotIotagentPlugincontractRequest) String() string {
	return tea.Prettify(s)
}

func (s GetsignurlBlockchainBotIotagentPlugincontractRequest) GoString() string {
	return s.String()
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractRequest) SetAuthToken(v string) *GetsignurlBlockchainBotIotagentPlugincontractRequest {
	s.AuthToken = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractRequest) SetProductInstanceId(v string) *GetsignurlBlockchainBotIotagentPlugincontractRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractRequest) SetPluginId(v string) *GetsignurlBlockchainBotIotagentPlugincontractRequest {
	s.PluginId = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractRequest) SetClientId(v string) *GetsignurlBlockchainBotIotagentPlugincontractRequest {
	s.ClientId = &v
	return s
}

type GetsignurlBlockchainBotIotagentPlugincontractResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签约 URL
	SignUrl *string `json:"sign_url,omitempty" xml:"sign_url,omitempty"`
	// 签约URL过期时间
	ExpireTime *string `json:"expire_time,omitempty" xml:"expire_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s GetsignurlBlockchainBotIotagentPlugincontractResponse) String() string {
	return tea.Prettify(s)
}

func (s GetsignurlBlockchainBotIotagentPlugincontractResponse) GoString() string {
	return s.String()
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractResponse) SetReqMsgId(v string) *GetsignurlBlockchainBotIotagentPlugincontractResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractResponse) SetResultCode(v string) *GetsignurlBlockchainBotIotagentPlugincontractResponse {
	s.ResultCode = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractResponse) SetResultMsg(v string) *GetsignurlBlockchainBotIotagentPlugincontractResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractResponse) SetSignUrl(v string) *GetsignurlBlockchainBotIotagentPlugincontractResponse {
	s.SignUrl = &v
	return s
}

func (s *GetsignurlBlockchainBotIotagentPlugincontractResponse) SetExpireTime(v string) *GetsignurlBlockchainBotIotagentPlugincontractResponse {
	s.ExpireTime = &v
	return s
}

type QueryBlockchainBotIotagentPlugincontractRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 插件ID，由蚂蚁侧提供
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 客户端ID，一般是设备 MAC 地址
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentPlugincontractRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentPlugincontractRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentPlugincontractRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentPlugincontractRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentPlugincontractRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractRequest) SetPluginId(v string) *QueryBlockchainBotIotagentPlugincontractRequest {
	s.PluginId = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractRequest) SetClientId(v string) *QueryBlockchainBotIotagentPlugincontractRequest {
	s.ClientId = &v
	return s
}

type QueryBlockchainBotIotagentPlugincontractResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签约状态：SIGNED（已签约）/ UNSIGNED（未签约）/ SIGNING（签约中）
	ContractStatus *string `json:"contract_status,omitempty" xml:"contract_status,omitempty"`
}

func (s QueryBlockchainBotIotagentPlugincontractResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentPlugincontractResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentPlugincontractResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentPlugincontractResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractResponse) SetResultCode(v string) *QueryBlockchainBotIotagentPlugincontractResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentPlugincontractResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentPlugincontractResponse) SetContractStatus(v string) *QueryBlockchainBotIotagentPlugincontractResponse {
	s.ContractStatus = &v
	return s
}

type QueryBlockchainBotIotagentUseridRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户名
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 页码
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize  *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s QueryBlockchainBotIotagentUseridRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentUseridRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentUseridRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentUseridRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentUseridRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridRequest) SetTenantId(v string) *QueryBlockchainBotIotagentUseridRequest {
	s.TenantId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridRequest) SetPageIndex(v int64) *QueryBlockchainBotIotagentUseridRequest {
	s.PageIndex = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridRequest) SetPageSize(v int64) *QueryBlockchainBotIotagentUseridRequest {
	s.PageSize = &v
	return s
}

type QueryBlockchainBotIotagentUseridResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 对应租户名下的user_id
	UserIdList []*string `json:"user_id_list,omitempty" xml:"user_id_list,omitempty" type:"Repeated"`
	Total      *int64    `json:"total,omitempty" xml:"total,omitempty"`
	PageNum    *int64    `json:"page_num,omitempty" xml:"page_num,omitempty"`
	PageSize   *int64    `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s QueryBlockchainBotIotagentUseridResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentUseridResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentUseridResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetResultCode(v string) *QueryBlockchainBotIotagentUseridResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentUseridResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetUserIdList(v []*string) *QueryBlockchainBotIotagentUseridResponse {
	s.UserIdList = v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetTotal(v int64) *QueryBlockchainBotIotagentUseridResponse {
	s.Total = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetPageNum(v int64) *QueryBlockchainBotIotagentUseridResponse {
	s.PageNum = &v
	return s
}

func (s *QueryBlockchainBotIotagentUseridResponse) SetPageSize(v int64) *QueryBlockchainBotIotagentUseridResponse {
	s.PageSize = &v
	return s
}

type QueryBlockchainBotIotagentFeatureRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户名
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 要素项目ID
	AssetElementProjectId *string `json:"asset_element_project_id,omitempty" xml:"asset_element_project_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentFeatureRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentFeatureRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentFeatureRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentFeatureRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentFeatureRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureRequest) SetTenantId(v string) *QueryBlockchainBotIotagentFeatureRequest {
	s.TenantId = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureRequest) SetAssetElementProjectId(v string) *QueryBlockchainBotIotagentFeatureRequest {
	s.AssetElementProjectId = &v
	return s
}

type QueryBlockchainBotIotagentFeatureResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// ThingModelFeatureList
	Data []*ThingModelFeatureResponse `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
}

func (s QueryBlockchainBotIotagentFeatureResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentFeatureResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentFeatureResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentFeatureResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureResponse) SetResultCode(v string) *QueryBlockchainBotIotagentFeatureResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentFeatureResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentFeatureResponse) SetData(v []*ThingModelFeatureResponse) *QueryBlockchainBotIotagentFeatureResponse {
	s.Data = v
	return s
}

type CreateBlockchainBotIotagentAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体名称
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 实例Id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 系统提示词
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// 模型提供方
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 模型名称
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// sklil内容
	Skills []*SkillInfo `json:"skills,omitempty" xml:"skills,omitempty" type:"Repeated"`
	// mcp配置
	Mcps []*McpInfo `json:"mcps,omitempty" xml:"mcps,omitempty" type:"Repeated"`
}

func (s CreateBlockchainBotIotagentAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentAgentRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetAuthToken(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetAgentName(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.AgentName = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetInstanceId(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetSystemPrompt(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.SystemPrompt = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetModelProvider(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.ModelProvider = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetModelId(v string) *CreateBlockchainBotIotagentAgentRequest {
	s.ModelId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetSkills(v []*SkillInfo) *CreateBlockchainBotIotagentAgentRequest {
	s.Skills = v
	return s
}

func (s *CreateBlockchainBotIotagentAgentRequest) SetMcps(v []*McpInfo) *CreateBlockchainBotIotagentAgentRequest {
	s.Mcps = v
	return s
}

type CreateBlockchainBotIotagentAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// agentId
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
}

func (s CreateBlockchainBotIotagentAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentAgentResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentAgentResponse) SetReqMsgId(v string) *CreateBlockchainBotIotagentAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentResponse) SetResultCode(v string) *CreateBlockchainBotIotagentAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentResponse) SetResultMsg(v string) *CreateBlockchainBotIotagentAgentResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentResponse) SetAgentId(v string) *CreateBlockchainBotIotagentAgentResponse {
	s.AgentId = &v
	return s
}

type UpdateBlockchainBotIotagentAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体id
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 智能体名字
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 智能体提示词
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// 模型提供方
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 模型id
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// skill集合
	Skills []*SkillInfo `json:"skills,omitempty" xml:"skills,omitempty" require:"true" type:"Repeated"`
	// mcp配置
	Mcps []*McpInfo `json:"mcps,omitempty" xml:"mcps,omitempty" type:"Repeated"`
	// 实例id，不允许编辑
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotagentAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentAgentRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetAuthToken(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetAgentId(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.AgentId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetAgentName(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.AgentName = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetSystemPrompt(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.SystemPrompt = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetModelProvider(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.ModelProvider = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetModelId(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetSkills(v []*SkillInfo) *UpdateBlockchainBotIotagentAgentRequest {
	s.Skills = v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetMcps(v []*McpInfo) *UpdateBlockchainBotIotagentAgentRequest {
	s.Mcps = v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentRequest) SetInstanceId(v string) *UpdateBlockchainBotIotagentAgentRequest {
	s.InstanceId = &v
	return s
}

type UpdateBlockchainBotIotagentAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UpdateBlockchainBotIotagentAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentAgentResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentAgentResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotagentAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentResponse) SetResultCode(v string) *UpdateBlockchainBotIotagentAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentResponse) SetResultMsg(v string) *UpdateBlockchainBotIotagentAgentResponse {
	s.ResultMsg = &v
	return s
}

type DeleteBlockchainBotIotagentAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体Id
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotagentAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentAgentRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentAgentRequest) SetAuthToken(v string) *DeleteBlockchainBotIotagentAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotagentAgentRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotagentAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentAgentRequest) SetAgentId(v string) *DeleteBlockchainBotIotagentAgentRequest {
	s.AgentId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentAgentRequest) SetInstanceId(v string) *DeleteBlockchainBotIotagentAgentRequest {
	s.InstanceId = &v
	return s
}

type DeleteBlockchainBotIotagentAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s DeleteBlockchainBotIotagentAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentAgentResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentAgentResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotagentAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentAgentResponse) SetResultCode(v string) *DeleteBlockchainBotIotagentAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotagentAgentResponse) SetResultMsg(v string) *DeleteBlockchainBotIotagentAgentResponse {
	s.ResultMsg = &v
	return s
}

type ListBlockchainBotIotagentAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 当前页
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s ListBlockchainBotIotagentAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentAgentRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentAgentRequest) SetAuthToken(v string) *ListBlockchainBotIotagentAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentRequest) SetProductInstanceId(v string) *ListBlockchainBotIotagentAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentRequest) SetInstanceId(v string) *ListBlockchainBotIotagentAgentRequest {
	s.InstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentRequest) SetPageIndex(v int64) *ListBlockchainBotIotagentAgentRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentRequest) SetPageSize(v int64) *ListBlockchainBotIotagentAgentRequest {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotagentAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体列表
	AgentInfoList []*AgentInfo `json:"agent_info_list,omitempty" xml:"agent_info_list,omitempty" type:"Repeated"`
	// 总页数
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 当前页
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListBlockchainBotIotagentAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentAgentResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentAgentResponse) SetReqMsgId(v string) *ListBlockchainBotIotagentAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetResultCode(v string) *ListBlockchainBotIotagentAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetResultMsg(v string) *ListBlockchainBotIotagentAgentResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetAgentInfoList(v []*AgentInfo) *ListBlockchainBotIotagentAgentResponse {
	s.AgentInfoList = v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetPages(v int64) *ListBlockchainBotIotagentAgentResponse {
	s.Pages = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetTotal(v int64) *ListBlockchainBotIotagentAgentResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetPageIndex(v int64) *ListBlockchainBotIotagentAgentResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentAgentResponse) SetPageSize(v int64) *ListBlockchainBotIotagentAgentResponse {
	s.PageSize = &v
	return s
}

type CreateBlockchainBotIotagentAgentteamRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 实例Id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 智能体名称
	AgentName *string `json:"agent_name,omitempty" xml:"agent_name,omitempty" require:"true"`
	// 系统提示词
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// 模型提供方
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 实例id
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// 子智能体ids
	SubAgents []*string `json:"sub_agents,omitempty" xml:"sub_agents,omitempty" require:"true" type:"Repeated"`
}

func (s CreateBlockchainBotIotagentAgentteamRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentAgentteamRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetAuthToken(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetInstanceId(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetAgentName(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.AgentName = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetSystemPrompt(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.SystemPrompt = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetModelProvider(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.ModelProvider = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetModelId(v string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.ModelId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamRequest) SetSubAgents(v []*string) *CreateBlockchainBotIotagentAgentteamRequest {
	s.SubAgents = v
	return s
}

type CreateBlockchainBotIotagentAgentteamResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
}

func (s CreateBlockchainBotIotagentAgentteamResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentAgentteamResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentAgentteamResponse) SetReqMsgId(v string) *CreateBlockchainBotIotagentAgentteamResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamResponse) SetResultCode(v string) *CreateBlockchainBotIotagentAgentteamResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamResponse) SetResultMsg(v string) *CreateBlockchainBotIotagentAgentteamResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotagentAgentteamResponse) SetAgentId(v string) *CreateBlockchainBotIotagentAgentteamResponse {
	s.AgentId = &v
	return s
}

type UpdateBlockchainBotIotagentAgentteamRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 系统提示词
	SystemPrompt *string `json:"system_prompt,omitempty" xml:"system_prompt,omitempty"`
	// 模型提供方
	ModelProvider *string `json:"model_provider,omitempty" xml:"model_provider,omitempty" require:"true"`
	// 模型
	ModelId *string `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	// 子智能体ids
	SubAgents []*string `json:"sub_agents,omitempty" xml:"sub_agents,omitempty" require:"true" type:"Repeated"`
}

func (s UpdateBlockchainBotIotagentAgentteamRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentAgentteamRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetAuthToken(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetAgentId(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.AgentId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetInstanceId(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetSystemPrompt(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.SystemPrompt = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetModelProvider(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.ModelProvider = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetModelId(v string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamRequest) SetSubAgents(v []*string) *UpdateBlockchainBotIotagentAgentteamRequest {
	s.SubAgents = v
	return s
}

type UpdateBlockchainBotIotagentAgentteamResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UpdateBlockchainBotIotagentAgentteamResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentAgentteamResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentAgentteamResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotagentAgentteamResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamResponse) SetResultCode(v string) *UpdateBlockchainBotIotagentAgentteamResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotagentAgentteamResponse) SetResultMsg(v string) *UpdateBlockchainBotIotagentAgentteamResponse {
	s.ResultMsg = &v
	return s
}

type DetailBlockchainBotIotagentAgentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体id
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
}

func (s DetailBlockchainBotIotagentAgentRequest) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotagentAgentRequest) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotagentAgentRequest) SetAuthToken(v string) *DetailBlockchainBotIotagentAgentRequest {
	s.AuthToken = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentRequest) SetProductInstanceId(v string) *DetailBlockchainBotIotagentAgentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentRequest) SetAgentId(v string) *DetailBlockchainBotIotagentAgentRequest {
	s.AgentId = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentRequest) SetInstanceId(v string) *DetailBlockchainBotIotagentAgentRequest {
	s.InstanceId = &v
	return s
}

type DetailBlockchainBotIotagentAgentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体详情
	AgentInfo *AgentInfo `json:"agent_info,omitempty" xml:"agent_info,omitempty"`
}

func (s DetailBlockchainBotIotagentAgentResponse) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotagentAgentResponse) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotagentAgentResponse) SetReqMsgId(v string) *DetailBlockchainBotIotagentAgentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentResponse) SetResultCode(v string) *DetailBlockchainBotIotagentAgentResponse {
	s.ResultCode = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentResponse) SetResultMsg(v string) *DetailBlockchainBotIotagentAgentResponse {
	s.ResultMsg = &v
	return s
}

func (s *DetailBlockchainBotIotagentAgentResponse) SetAgentInfo(v *AgentInfo) *DetailBlockchainBotIotagentAgentResponse {
	s.AgentInfo = v
	return s
}

type CreateBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；设备模式可省略，由 client_id 权威绑定解析唯一 Agent；存量模式保留必传；显式传入须与解析结果一致（I-0152）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 用户ID；可省略；设备模式未传时由服务端分配会话级匿名身份并保存；后续从 Session 继承（I-0152）
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 设备标识（如 MAC/IMEI）；设备模式主入口：按权威绑定解析 Agent/业务实例；存量模式为可选绑定校验（I-0152）
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 实例ID；设备绑定归属唯一时可省略，歧义时须补传；显式传入须与归属一致否则拒绝（I-0152）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
	// 客户端类型，可选；支持 DEFAULT_IOA_API（默认）、MOBILE_IOA_API（移动端 H5/App）、WEB_IOA_API（PC 网页端），不传默认走 DEFAULT_IOA_API
	ClientType *string `json:"client_type,omitempty" xml:"client_type,omitempty"`
}

func (s CreateBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetAgentId(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetUserId(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetClientId(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.ClientId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionRequest) SetClientType(v string) *CreateBlockchainBotIotagentSessionRequest {
	s.ClientType = &v
	return s
}

type CreateBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
}

func (s CreateBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *CreateBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionResponse) SetResultCode(v string) *CreateBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *CreateBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotagentSessionResponse) SetSessionId(v string) *CreateBlockchainBotIotagentSessionResponse {
	s.SessionId = &v
	return s
}

type RenameBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// session名称
	SessionName *string `json:"session_name,omitempty" xml:"session_name,omitempty" require:"true"`
	// session Id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 用户Id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
}

func (s RenameBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s RenameBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetAgentId(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetSessionName(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.SessionName = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetSessionId(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionRequest) SetUserId(v string) *RenameBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

type RenameBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RenameBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s RenameBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *RenameBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *RenameBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionResponse) SetResultCode(v string) *RenameBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *RenameBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *RenameBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

type DeleteBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 会话Id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// agentid
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 用户id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
}

func (s DeleteBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetSessionId(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetAgentId(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionRequest) SetUserId(v string) *DeleteBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

type DeleteBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s DeleteBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionResponse) SetResultCode(v string) *DeleteBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *DeleteBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

type HistoryBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
	// 用户id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 当前页面
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
}

func (s HistoryBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s HistoryBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetAgentId(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetSessionId(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetUserId(v string) *HistoryBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetPageSize(v int64) *HistoryBlockchainBotIotagentSessionRequest {
	s.PageSize = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionRequest) SetPageIndex(v int64) *HistoryBlockchainBotIotagentSessionRequest {
	s.PageIndex = &v
	return s
}

type HistoryBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话历史
	SessionList *string `json:"session_list,omitempty" xml:"session_list,omitempty"`
	// 总条数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 总页数
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 当前页
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s HistoryBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s HistoryBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *HistoryBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetResultCode(v string) *HistoryBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *HistoryBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetSessionList(v string) *HistoryBlockchainBotIotagentSessionResponse {
	s.SessionList = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetTotal(v int64) *HistoryBlockchainBotIotagentSessionResponse {
	s.Total = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetPages(v int64) *HistoryBlockchainBotIotagentSessionResponse {
	s.Pages = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetPageIndex(v int64) *HistoryBlockchainBotIotagentSessionResponse {
	s.PageIndex = &v
	return s
}

func (s *HistoryBlockchainBotIotagentSessionResponse) SetPageSize(v int64) *HistoryBlockchainBotIotagentSessionResponse {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；设备模式可省略（改传 client_id）；存量模式保留（I-0152）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 用户ID；仅作可选过滤，不作为授权依据（I-0152）
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 设备标识（如 MAC/IMEI）；设备维度查会话列表（I-0152）：返回该设备绑定的会话，不因改绑把历史归到新 Agent
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 实例ID；设备模式可省略；存量模式保留（I-0152）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
	// 会话更新时间筛选区间起点（毫秒时间戳，闭区间）；上游按日期加载时传当天 00:00:00.000；与 end_time 可只传其一，不传则该侧不限
	StartTime *int64 `json:"start_time,omitempty" xml:"start_time,omitempty"`
	// 会话更新时间筛选区间终点（毫秒时间戳，闭区间）；上游按日期加载时传当天 23:59:59.999；与 start_time 可只传其一，不传则该侧不限
	EndTime *int64 `json:"end_time,omitempty" xml:"end_time,omitempty"`
	// 当前页
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s ListBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *ListBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *ListBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetAgentId(v string) *ListBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetUserId(v string) *ListBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetClientId(v string) *ListBlockchainBotIotagentSessionRequest {
	s.ClientId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *ListBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetStartTime(v int64) *ListBlockchainBotIotagentSessionRequest {
	s.StartTime = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetEndTime(v int64) *ListBlockchainBotIotagentSessionRequest {
	s.EndTime = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetPageIndex(v int64) *ListBlockchainBotIotagentSessionRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionRequest) SetPageSize(v int64) *ListBlockchainBotIotagentSessionRequest {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// session 信息
	SessionList []*SessionInfo `json:"session_list,omitempty" xml:"session_list,omitempty" type:"Repeated"`
	// 总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 总页数
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 当前页面
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *ListBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetResultCode(v string) *ListBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *ListBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetSessionList(v []*SessionInfo) *ListBlockchainBotIotagentSessionResponse {
	s.SessionList = v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetTotal(v int64) *ListBlockchainBotIotagentSessionResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetPages(v int64) *ListBlockchainBotIotagentSessionResponse {
	s.Pages = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetPageIndex(v int64) *ListBlockchainBotIotagentSessionResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentSessionResponse) SetPageSize(v int64) *ListBlockchainBotIotagentSessionResponse {
	s.PageSize = &v
	return s
}

type ChatBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；已有会话可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152 设备会话身份继承）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 用户ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 会话类型；文本新建可省略，默认 text；不放宽非文本协议（I-0152）
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 问题（新建模式必填；携 resume 续接时互斥不传）
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// 附件
	AttachFiles []*FileInfo `json:"attach_files,omitempty" xml:"attach_files,omitempty" type:"Repeated"`
	// josn字符串
	ExtraParams *string `json:"extra_params,omitempty" xml:"extra_params,omitempty"`
	// 续接结构体 JSON（系分 §8.1.1）：{turnId 必填, afterSequence 可选, command 可选={type:DECIDE/ANSWER/CANCEL, expectedVersion, payload}}；payload 键 camelCase：DECIDE={interactionId,decision,scope} ANSWER={interactionId,answer} CANCEL={reason}
	Resume *string `json:"resume,omitempty" xml:"resume,omitempty"`
	// 用户侧模型选择（§8.1.2）：本地模型目录稳定键（如 dtmaas/deepseek-flash），独立顶层参数唯一入口；仅新建 Turn 可传，省略沿默认配置，空/非法值拒绝；不得经 extra_params 携带
	ModelKey *string `json:"model_key,omitempty" xml:"model_key,omitempty"`
	// 用户侧思考等级选择（§8.1.2）：受控选项，须为选中模型目录声明 supported_efforts 内取值（model.list 返回），非法值拒绝；仅新建 Turn 可传，不得经 extra_params 携带
	ReasoningEffort *string `json:"reasoning_effort,omitempty" xml:"reasoning_effort,omitempty"`
	// 客户端工具定义（I-0152 第十一键）：OpenAI 风格 function 工具定义的 JSON 数组字符串；仅新建 Turn 可传，携 resume 时不得携带；省略或 [] 保持原授权工具链；非空与原授权插件工具增量合并，不能关闭或替换原工具；与原工具重名拒绝；extra_params 内出现 tools 作为执行配置将被拒绝
	Tools *string `json:"tools,omitempty" xml:"tools,omitempty"`
}

func (s ChatBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s ChatBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetAgentId(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetSessionId(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetUserId(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetType(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.Type = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetQuery(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.Query = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetAttachFiles(v []*FileInfo) *ChatBlockchainBotIotagentSessionRequest {
	s.AttachFiles = v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetExtraParams(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.ExtraParams = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetResume(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.Resume = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetModelKey(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.ModelKey = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetReasoningEffort(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.ReasoningEffort = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionRequest) SetTools(v string) *ChatBlockchainBotIotagentSessionRequest {
	s.Tools = &v
	return s
}

type ChatBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回的json信息（SSE 帧流：CHAT_INIT/回放/命令收据/业务事件/stream_end）
	ChatCompletionObject *string `json:"chat_completion_object,omitempty" xml:"chat_completion_object,omitempty"`
}

func (s ChatBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s ChatBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *ChatBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *ChatBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionResponse) SetResultCode(v string) *ChatBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *ChatBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *ChatBlockchainBotIotagentSessionResponse) SetChatCompletionObject(v string) *ChatBlockchainBotIotagentSessionResponse {
	s.ChatCompletionObject = &v
	return s
}

type InterruptBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s InterruptBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s InterruptBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetAgentId(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetSessionId(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetUserId(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *InterruptBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

type InterruptBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s InterruptBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s InterruptBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *InterruptBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *InterruptBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionResponse) SetResultCode(v string) *InterruptBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *InterruptBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *InterruptBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

type PushBlockchainBotIotagentMessageRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 消息ID，用于幂等
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty" require:"true"`
	// 指令类型。消息播报用 AUDIO_BROADCAST；未来可扩展其他指令
	OperationType *string `json:"operation_type,omitempty" xml:"operation_type,omitempty" require:"true"`
	// 播报/指令文案
	Instruction *string `json:"instruction,omitempty" xml:"instruction,omitempty" require:"true"`
	// 已解析的设备身份（tenantId/agentId/clientType/clientId/sessionId），非aiotdatalink调用时，需传；
	// aiotdatalink调用时，不传。
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// 用户身份ID，source 没传时用，当aiotdatalink调用时必传
	OutUserId *string `json:"out_user_id,omitempty" xml:"out_user_id,omitempty"`
	// 用户身份类型，source没传时用，当aiotdatalink调用时必传
	// 取值范围：ALIPAY_UID->支付宝UID;
	OutUserType *string `json:"out_user_type,omitempty" xml:"out_user_type,omitempty"`
	// 业务扩展信息宽字段，值是有效的json。aiotdatalink调用时的AntFinanceAssistant业务消息字段（screenText/screenTip/messageType/generatedTime/contextId/contextExpireTime/priority 等）放这里
	ExtraInfo *string `json:"extra_info,omitempty" xml:"extra_info,omitempty"`
	// 最晚允许播放时间。超时消息不播报
	ExpireTime *string `json:"expire_time,omitempty" xml:"expire_time,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s PushBlockchainBotIotagentMessageRequest) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentMessageRequest) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentMessageRequest) SetAuthToken(v string) *PushBlockchainBotIotagentMessageRequest {
	s.AuthToken = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetProductInstanceId(v string) *PushBlockchainBotIotagentMessageRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetMessageId(v string) *PushBlockchainBotIotagentMessageRequest {
	s.MessageId = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetOperationType(v string) *PushBlockchainBotIotagentMessageRequest {
	s.OperationType = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetInstruction(v string) *PushBlockchainBotIotagentMessageRequest {
	s.Instruction = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetSource(v string) *PushBlockchainBotIotagentMessageRequest {
	s.Source = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetOutUserId(v string) *PushBlockchainBotIotagentMessageRequest {
	s.OutUserId = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetOutUserType(v string) *PushBlockchainBotIotagentMessageRequest {
	s.OutUserType = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetExtraInfo(v string) *PushBlockchainBotIotagentMessageRequest {
	s.ExtraInfo = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageRequest) SetExpireTime(v string) *PushBlockchainBotIotagentMessageRequest {
	s.ExpireTime = &v
	return s
}

type PushBlockchainBotIotagentMessageResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 受理标识，后续可通过该标识查询消息/指令推送进度
	ReceiptId *string `json:"receipt_id,omitempty" xml:"receipt_id,omitempty"`
}

func (s PushBlockchainBotIotagentMessageResponse) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentMessageResponse) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentMessageResponse) SetReqMsgId(v string) *PushBlockchainBotIotagentMessageResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageResponse) SetResultCode(v string) *PushBlockchainBotIotagentMessageResponse {
	s.ResultCode = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageResponse) SetResultMsg(v string) *PushBlockchainBotIotagentMessageResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushBlockchainBotIotagentMessageResponse) SetReceiptId(v string) *PushBlockchainBotIotagentMessageResponse {
	s.ReceiptId = &v
	return s
}

type QuerypushstatusBlockchainBotIotagentMessageRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// push接口返回的受理标识，与message_id至少填一个
	ReceiptId *string `json:"receipt_id,omitempty" xml:"receipt_id,omitempty"`
	// 消息ID，与receipt_id至少填一个
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
}

func (s QuerypushstatusBlockchainBotIotagentMessageRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerypushstatusBlockchainBotIotagentMessageRequest) GoString() string {
	return s.String()
}

func (s *QuerypushstatusBlockchainBotIotagentMessageRequest) SetAuthToken(v string) *QuerypushstatusBlockchainBotIotagentMessageRequest {
	s.AuthToken = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageRequest) SetProductInstanceId(v string) *QuerypushstatusBlockchainBotIotagentMessageRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageRequest) SetReceiptId(v string) *QuerypushstatusBlockchainBotIotagentMessageRequest {
	s.ReceiptId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageRequest) SetMessageId(v string) *QuerypushstatusBlockchainBotIotagentMessageRequest {
	s.MessageId = &v
	return s
}

type QuerypushstatusBlockchainBotIotagentMessageResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 推送消息的受理标识
	ReceiptId *string `json:"receipt_id,omitempty" xml:"receipt_id,omitempty"`
	// 消息ID
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 客户端ID
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 最后的状态更新时间
	UpdateTime *string `json:"update_time,omitempty" xml:"update_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 失败的异常信息
	FailedReason *string `json:"failed_reason,omitempty" xml:"failed_reason,omitempty"`
	// 状态，取值范围：PENDING->已入队；WAITING->等待中（设备离线/忙碌）;EXECUTING->已下发设备、执行中；SUCCEEDED->成功；FAILED->失败；EXPIRED->已过期
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s QuerypushstatusBlockchainBotIotagentMessageResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerypushstatusBlockchainBotIotagentMessageResponse) GoString() string {
	return s.String()
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetReqMsgId(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetResultCode(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.ResultCode = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetResultMsg(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.ResultMsg = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetReceiptId(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.ReceiptId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetMessageId(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.MessageId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetClientId(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.ClientId = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetUpdateTime(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.UpdateTime = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetFailedReason(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.FailedReason = &v
	return s
}

func (s *QuerypushstatusBlockchainBotIotagentMessageResponse) SetStatus(v string) *QuerypushstatusBlockchainBotIotagentMessageResponse {
	s.Status = &v
	return s
}

type ListfilesBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体id
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例id
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 用户id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 当前页
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s ListfilesBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s ListfilesBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetAgentId(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetUserId(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetSessionId(v string) *ListfilesBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetPageIndex(v int64) *ListfilesBlockchainBotIotagentSessionRequest {
	s.PageIndex = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionRequest) SetPageSize(v int64) *ListfilesBlockchainBotIotagentSessionRequest {
	s.PageSize = &v
	return s
}

type ListfilesBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 空间id
	WorkspaceId *string `json:"workspace_id,omitempty" xml:"workspace_id,omitempty"`
	// 文件列表
	Data []*FileInfo `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// 总记录
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 10
	Pages *int64 `json:"pages,omitempty" xml:"pages,omitempty"`
	// 当前页面
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 页面大小
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListfilesBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s ListfilesBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *ListfilesBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetResultCode(v string) *ListfilesBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *ListfilesBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetWorkspaceId(v string) *ListfilesBlockchainBotIotagentSessionResponse {
	s.WorkspaceId = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetData(v []*FileInfo) *ListfilesBlockchainBotIotagentSessionResponse {
	s.Data = v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetTotal(v int64) *ListfilesBlockchainBotIotagentSessionResponse {
	s.Total = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetPages(v int64) *ListfilesBlockchainBotIotagentSessionResponse {
	s.Pages = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetPageIndex(v int64) *ListfilesBlockchainBotIotagentSessionResponse {
	s.PageIndex = &v
	return s
}

func (s *ListfilesBlockchainBotIotagentSessionResponse) SetPageSize(v int64) *ListfilesBlockchainBotIotagentSessionResponse {
	s.PageSize = &v
	return s
}

type FliedownloadBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 空间id
	WorkspaceId *string `json:"workspace_id,omitempty" xml:"workspace_id,omitempty" require:"true"`
	// 文件id
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 用户id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 智能体id
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
}

func (s FliedownloadBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s FliedownloadBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetWorkspaceId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetFileObject(v io.Reader) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.FileObject = v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetFileObjectName(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.FileObjectName = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetFileId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.FileId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetSessionId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetUserId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionRequest) SetAgentId(v string) *FliedownloadBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

type FliedownloadBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 文件信息
	File *FileInfo `json:"file,omitempty" xml:"file,omitempty"`
}

func (s FliedownloadBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s FliedownloadBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *FliedownloadBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *FliedownloadBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionResponse) SetResultCode(v string) *FliedownloadBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *FliedownloadBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *FliedownloadBlockchainBotIotagentSessionResponse) SetFile(v *FileInfo) *FliedownloadBlockchainBotIotagentSessionResponse {
	s.File = v
	return s
}

type FilepreviewBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	WorkspaceId       *string `json:"workspace_id,omitempty" xml:"workspace_id,omitempty" require:"true"`
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	InstanceId     *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	SessionId      *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	UserId         *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	AgentId        *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
}

func (s FilepreviewBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s FilepreviewBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetWorkspaceId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.WorkspaceId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetFileObject(v io.Reader) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.FileObject = v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetFileObjectName(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.FileObjectName = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetFileId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.FileId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetSessionId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetUserId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.UserId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionRequest) SetAgentId(v string) *FilepreviewBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

type FilepreviewBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string          `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	File      *PreviewFileInfo `json:"file,omitempty" xml:"file,omitempty"`
}

func (s FilepreviewBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s FilepreviewBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *FilepreviewBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *FilepreviewBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionResponse) SetResultCode(v string) *FilepreviewBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *FilepreviewBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *FilepreviewBlockchainBotIotagentSessionResponse) SetFile(v *PreviewFileInfo) *FilepreviewBlockchainBotIotagentSessionResponse {
	s.File = v
	return s
}

type PushBlockchainBotIotagentAudioscribeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	Type           *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	MessageId      *string `json:"message_id,omitempty" xml:"message_id,omitempty" require:"true"`
	TargetPluginId *string `json:"target_plugin_id,omitempty" xml:"target_plugin_id,omitempty" require:"true"`
	// 如： audio_push、status_query、detail_query、asr_retry、summary_retry
	MessageType *string `json:"message_type,omitempty" xml:"message_type,omitempty" require:"true"`
	// 业务字段，JSON格式
	Payload *string `json:"payload,omitempty" xml:"payload,omitempty" require:"true"`
	// Unix Epoch 毫秒
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty" require:"true"`
}

func (s PushBlockchainBotIotagentAudioscribeRequest) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentAudioscribeRequest) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetAuthToken(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.AuthToken = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetProductInstanceId(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetFileObject(v io.Reader) *PushBlockchainBotIotagentAudioscribeRequest {
	s.FileObject = v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetFileObjectName(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.FileObjectName = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetFileId(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.FileId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetType(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.Type = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetMessageId(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.MessageId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetTargetPluginId(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.TargetPluginId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetMessageType(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.MessageType = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetPayload(v string) *PushBlockchainBotIotagentAudioscribeRequest {
	s.Payload = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeRequest) SetTimestamp(v int64) *PushBlockchainBotIotagentAudioscribeRequest {
	s.Timestamp = &v
	return s
}

type PushBlockchainBotIotagentAudioscribeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg      *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Type           *string `json:"type,omitempty" xml:"type,omitempty"`
	MessageId      *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	TargetPluginId *string `json:"target_plugin_id,omitempty" xml:"target_plugin_id,omitempty"`
	MessageType    *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// 业务响应，json格式
	Payload *string `json:"payload,omitempty" xml:"payload,omitempty"`
	// Unix Epoch 毫秒
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s PushBlockchainBotIotagentAudioscribeResponse) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentAudioscribeResponse) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetReqMsgId(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetResultCode(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.ResultCode = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetResultMsg(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetType(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.Type = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetMessageId(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.MessageId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetTargetPluginId(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.TargetPluginId = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetMessageType(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.MessageType = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetPayload(v string) *PushBlockchainBotIotagentAudioscribeResponse {
	s.Payload = &v
	return s
}

func (s *PushBlockchainBotIotagentAudioscribeResponse) SetTimestamp(v int64) *PushBlockchainBotIotagentAudioscribeResponse {
	s.Timestamp = &v
	return s
}

type ExecBlockchainBotIotagentPluginRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// dt-plugin
	Type      *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty" require:"true"`
	// audio_scribe
	TargetPluginId *string `json:"target_plugin_id,omitempty" xml:"target_plugin_id,omitempty" require:"true"`
	MessageType    *string `json:"message_type,omitempty" xml:"message_type,omitempty" require:"true"`
	// 业务数据，JSON格式
	Payload *string `json:"payload,omitempty" xml:"payload,omitempty" require:"true"`
	// Unix Epoch 毫秒
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty" require:"true"`
}

func (s ExecBlockchainBotIotagentPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecBlockchainBotIotagentPluginRequest) GoString() string {
	return s.String()
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetAuthToken(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetProductInstanceId(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetType(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.Type = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetMessageId(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.MessageId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetTargetPluginId(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.TargetPluginId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetMessageType(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.MessageType = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetPayload(v string) *ExecBlockchainBotIotagentPluginRequest {
	s.Payload = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginRequest) SetTimestamp(v int64) *ExecBlockchainBotIotagentPluginRequest {
	s.Timestamp = &v
	return s
}

type ExecBlockchainBotIotagentPluginResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg      *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Type           *string `json:"type,omitempty" xml:"type,omitempty"`
	TargetPluginId *string `json:"target_plugin_id,omitempty" xml:"target_plugin_id,omitempty"`
	MessageId      *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	MessageType    *string `json:"message_type,omitempty" xml:"message_type,omitempty"`
	// 业务响应数据，JSON格式
	Payload *string `json:"payload,omitempty" xml:"payload,omitempty"`
	// Unix Epoch 毫秒
	Timestamp *int64 `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s ExecBlockchainBotIotagentPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecBlockchainBotIotagentPluginResponse) GoString() string {
	return s.String()
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetReqMsgId(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetResultCode(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetResultMsg(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetType(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.Type = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetTargetPluginId(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.TargetPluginId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetMessageId(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.MessageId = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetMessageType(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.MessageType = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetPayload(v string) *ExecBlockchainBotIotagentPluginResponse {
	s.Payload = &v
	return s
}

func (s *ExecBlockchainBotIotagentPluginResponse) SetTimestamp(v int64) *ExecBlockchainBotIotagentPluginResponse {
	s.Timestamp = &v
	return s
}

type PushBlockchainBotIotagentWorkspaceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	FileName          *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	MediaType         *string `json:"media_type,omitempty" xml:"media_type,omitempty" require:"true"`
	SizeBytes         *int64  `json:"size_bytes,omitempty" xml:"size_bytes,omitempty" require:"true"`
	Sha256            *string `json:"sha256,omitempty" xml:"sha256,omitempty"`
	ClientId          *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	SessionId         *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
}

func (s PushBlockchainBotIotagentWorkspaceRequest) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetAuthToken(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.AuthToken = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetProductInstanceId(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetFileName(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.FileName = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetMediaType(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.MediaType = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetSizeBytes(v int64) *PushBlockchainBotIotagentWorkspaceRequest {
	s.SizeBytes = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetSha256(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.Sha256 = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetClientId(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.ClientId = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceRequest) SetSessionId(v string) *PushBlockchainBotIotagentWorkspaceRequest {
	s.SessionId = &v
	return s
}

type PushBlockchainBotIotagentWorkspaceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	FileId    *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// 短期OSS PUT 预签名URL
	UploadUrl *string `json:"upload_url,omitempty" xml:"upload_url,omitempty"`
	ExpireAt  *string `json:"expire_at,omitempty" xml:"expire_at,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s PushBlockchainBotIotagentWorkspaceResponse) String() string {
	return tea.Prettify(s)
}

func (s PushBlockchainBotIotagentWorkspaceResponse) GoString() string {
	return s.String()
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetReqMsgId(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetResultCode(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.ResultCode = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetResultMsg(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetFileId(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.FileId = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetUploadUrl(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.UploadUrl = &v
	return s
}

func (s *PushBlockchainBotIotagentWorkspaceResponse) SetExpireAt(v string) *PushBlockchainBotIotagentWorkspaceResponse {
	s.ExpireAt = &v
	return s
}

type ConfirmBlockchainBotIotagentWorkspaceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	SizeBytes      *int64  `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	Sha256         *string `json:"sha256,omitempty" xml:"sha256,omitempty"`
}

func (s ConfirmBlockchainBotIotagentWorkspaceRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmBlockchainBotIotagentWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetAuthToken(v string) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.AuthToken = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetProductInstanceId(v string) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetFileObject(v io.Reader) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.FileObject = v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetFileObjectName(v string) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.FileObjectName = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetFileId(v string) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.FileId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetSizeBytes(v int64) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.SizeBytes = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceRequest) SetSha256(v string) *ConfirmBlockchainBotIotagentWorkspaceRequest {
	s.Sha256 = &v
	return s
}

type ConfirmBlockchainBotIotagentWorkspaceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	FileId    *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	FileName  *string `json:"file_name,omitempty" xml:"file_name,omitempty"`
	MediaType *string `json:"media_type,omitempty" xml:"media_type,omitempty"`
	SizeBytes *int64  `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	CreatedAt *string `json:"created_at,omitempty" xml:"created_at,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s ConfirmBlockchainBotIotagentWorkspaceResponse) String() string {
	return tea.Prettify(s)
}

func (s ConfirmBlockchainBotIotagentWorkspaceResponse) GoString() string {
	return s.String()
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetReqMsgId(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetResultCode(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.ResultCode = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetResultMsg(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.ResultMsg = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetFileId(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.FileId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetFileName(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.FileName = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetMediaType(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.MediaType = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetSizeBytes(v int64) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.SizeBytes = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentWorkspaceResponse) SetCreatedAt(v string) *ConfirmBlockchainBotIotagentWorkspaceResponse {
	s.CreatedAt = &v
	return s
}

type StatusBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
}

func (s StatusBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *StatusBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *StatusBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicRequest) SetAgentId(v string) *StatusBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicRequest) SetClientId(v string) *StatusBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

type StatusBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// token 类型，取值范围：NONE=未登录 / ANONYMOUS=匿名 token / FORMAL=正式登录
	TokenType *string `json:"token_type,omitempty" xml:"token_type,omitempty"`
	// 昵称
	Nickname *string `json:"nickname,omitempty" xml:"nickname,omitempty"`
	// 头像 URL
	AvatarUrl *string `json:"avatar_url,omitempty" xml:"avatar_url,omitempty"`
	// 性别，取值范围：0=未知 / 1=男 / 2=女
	Gender *int64 `json:"gender,omitempty" xml:"gender,omitempty"`
	// VIP 类型，取值范围：FREE=非会员 / BLACK_VIP=黑胶 VIP / SVIP=SVIP / SINGLE_DEVICE=单设备会员
	VipType *string `json:"vip_type,omitempty" xml:"vip_type,omitempty"`
	// VIP 到期时间（毫秒时间戳）
	VipExpireTime *int64 `json:"vip_expire_time,omitempty" xml:"vip_expire_time,omitempty"`
}

func (s StatusBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetResultCode(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetTokenType(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.TokenType = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetNickname(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.Nickname = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetAvatarUrl(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.AvatarUrl = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetGender(v int64) *StatusBlockchainBotIotagentMusicResponse {
	s.Gender = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetVipType(v string) *StatusBlockchainBotIotagentMusicResponse {
	s.VipType = &v
	return s
}

func (s *StatusBlockchainBotIotagentMusicResponse) SetVipExpireTime(v int64) *StatusBlockchainBotIotagentMusicResponse {
	s.VipExpireTime = &v
	return s
}

type LoginurlBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
}

func (s LoginurlBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s LoginurlBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *LoginurlBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *LoginurlBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *LoginurlBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicRequest) SetAgentId(v string) *LoginurlBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicRequest) SetClientId(v string) *LoginurlBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

type LoginurlBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 云音乐 H5 登录 URL
	LoginUrl *string `json:"login_url,omitempty" xml:"login_url,omitempty"`
	// OAuth state（回调校验用）
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s LoginurlBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s LoginurlBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *LoginurlBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *LoginurlBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicResponse) SetResultCode(v string) *LoginurlBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *LoginurlBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicResponse) SetLoginUrl(v string) *LoginurlBlockchainBotIotagentMusicResponse {
	s.LoginUrl = &v
	return s
}

func (s *LoginurlBlockchainBotIotagentMusicResponse) SetState(v string) *LoginurlBlockchainBotIotagentMusicResponse {
	s.State = &v
	return s
}

type PlayhistoryBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 返回条数，默认 50
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
}

func (s PlayhistoryBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s PlayhistoryBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *PlayhistoryBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *PlayhistoryBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *PlayhistoryBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicRequest) SetAgentId(v string) *PlayhistoryBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicRequest) SetClientId(v string) *PlayhistoryBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicRequest) SetLimit(v int64) *PlayhistoryBlockchainBotIotagentMusicRequest {
	s.Limit = &v
	return s
}

type PlayhistoryBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 历史歌曲列表
	Songs []*AgentMusicSong `json:"songs,omitempty" xml:"songs,omitempty" type:"Repeated"`
	// 总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s PlayhistoryBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s PlayhistoryBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *PlayhistoryBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *PlayhistoryBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicResponse) SetResultCode(v string) *PlayhistoryBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *PlayhistoryBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicResponse) SetSongs(v []*AgentMusicSong) *PlayhistoryBlockchainBotIotagentMusicResponse {
	s.Songs = v
	return s
}

func (s *PlayhistoryBlockchainBotIotagentMusicResponse) SetTotal(v int64) *PlayhistoryBlockchainBotIotagentMusicResponse {
	s.Total = &v
	return s
}

type FavoritesBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 返回条数，默认 30
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
	// 偏移量，默认 0
	Offset *int64 `json:"offset,omitempty" xml:"offset,omitempty"`
}

func (s FavoritesBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s FavoritesBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *FavoritesBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *FavoritesBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetAgentId(v string) *FavoritesBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetClientId(v string) *FavoritesBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetLimit(v int64) *FavoritesBlockchainBotIotagentMusicRequest {
	s.Limit = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicRequest) SetOffset(v int64) *FavoritesBlockchainBotIotagentMusicRequest {
	s.Offset = &v
	return s
}

type FavoritesBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 红心歌曲列表
	Songs []*AgentMusicSong `json:"songs,omitempty" xml:"songs,omitempty" type:"Repeated"`
}

func (s FavoritesBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s FavoritesBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *FavoritesBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *FavoritesBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicResponse) SetResultCode(v string) *FavoritesBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *FavoritesBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *FavoritesBlockchainBotIotagentMusicResponse) SetSongs(v []*AgentMusicSong) *FavoritesBlockchainBotIotagentMusicResponse {
	s.Songs = v
	return s
}

type LyricsBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 歌曲 ID
	SongId *string `json:"song_id,omitempty" xml:"song_id,omitempty" require:"true"`
}

func (s LyricsBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s LyricsBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *LyricsBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *LyricsBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *LyricsBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicRequest) SetAgentId(v string) *LyricsBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicRequest) SetClientId(v string) *LyricsBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicRequest) SetSongId(v string) *LyricsBlockchainBotIotagentMusicRequest {
	s.SongId = &v
	return s
}

type LyricsBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 原文歌词（带时间戳）
	Lyric *string `json:"lyric,omitempty" xml:"lyric,omitempty"`
	// 译文歌词
	TransLyric *string `json:"trans_lyric,omitempty" xml:"trans_lyric,omitempty"`
	// 纯文本歌词
	TxtLyric *string `json:"txt_lyric,omitempty" xml:"txt_lyric,omitempty"`
	// 是否无歌词（true=无歌词）
	NoLyric *bool `json:"no_lyric,omitempty" xml:"no_lyric,omitempty"`
}

func (s LyricsBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s LyricsBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetResultCode(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetLyric(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.Lyric = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetTransLyric(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.TransLyric = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetTxtLyric(v string) *LyricsBlockchainBotIotagentMusicResponse {
	s.TxtLyric = &v
	return s
}

func (s *LyricsBlockchainBotIotagentMusicResponse) SetNoLyric(v bool) *LyricsBlockchainBotIotagentMusicResponse {
	s.NoLyric = &v
	return s
}

type LikeBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 歌曲 ID
	SongId *string `json:"song_id,omitempty" xml:"song_id,omitempty" require:"true"`
	// 红心操作：true=喜欢，false=取消
	IsLike *bool `json:"is_like,omitempty" xml:"is_like,omitempty" require:"true"`
}

func (s LikeBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s LikeBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *LikeBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *LikeBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetAgentId(v string) *LikeBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetClientId(v string) *LikeBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetSongId(v string) *LikeBlockchainBotIotagentMusicRequest {
	s.SongId = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicRequest) SetIsLike(v bool) *LikeBlockchainBotIotagentMusicRequest {
	s.IsLike = &v
	return s
}

type LikeBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s LikeBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s LikeBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *LikeBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *LikeBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicResponse) SetResultCode(v string) *LikeBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *LikeBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *LikeBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

type LogoutBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID，与client_id至少填1项
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 客户端 ID，与agent_id至少填1项
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
}

func (s LogoutBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s LogoutBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *LogoutBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *LogoutBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *LogoutBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *LogoutBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *LogoutBlockchainBotIotagentMusicRequest) SetAgentId(v string) *LogoutBlockchainBotIotagentMusicRequest {
	s.AgentId = &v
	return s
}

func (s *LogoutBlockchainBotIotagentMusicRequest) SetClientId(v string) *LogoutBlockchainBotIotagentMusicRequest {
	s.ClientId = &v
	return s
}

type LogoutBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s LogoutBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s LogoutBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *LogoutBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *LogoutBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *LogoutBlockchainBotIotagentMusicResponse) SetResultCode(v string) *LogoutBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *LogoutBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *LogoutBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

type CallbackBlockchainBotIotagentMusicRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 云音乐授权码
	Code *string `json:"code,omitempty" xml:"code,omitempty" require:"true"`
	// 云音乐CSRF状态码
	State *string `json:"state,omitempty" xml:"state,omitempty" require:"true"`
}

func (s CallbackBlockchainBotIotagentMusicRequest) String() string {
	return tea.Prettify(s)
}

func (s CallbackBlockchainBotIotagentMusicRequest) GoString() string {
	return s.String()
}

func (s *CallbackBlockchainBotIotagentMusicRequest) SetAuthToken(v string) *CallbackBlockchainBotIotagentMusicRequest {
	s.AuthToken = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicRequest) SetProductInstanceId(v string) *CallbackBlockchainBotIotagentMusicRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicRequest) SetCode(v string) *CallbackBlockchainBotIotagentMusicRequest {
	s.Code = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicRequest) SetState(v string) *CallbackBlockchainBotIotagentMusicRequest {
	s.State = &v
	return s
}

type CallbackBlockchainBotIotagentMusicResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
}

func (s CallbackBlockchainBotIotagentMusicResponse) String() string {
	return tea.Prettify(s)
}

func (s CallbackBlockchainBotIotagentMusicResponse) GoString() string {
	return s.String()
}

func (s *CallbackBlockchainBotIotagentMusicResponse) SetReqMsgId(v string) *CallbackBlockchainBotIotagentMusicResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicResponse) SetResultCode(v string) *CallbackBlockchainBotIotagentMusicResponse {
	s.ResultCode = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicResponse) SetResultMsg(v string) *CallbackBlockchainBotIotagentMusicResponse {
	s.ResultMsg = &v
	return s
}

func (s *CallbackBlockchainBotIotagentMusicResponse) SetAgentId(v string) *CallbackBlockchainBotIotagentMusicResponse {
	s.AgentId = &v
	return s
}

type UsageBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 实例ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝（I-0152）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 页码，从1开始，默认1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 每页数量，默认20
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
}

func (s UsageBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s UsageBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *UsageBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *UsageBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetAgentId(v string) *UsageBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *UsageBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetSessionId(v string) *UsageBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetPageIndex(v int64) *UsageBlockchainBotIotagentSessionRequest {
	s.PageIndex = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionRequest) SetPageSize(v int64) *UsageBlockchainBotIotagentSessionRequest {
	s.PageSize = &v
	return s
}

type UsageBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话总量（全量聚合，不随分页变化）
	SessionUsage *SessionUsage `json:"session_usage,omitempty" xml:"session_usage,omitempty"`
	// 总轮次数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
	// 本页轮次明细
	Turns []*TurnModelCallsUsages `json:"turns,omitempty" xml:"turns,omitempty" type:"Repeated"`
	// 上下文占用分析（基于最后一次模型调用估算）
	Context *ContextOccupancy `json:"context,omitempty" xml:"context,omitempty"`
}

func (s UsageBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s UsageBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *UsageBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetResultCode(v string) *UsageBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *UsageBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetSessionUsage(v *SessionUsage) *UsageBlockchainBotIotagentSessionResponse {
	s.SessionUsage = v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetTotal(v int64) *UsageBlockchainBotIotagentSessionResponse {
	s.Total = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetTurns(v []*TurnModelCallsUsages) *UsageBlockchainBotIotagentSessionResponse {
	s.Turns = v
	return s
}

func (s *UsageBlockchainBotIotagentSessionResponse) SetContext(v *ContextOccupancy) *UsageBlockchainBotIotagentSessionResponse {
	s.Context = v
	return s
}

type ActionBlockchainBotIotagentSessioncontextRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体 ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例 ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 操作类型：COMPACT_CURRENT
	OperationType *string `json:"operation_type,omitempty" xml:"operation_type,omitempty" require:"true"`
}

func (s ActionBlockchainBotIotagentSessioncontextRequest) String() string {
	return tea.Prettify(s)
}

func (s ActionBlockchainBotIotagentSessioncontextRequest) GoString() string {
	return s.String()
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetAuthToken(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.AuthToken = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetProductInstanceId(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetAgentId(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.AgentId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetInstanceId(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.InstanceId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetSessionId(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.SessionId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextRequest) SetOperationType(v string) *ActionBlockchainBotIotagentSessioncontextRequest {
	s.OperationType = &v
	return s
}

type ActionBlockchainBotIotagentSessioncontextResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 操作 ID
	OperationId *string `json:"operation_id,omitempty" xml:"operation_id,omitempty"`
	// 操作状态：RUNNING / SUCCEEDED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 原会话 ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 失败原因（FAILED 时返回）
	FailureReason *string `json:"failure_reason,omitempty" xml:"failure_reason,omitempty"`
}

func (s ActionBlockchainBotIotagentSessioncontextResponse) String() string {
	return tea.Prettify(s)
}

func (s ActionBlockchainBotIotagentSessioncontextResponse) GoString() string {
	return s.String()
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetReqMsgId(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetResultCode(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.ResultCode = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetResultMsg(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.ResultMsg = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetOperationId(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.OperationId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetStatus(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.Status = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetSessionId(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.SessionId = &v
	return s
}

func (s *ActionBlockchainBotIotagentSessioncontextResponse) SetFailureReason(v string) *ActionBlockchainBotIotagentSessioncontextResponse {
	s.FailureReason = &v
	return s
}

type QueryBlockchainBotIotagentSessioncontextactionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 操作 ID（从 action 接口获取）
	OperationId *string `json:"operation_id,omitempty" xml:"operation_id,omitempty" require:"true"`
}

func (s QueryBlockchainBotIotagentSessioncontextactionRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentSessioncontextactionRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetAuthToken(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetProductInstanceId(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetAgentId(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.AgentId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetInstanceId(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.InstanceId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetSessionId(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.SessionId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionRequest) SetOperationId(v string) *QueryBlockchainBotIotagentSessioncontextactionRequest {
	s.OperationId = &v
	return s
}

type QueryBlockchainBotIotagentSessioncontextactionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 操作 ID
	OperationId *string `json:"operation_id,omitempty" xml:"operation_id,omitempty"`
	// 操作状态：RUNNING / SUCCEEDED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 失败原因（FAILED 时返回）
	FailureReason *string `json:"failure_reason,omitempty" xml:"failure_reason,omitempty"`
}

func (s QueryBlockchainBotIotagentSessioncontextactionResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotIotagentSessioncontextactionResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetReqMsgId(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetResultCode(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetResultMsg(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetOperationId(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.OperationId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetStatus(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.Status = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetSessionId(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.SessionId = &v
	return s
}

func (s *QueryBlockchainBotIotagentSessioncontextactionResponse) SetFailureReason(v string) *QueryBlockchainBotIotagentSessioncontextactionResponse {
	s.FailureReason = &v
	return s
}

type QueryBlockchainBotAgentDailysummaryRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 设备客户端ID；与 agent_id 至少传一个
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty"`
	// 智能体ID；与 client_id 至少传一个，两者同时传入时必须与设备绑定的智能体一致
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 总结日期，格式 yyyy-MM-dd，按 GMT+8 自然日
	Date *string `json:"date,omitempty" xml:"date,omitempty" require:"true"`
}

func (s QueryBlockchainBotAgentDailysummaryRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentDailysummaryRequest) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentDailysummaryRequest) SetAuthToken(v string) *QueryBlockchainBotAgentDailysummaryRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryRequest) SetProductInstanceId(v string) *QueryBlockchainBotAgentDailysummaryRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryRequest) SetClientId(v string) *QueryBlockchainBotAgentDailysummaryRequest {
	s.ClientId = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryRequest) SetAgentId(v string) *QueryBlockchainBotAgentDailysummaryRequest {
	s.AgentId = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryRequest) SetDate(v string) *QueryBlockchainBotAgentDailysummaryRequest {
	s.Date = &v
	return s
}

type QueryBlockchainBotAgentDailysummaryResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 总结日期，格式 yyyy-MM-dd
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// 总结正文；为空表示尚未生成或当日无对话
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 总结最近更新时间；content 为空时不返回
	GmtModified *string `json:"gmt_modified,omitempty" xml:"gmt_modified,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
}

func (s QueryBlockchainBotAgentDailysummaryResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryBlockchainBotAgentDailysummaryResponse) GoString() string {
	return s.String()
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetReqMsgId(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetResultCode(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetResultMsg(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetAgentId(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.AgentId = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetDate(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.Date = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetContent(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.Content = &v
	return s
}

func (s *QueryBlockchainBotAgentDailysummaryResponse) SetGmtModified(v string) *QueryBlockchainBotAgentDailysummaryResponse {
	s.GmtModified = &v
	return s
}

type GenerateBlockchainBotAgentDailysummaryRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 设备客户端ID
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
	// 智能体ID；传入时必须与设备绑定的智能体一致
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 总结日期，格式 yyyy-MM-dd，按 GMT+8 自然日
	Date *string `json:"date,omitempty" xml:"date,omitempty" require:"true"`
}

func (s GenerateBlockchainBotAgentDailysummaryRequest) String() string {
	return tea.Prettify(s)
}

func (s GenerateBlockchainBotAgentDailysummaryRequest) GoString() string {
	return s.String()
}

func (s *GenerateBlockchainBotAgentDailysummaryRequest) SetAuthToken(v string) *GenerateBlockchainBotAgentDailysummaryRequest {
	s.AuthToken = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryRequest) SetProductInstanceId(v string) *GenerateBlockchainBotAgentDailysummaryRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryRequest) SetClientId(v string) *GenerateBlockchainBotAgentDailysummaryRequest {
	s.ClientId = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryRequest) SetAgentId(v string) *GenerateBlockchainBotAgentDailysummaryRequest {
	s.AgentId = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryRequest) SetDate(v string) *GenerateBlockchainBotAgentDailysummaryRequest {
	s.Date = &v
	return s
}

type GenerateBlockchainBotAgentDailysummaryResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s GenerateBlockchainBotAgentDailysummaryResponse) String() string {
	return tea.Prettify(s)
}

func (s GenerateBlockchainBotAgentDailysummaryResponse) GoString() string {
	return s.String()
}

func (s *GenerateBlockchainBotAgentDailysummaryResponse) SetReqMsgId(v string) *GenerateBlockchainBotAgentDailysummaryResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryResponse) SetResultCode(v string) *GenerateBlockchainBotAgentDailysummaryResponse {
	s.ResultCode = &v
	return s
}

func (s *GenerateBlockchainBotAgentDailysummaryResponse) SetResultMsg(v string) *GenerateBlockchainBotAgentDailysummaryResponse {
	s.ResultMsg = &v
	return s
}

type TrajectoryBlockchainBotIotagentSessionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 作用域类型 TURNS|CONTEXT_OPERATIONS，默认 TURNS
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty"`
	// 分页游标，首次为空
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// 每页大小 1-50，默认 20
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 诊断标签过滤，逗号分隔
	Diagnostics *string `json:"diagnostics,omitempty" xml:"diagnostics,omitempty"`
	// 关键词搜索，最长100字
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// 排序 NONE|DURATION|TOKENS
	TopBy *string `json:"top_by,omitempty" xml:"top_by,omitempty"`
}

func (s TrajectoryBlockchainBotIotagentSessionRequest) String() string {
	return tea.Prettify(s)
}

func (s TrajectoryBlockchainBotIotagentSessionRequest) GoString() string {
	return s.String()
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetAuthToken(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.AuthToken = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetProductInstanceId(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetAgentId(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.AgentId = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetInstanceId(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.InstanceId = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetSessionId(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.SessionId = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetScope(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.Scope = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetCursor(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.Cursor = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetPageSize(v int64) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.PageSize = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetDiagnostics(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.Diagnostics = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetKeyword(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.Keyword = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionRequest) SetTopBy(v string) *TrajectoryBlockchainBotIotagentSessionRequest {
	s.TopBy = &v
	return s
}

type TrajectoryBlockchainBotIotagentSessionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 轮次索引列表(JSON)
	ScopesJson *string `json:"scopes_json,omitempty" xml:"scopes_json,omitempty"`
	// 覆盖状态(JSON)
	CoverageJson *string `json:"coverage_json,omitempty" xml:"coverage_json,omitempty"`
	// 下一页游标
	NextCursor *string `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	// 总轮次数
	TotalScopes *int64 `json:"total_scopes,omitempty" xml:"total_scopes,omitempty"`
}

func (s TrajectoryBlockchainBotIotagentSessionResponse) String() string {
	return tea.Prettify(s)
}

func (s TrajectoryBlockchainBotIotagentSessionResponse) GoString() string {
	return s.String()
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetReqMsgId(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetResultCode(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.ResultCode = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetResultMsg(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.ResultMsg = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetScopesJson(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.ScopesJson = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetCoverageJson(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.CoverageJson = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetNextCursor(v string) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.NextCursor = &v
	return s
}

func (s *TrajectoryBlockchainBotIotagentSessionResponse) SetTotalScopes(v int64) *TrajectoryBlockchainBotIotagentSessionResponse {
	s.TotalScopes = &v
	return s
}

type StepsBlockchainBotIotagentSessionTrajectoryRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 实例ID
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 轮次ID或操作ID
	TurnId *string `json:"turn_id,omitempty" xml:"turn_id,omitempty" require:"true"`
	// 分页游标，首次为空
	Cursor *string `json:"cursor,omitempty" xml:"cursor,omitempty"`
	// 每页大小 1-200，默认 100
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 定位步骤ID，首次定位用，不可与cursor同传
	FocusStepId *string `json:"focus_step_id,omitempty" xml:"focus_step_id,omitempty"`
}

func (s StepsBlockchainBotIotagentSessionTrajectoryRequest) String() string {
	return tea.Prettify(s)
}

func (s StepsBlockchainBotIotagentSessionTrajectoryRequest) GoString() string {
	return s.String()
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetAuthToken(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.AuthToken = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetProductInstanceId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetAgentId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.AgentId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetInstanceId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.InstanceId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetSessionId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.SessionId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetTurnId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.TurnId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetCursor(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.Cursor = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetPageSize(v int64) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.PageSize = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryRequest) SetFocusStepId(v string) *StepsBlockchainBotIotagentSessionTrajectoryRequest {
	s.FocusStepId = &v
	return s
}

type StepsBlockchainBotIotagentSessionTrajectoryResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 执行步骤列表(JSON)
	StepsJson *string `json:"steps_json,omitempty" xml:"steps_json,omitempty"`
	// 下一页游标
	NextCursor *string `json:"next_cursor,omitempty" xml:"next_cursor,omitempty"`
	// 总步骤数
	TotalSteps *int64 `json:"total_steps,omitempty" xml:"total_steps,omitempty"`
}

func (s StepsBlockchainBotIotagentSessionTrajectoryResponse) String() string {
	return tea.Prettify(s)
}

func (s StepsBlockchainBotIotagentSessionTrajectoryResponse) GoString() string {
	return s.String()
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetReqMsgId(v string) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetResultCode(v string) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.ResultCode = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetResultMsg(v string) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.ResultMsg = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetStepsJson(v string) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.StepsJson = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetNextCursor(v string) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.NextCursor = &v
	return s
}

func (s *StepsBlockchainBotIotagentSessionTrajectoryResponse) SetTotalSteps(v int64) *StepsBlockchainBotIotagentSessionTrajectoryResponse {
	s.TotalSteps = &v
	return s
}

type UploadurlBlockchainBotIotagentFilesRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 媒体类型
	MediaType *string `json:"media_type,omitempty" xml:"media_type,omitempty" require:"true"`
	// 文件字节数
	SizeBytes *string `json:"size_bytes,omitempty" xml:"size_bytes,omitempty" require:"true"`
	// 内容 SHA-256（十六进制小写）
	Sha256 *string `json:"sha256,omitempty" xml:"sha256,omitempty" require:"true"`
	// 客户端绑定 ID（租户绑定鉴权锚点）
	ClientId *string `json:"client_id,omitempty" xml:"client_id,omitempty" require:"true"`
	// 会话ID（scene=SESSION_FILE 时必填）
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 上传场景：SESSION_FILE（默认，会话附件）/SKILL_PACKAGE（SKILL 上传暂存）
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
}

func (s UploadurlBlockchainBotIotagentFilesRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadurlBlockchainBotIotagentFilesRequest) GoString() string {
	return s.String()
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetAuthToken(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetProductInstanceId(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetFileName(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.FileName = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetMediaType(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.MediaType = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetSizeBytes(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.SizeBytes = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetSha256(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.Sha256 = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetClientId(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.ClientId = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetSessionId(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.SessionId = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesRequest) SetScene(v string) *UploadurlBlockchainBotIotagentFilesRequest {
	s.Scene = &v
	return s
}

type UploadurlBlockchainBotIotagentFilesResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 文件ID
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// OSS 预签名 PUT 地址
	UploadUrl *string `json:"upload_url,omitempty" xml:"upload_url,omitempty"`
	// 上传窗口过期时间
	ExpireAt *string `json:"expire_at,omitempty" xml:"expire_at,omitempty"`
}

func (s UploadurlBlockchainBotIotagentFilesResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadurlBlockchainBotIotagentFilesResponse) GoString() string {
	return s.String()
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetReqMsgId(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetResultCode(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetResultMsg(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetFileId(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.FileId = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetUploadUrl(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.UploadUrl = &v
	return s
}

func (s *UploadurlBlockchainBotIotagentFilesResponse) SetExpireAt(v string) *UploadurlBlockchainBotIotagentFilesResponse {
	s.ExpireAt = &v
	return s
}

type ConfirmBlockchainBotIotagentFilesRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 文件ID
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 声明字节数（校验一致）
	SizeBytes *string `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	// 声明 SHA-256（校验一致）
	Sha256 *string `json:"sha256,omitempty" xml:"sha256,omitempty"`
}

func (s ConfirmBlockchainBotIotagentFilesRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmBlockchainBotIotagentFilesRequest) GoString() string {
	return s.String()
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetAuthToken(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.AuthToken = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetProductInstanceId(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetFileObject(v io.Reader) *ConfirmBlockchainBotIotagentFilesRequest {
	s.FileObject = v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetFileObjectName(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.FileObjectName = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetFileId(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.FileId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetSizeBytes(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.SizeBytes = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesRequest) SetSha256(v string) *ConfirmBlockchainBotIotagentFilesRequest {
	s.Sha256 = &v
	return s
}

type ConfirmBlockchainBotIotagentFilesResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 文件ID
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// 文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty"`
	// 媒体类型
	MediaType *string `json:"media_type,omitempty" xml:"media_type,omitempty"`
	// 字节数
	SizeBytes *string `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	// 确认时间
	CreatedAt *string `json:"created_at,omitempty" xml:"created_at,omitempty"`
}

func (s ConfirmBlockchainBotIotagentFilesResponse) String() string {
	return tea.Prettify(s)
}

func (s ConfirmBlockchainBotIotagentFilesResponse) GoString() string {
	return s.String()
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetReqMsgId(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetResultCode(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.ResultCode = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetResultMsg(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.ResultMsg = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetFileId(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.FileId = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetFileName(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.FileName = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetMediaType(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.MediaType = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetSizeBytes(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.SizeBytes = &v
	return s
}

func (s *ConfirmBlockchainBotIotagentFilesResponse) SetCreatedAt(v string) *ConfirmBlockchainBotIotagentFilesResponse {
	s.CreatedAt = &v
	return s
}

type FileurlBlockchainBotIotagentFilesRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 文件ID
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
}

func (s FileurlBlockchainBotIotagentFilesRequest) String() string {
	return tea.Prettify(s)
}

func (s FileurlBlockchainBotIotagentFilesRequest) GoString() string {
	return s.String()
}

func (s *FileurlBlockchainBotIotagentFilesRequest) SetAuthToken(v string) *FileurlBlockchainBotIotagentFilesRequest {
	s.AuthToken = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesRequest) SetProductInstanceId(v string) *FileurlBlockchainBotIotagentFilesRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesRequest) SetFileObject(v io.Reader) *FileurlBlockchainBotIotagentFilesRequest {
	s.FileObject = v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesRequest) SetFileObjectName(v string) *FileurlBlockchainBotIotagentFilesRequest {
	s.FileObjectName = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesRequest) SetFileId(v string) *FileurlBlockchainBotIotagentFilesRequest {
	s.FileId = &v
	return s
}

type FileurlBlockchainBotIotagentFilesResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 文件ID
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// 短期预签名下载地址
	FileUrl *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	// 下载地址过期时间（ISO-8601）
	ExpireAt *string `json:"expire_at,omitempty" xml:"expire_at,omitempty"`
}

func (s FileurlBlockchainBotIotagentFilesResponse) String() string {
	return tea.Prettify(s)
}

func (s FileurlBlockchainBotIotagentFilesResponse) GoString() string {
	return s.String()
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetReqMsgId(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.ReqMsgId = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetResultCode(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.ResultCode = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetResultMsg(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.ResultMsg = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetFileId(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.FileId = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetFileUrl(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.FileUrl = &v
	return s
}

func (s *FileurlBlockchainBotIotagentFilesResponse) SetExpireAt(v string) *FileurlBlockchainBotIotagentFilesResponse {
	s.ExpireAt = &v
	return s
}

type MountBlockchainBotIotagentKbRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 目标 Agent ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 知识库 ID
	KbId *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 产品实例 ID（共享租户/实例范围接入时传入校验可见性）
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s MountBlockchainBotIotagentKbRequest) String() string {
	return tea.Prettify(s)
}

func (s MountBlockchainBotIotagentKbRequest) GoString() string {
	return s.String()
}

func (s *MountBlockchainBotIotagentKbRequest) SetAuthToken(v string) *MountBlockchainBotIotagentKbRequest {
	s.AuthToken = &v
	return s
}

func (s *MountBlockchainBotIotagentKbRequest) SetProductInstanceId(v string) *MountBlockchainBotIotagentKbRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *MountBlockchainBotIotagentKbRequest) SetAgentId(v string) *MountBlockchainBotIotagentKbRequest {
	s.AgentId = &v
	return s
}

func (s *MountBlockchainBotIotagentKbRequest) SetKbId(v string) *MountBlockchainBotIotagentKbRequest {
	s.KbId = &v
	return s
}

func (s *MountBlockchainBotIotagentKbRequest) SetInstanceId(v string) *MountBlockchainBotIotagentKbRequest {
	s.InstanceId = &v
	return s
}

type MountBlockchainBotIotagentKbResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s MountBlockchainBotIotagentKbResponse) String() string {
	return tea.Prettify(s)
}

func (s MountBlockchainBotIotagentKbResponse) GoString() string {
	return s.String()
}

func (s *MountBlockchainBotIotagentKbResponse) SetReqMsgId(v string) *MountBlockchainBotIotagentKbResponse {
	s.ReqMsgId = &v
	return s
}

func (s *MountBlockchainBotIotagentKbResponse) SetResultCode(v string) *MountBlockchainBotIotagentKbResponse {
	s.ResultCode = &v
	return s
}

func (s *MountBlockchainBotIotagentKbResponse) SetResultMsg(v string) *MountBlockchainBotIotagentKbResponse {
	s.ResultMsg = &v
	return s
}

type UnmountBlockchainBotIotagentKbRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 目标 Agent ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 知识库 ID
	KbId *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
}

func (s UnmountBlockchainBotIotagentKbRequest) String() string {
	return tea.Prettify(s)
}

func (s UnmountBlockchainBotIotagentKbRequest) GoString() string {
	return s.String()
}

func (s *UnmountBlockchainBotIotagentKbRequest) SetAuthToken(v string) *UnmountBlockchainBotIotagentKbRequest {
	s.AuthToken = &v
	return s
}

func (s *UnmountBlockchainBotIotagentKbRequest) SetProductInstanceId(v string) *UnmountBlockchainBotIotagentKbRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UnmountBlockchainBotIotagentKbRequest) SetAgentId(v string) *UnmountBlockchainBotIotagentKbRequest {
	s.AgentId = &v
	return s
}

func (s *UnmountBlockchainBotIotagentKbRequest) SetKbId(v string) *UnmountBlockchainBotIotagentKbRequest {
	s.KbId = &v
	return s
}

type UnmountBlockchainBotIotagentKbResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UnmountBlockchainBotIotagentKbResponse) String() string {
	return tea.Prettify(s)
}

func (s UnmountBlockchainBotIotagentKbResponse) GoString() string {
	return s.String()
}

func (s *UnmountBlockchainBotIotagentKbResponse) SetReqMsgId(v string) *UnmountBlockchainBotIotagentKbResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UnmountBlockchainBotIotagentKbResponse) SetResultCode(v string) *UnmountBlockchainBotIotagentKbResponse {
	s.ResultCode = &v
	return s
}

func (s *UnmountBlockchainBotIotagentKbResponse) SetResultMsg(v string) *UnmountBlockchainBotIotagentKbResponse {
	s.ResultMsg = &v
	return s
}

type ListBlockchainBotIotagentKbRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 目标 Agent ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty" require:"true"`
	// 页码，从 1 开始，默认 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 每页数量，默认 20，最大 100
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListBlockchainBotIotagentKbRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentKbRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentKbRequest) SetAuthToken(v string) *ListBlockchainBotIotagentKbRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotagentKbRequest) SetProductInstanceId(v string) *ListBlockchainBotIotagentKbRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentKbRequest) SetAgentId(v string) *ListBlockchainBotIotagentKbRequest {
	s.AgentId = &v
	return s
}

func (s *ListBlockchainBotIotagentKbRequest) SetPageIndex(v int64) *ListBlockchainBotIotagentKbRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentKbRequest) SetPageSize(v int64) *ListBlockchainBotIotagentKbRequest {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotagentKbResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// Agent ID
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 挂载的知识库总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	// 当前页码
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 每页数量
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 当前页挂载的知识库列表
	Items []*OpenApiKbMountItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotagentKbResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentKbResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentKbResponse) SetReqMsgId(v string) *ListBlockchainBotIotagentKbResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetResultCode(v string) *ListBlockchainBotIotagentKbResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetResultMsg(v string) *ListBlockchainBotIotagentKbResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetAgentId(v string) *ListBlockchainBotIotagentKbResponse {
	s.AgentId = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetTotal(v int64) *ListBlockchainBotIotagentKbResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetPageIndex(v int64) *ListBlockchainBotIotagentKbResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetPageSize(v int64) *ListBlockchainBotIotagentKbResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotagentKbResponse) SetItems(v []*OpenApiKbMountItem) *ListBlockchainBotIotagentKbResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotagentModelRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 可选能力位过滤（如 TEXT）；缺省返回全部启用模型，非法值 PARAM_INVALID 拒绝
	Capability *string `json:"capability,omitempty" xml:"capability,omitempty"`
}

func (s ListBlockchainBotIotagentModelRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentModelRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentModelRequest) SetAuthToken(v string) *ListBlockchainBotIotagentModelRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotagentModelRequest) SetProductInstanceId(v string) *ListBlockchainBotIotagentModelRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentModelRequest) SetCapability(v string) *ListBlockchainBotIotagentModelRequest {
	s.Capability = &v
	return s
}

type ListBlockchainBotIotagentModelResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回的模型总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	// 模型目录条目列表
	Items []*OpenApiModelItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotagentModelResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentModelResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentModelResponse) SetReqMsgId(v string) *ListBlockchainBotIotagentModelResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotagentModelResponse) SetResultCode(v string) *ListBlockchainBotIotagentModelResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotagentModelResponse) SetResultMsg(v string) *ListBlockchainBotIotagentModelResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotagentModelResponse) SetTotal(v int64) *ListBlockchainBotIotagentModelResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotagentModelResponse) SetItems(v []*OpenApiModelItem) *ListBlockchainBotIotagentModelResponse {
	s.Items = v
	return s
}

type UpdateBlockchainBotIotagentTaskRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 任务 ID（对话轨迹或 task.list 获取）
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 新标题；省略不修改
	Title *string `json:"title,omitempty" xml:"title,omitempty"`
	// 新内容（提醒事项文本）；省略不修改
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 新 cron 表达式（仅 CRON 周期任务可改，6 位 quartz 格式）；省略不修改
	CronExpr *string `json:"cron_expr,omitempty" xml:"cron_expr,omitempty"`
	// 新一次性触发时间（仅 AT 一次性任务可改，ISO-8601）；省略不修改
	FireAt *string `json:"fire_at,omitempty" xml:"fire_at,omitempty"`
	// 启停：true 恢复调度 / false 暂停；省略不改启停状态
	Enabled *string `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s UpdateBlockchainBotIotagentTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentTaskRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetAuthToken(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetTaskId(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.TaskId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetTitle(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.Title = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetContent(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.Content = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetCronExpr(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.CronExpr = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetFireAt(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.FireAt = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskRequest) SetEnabled(v string) *UpdateBlockchainBotIotagentTaskRequest {
	s.Enabled = &v
	return s
}

type UpdateBlockchainBotIotagentTaskResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 更新后任务状态：ACTIVE/PAUSED/CANCELLED
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotagentTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotagentTaskResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotagentTaskResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotagentTaskResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskResponse) SetResultCode(v string) *UpdateBlockchainBotIotagentTaskResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskResponse) SetResultMsg(v string) *UpdateBlockchainBotIotagentTaskResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskResponse) SetTaskId(v string) *UpdateBlockchainBotIotagentTaskResponse {
	s.TaskId = &v
	return s
}

func (s *UpdateBlockchainBotIotagentTaskResponse) SetStatus(v string) *UpdateBlockchainBotIotagentTaskResponse {
	s.Status = &v
	return s
}

type DeleteBlockchainBotIotagentTaskRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 任务 ID（对话轨迹或 task.list 获取）
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotagentTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentTaskRequest) SetAuthToken(v string) *DeleteBlockchainBotIotagentTaskRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotagentTaskRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskRequest) SetTaskId(v string) *DeleteBlockchainBotIotagentTaskRequest {
	s.TaskId = &v
	return s
}

type DeleteBlockchainBotIotagentTaskResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
	// 删除后状态：CANCELLED
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotagentTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotagentTaskResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotagentTaskResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotagentTaskResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskResponse) SetResultCode(v string) *DeleteBlockchainBotIotagentTaskResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskResponse) SetResultMsg(v string) *DeleteBlockchainBotIotagentTaskResponse {
	s.ResultMsg = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskResponse) SetTaskId(v string) *DeleteBlockchainBotIotagentTaskResponse {
	s.TaskId = &v
	return s
}

func (s *DeleteBlockchainBotIotagentTaskResponse) SetStatus(v string) *DeleteBlockchainBotIotagentTaskResponse {
	s.Status = &v
	return s
}

type ListBlockchainBotIotagentTaskRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 按 Agent 过滤；省略查实例下全部任务
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 页码，从 1 开始，默认 1
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 每页条数，默认 10，上限 100
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListBlockchainBotIotagentTaskRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentTaskRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentTaskRequest) SetAuthToken(v string) *ListBlockchainBotIotagentTaskRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskRequest) SetProductInstanceId(v string) *ListBlockchainBotIotagentTaskRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskRequest) SetAgentId(v string) *ListBlockchainBotIotagentTaskRequest {
	s.AgentId = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskRequest) SetPageIndex(v int64) *ListBlockchainBotIotagentTaskRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskRequest) SetPageSize(v int64) *ListBlockchainBotIotagentTaskRequest {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotagentTaskResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 过滤的 Agent ID（省略过滤时为空）
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 任务总数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	// 当前页码
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 每页条数
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 当前页任务列表
	Items []*OpenApiTaskItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotagentTaskResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotagentTaskResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotagentTaskResponse) SetReqMsgId(v string) *ListBlockchainBotIotagentTaskResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetResultCode(v string) *ListBlockchainBotIotagentTaskResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetResultMsg(v string) *ListBlockchainBotIotagentTaskResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetAgentId(v string) *ListBlockchainBotIotagentTaskResponse {
	s.AgentId = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetTotal(v int64) *ListBlockchainBotIotagentTaskResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetPageIndex(v int64) *ListBlockchainBotIotagentTaskResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetPageSize(v int64) *ListBlockchainBotIotagentTaskResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotagentTaskResponse) SetItems(v []*OpenApiTaskItem) *ListBlockchainBotIotagentTaskResponse {
	s.Items = v
	return s
}

type UsageBlockchainBotIotagentSessionTurnRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 智能体ID；可省略，由 Session 继承；显式传入须与 Session 一致否则拒绝
	AgentId *string `json:"agent_id,omitempty" xml:"agent_id,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 轮次ID（Chat 收流帧顶层 turnId）
	TurnId *string `json:"turn_id,omitempty" xml:"turn_id,omitempty" require:"true"`
}

func (s UsageBlockchainBotIotagentSessionTurnRequest) String() string {
	return tea.Prettify(s)
}

func (s UsageBlockchainBotIotagentSessionTurnRequest) GoString() string {
	return s.String()
}

func (s *UsageBlockchainBotIotagentSessionTurnRequest) SetAuthToken(v string) *UsageBlockchainBotIotagentSessionTurnRequest {
	s.AuthToken = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnRequest) SetProductInstanceId(v string) *UsageBlockchainBotIotagentSessionTurnRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnRequest) SetAgentId(v string) *UsageBlockchainBotIotagentSessionTurnRequest {
	s.AgentId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnRequest) SetSessionId(v string) *UsageBlockchainBotIotagentSessionTurnRequest {
	s.SessionId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnRequest) SetTurnId(v string) *UsageBlockchainBotIotagentSessionTurnRequest {
	s.TurnId = &v
	return s
}

type UsageBlockchainBotIotagentSessionTurnResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 轮次ID
	TurnId *string `json:"turn_id,omitempty" xml:"turn_id,omitempty"`
	// 结算状态：PENDING（运行中/等待输入/待核实，退避补查）或 FINAL
	SettlementStatus *string `json:"settlement_status,omitempty" xml:"settlement_status,omitempty"`
	// 结算凭证号，仅 FINAL 有值；与 Chat 收流帧一致，按此幂等落账
	UsageId *string `json:"usage_id,omitempty" xml:"usage_id,omitempty"`
	// 结算计量是否完整（不表示业务成功），仅 FINAL 有值
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty"`
	// Turn 开始至业务终态的墙钟耗时（毫秒），仅 FINAL 有值
	TurnDurationMs *int64 `json:"turn_duration_ms,omitempty" xml:"turn_duration_ms,omitempty"`
	// 整轮汇总，仅 FINAL 有值
	TotalUsage *TurnUsageTotal `json:"total_usage,omitempty" xml:"total_usage,omitempty"`
	// 逐次模型调用明细，仅 FINAL 有值
	ModelCalls []*TurnUsageModelCall `json:"model_calls,omitempty" xml:"model_calls,omitempty" type:"Repeated"`
	// 按计费口径分组小计，仅存在不同计费口径时返回
	UsageByBillingItem []*TurnUsageBillingItem `json:"usage_by_billing_item,omitempty" xml:"usage_by_billing_item,omitempty" type:"Repeated"`
}

func (s UsageBlockchainBotIotagentSessionTurnResponse) String() string {
	return tea.Prettify(s)
}

func (s UsageBlockchainBotIotagentSessionTurnResponse) GoString() string {
	return s.String()
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetReqMsgId(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetResultCode(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.ResultCode = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetResultMsg(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.ResultMsg = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetSessionId(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.SessionId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetTurnId(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.TurnId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetSettlementStatus(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.SettlementStatus = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetUsageId(v string) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.UsageId = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetComplete(v bool) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.Complete = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetTurnDurationMs(v int64) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.TurnDurationMs = &v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetTotalUsage(v *TurnUsageTotal) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.TotalUsage = v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetModelCalls(v []*TurnUsageModelCall) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.ModelCalls = v
	return s
}

func (s *UsageBlockchainBotIotagentSessionTurnResponse) SetUsageByBillingItem(v []*TurnUsageBillingItem) *UsageBlockchainBotIotagentSessionTurnResponse {
	s.UsageByBillingItem = v
	return s
}

type QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 支付宝用户UID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
}

func (s QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) String() string {
	return tea.Prettify(s)
}

func (s QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) GoString() string {
	return s.String()
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetAuthToken(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.AuthToken = &v
	return s
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetProductInstanceId(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetUserId(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.UserId = &v
	return s
}

type QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 是否已签约
	AgreementSigned *bool `json:"agreement_signed,omitempty" xml:"agreement_signed,omitempty"`
}

func (s QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) String() string {
	return tea.Prettify(s)
}

func (s QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) GoString() string {
	return s.String()
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetReqMsgId(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultCode(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultCode = &v
	return s
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultMsg(v string) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultMsg = &v
	return s
}

func (s *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetAgreementSigned(v bool) *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.AgreementSigned = &v
	return s
}

type SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 支付宝用户UID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
}

func (s SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) String() string {
	return tea.Prettify(s)
}

func (s SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) GoString() string {
	return s.String()
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetAuthToken(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.AuthToken = &v
	return s
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetProductInstanceId(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetUserId(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.UserId = &v
	return s
}

type SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 是否签约成功
	SignSuccess *bool `json:"sign_success,omitempty" xml:"sign_success,omitempty"`
}

func (s SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) String() string {
	return tea.Prettify(s)
}

func (s SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) GoString() string {
	return s.String()
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetReqMsgId(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultCode(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultCode = &v
	return s
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultMsg(v string) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultMsg = &v
	return s
}

func (s *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetSignSuccess(v bool) *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.SignSuccess = &v
	return s
}

type ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 支付宝用户UID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 语言
	Language *string `json:"language,omitempty" xml:"language,omitempty" require:"true"`
	// 用户/会话维度的扩展信息，JSON对应类型：map<string,string>
	UserInfoMap *string `json:"user_info_map,omitempty" xml:"user_info_map,omitempty" require:"true"`
	// 透传扩展参数，JSON对应类型：map<string,string>
	ExtParams *string `json:"ext_params,omitempty" xml:"ext_params,omitempty" require:"true"`
	// 科技板块怎么样
	UserQuery *string `json:"user_query,omitempty" xml:"user_query,omitempty" require:"true"`
	// query 类型，枚举（手输：user_input、语音输入：voice_input、sug点击：card_click）
	QueryType *string `json:"query_type,omitempty" xml:"query_type,omitempty" require:"true"`
	// 会话 ID，用于上下文延续
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 引用的上一轮 chatId（上下文引用，可空）
	RefChatId *string `json:"ref_chat_id,omitempty" xml:"ref_chat_id,omitempty"`
}

func (s ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) String() string {
	return tea.Prettify(s)
}

func (s ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) GoString() string {
	return s.String()
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetAuthToken(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.AuthToken = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetProductInstanceId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetUserId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.UserId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetLanguage(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.Language = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetUserInfoMap(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.UserInfoMap = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetExtParams(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ExtParams = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetUserQuery(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.UserQuery = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetQueryType(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.QueryType = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetSessionId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.SessionId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetRefChatId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.RefChatId = &v
	return s
}

type ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话ID,多轮场景需要回传
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 扩展参数（JSON 字符串）
	ExtParams *string `json:"ext_params,omitempty" xml:"ext_params,omitempty"`
	// 本轮对话唯一ID
	ChatId *string `json:"chat_id,omitempty" xml:"chat_id,omitempty"`
	// 响应文本
	Response *string `json:"response,omitempty" xml:"response,omitempty"`
	// 回复置信度分数
	Score *string `json:"score,omitempty" xml:"score,omitempty"`
	// 响应标题
	ResponseTitle *string `json:"response_title,omitempty" xml:"response_title,omitempty"`
	// 回复生效的条件
	ResponseCondition *string `json:"response_condition,omitempty" xml:"response_condition,omitempty"`
}

func (s ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) String() string {
	return tea.Prettify(s)
}

func (s ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) GoString() string {
	return s.String()
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetReqMsgId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultCode(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultCode = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultMsg(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultMsg = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetSessionId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.SessionId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetExtParams(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ExtParams = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetChatId(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ChatId = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResponse(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.Response = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetScore(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.Score = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResponseTitle(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResponseTitle = &v
	return s
}

func (s *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResponseCondition(v string) *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResponseCondition = &v
	return s
}

type StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 请求内容，内容为json字符串
	ChatRequest *string `json:"chat_request,omitempty" xml:"chat_request,omitempty" require:"true"`
}

func (s StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) String() string {
	return tea.Prettify(s)
}

func (s StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) GoString() string {
	return s.String()
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetAuthToken(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.AuthToken = &v
	return s
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetProductInstanceId(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) SetChatRequest(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest {
	s.ChatRequest = &v
	return s
}

type StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话结果
	ChatCompletionObject *string `json:"chat_completion_object,omitempty" xml:"chat_completion_object,omitempty"`
}

func (s StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) String() string {
	return tea.Prettify(s)
}

func (s StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) GoString() string {
	return s.String()
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetReqMsgId(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultCode(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultCode = &v
	return s
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetResultMsg(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ResultMsg = &v
	return s
}

func (s *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse) SetChatCompletionObject(v string) *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse {
	s.ChatCompletionObject = &v
	return s
}

type CreateBlockchainBotIotsuccessProductRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Description       *string `json:"description,omitempty" xml:"description,omitempty" require:"true"`
	CategoryId        *string `json:"category_id,omitempty" xml:"category_id,omitempty" require:"true"`
	// 来自listCategories有效组合
	ServiceForm *string `json:"service_form,omitempty" xml:"service_form,omitempty" require:"true"`
	// 枚举:LICENSE,INSTANCE
	AuthorizationMode *string `json:"authorization_mode,omitempty" xml:"authorization_mode,omitempty" require:"true"`
	// 来自listCategories的activationTypes
	ActivationType *string `json:"activation_type,omitempty" xml:"activation_type,omitempty" require:"true"`
	// 来自品类目录
	NetworkMode       *string `json:"network_mode,omitempty" xml:"network_mode,omitempty"`
	ExternalId        *string `json:"external_id,omitempty" xml:"external_id,omitempty"`
	LongMemoryEnabled *bool   `json:"long_memory_enabled,omitempty" xml:"long_memory_enabled,omitempty"`
}

func (s CreateBlockchainBotIotsuccessProductRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetAuthToken(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetName(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetDescription(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.Description = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetCategoryId(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.CategoryId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetServiceForm(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.ServiceForm = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetAuthorizationMode(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.AuthorizationMode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetActivationType(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.ActivationType = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetNetworkMode(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.NetworkMode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetExternalId(v string) *CreateBlockchainBotIotsuccessProductRequest {
	s.ExternalId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductRequest) SetLongMemoryEnabled(v bool) *CreateBlockchainBotIotsuccessProductRequest {
	s.LongMemoryEnabled = &v
	return s
}

type CreateBlockchainBotIotsuccessProductResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 产品业务云实例，非网关product_instance_id；设备导入无需传入
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	// 产品绑定的Agent接入凭证，非网关SK或IoTBasic原生Secret；仅首次，禁止日志记录
	ProductSecret     *string `json:"product_secret,omitempty" xml:"product_secret,omitempty" require:"true"`
	DefaultTemplateId *string `json:"default_template_id,omitempty" xml:"default_template_id,omitempty" require:"true"`
}

func (s CreateBlockchainBotIotsuccessProductResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetReqMsgId(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetResultCode(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetResultMsg(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetProductKey(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.ProductKey = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetInstanceId(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.InstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetProductSecret(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.ProductSecret = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductResponse) SetDefaultTemplateId(v string) *CreateBlockchainBotIotsuccessProductResponse {
	s.DefaultTemplateId = &v
	return s
}

type DetailBlockchainBotIotsuccessProductRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
}

func (s DetailBlockchainBotIotsuccessProductRequest) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductRequest) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductRequest) SetAuthToken(v string) *DetailBlockchainBotIotsuccessProductRequest {
	s.AuthToken = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductRequest) SetProductInstanceId(v string) *DetailBlockchainBotIotsuccessProductRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductRequest) SetProductKey(v string) *DetailBlockchainBotIotsuccessProductRequest {
	s.ProductKey = &v
	return s
}

type DetailBlockchainBotIotsuccessProductResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 产品业务云实例，非网关product_instance_id；由服务端按认证租户和productKey映射
	InstanceId  *string `json:"instance_id,omitempty" xml:"instance_id,omitempty" require:"true"`
	Name        *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Description *string `json:"description,omitempty" xml:"description,omitempty" require:"true"`
	CategoryId  *string `json:"category_id,omitempty" xml:"category_id,omitempty" require:"true"`
	ServiceForm *string `json:"service_form,omitempty" xml:"service_form,omitempty" require:"true"`
	// 枚举:LICENSE,INSTANCE
	AuthorizationMode *string              `json:"authorization_mode,omitempty" xml:"authorization_mode,omitempty" require:"true"`
	ActivationType    *string              `json:"activation_type,omitempty" xml:"activation_type,omitempty" require:"true"`
	NetworkMode       *string              `json:"network_mode,omitempty" xml:"network_mode,omitempty"`
	ExternalId        *string              `json:"external_id,omitempty" xml:"external_id,omitempty"`
	LongMemoryEnabled *bool                `json:"long_memory_enabled,omitempty" xml:"long_memory_enabled,omitempty" require:"true"`
	CreatedAt         *string              `json:"created_at,omitempty" xml:"created_at,omitempty" require:"true"`
	DefaultTemplate   *OpenApiTemplateInfo `json:"default_template,omitempty" xml:"default_template,omitempty" require:"true"`
	Plugins           []*OpenApiPluginInfo `json:"plugins,omitempty" xml:"plugins,omitempty" require:"true" type:"Repeated"`
}

func (s DetailBlockchainBotIotsuccessProductResponse) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductResponse) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetReqMsgId(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetResultCode(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ResultCode = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetResultMsg(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ResultMsg = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetProductKey(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ProductKey = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetInstanceId(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.InstanceId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetName(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.Name = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetDescription(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.Description = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetCategoryId(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.CategoryId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetServiceForm(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ServiceForm = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetAuthorizationMode(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.AuthorizationMode = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetActivationType(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ActivationType = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetNetworkMode(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.NetworkMode = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetExternalId(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.ExternalId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetLongMemoryEnabled(v bool) *DetailBlockchainBotIotsuccessProductResponse {
	s.LongMemoryEnabled = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetCreatedAt(v string) *DetailBlockchainBotIotsuccessProductResponse {
	s.CreatedAt = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetDefaultTemplate(v *OpenApiTemplateInfo) *DetailBlockchainBotIotsuccessProductResponse {
	s.DefaultTemplate = v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductResponse) SetPlugins(v []*OpenApiPluginInfo) *DetailBlockchainBotIotsuccessProductResponse {
	s.Plugins = v
	return s
}

type UpdateBlockchainBotIotsuccessProductRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty"`
	Description       *string `json:"description,omitempty" xml:"description,omitempty"`
	ExternalId        *string `json:"external_id,omitempty" xml:"external_id,omitempty"`
	LongMemoryEnabled *bool   `json:"long_memory_enabled,omitempty" xml:"long_memory_enabled,omitempty"`
}

func (s UpdateBlockchainBotIotsuccessProductRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetAuthToken(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetProductKey(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.ProductKey = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetName(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.Name = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetDescription(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.Description = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetExternalId(v string) *UpdateBlockchainBotIotsuccessProductRequest {
	s.ExternalId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductRequest) SetLongMemoryEnabled(v bool) *UpdateBlockchainBotIotsuccessProductRequest {
	s.LongMemoryEnabled = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	Updated    *bool   `json:"updated,omitempty" xml:"updated,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotsuccessProductResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotsuccessProductResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductResponse) SetResultCode(v string) *UpdateBlockchainBotIotsuccessProductResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductResponse) SetResultMsg(v string) *UpdateBlockchainBotIotsuccessProductResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductResponse) SetProductKey(v string) *UpdateBlockchainBotIotsuccessProductResponse {
	s.ProductKey = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductResponse) SetUpdated(v bool) *UpdateBlockchainBotIotsuccessProductResponse {
	s.Updated = &v
	return s
}

type ListBlockchainBotIotsuccessProductRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty"`
	ExternalId        *string `json:"external_id,omitempty" xml:"external_id,omitempty"`
	// 枚举:LICENSE,INSTANCE
	AuthorizationMode *string `json:"authorization_mode,omitempty" xml:"authorization_mode,omitempty"`
	From              *string `json:"from,omitempty" xml:"from,omitempty"`
	To                *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetName(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.Name = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetExternalId(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.ExternalId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetAuthorizationMode(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.AuthorizationMode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetFrom(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.From = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductRequest) SetTo(v string) *ListBlockchainBotIotsuccessProductRequest {
	s.To = &v
	return s
}

type ListBlockchainBotIotsuccessProductResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string               `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64                `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64                `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64                `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items     []*OpenApiProductItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductResponse) SetItems(v []*OpenApiProductItem) *ListBlockchainBotIotsuccessProductResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductCategoryRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductCategoryRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductCategoryRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductCategoryRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductCategoryRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductCategoryRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductCategoryRequest {
	s.ProductInstanceId = &v
	return s
}

type ListBlockchainBotIotsuccessProductCategoryResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string                `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Categories []*OpenApiCategoryInfo `json:"categories,omitempty" xml:"categories,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductCategoryResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductCategoryResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductCategoryResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductCategoryResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductCategoryResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductCategoryResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductCategoryResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductCategoryResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductCategoryResponse) SetCategories(v []*OpenApiCategoryInfo) *ListBlockchainBotIotsuccessProductCategoryResponse {
	s.Categories = v
	return s
}

type ListBlockchainBotIotsuccessProductTemplateGlobalRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductTemplateGlobalRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductTemplateGlobalRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductTemplateGlobalRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductTemplateGlobalRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductTemplateGlobalRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductTemplateGlobalRequest {
	s.PageSize = &v
	return s
}

type ListBlockchainBotIotsuccessProductTemplateGlobalResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string                `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64                 `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64                 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64                 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items     []*OpenApiTemplateInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductTemplateGlobalResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductTemplateGlobalResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateGlobalResponse) SetItems(v []*OpenApiTemplateInfo) *ListBlockchainBotIotsuccessProductTemplateGlobalResponse {
	s.Items = v
	return s
}

type CreateBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 支持的BCP47语言值，目录为准
	Language        *string                 `json:"language,omitempty" xml:"language,omitempty"`
	VoiceId         *string                 `json:"voice_id,omitempty" xml:"voice_id,omitempty"`
	RolePrompt      *string                 `json:"role_prompt,omitempty" xml:"role_prompt,omitempty"`
	ModelId         *string                 `json:"model_id,omitempty" xml:"model_id,omitempty"`
	VoiceParameters *OpenApiVoiceParameters `json:"voice_parameters,omitempty" xml:"voice_parameters,omitempty"`
	Name            *string                 `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	BaseTemplateId  *string                 `json:"base_template_id,omitempty" xml:"base_template_id,omitempty"`
}

func (s CreateBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetLanguage(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.Language = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetVoiceId(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.VoiceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetRolePrompt(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.RolePrompt = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetModelId(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.ModelId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetVoiceParameters(v *OpenApiVoiceParameters) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.VoiceParameters = v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetName(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateRequest) SetBaseTemplateId(v string) *CreateBlockchainBotIotsuccessProductTemplateRequest {
	s.BaseTemplateId = &v
	return s
}

type CreateBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg       *string                 `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Language        *string                 `json:"language,omitempty" xml:"language,omitempty" require:"true"`
	VoiceId         *string                 `json:"voice_id,omitempty" xml:"voice_id,omitempty" require:"true"`
	RolePrompt      *string                 `json:"role_prompt,omitempty" xml:"role_prompt,omitempty" require:"true"`
	ModelId         *string                 `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	VoiceParameters *OpenApiVoiceParameters `json:"voice_parameters,omitempty" xml:"voice_parameters,omitempty" require:"true"`
	TemplateId      *string                 `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	Name            *string                 `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	DefaultTemplate *bool                   `json:"default_template,omitempty" xml:"default_template,omitempty" require:"true"`
	BaseTemplateId  *string                 `json:"base_template_id,omitempty" xml:"base_template_id,omitempty"`
}

func (s CreateBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetLanguage(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.Language = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetVoiceId(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.VoiceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetRolePrompt(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.RolePrompt = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetModelId(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.ModelId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetVoiceParameters(v *OpenApiVoiceParameters) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.VoiceParameters = v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetTemplateId(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.TemplateId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetName(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetDefaultTemplate(v bool) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.DefaultTemplate = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductTemplateResponse) SetBaseTemplateId(v string) *CreateBlockchainBotIotsuccessProductTemplateResponse {
	s.BaseTemplateId = &v
	return s
}

type ListBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
}

func (s ListBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *ListBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

type ListBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string                `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiTemplateInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductTemplateResponse) SetItems(v []*OpenApiTemplateInfo) *ListBlockchainBotIotsuccessProductTemplateResponse {
	s.Items = v
	return s
}

type DetailBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	TemplateId        *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s DetailBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *DetailBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *DetailBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *DetailBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateRequest) SetTemplateId(v string) *DetailBlockchainBotIotsuccessProductTemplateRequest {
	s.TemplateId = &v
	return s
}

type DetailBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg       *string                 `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Language        *string                 `json:"language,omitempty" xml:"language,omitempty" require:"true"`
	VoiceId         *string                 `json:"voice_id,omitempty" xml:"voice_id,omitempty" require:"true"`
	RolePrompt      *string                 `json:"role_prompt,omitempty" xml:"role_prompt,omitempty" require:"true"`
	ModelId         *string                 `json:"model_id,omitempty" xml:"model_id,omitempty" require:"true"`
	VoiceParameters *OpenApiVoiceParameters `json:"voice_parameters,omitempty" xml:"voice_parameters,omitempty" require:"true"`
	TemplateId      *string                 `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	Name            *string                 `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	DefaultTemplate *bool                   `json:"default_template,omitempty" xml:"default_template,omitempty" require:"true"`
	BaseTemplateId  *string                 `json:"base_template_id,omitempty" xml:"base_template_id,omitempty"`
}

func (s DetailBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetLanguage(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.Language = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetVoiceId(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.VoiceId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetRolePrompt(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.RolePrompt = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetModelId(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.ModelId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetVoiceParameters(v *OpenApiVoiceParameters) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.VoiceParameters = v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetTemplateId(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.TemplateId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetName(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.Name = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetDefaultTemplate(v bool) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.DefaultTemplate = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductTemplateResponse) SetBaseTemplateId(v string) *DetailBlockchainBotIotsuccessProductTemplateResponse {
	s.BaseTemplateId = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	TemplateId        *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	// 支持的BCP47语言值，目录为准
	Language        *string                 `json:"language,omitempty" xml:"language,omitempty"`
	VoiceId         *string                 `json:"voice_id,omitempty" xml:"voice_id,omitempty"`
	RolePrompt      *string                 `json:"role_prompt,omitempty" xml:"role_prompt,omitempty"`
	ModelId         *string                 `json:"model_id,omitempty" xml:"model_id,omitempty"`
	VoiceParameters *OpenApiVoiceParameters `json:"voice_parameters,omitempty" xml:"voice_parameters,omitempty"`
}

func (s UpdateBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetTemplateId(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetLanguage(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.Language = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetVoiceId(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.VoiceId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetRolePrompt(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.RolePrompt = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetModelId(v string) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.ModelId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateRequest) SetVoiceParameters(v *OpenApiVoiceParameters) *UpdateBlockchainBotIotsuccessProductTemplateRequest {
	s.VoiceParameters = v
	return s
}

type UpdateBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	Updated    *bool   `json:"updated,omitempty" xml:"updated,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *UpdateBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *UpdateBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateResponse) SetTemplateId(v string) *UpdateBlockchainBotIotsuccessProductTemplateResponse {
	s.TemplateId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductTemplateResponse) SetUpdated(v bool) *UpdateBlockchainBotIotsuccessProductTemplateResponse {
	s.Updated = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	TemplateId        *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *DeleteBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *DeleteBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateRequest) SetTemplateId(v string) *DeleteBlockchainBotIotsuccessProductTemplateRequest {
	s.TemplateId = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg  *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Deleted    *bool   `json:"deleted,omitempty" xml:"deleted,omitempty" require:"true"`
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *DeleteBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *DeleteBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateResponse) SetDeleted(v bool) *DeleteBlockchainBotIotsuccessProductTemplateResponse {
	s.Deleted = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductTemplateResponse) SetTemplateId(v string) *DeleteBlockchainBotIotsuccessProductTemplateResponse {
	s.TemplateId = &v
	return s
}

type DefaultBlockchainBotIotsuccessProductTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	TemplateId        *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s DefaultBlockchainBotIotsuccessProductTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s DefaultBlockchainBotIotsuccessProductTemplateRequest) GoString() string {
	return s.String()
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateRequest) SetAuthToken(v string) *DefaultBlockchainBotIotsuccessProductTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateRequest) SetProductInstanceId(v string) *DefaultBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateRequest) SetProductKey(v string) *DefaultBlockchainBotIotsuccessProductTemplateRequest {
	s.ProductKey = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateRequest) SetTemplateId(v string) *DefaultBlockchainBotIotsuccessProductTemplateRequest {
	s.TemplateId = &v
	return s
}

type DefaultBlockchainBotIotsuccessProductTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 枚举:NEW_TEMPLATE_SELECTIONS
	EffectiveFor *string `json:"effective_for,omitempty" xml:"effective_for,omitempty" require:"true"`
	TemplateId   *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s DefaultBlockchainBotIotsuccessProductTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s DefaultBlockchainBotIotsuccessProductTemplateResponse) GoString() string {
	return s.String()
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateResponse) SetReqMsgId(v string) *DefaultBlockchainBotIotsuccessProductTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateResponse) SetResultCode(v string) *DefaultBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateResponse) SetResultMsg(v string) *DefaultBlockchainBotIotsuccessProductTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateResponse) SetEffectiveFor(v string) *DefaultBlockchainBotIotsuccessProductTemplateResponse {
	s.EffectiveFor = &v
	return s
}

func (s *DefaultBlockchainBotIotsuccessProductTemplateResponse) SetTemplateId(v string) *DefaultBlockchainBotIotsuccessProductTemplateResponse {
	s.TemplateId = &v
	return s
}

type ListBlockchainBotIotsuccessProductVoiceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	Language          *string `json:"language,omitempty" xml:"language,omitempty" require:"true"`
}

func (s ListBlockchainBotIotsuccessProductVoiceRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductVoiceRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductVoiceRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductVoiceRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductVoiceRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductVoiceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductVoiceRequest) SetLanguage(v string) *ListBlockchainBotIotsuccessProductVoiceRequest {
	s.Language = &v
	return s
}

type ListBlockchainBotIotsuccessProductVoiceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string             `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiVoiceInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductVoiceResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductVoiceResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductVoiceResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductVoiceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductVoiceResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductVoiceResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductVoiceResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductVoiceResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductVoiceResponse) SetItems(v []*OpenApiVoiceInfo) *ListBlockchainBotIotsuccessProductVoiceResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductModelRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	Region            *string `json:"region,omitempty" xml:"region,omitempty" require:"true"`
}

func (s ListBlockchainBotIotsuccessProductModelRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductModelRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductModelRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductModelRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductModelRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelRequest) SetProductKey(v string) *ListBlockchainBotIotsuccessProductModelRequest {
	s.ProductKey = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelRequest) SetRegion(v string) *ListBlockchainBotIotsuccessProductModelRequest {
	s.Region = &v
	return s
}

type ListBlockchainBotIotsuccessProductModelResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string             `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiModelInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductModelResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductModelResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductModelResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductModelResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductModelResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductModelResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductModelResponse) SetItems(v []*OpenApiModelInfo) *ListBlockchainBotIotsuccessProductModelResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductPluginStoreRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 枚举:DEVICE,CLOUD,KNOWLEDGE_BASE,MCP,SKILL
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductPluginStoreRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductPluginStoreRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductPluginStoreRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductPluginStoreRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductPluginStoreRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductPluginStoreRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreRequest) SetType(v string) *ListBlockchainBotIotsuccessProductPluginStoreRequest {
	s.Type = &v
	return s
}

type ListBlockchainBotIotsuccessProductPluginStoreResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string              `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64               `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64               `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64               `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items     []*OpenApiPluginInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductPluginStoreResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductPluginStoreResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginStoreResponse) SetItems(v []*OpenApiPluginInfo) *ListBlockchainBotIotsuccessProductPluginStoreResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductPluginBindingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
}

func (s ListBlockchainBotIotsuccessProductPluginBindingRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductPluginBindingRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductPluginBindingRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductPluginBindingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingRequest) SetProductKey(v string) *ListBlockchainBotIotsuccessProductPluginBindingRequest {
	s.ProductKey = &v
	return s
}

type ListBlockchainBotIotsuccessProductPluginBindingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string                   `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiBoundPluginInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductPluginBindingResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductPluginBindingResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductPluginBindingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductPluginBindingResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductPluginBindingResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductPluginBindingResponse) SetItems(v []*OpenApiBoundPluginInfo) *ListBlockchainBotIotsuccessProductPluginBindingResponse {
	s.Items = v
	return s
}

type BindBlockchainBotIotsuccessProductPluginRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string   `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string   `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string   `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	PluginIds         []*string `json:"plugin_ids,omitempty" xml:"plugin_ids,omitempty" require:"true" type:"Repeated"`
}

func (s BindBlockchainBotIotsuccessProductPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s BindBlockchainBotIotsuccessProductPluginRequest) GoString() string {
	return s.String()
}

func (s *BindBlockchainBotIotsuccessProductPluginRequest) SetAuthToken(v string) *BindBlockchainBotIotsuccessProductPluginRequest {
	s.AuthToken = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginRequest) SetProductInstanceId(v string) *BindBlockchainBotIotsuccessProductPluginRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginRequest) SetProductKey(v string) *BindBlockchainBotIotsuccessProductPluginRequest {
	s.ProductKey = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginRequest) SetPluginIds(v []*string) *BindBlockchainBotIotsuccessProductPluginRequest {
	s.PluginIds = v
	return s
}

type BindBlockchainBotIotsuccessProductPluginResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string   `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	BoundIds  []*string `json:"bound_ids,omitempty" xml:"bound_ids,omitempty" require:"true" type:"Repeated"`
	// 枚举:NEXT_INTERACTION
	EffectiveFor *string `json:"effective_for,omitempty" xml:"effective_for,omitempty" require:"true"`
}

func (s BindBlockchainBotIotsuccessProductPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s BindBlockchainBotIotsuccessProductPluginResponse) GoString() string {
	return s.String()
}

func (s *BindBlockchainBotIotsuccessProductPluginResponse) SetReqMsgId(v string) *BindBlockchainBotIotsuccessProductPluginResponse {
	s.ReqMsgId = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginResponse) SetResultCode(v string) *BindBlockchainBotIotsuccessProductPluginResponse {
	s.ResultCode = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginResponse) SetResultMsg(v string) *BindBlockchainBotIotsuccessProductPluginResponse {
	s.ResultMsg = &v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginResponse) SetBoundIds(v []*string) *BindBlockchainBotIotsuccessProductPluginResponse {
	s.BoundIds = v
	return s
}

func (s *BindBlockchainBotIotsuccessProductPluginResponse) SetEffectiveFor(v string) *BindBlockchainBotIotsuccessProductPluginResponse {
	s.EffectiveFor = &v
	return s
}

type UnbindBlockchainBotIotsuccessProductPluginRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	PluginId          *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 类型正确后由业务守卫判断；缺失或false返回CONFIRM_REQUIRED，只有true执行解绑
	Confirm *bool `json:"confirm,omitempty" xml:"confirm,omitempty"`
}

func (s UnbindBlockchainBotIotsuccessProductPluginRequest) String() string {
	return tea.Prettify(s)
}

func (s UnbindBlockchainBotIotsuccessProductPluginRequest) GoString() string {
	return s.String()
}

func (s *UnbindBlockchainBotIotsuccessProductPluginRequest) SetAuthToken(v string) *UnbindBlockchainBotIotsuccessProductPluginRequest {
	s.AuthToken = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginRequest) SetProductInstanceId(v string) *UnbindBlockchainBotIotsuccessProductPluginRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginRequest) SetProductKey(v string) *UnbindBlockchainBotIotsuccessProductPluginRequest {
	s.ProductKey = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginRequest) SetPluginId(v string) *UnbindBlockchainBotIotsuccessProductPluginRequest {
	s.PluginId = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginRequest) SetConfirm(v bool) *UnbindBlockchainBotIotsuccessProductPluginRequest {
	s.Confirm = &v
	return s
}

type UnbindBlockchainBotIotsuccessProductPluginResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 枚举:NEXT_INTERACTION
	EffectiveFor *string `json:"effective_for,omitempty" xml:"effective_for,omitempty" require:"true"`
	PluginId     *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	ProductKey   *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	Unbound      *bool   `json:"unbound,omitempty" xml:"unbound,omitempty" require:"true"`
}

func (s UnbindBlockchainBotIotsuccessProductPluginResponse) String() string {
	return tea.Prettify(s)
}

func (s UnbindBlockchainBotIotsuccessProductPluginResponse) GoString() string {
	return s.String()
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetReqMsgId(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetResultCode(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.ResultCode = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetResultMsg(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.ResultMsg = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetEffectiveFor(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.EffectiveFor = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetPluginId(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.PluginId = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetProductKey(v string) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.ProductKey = &v
	return s
}

func (s *UnbindBlockchainBotIotsuccessProductPluginResponse) SetUnbound(v bool) *UnbindBlockchainBotIotsuccessProductPluginResponse {
	s.Unbound = &v
	return s
}

type UploadBlockchainBotIotsuccessProductSkillRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	FileName          *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 解码不超过10MiB（评审初值），不得包含目录穿越
	ContentBase64 *string `json:"content_base64,omitempty" xml:"content_base64,omitempty" require:"true"`
	Name          *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Description   *string `json:"description,omitempty" xml:"description,omitempty"`
}

func (s UploadBlockchainBotIotsuccessProductSkillRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadBlockchainBotIotsuccessProductSkillRequest) GoString() string {
	return s.String()
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetAuthToken(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetProductInstanceId(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetFileName(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.FileName = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetContentBase64(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.ContentBase64 = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetName(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.Name = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillRequest) SetDescription(v string) *UploadBlockchainBotIotsuccessProductSkillRequest {
	s.Description = &v
	return s
}

type UploadBlockchainBotIotsuccessProductSkillResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// createSkillPlugin返回插件ID
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 已解析文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 已保存包版本摘要
	Revision   *string             `json:"revision,omitempty" xml:"revision,omitempty" require:"true"`
	SkillCount *int64              `json:"skill_count,omitempty" xml:"skill_count,omitempty" require:"true"`
	Skills     []*OpenApiSkillInfo `json:"skills,omitempty" xml:"skills,omitempty" require:"true" type:"Repeated"`
}

func (s UploadBlockchainBotIotsuccessProductSkillResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadBlockchainBotIotsuccessProductSkillResponse) GoString() string {
	return s.String()
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetReqMsgId(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetResultCode(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetResultMsg(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetPluginId(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.PluginId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetFileName(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.FileName = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetRevision(v string) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.Revision = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetSkillCount(v int64) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.SkillCount = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductSkillResponse) SetSkills(v []*OpenApiSkillInfo) *UploadBlockchainBotIotsuccessProductSkillResponse {
	s.Skills = v
	return s
}

type StatusBlockchainBotIotsuccessProductSkillRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 上传返回的插件ID
	PluginId *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
}

func (s StatusBlockchainBotIotsuccessProductSkillRequest) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductSkillRequest) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductSkillRequest) SetAuthToken(v string) *StatusBlockchainBotIotsuccessProductSkillRequest {
	s.AuthToken = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillRequest) SetProductInstanceId(v string) *StatusBlockchainBotIotsuccessProductSkillRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillRequest) SetPluginId(v string) *StatusBlockchainBotIotsuccessProductSkillRequest {
	s.PluginId = &v
	return s
}

type StatusBlockchainBotIotsuccessProductSkillResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	PluginId  *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 既有Skill配置revision，缺失为null
	Revision *string `json:"revision,omitempty" xml:"revision,omitempty" require:"true"`
	// 已有资产启用状态；不等于安全审核通过
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
	// 已有权威资产安全状态；未接通或源字段不存在为null，不虚构READY
	PublishStatus *string `json:"publish_status,omitempty" xml:"publish_status,omitempty" require:"true"`
	// 源记录有失败原因时脱敏返回，否则null
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty" require:"true"`
}

func (s StatusBlockchainBotIotsuccessProductSkillResponse) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductSkillResponse) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetReqMsgId(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetResultCode(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.ResultCode = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetResultMsg(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.ResultMsg = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetPluginId(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.PluginId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetRevision(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.Revision = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetEnable(v bool) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.Enable = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetPublishStatus(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.PublishStatus = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductSkillResponse) SetErrorMessage(v string) *StatusBlockchainBotIotsuccessProductSkillResponse {
	s.ErrorMessage = &v
	return s
}

type CreateBlockchainBotIotsuccessProductMcpRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	Url               *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	// JSON对象字符串
	Headers *string `json:"headers,omitempty" xml:"headers,omitempty"`
	Name    *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Purpose *string `json:"purpose,omitempty" xml:"purpose,omitempty" require:"true"`
}

func (s CreateBlockchainBotIotsuccessProductMcpRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductMcpRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetAuthToken(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetUrl(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.Url = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetHeaders(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.Headers = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetName(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpRequest) SetPurpose(v string) *CreateBlockchainBotIotsuccessProductMcpRequest {
	s.Purpose = &v
	return s
}

type CreateBlockchainBotIotsuccessProductMcpResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	PluginId  *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	// 枚举:REVIEWING,READY,FAILED
	State       *string   `json:"state,omitempty" xml:"state,omitempty" require:"true"`
	HeaderNames []*string `json:"header_names,omitempty" xml:"header_names,omitempty" require:"true" type:"Repeated"`
	HasSecret   *bool     `json:"has_secret,omitempty" xml:"has_secret,omitempty" require:"true"`
}

func (s CreateBlockchainBotIotsuccessProductMcpResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductMcpResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetReqMsgId(v string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetResultCode(v string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetResultMsg(v string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetPluginId(v string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.PluginId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetState(v string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.State = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetHeaderNames(v []*string) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.HeaderNames = v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductMcpResponse) SetHasSecret(v bool) *CreateBlockchainBotIotsuccessProductMcpResponse {
	s.HasSecret = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductMcpRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PluginId          *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	Url               *string `json:"url,omitempty" xml:"url,omitempty"`
	// JSON对象字符串
	Headers *string `json:"headers,omitempty" xml:"headers,omitempty"`
	Purpose *string `json:"purpose,omitempty" xml:"purpose,omitempty"`
}

func (s UpdateBlockchainBotIotsuccessProductMcpRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductMcpRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetAuthToken(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetPluginId(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.PluginId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetUrl(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.Url = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetHeaders(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.Headers = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpRequest) SetPurpose(v string) *UpdateBlockchainBotIotsuccessProductMcpRequest {
	s.Purpose = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductMcpResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	PluginId  *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
	Updated   *bool   `json:"updated,omitempty" xml:"updated,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotsuccessProductMcpResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductMcpResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductMcpResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotsuccessProductMcpResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpResponse) SetResultCode(v string) *UpdateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpResponse) SetResultMsg(v string) *UpdateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpResponse) SetPluginId(v string) *UpdateBlockchainBotIotsuccessProductMcpResponse {
	s.PluginId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductMcpResponse) SetUpdated(v bool) *UpdateBlockchainBotIotsuccessProductMcpResponse {
	s.Updated = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductMcpRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PluginId          *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductMcpRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductMcpRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductMcpRequest) SetAuthToken(v string) *DeleteBlockchainBotIotsuccessProductMcpRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotsuccessProductMcpRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpRequest) SetPluginId(v string) *DeleteBlockchainBotIotsuccessProductMcpRequest {
	s.PluginId = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductMcpResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Deleted   *bool   `json:"deleted,omitempty" xml:"deleted,omitempty" require:"true"`
	PluginId  *string `json:"plugin_id,omitempty" xml:"plugin_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductMcpResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductMcpResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductMcpResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotsuccessProductMcpResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpResponse) SetResultCode(v string) *DeleteBlockchainBotIotsuccessProductMcpResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpResponse) SetResultMsg(v string) *DeleteBlockchainBotIotsuccessProductMcpResponse {
	s.ResultMsg = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpResponse) SetDeleted(v bool) *DeleteBlockchainBotIotsuccessProductMcpResponse {
	s.Deleted = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductMcpResponse) SetPluginId(v string) *DeleteBlockchainBotIotsuccessProductMcpResponse {
	s.PluginId = &v
	return s
}

type ValidateBlockchainBotIotsuccessProductMcpRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	Url               *string `json:"url,omitempty" xml:"url,omitempty" require:"true"`
	// JSON对象字符串
	Headers *string `json:"headers,omitempty" xml:"headers,omitempty"`
}

func (s ValidateBlockchainBotIotsuccessProductMcpRequest) String() string {
	return tea.Prettify(s)
}

func (s ValidateBlockchainBotIotsuccessProductMcpRequest) GoString() string {
	return s.String()
}

func (s *ValidateBlockchainBotIotsuccessProductMcpRequest) SetAuthToken(v string) *ValidateBlockchainBotIotsuccessProductMcpRequest {
	s.AuthToken = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpRequest) SetProductInstanceId(v string) *ValidateBlockchainBotIotsuccessProductMcpRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpRequest) SetUrl(v string) *ValidateBlockchainBotIotsuccessProductMcpRequest {
	s.Url = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpRequest) SetHeaders(v string) *ValidateBlockchainBotIotsuccessProductMcpRequest {
	s.Headers = &v
	return s
}

type ValidateBlockchainBotIotsuccessProductMcpResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Reachable *bool   `json:"reachable,omitempty" xml:"reachable,omitempty" require:"true"`
	// 应用层鉴权结果；无可判定认证机制时为null，WebSocket握手不等于鉴权成功
	Authenticated *bool `json:"authenticated,omitempty" xml:"authenticated,omitempty" require:"true"`
	// 完成initialize及initialized通知和tools/list；仅握手成功不得为true
	ProtocolReady *bool  `json:"protocol_ready,omitempty" xml:"protocol_ready,omitempty" require:"true"`
	LatencyMs     *int64 `json:"latency_ms,omitempty" xml:"latency_ms,omitempty" require:"true"`
}

func (s ValidateBlockchainBotIotsuccessProductMcpResponse) String() string {
	return tea.Prettify(s)
}

func (s ValidateBlockchainBotIotsuccessProductMcpResponse) GoString() string {
	return s.String()
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetReqMsgId(v string) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetResultCode(v string) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultCode = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetResultMsg(v string) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.ResultMsg = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetReachable(v bool) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.Reachable = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetAuthenticated(v bool) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.Authenticated = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetProtocolReady(v bool) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.ProtocolReady = &v
	return s
}

func (s *ValidateBlockchainBotIotsuccessProductMcpResponse) SetLatencyMs(v int64) *ValidateBlockchainBotIotsuccessProductMcpResponse {
	s.LatencyMs = &v
	return s
}

type ImportBlockchainBotIotsuccessProductDeviceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 当前租户业务产品标识
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 设备MAC列表；沿已有校验、去重与数量限制
	UidList []*string `json:"uid_list,omitempty" xml:"uid_list,omitempty" require:"true" type:"Repeated"`
	// 可选产品模板标识，适配为已有templateAgentId
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty"`
}

func (s ImportBlockchainBotIotsuccessProductDeviceRequest) String() string {
	return tea.Prettify(s)
}

func (s ImportBlockchainBotIotsuccessProductDeviceRequest) GoString() string {
	return s.String()
}

func (s *ImportBlockchainBotIotsuccessProductDeviceRequest) SetAuthToken(v string) *ImportBlockchainBotIotsuccessProductDeviceRequest {
	s.AuthToken = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceRequest) SetProductInstanceId(v string) *ImportBlockchainBotIotsuccessProductDeviceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceRequest) SetProductKey(v string) *ImportBlockchainBotIotsuccessProductDeviceRequest {
	s.ProductKey = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceRequest) SetUidList(v []*string) *ImportBlockchainBotIotsuccessProductDeviceRequest {
	s.UidList = v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceRequest) SetTemplateId(v string) *ImportBlockchainBotIotsuccessProductDeviceRequest {
	s.TemplateId = &v
	return s
}

type ImportBlockchainBotIotsuccessProductDeviceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 已有导入链已提交的MAC，不等于注册完成或已激活
	SuccessUidList []*string `json:"success_uid_list,omitempty" xml:"success_uid_list,omitempty" require:"true" type:"Repeated"`
	// 已有设备记录的MAC，可能仍在REGISTERING；沿旧名单语义
	ExistedUidList []*string `json:"existed_uid_list,omitempty" xml:"existed_uid_list,omitempty" require:"true" type:"Repeated"`
	// 已有MAC校验判定无效的输入
	InvalidUidList []*string `json:"invalid_uid_list,omitempty" xml:"invalid_uid_list,omitempty" require:"true" type:"Repeated"`
}

func (s ImportBlockchainBotIotsuccessProductDeviceResponse) String() string {
	return tea.Prettify(s)
}

func (s ImportBlockchainBotIotsuccessProductDeviceResponse) GoString() string {
	return s.String()
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetReqMsgId(v string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetResultCode(v string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.ResultCode = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetResultMsg(v string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.ResultMsg = &v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetSuccessUidList(v []*string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.SuccessUidList = v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetExistedUidList(v []*string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.ExistedUidList = v
	return s
}

func (s *ImportBlockchainBotIotsuccessProductDeviceResponse) SetInvalidUidList(v []*string) *ImportBlockchainBotIotsuccessProductDeviceResponse {
	s.InvalidUidList = v
	return s
}

type StatusBlockchainBotIotsuccessProductDeviceImportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 认证租户内产品标识
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 要查询的设备MAC列表，不查询新建task
	UidList []*string `json:"uid_list,omitempty" xml:"uid_list,omitempty" require:"true" type:"Repeated"`
}

func (s StatusBlockchainBotIotsuccessProductDeviceImportRequest) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductDeviceImportRequest) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportRequest) SetAuthToken(v string) *StatusBlockchainBotIotsuccessProductDeviceImportRequest {
	s.AuthToken = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportRequest) SetProductInstanceId(v string) *StatusBlockchainBotIotsuccessProductDeviceImportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportRequest) SetProductKey(v string) *StatusBlockchainBotIotsuccessProductDeviceImportRequest {
	s.ProductKey = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportRequest) SetUidList(v []*string) *StatusBlockchainBotIotsuccessProductDeviceImportRequest {
	s.UidList = v
	return s
}

type StatusBlockchainBotIotsuccessProductDeviceImportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string                          `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiDeviceImportStatusItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s StatusBlockchainBotIotsuccessProductDeviceImportResponse) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductDeviceImportResponse) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportResponse) SetReqMsgId(v string) *StatusBlockchainBotIotsuccessProductDeviceImportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportResponse) SetResultCode(v string) *StatusBlockchainBotIotsuccessProductDeviceImportResponse {
	s.ResultCode = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportResponse) SetResultMsg(v string) *StatusBlockchainBotIotsuccessProductDeviceImportResponse {
	s.ResultMsg = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductDeviceImportResponse) SetItems(v []*OpenApiDeviceImportStatusItem) *StatusBlockchainBotIotsuccessProductDeviceImportResponse {
	s.Items = v
	return s
}

type CreateBlockchainBotIotsuccessProductKnowledgebaseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	Description       *string `json:"description,omitempty" xml:"description,omitempty"`
	// 实例ID，非必填，可用于产品实例间知识库隔离。
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetAuthToken(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetProductInstanceId(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetName(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetDescription(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.Description = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetInstanceId(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.InstanceId = &v
	return s
}

type CreateBlockchainBotIotsuccessProductKnowledgebaseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 映射kbName
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 映射kbDescription
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 枚举:OFFICIAL,CUSTOM
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
	Enable   *bool   `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
	// 映射docCount
	ContentCount   *int64 `json:"content_count,omitempty" xml:"content_count,omitempty" require:"true"`
	ParagraphCount *int64 `json:"paragraph_count,omitempty" xml:"paragraph_count,omitempty" require:"true"`
	// 沿现有关联查询聚合；不新增版本账本
	AssociatedProductKeys []*string `json:"associated_product_keys,omitempty" xml:"associated_product_keys,omitempty" require:"true" type:"Repeated"`
	// 归属实例ID（按实例创建的知识库）；租户范围库为 null
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) GoString() string {
	return s.String()
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetReqMsgId(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultCode(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultMsg(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetKbId(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.KbId = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetName(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Name = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetDescription(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Description = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetProvider(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Provider = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetEnable(v bool) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Enable = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetContentCount(v int64) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ContentCount = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetParagraphCount(v int64) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ParagraphCount = &v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetAssociatedProductKeys(v []*string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.AssociatedProductKeys = v
	return s
}

func (s *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetInstanceId(v string) *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.InstanceId = &v
	return s
}

type ListBlockchainBotIotsuccessProductKnowledgebaseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty"`
	// 实例ID：按实例严格过滤（instance_id = 该值，不包含租户范围库）；不传=租户全量
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetName(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.Name = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) SetInstanceId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.InstanceId = &v
	return s
}

type ListBlockchainBotIotsuccessProductKnowledgebaseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string          `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64           `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64           `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64           `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items     []*OpenApiKbInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseResponse) SetItems(v []*OpenApiKbInfo) *ListBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Items = v
	return s
}

type DetailBlockchainBotIotsuccessProductKnowledgebaseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
}

func (s DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) SetAuthToken(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.AuthToken = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) SetProductInstanceId(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) SetKbId(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.KbId = &v
	return s
}

type DetailBlockchainBotIotsuccessProductKnowledgebaseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 映射kbName
	Name *string `json:"name,omitempty" xml:"name,omitempty" require:"true"`
	// 映射kbDescription
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// 枚举:OFFICIAL,CUSTOM
	Provider *string `json:"provider,omitempty" xml:"provider,omitempty" require:"true"`
	Enable   *bool   `json:"enable,omitempty" xml:"enable,omitempty" require:"true"`
	// 映射docCount
	ContentCount   *int64 `json:"content_count,omitempty" xml:"content_count,omitempty" require:"true"`
	ParagraphCount *int64 `json:"paragraph_count,omitempty" xml:"paragraph_count,omitempty" require:"true"`
	// 沿现有关联查询聚合；不新增版本账本
	AssociatedProductKeys []*string `json:"associated_product_keys,omitempty" xml:"associated_product_keys,omitempty" require:"true" type:"Repeated"`
	// 归属实例ID（按实例创建的知识库）；租户范围库为 null
	InstanceId *string `json:"instance_id,omitempty" xml:"instance_id,omitempty"`
}

func (s DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) String() string {
	return tea.Prettify(s)
}

func (s DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) GoString() string {
	return s.String()
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetReqMsgId(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultCode(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultCode = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultMsg(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultMsg = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetKbId(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.KbId = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetName(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Name = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetDescription(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Description = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetProvider(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Provider = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetEnable(v bool) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Enable = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetContentCount(v int64) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ContentCount = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetParagraphCount(v int64) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ParagraphCount = &v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetAssociatedProductKeys(v []*string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.AssociatedProductKeys = v
	return s
}

func (s *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse) SetInstanceId(v string) *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.InstanceId = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	Name              *string `json:"name,omitempty" xml:"name,omitempty"`
	Description       *string `json:"description,omitempty" xml:"description,omitempty"`
}

func (s UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetAuthToken(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetProductInstanceId(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetKbId(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.KbId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetName(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.Name = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) SetDescription(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.Description = &v
	return s
}

type UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	Updated   *bool   `json:"updated,omitempty" xml:"updated,omitempty" require:"true"`
}

func (s UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) GoString() string {
	return s.String()
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetReqMsgId(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultCode(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultMsg(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetKbId(v string) *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.KbId = &v
	return s
}

func (s *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse) SetUpdated(v bool) *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Updated = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) SetAuthToken(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) SetKbId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest {
	s.KbId = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Deleted   *bool   `json:"deleted,omitempty" xml:"deleted,omitempty" require:"true"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultCode(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) SetResultMsg(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.ResultMsg = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) SetDeleted(v bool) *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.Deleted = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse) SetKbId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse {
	s.KbId = &v
	return s
}

type UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	FileName          *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 解码不超过10MiB（评审初值），不得包含目录穿越
	ContentBase64 *string `json:"content_base64,omitempty" xml:"content_base64,omitempty" require:"true"`
	// 枚举:TXT,MD,JSON,CSV,XLSX,XLS,DOCX,DOC,PDF
	FileType *string `json:"file_type,omitempty" xml:"file_type,omitempty" require:"true"`
}

func (s UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) GoString() string {
	return s.String()
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetAuthToken(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetProductInstanceId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetKbId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.KbId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetFileName(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.FileName = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetContentBase64(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.ContentBase64 = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetFileType(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.FileType = &v
	return s
}

type UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 已有ai_knowledge_document.doc_id
	DocId *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
	// 已有解析任务关联，接纳时可能尚未分配
	ParseTaskId *string `json:"parse_task_id,omitempty" xml:"parse_task_id,omitempty" require:"true"`
	// 枚举:PENDING,PROCESSING,COMPLETED,FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 现有文档error_message，脱敏返回
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty" require:"true"`
}

func (s UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) GoString() string {
	return s.String()
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetReqMsgId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultCode(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultMsg(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetKbId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.KbId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetDocId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.DocId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetParseTaskId(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ParseTaskId = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetStatus(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.Status = &v
	return s
}

func (s *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetErrorMessage(v string) *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ErrorMessage = &v
	return s
}

type StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 上传返回的已有文档ID
	DocId *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
}

func (s StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetAuthToken(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.AuthToken = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetProductInstanceId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetKbId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.KbId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetDocId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.DocId = &v
	return s
}

type StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 已有ai_knowledge_document.doc_id
	DocId *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
	// 已有解析任务关联，接纳时可能尚未分配
	ParseTaskId *string `json:"parse_task_id,omitempty" xml:"parse_task_id,omitempty" require:"true"`
	// 枚举:PENDING,PROCESSING,COMPLETED,FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 现有文档error_message，脱敏返回
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty" require:"true"`
	// 文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 文件类型
	FileType *string `json:"file_type,omitempty" xml:"file_type,omitempty"`
	// 文件大小（字节）
	FileSize *string `json:"file_size,omitempty" xml:"file_size,omitempty"`
	// 解析开始时间（ISO 8601 带时区；未开始为 null）
	ParseStartTime *string `json:"parse_start_time,omitempty" xml:"parse_start_time,omitempty"`
	// 创建时间（ISO 8601 带时区）
	CreatedAt *string `json:"created_at,omitempty" xml:"created_at,omitempty" require:"true"`
}

func (s StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetReqMsgId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultCode(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultCode = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultMsg(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultMsg = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetKbId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.KbId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetDocId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.DocId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetParseTaskId(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ParseTaskId = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetStatus(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.Status = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetErrorMessage(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ErrorMessage = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetFileName(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.FileName = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetFileType(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.FileType = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetFileSize(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.FileSize = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetParseStartTime(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ParseStartTime = &v
	return s
}

func (s *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetCreatedAt(v string) *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.CreatedAt = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	DocId             *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetAuthToken(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetProductInstanceId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetKbId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.KbId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetDocId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.DocId = &v
	return s
}

type DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	DocId     *string `json:"doc_id,omitempty" xml:"doc_id,omitempty" require:"true"`
	Deleted   *bool   `json:"deleted,omitempty" xml:"deleted,omitempty" require:"true"`
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) GoString() string {
	return s.String()
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetReqMsgId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultCode(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultMsg(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultMsg = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetKbId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.KbId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetDocId(v string) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.DocId = &v
	return s
}

func (s *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetDeleted(v bool) *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.Deleted = &v
	return s
}

type SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 枚举:ANY,ALL
	Combine  *string   `json:"combine,omitempty" xml:"combine,omitempty" require:"true"`
	Keywords []*string `json:"keywords,omitempty" xml:"keywords,omitempty" type:"Repeated"`
	Intents  []*string `json:"intents,omitempty" xml:"intents,omitempty" type:"Repeated"`
	Entities []*string `json:"entities,omitempty" xml:"entities,omitempty" type:"Repeated"`
}

func (s SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) String() string {
	return tea.Prettify(s)
}

func (s SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) GoString() string {
	return s.String()
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetAuthToken(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.AuthToken = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetProductInstanceId(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetKbId(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.KbId = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetCombine(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.Combine = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetKeywords(v []*string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.Keywords = v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetIntents(v []*string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.Intents = v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) SetEntities(v []*string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest {
	s.Entities = v
	return s
}

type SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	KbId      *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	Updated   *bool   `json:"updated,omitempty" xml:"updated,omitempty" require:"true"`
}

func (s SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) String() string {
	return tea.Prettify(s)
}

func (s SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) GoString() string {
	return s.String()
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) SetReqMsgId(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) SetResultCode(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse {
	s.ResultCode = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) SetResultMsg(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse {
	s.ResultMsg = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) SetKbId(v string) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse {
	s.KbId = &v
	return s
}

func (s *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse) SetUpdated(v bool) *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse {
	s.Updated = &v
	return s
}

type TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	KbId              *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	Query             *string `json:"query,omitempty" xml:"query,omitempty" require:"true"`
	TopK              *int64  `json:"top_k,omitempty" xml:"top_k,omitempty"`
}

func (s TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) String() string {
	return tea.Prettify(s)
}

func (s TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) GoString() string {
	return s.String()
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) SetAuthToken(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest {
	s.AuthToken = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) SetProductInstanceId(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) SetKbId(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest {
	s.KbId = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) SetQuery(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest {
	s.Query = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) SetTopK(v int64) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest {
	s.TopK = &v
	return s
}

type TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string              `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiRecallItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) String() string {
	return tea.Prettify(s)
}

func (s TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) GoString() string {
	return s.String()
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) SetReqMsgId(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse {
	s.ReqMsgId = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) SetResultCode(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse {
	s.ResultCode = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) SetResultMsg(v string) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse {
	s.ResultMsg = &v
	return s
}

func (s *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse) SetItems(v []*OpenApiRecallItem) *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductLicenseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 枚举:INACTIVE,ACTIVE,EXPIRED
	ActivationState *string `json:"activation_state,omitempty" xml:"activation_state,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductLicenseRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductLicenseRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetProductKey(v string) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.ProductKey = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseRequest) SetActivationState(v string) *ListBlockchainBotIotsuccessProductLicenseRequest {
	s.ActivationState = &v
	return s
}

type ListBlockchainBotIotsuccessProductLicenseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string               `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64                `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64                `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64                `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items     []*OpenApiLicenseItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductLicenseResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductLicenseResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductLicenseResponse) SetItems(v []*OpenApiLicenseItem) *ListBlockchainBotIotsuccessProductLicenseResponse {
	s.Items = v
	return s
}

type OverviewBlockchainBotIotsuccessProductQuotaRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
}

func (s OverviewBlockchainBotIotsuccessProductQuotaRequest) String() string {
	return tea.Prettify(s)
}

func (s OverviewBlockchainBotIotsuccessProductQuotaRequest) GoString() string {
	return s.String()
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaRequest) SetAuthToken(v string) *OverviewBlockchainBotIotsuccessProductQuotaRequest {
	s.AuthToken = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaRequest) SetProductInstanceId(v string) *OverviewBlockchainBotIotsuccessProductQuotaRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaRequest) SetProductKey(v string) *OverviewBlockchainBotIotsuccessProductQuotaRequest {
	s.ProductKey = &v
	return s
}

type OverviewBlockchainBotIotsuccessProductQuotaResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 枚举:LICENSE,INSTANCE
	AuthorizationMode *string `json:"authorization_mode,omitempty" xml:"authorization_mode,omitempty" require:"true"`
	// 枚举:LICENSES,INSTANCE_POOL
	Scope *string `json:"scope,omitempty" xml:"scope,omitempty" require:"true"`
	// 多产品关联同一实例池时为true，池消费不等于单产品独占消费
	SharedPool *bool `json:"shared_pool,omitempty" xml:"shared_pool,omitempty" require:"true"`
	// 枚举:AGENT_REQUEST
	ResourceType *string `json:"resource_type,omitempty" xml:"resource_type,omitempty" require:"true"`
	Total        *int64  `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	Used         *int64  `json:"used,omitempty" xml:"used,omitempty" require:"true"`
	// total-used，保留负值
	Remaining *int64 `json:"remaining,omitempty" xml:"remaining,omitempty" require:"true"`
	// 额度点，不是token或音频秒数；枚举:QUOTA_POINT
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty" require:"true"`
	AsOf *string `json:"as_of,omitempty" xml:"as_of,omitempty" require:"true"`
}

func (s OverviewBlockchainBotIotsuccessProductQuotaResponse) String() string {
	return tea.Prettify(s)
}

func (s OverviewBlockchainBotIotsuccessProductQuotaResponse) GoString() string {
	return s.String()
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetReqMsgId(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.ReqMsgId = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetResultCode(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.ResultCode = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetResultMsg(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.ResultMsg = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetAuthorizationMode(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.AuthorizationMode = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetScope(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.Scope = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetSharedPool(v bool) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.SharedPool = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetResourceType(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.ResourceType = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetTotal(v int64) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.Total = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetUsed(v int64) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.Used = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetRemaining(v int64) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.Remaining = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetUnit(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.Unit = &v
	return s
}

func (s *OverviewBlockchainBotIotsuccessProductQuotaResponse) SetAsOf(v string) *OverviewBlockchainBotIotsuccessProductQuotaResponse {
	s.AsOf = &v
	return s
}

type ListBlockchainBotIotsuccessProductQuotaConsumptionRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	ProductKey        *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	PageIndex         *int64  `json:"page_index,omitempty" xml:"page_index,omitempty"`
	PageSize          *int64  `json:"page_size,omitempty" xml:"page_size,omitempty"`
	From              *string `json:"from,omitempty" xml:"from,omitempty" require:"true"`
	To                *string `json:"to,omitempty" xml:"to,omitempty" require:"true"`
	// 枚举:DAY,WEEK,MONTH
	Granularity *string `json:"granularity,omitempty" xml:"granularity,omitempty" require:"true"`
}

func (s ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetProductKey(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.ProductKey = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetFrom(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.From = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetTo(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.To = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) SetGranularity(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest {
	s.Granularity = &v
	return s
}

type ListBlockchainBotIotsuccessProductQuotaConsumptionResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Total     *int64  `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	PageIndex *int64  `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	PageSize  *int64  `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 枚举:LICENSES,INSTANCE_POOL
	Scope      *string `json:"scope,omitempty" xml:"scope,omitempty" require:"true"`
	SharedPool *bool   `json:"shared_pool,omitempty" xml:"shared_pool,omitempty" require:"true"`
	// 枚举:AGENT_REQUEST
	ResourceType *string `json:"resource_type,omitempty" xml:"resource_type,omitempty" require:"true"`
	// 枚举:QUOTA_POINT
	Unit *string `json:"unit,omitempty" xml:"unit,omitempty" require:"true"`
	// 所有入口切换并完成在途处理和基准余额保存后的可靠覆盖起点；未知为null
	CoverageFrom *string `json:"coverage_from,omitempty" xml:"coverage_from,omitempty" require:"true"`
	// 当前请求范围中所有周期均有已提交流水覆盖
	Complete *bool `json:"complete,omitempty" xml:"complete,omitempty" require:"true"`
	// 本次强一致查询时点，不是完整结算水位或跨页快照
	AsOf  *string                        `json:"as_of,omitempty" xml:"as_of,omitempty" require:"true"`
	Items []*OpenApiQuotaConsumptionItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetScope(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.Scope = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetSharedPool(v bool) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.SharedPool = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetResourceType(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.ResourceType = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetUnit(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.Unit = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetCoverageFrom(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.CoverageFrom = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetComplete(v bool) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.Complete = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetAsOf(v string) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.AsOf = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse) SetItems(v []*OpenApiQuotaConsumptionItem) *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse {
	s.Items = v
	return s
}

type StatusBlockchainBotIoaProductDeviceImportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 认证租户内产品标识
	ProductKey *string `json:"product_key,omitempty" xml:"product_key,omitempty" require:"true"`
	// 要查询的设备MAC列表，不查询新建task
	UidList []*string `json:"uid_list,omitempty" xml:"uid_list,omitempty" require:"true" type:"Repeated"`
}

func (s StatusBlockchainBotIoaProductDeviceImportRequest) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIoaProductDeviceImportRequest) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIoaProductDeviceImportRequest) SetAuthToken(v string) *StatusBlockchainBotIoaProductDeviceImportRequest {
	s.AuthToken = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportRequest) SetProductInstanceId(v string) *StatusBlockchainBotIoaProductDeviceImportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportRequest) SetProductKey(v string) *StatusBlockchainBotIoaProductDeviceImportRequest {
	s.ProductKey = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportRequest) SetUidList(v []*string) *StatusBlockchainBotIoaProductDeviceImportRequest {
	s.UidList = v
	return s
}

type StatusBlockchainBotIoaProductDeviceImportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string                          `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	Items     []*OpenApiDeviceImportStatusItem `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s StatusBlockchainBotIoaProductDeviceImportResponse) String() string {
	return tea.Prettify(s)
}

func (s StatusBlockchainBotIoaProductDeviceImportResponse) GoString() string {
	return s.String()
}

func (s *StatusBlockchainBotIoaProductDeviceImportResponse) SetReqMsgId(v string) *StatusBlockchainBotIoaProductDeviceImportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportResponse) SetResultCode(v string) *StatusBlockchainBotIoaProductDeviceImportResponse {
	s.ResultCode = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportResponse) SetResultMsg(v string) *StatusBlockchainBotIoaProductDeviceImportResponse {
	s.ResultMsg = &v
	return s
}

func (s *StatusBlockchainBotIoaProductDeviceImportResponse) SetItems(v []*OpenApiDeviceImportStatusItem) *StatusBlockchainBotIoaProductDeviceImportResponse {
	s.Items = v
	return s
}

type ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 知识库ID
	KbId *string `json:"kb_id,omitempty" xml:"kb_id,omitempty" require:"true"`
	// 当前页码（从 1 起）
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty"`
	// 每页条数（最大 100）
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 按解析状态过滤：PENDING/PROCESSING/COMPLETED/FAILED（可选）
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetAuthToken(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.AuthToken = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetProductInstanceId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetKbId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.KbId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) SetStatus(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest {
	s.Status = &v
	return s
}

type ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 过滤后总条数
	Total *int64 `json:"total,omitempty" xml:"total,omitempty" require:"true"`
	// 当前页码（从 1 起）
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
	// 每页条数（最大 100）
	PageSize *int64                   `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	Items    []*OpenApiKbDocumentInfo `json:"items,omitempty" xml:"items,omitempty" require:"true" type:"Repeated"`
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) String() string {
	return tea.Prettify(s)
}

func (s ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) GoString() string {
	return s.String()
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetReqMsgId(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultCode(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultCode = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetResultMsg(v string) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetTotal(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.Total = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetPageIndex(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.PageIndex = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetPageSize(v int64) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.PageSize = &v
	return s
}

func (s *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse) SetItems(v []*OpenApiKbDocumentInfo) *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse {
	s.Items = v
	return s
}

type CreateAntcloudGatewayxFileUploadRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 上传文件作用的openapi method
	ApiCode *string `json:"api_code,omitempty" xml:"api_code,omitempty" require:"true"`
	// 文件标签，多个标签;分割
	FileLabel *string `json:"file_label,omitempty" xml:"file_label,omitempty" maxLength:"100"`
	// 自定义的文件元数据
	FileMetadata *string `json:"file_metadata,omitempty" xml:"file_metadata,omitempty" maxLength:"1000"`
	// 文件名，不传则随机生成文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" maxLength:"100"`
	// 文件的多媒体类型
	MimeType *string `json:"mime_type,omitempty" xml:"mime_type,omitempty"`
	// 产品方的api归属集群，即productInstanceId
	ApiCluster *string `json:"api_cluster,omitempty" xml:"api_cluster,omitempty"`
}

func (s CreateAntcloudGatewayxFileUploadRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntcloudGatewayxFileUploadRequest) GoString() string {
	return s.String()
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetAuthToken(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetApiCode(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.ApiCode = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetFileLabel(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.FileLabel = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetFileMetadata(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.FileMetadata = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetFileName(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.FileName = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetMimeType(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.MimeType = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadRequest) SetApiCluster(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.ApiCluster = &v
	return s
}

type CreateAntcloudGatewayxFileUploadResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 上传有效期
	ExpiredTime *string `json:"expired_time,omitempty" xml:"expired_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 32位文件唯一id
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// 放入http请求头里
	UploadHeaders []*XNameValuePair `json:"upload_headers,omitempty" xml:"upload_headers,omitempty" type:"Repeated"`
	// 文件上传地址
	UploadUrl *string `json:"upload_url,omitempty" xml:"upload_url,omitempty"`
}

func (s CreateAntcloudGatewayxFileUploadResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntcloudGatewayxFileUploadResponse) GoString() string {
	return s.String()
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetReqMsgId(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetResultCode(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetResultMsg(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetExpiredTime(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.ExpiredTime = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetFileId(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.FileId = &v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetUploadHeaders(v []*XNameValuePair) *CreateAntcloudGatewayxFileUploadResponse {
	s.UploadHeaders = v
	return s
}

func (s *CreateAntcloudGatewayxFileUploadResponse) SetUploadUrl(v string) *CreateAntcloudGatewayxFileUploadResponse {
	s.UploadUrl = &v
	return s
}

type Client struct {
	Endpoint                *string
	RegionId                *string
	AccessKeyId             *string
	AccessKeySecret         *string
	Protocol                *string
	UserAgent               *string
	ReadTimeout             *int
	ConnectTimeout          *int
	HttpProxy               *string
	HttpsProxy              *string
	Socks5Proxy             *string
	Socks5NetWork           *string
	NoProxy                 *string
	MaxIdleConns            *int
	SecurityToken           *string
	MaxIdleTimeMillis       *int
	KeepAliveDurationMillis *int
	MaxRequests             *int
	MaxRequestsPerHost      *int
}

// Description:
//
// # Init client with Config
//
// @param config - config contains the necessary information to create a client
func NewClient(config *Config) (*Client, error) {
	client := new(Client)
	err := client.Init(config)
	return client, err
}

func (client *Client) Init(config *Config) (_err error) {
	if tea.BoolValue(util.IsUnset(config)) {
		_err = tea.NewSDKError(map[string]interface{}{
			"code":    "ParameterMissing",
			"message": "'config' can not be unset",
		})
		return _err
	}

	client.AccessKeyId = config.AccessKeyId
	client.AccessKeySecret = config.AccessKeySecret
	client.SecurityToken = config.SecurityToken
	client.Endpoint = config.Endpoint
	client.Protocol = config.Protocol
	client.UserAgent = config.UserAgent
	client.ReadTimeout = util.DefaultNumber(config.ReadTimeout, tea.Int(20000))
	client.ConnectTimeout = util.DefaultNumber(config.ConnectTimeout, tea.Int(20000))
	client.HttpProxy = config.HttpProxy
	client.HttpsProxy = config.HttpsProxy
	client.NoProxy = config.NoProxy
	client.Socks5Proxy = config.Socks5Proxy
	client.Socks5NetWork = config.Socks5NetWork
	client.MaxIdleConns = util.DefaultNumber(config.MaxIdleConns, tea.Int(60000))
	client.MaxIdleTimeMillis = util.DefaultNumber(config.MaxIdleTimeMillis, tea.Int(5))
	client.KeepAliveDurationMillis = util.DefaultNumber(config.KeepAliveDurationMillis, tea.Int(5000))
	client.MaxRequests = util.DefaultNumber(config.MaxRequests, tea.Int(100))
	client.MaxRequestsPerHost = util.DefaultNumber(config.MaxRequestsPerHost, tea.Int(100))
	return nil
}

// Description:
//
// # Encapsulate the request and invoke the network
//
// @param action - api name
//
// @param protocol - http or https
//
// @param method - e.g. GET
//
// @param pathname - pathname of every api
//
// @param request - which contains request params
//
// @param runtime - which controls some details of call api, such as retry times
//
// @return the response
func (client *Client) DoRequest(version *string, action *string, protocol *string, method *string, pathname *string, request map[string]interface{}, headers map[string]*string, runtime *util.RuntimeOptions) (_result map[string]interface{}, _err error) {
	_err = tea.Validate(runtime)
	if _err != nil {
		return _result, _err
	}
	_runtime := map[string]interface{}{
		"timeouted":          "retry",
		"readTimeout":        tea.IntValue(util.DefaultNumber(runtime.ReadTimeout, client.ReadTimeout)),
		"connectTimeout":     tea.IntValue(util.DefaultNumber(runtime.ConnectTimeout, client.ConnectTimeout)),
		"httpProxy":          tea.StringValue(util.DefaultString(runtime.HttpProxy, client.HttpProxy)),
		"httpsProxy":         tea.StringValue(util.DefaultString(runtime.HttpsProxy, client.HttpsProxy)),
		"noProxy":            tea.StringValue(util.DefaultString(runtime.NoProxy, client.NoProxy)),
		"maxIdleConns":       tea.IntValue(util.DefaultNumber(runtime.MaxIdleConns, client.MaxIdleConns)),
		"maxIdleTimeMillis":  tea.IntValue(client.MaxIdleTimeMillis),
		"keepAliveDuration":  tea.IntValue(client.KeepAliveDurationMillis),
		"maxRequests":        tea.IntValue(client.MaxRequests),
		"maxRequestsPerHost": tea.IntValue(client.MaxRequestsPerHost),
		"retry": map[string]interface{}{
			"retryable":   tea.BoolValue(runtime.Autoretry),
			"maxAttempts": tea.IntValue(util.DefaultNumber(runtime.MaxAttempts, tea.Int(3))),
		},
		"backoff": map[string]interface{}{
			"policy": tea.StringValue(util.DefaultString(runtime.BackoffPolicy, tea.String("no"))),
			"period": tea.IntValue(util.DefaultNumber(runtime.BackoffPeriod, tea.Int(1))),
		},
		"ignoreSSL": tea.BoolValue(runtime.IgnoreSSL),
	}

	_resp := make(map[string]interface{})
	for _retryTimes := 0; tea.BoolValue(tea.AllowRetry(_runtime["retry"], tea.Int(_retryTimes))); _retryTimes++ {
		if _retryTimes > 0 {
			_backoffTime := tea.GetBackoffTime(_runtime["backoff"], tea.Int(_retryTimes))
			if tea.IntValue(_backoffTime) > 0 {
				tea.Sleep(_backoffTime)
			}
		}

		_resp, _err = func() (map[string]interface{}, error) {
			request_ := tea.NewRequest()
			request_.Protocol = util.DefaultString(client.Protocol, protocol)
			request_.Method = method
			request_.Pathname = pathname
			request_.Query = map[string]*string{
				"method":           action,
				"version":          version,
				"sign_type":        tea.String("HmacSHA1"),
				"req_time":         antchainutil.GetTimestamp(),
				"req_msg_id":       antchainutil.GetNonce(),
				"access_key":       client.AccessKeyId,
				"base_sdk_version": tea.String("TeaSDK-2.0"),
				"sdk_version":      tea.String("1.5.7"),
				"_prod_code":       tea.String("IOTAGENT"),
				"_prod_channel":    tea.String("undefined"),
			}
			if !tea.BoolValue(util.Empty(client.SecurityToken)) {
				request_.Query["security_token"] = client.SecurityToken
			}

			request_.Headers = tea.Merge(map[string]*string{
				"host":       util.DefaultString(client.Endpoint, tea.String("openapi.antchain.antgroup.com")),
				"user-agent": util.GetUserAgent(client.UserAgent),
			}, headers)
			tmp := util.AnyifyMapValue(rpcutil.Query(request))
			request_.Body = tea.ToReader(util.ToFormString(tmp))
			request_.Headers["content-type"] = tea.String("application/x-www-form-urlencoded")
			signedParam := tea.Merge(request_.Query,
				rpcutil.Query(request))
			request_.Query["sign"] = antchainutil.GetSignature(signedParam, client.AccessKeySecret)
			response_, _err := tea.DoRequest(request_, _runtime)
			if _err != nil {
				return _result, _err
			}
			raw, _err := util.ReadAsString(response_.Body)
			if _err != nil {
				return _result, _err
			}

			obj := util.ParseJSON(raw)
			res, _err := util.AssertAsMap(obj)
			if _err != nil {
				return _result, _err
			}

			resp, _err := util.AssertAsMap(res["response"])
			if _err != nil {
				return _result, _err
			}

			if tea.BoolValue(antchainutil.HasError(raw, client.AccessKeySecret)) {
				_err = tea.NewSDKError(map[string]interface{}{
					"message": resp["result_msg"],
					"data":    resp,
					"code":    resp["result_code"],
				})
				return _result, _err
			}

			_result = resp
			return _result, _err
		}()
		if !tea.BoolValue(tea.Retryable(_err)) {
			break
		}
	}

	return _resp, _err
}

// Description:
//
// Description: 查询租户下的userid
//
// Summary: 查询租户下的userid
func (client *Client) QueryBlockchainBotIotagentUserids(request *QueryBlockchainBotIotagentUseridsRequest) (_result *QueryBlockchainBotIotagentUseridsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentUseridsResponse{}
	_body, _err := client.QueryBlockchainBotIotagentUseridsEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询租户下的userid
//
// Summary: 查询租户下的userid
func (client *Client) QueryBlockchainBotIotagentUseridsEx(request *QueryBlockchainBotIotagentUseridsRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentUseridsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentUseridsResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.userids.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 测试用
//
// Summary: 测试用
func (client *Client) TestBlockchainBotIotagentPlugin(request *TestBlockchainBotIotagentPluginRequest) (_result *TestBlockchainBotIotagentPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TestBlockchainBotIotagentPluginResponse{}
	_body, _err := client.TestBlockchainBotIotagentPluginEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 测试用
//
// Summary: 测试用
func (client *Client) TestBlockchainBotIotagentPluginEx(request *TestBlockchainBotIotagentPluginRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *TestBlockchainBotIotagentPluginResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("blockchain.bot.iotagent.plugin.test"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			testBlockchainBotIotagentPluginResponse := &TestBlockchainBotIotagentPluginResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = testBlockchainBotIotagentPluginResponse
			return _result, _err
		}

		uploadHeaders := antchainutil.ParseUploadHeaders(uploadResp.UploadHeaders)
		_err = antchainutil.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl)
		if _err != nil {
			return _result, _err
		}
		request.FileId = uploadResp.FileId
		request.FileObject = nil
	}

	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &TestBlockchainBotIotagentPluginResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.plugin.test"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取智能体信息
//
// Summary: 获取智能体信息
func (client *Client) QueryBlockchainBotIoaAgent(request *QueryBlockchainBotIoaAgentRequest) (_result *QueryBlockchainBotIoaAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIoaAgentResponse{}
	_body, _err := client.QueryBlockchainBotIoaAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取智能体信息
//
// Summary: 获取智能体信息
func (client *Client) QueryBlockchainBotIoaAgentEx(request *QueryBlockchainBotIoaAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIoaAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIoaAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.ioa.agent.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 更新智能体信息
//
// Summary: 更新智能体信息
func (client *Client) SaveBlockchainBotIoaAgent(request *SaveBlockchainBotIoaAgentRequest) (_result *SaveBlockchainBotIoaAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SaveBlockchainBotIoaAgentResponse{}
	_body, _err := client.SaveBlockchainBotIoaAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 更新智能体信息
//
// Summary: 更新智能体信息
func (client *Client) SaveBlockchainBotIoaAgentEx(request *SaveBlockchainBotIoaAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SaveBlockchainBotIoaAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SaveBlockchainBotIoaAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.ioa.agent.save"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询用户可选的模板列表详情
//
// Summary: 查询用户可选的模板列表详情
func (client *Client) QueryBlockchainBotIoaTemplates(request *QueryBlockchainBotIoaTemplatesRequest) (_result *QueryBlockchainBotIoaTemplatesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIoaTemplatesResponse{}
	_body, _err := client.QueryBlockchainBotIoaTemplatesEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询用户可选的模板列表详情
//
// Summary: 查询用户可选的模板列表详情
func (client *Client) QueryBlockchainBotIoaTemplatesEx(request *QueryBlockchainBotIoaTemplatesRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIoaTemplatesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIoaTemplatesResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.ioa.templates.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询聊天记录
//
// Summary: 查询聊天记录
func (client *Client) QueryBlockchainBotAgentchatHistory(request *QueryBlockchainBotAgentchatHistoryRequest) (_result *QueryBlockchainBotAgentchatHistoryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotAgentchatHistoryResponse{}
	_body, _err := client.QueryBlockchainBotAgentchatHistoryEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询聊天记录
//
// Summary: 查询聊天记录
func (client *Client) QueryBlockchainBotAgentchatHistoryEx(request *QueryBlockchainBotAgentchatHistoryRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotAgentchatHistoryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotAgentchatHistoryResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.agentchat.history.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询 Session 列表
//
// Summary: 查询 Session 列表
func (client *Client) QueryBlockchainBotAgentSessions(request *QueryBlockchainBotAgentSessionsRequest) (_result *QueryBlockchainBotAgentSessionsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotAgentSessionsResponse{}
	_body, _err := client.QueryBlockchainBotAgentSessionsEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询 Session 列表
//
// Summary: 查询 Session 列表
func (client *Client) QueryBlockchainBotAgentSessionsEx(request *QueryBlockchainBotAgentSessionsRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotAgentSessionsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotAgentSessionsResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.agent.sessions.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询ai设备可用状态
//
// Summary: 查询ai设备可用状态
func (client *Client) QueryBlockchainBotIotagentAidevice(request *QueryBlockchainBotIotagentAideviceRequest) (_result *QueryBlockchainBotIotagentAideviceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentAideviceResponse{}
	_body, _err := client.QueryBlockchainBotIotagentAideviceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询ai设备可用状态
//
// Summary: 查询ai设备可用状态
func (client *Client) QueryBlockchainBotIotagentAideviceEx(request *QueryBlockchainBotIotagentAideviceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentAideviceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentAideviceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.aidevice.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询物模型上报数据时间范围
//
// Summary: 查询物模型上报数据时间范围
func (client *Client) QueryBlockchainBotIotagentThingmodelrange(request *QueryBlockchainBotIotagentThingmodelrangeRequest) (_result *QueryBlockchainBotIotagentThingmodelrangeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentThingmodelrangeResponse{}
	_body, _err := client.QueryBlockchainBotIotagentThingmodelrangeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询物模型上报数据时间范围
//
// Summary: 查询物模型上报数据时间范围
func (client *Client) QueryBlockchainBotIotagentThingmodelrangeEx(request *QueryBlockchainBotIotagentThingmodelrangeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentThingmodelrangeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentThingmodelrangeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.thingmodelrange.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询物模型上报数据
//
// Summary: 查询物模型上报数据
func (client *Client) QueryBlockchainBotIotagentThingmodeldata(request *QueryBlockchainBotIotagentThingmodeldataRequest) (_result *QueryBlockchainBotIotagentThingmodeldataResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentThingmodeldataResponse{}
	_body, _err := client.QueryBlockchainBotIotagentThingmodeldataEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询物模型上报数据
//
// Summary: 查询物模型上报数据
func (client *Client) QueryBlockchainBotIotagentThingmodeldataEx(request *QueryBlockchainBotIotagentThingmodeldataRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentThingmodeldataResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentThingmodeldataResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.thingmodeldata.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: IoT智能体插件签约URL获取接口
//
// Summary: IoT智能体插件签约URL获取接口
func (client *Client) GetsignurlBlockchainBotIotagentPlugincontract(request *GetsignurlBlockchainBotIotagentPlugincontractRequest) (_result *GetsignurlBlockchainBotIotagentPlugincontractResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetsignurlBlockchainBotIotagentPlugincontractResponse{}
	_body, _err := client.GetsignurlBlockchainBotIotagentPlugincontractEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: IoT智能体插件签约URL获取接口
//
// Summary: IoT智能体插件签约URL获取接口
func (client *Client) GetsignurlBlockchainBotIotagentPlugincontractEx(request *GetsignurlBlockchainBotIotagentPlugincontractRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetsignurlBlockchainBotIotagentPlugincontractResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetsignurlBlockchainBotIotagentPlugincontractResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.plugincontract.getsignurl"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: IoT智能体插件签约查询接口
//
// Summary: IoT智能体插件签约查询接口
func (client *Client) QueryBlockchainBotIotagentPlugincontract(request *QueryBlockchainBotIotagentPlugincontractRequest) (_result *QueryBlockchainBotIotagentPlugincontractResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentPlugincontractResponse{}
	_body, _err := client.QueryBlockchainBotIotagentPlugincontractEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: IoT智能体插件签约查询接口
//
// Summary: IoT智能体插件签约查询接口
func (client *Client) QueryBlockchainBotIotagentPlugincontractEx(request *QueryBlockchainBotIotagentPlugincontractRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentPlugincontractResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentPlugincontractResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.plugincontract.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 根据tenant获取tenant下的userId
//
// Summary: 根据tenant获取tenant下的userId
func (client *Client) QueryBlockchainBotIotagentUserid(request *QueryBlockchainBotIotagentUseridRequest) (_result *QueryBlockchainBotIotagentUseridResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentUseridResponse{}
	_body, _err := client.QueryBlockchainBotIotagentUseridEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 根据tenant获取tenant下的userId
//
// Summary: 根据tenant获取tenant下的userId
func (client *Client) QueryBlockchainBotIotagentUseridEx(request *QueryBlockchainBotIotagentUseridRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentUseridResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentUseridResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.userid.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 根据tenant获取featureId
//
// Summary: 根据tenant获取featureId
func (client *Client) QueryBlockchainBotIotagentFeature(request *QueryBlockchainBotIotagentFeatureRequest) (_result *QueryBlockchainBotIotagentFeatureResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentFeatureResponse{}
	_body, _err := client.QueryBlockchainBotIotagentFeatureEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 根据tenant获取featureId
//
// Summary: 根据tenant获取featureId
func (client *Client) QueryBlockchainBotIotagentFeatureEx(request *QueryBlockchainBotIotagentFeatureRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentFeatureResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentFeatureResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.feature.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体创建
//
// Summary: 智能体创建
func (client *Client) CreateBlockchainBotIotagentAgent(request *CreateBlockchainBotIotagentAgentRequest) (_result *CreateBlockchainBotIotagentAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotagentAgentResponse{}
	_body, _err := client.CreateBlockchainBotIotagentAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体创建
//
// Summary: 智能体创建
func (client *Client) CreateBlockchainBotIotagentAgentEx(request *CreateBlockchainBotIotagentAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotagentAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agent.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体更新
//
// Summary: 智能体更新
func (client *Client) UpdateBlockchainBotIotagentAgent(request *UpdateBlockchainBotIotagentAgentRequest) (_result *UpdateBlockchainBotIotagentAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotagentAgentResponse{}
	_body, _err := client.UpdateBlockchainBotIotagentAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体更新
//
// Summary: 智能体更新
func (client *Client) UpdateBlockchainBotIotagentAgentEx(request *UpdateBlockchainBotIotagentAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotagentAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agent.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体删除
//
// Summary: 智能体删除
func (client *Client) DeleteBlockchainBotIotagentAgent(request *DeleteBlockchainBotIotagentAgentRequest) (_result *DeleteBlockchainBotIotagentAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DeleteBlockchainBotIotagentAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体删除
//
// Summary: 智能体删除
func (client *Client) DeleteBlockchainBotIotagentAgentEx(request *DeleteBlockchainBotIotagentAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotagentAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agent.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体列表
//
// Summary: 智能体列表
func (client *Client) ListBlockchainBotIotagentAgent(request *ListBlockchainBotIotagentAgentRequest) (_result *ListBlockchainBotIotagentAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotagentAgentResponse{}
	_body, _err := client.ListBlockchainBotIotagentAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体列表
//
// Summary: 智能体列表
func (client *Client) ListBlockchainBotIotagentAgentEx(request *ListBlockchainBotIotagentAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotagentAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agent.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体团队创建
//
// Summary: 智能体团队创建
func (client *Client) CreateBlockchainBotIotagentAgentteam(request *CreateBlockchainBotIotagentAgentteamRequest) (_result *CreateBlockchainBotIotagentAgentteamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotagentAgentteamResponse{}
	_body, _err := client.CreateBlockchainBotIotagentAgentteamEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体团队创建
//
// Summary: 智能体团队创建
func (client *Client) CreateBlockchainBotIotagentAgentteamEx(request *CreateBlockchainBotIotagentAgentteamRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotagentAgentteamResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotagentAgentteamResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agentteam.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体团队编辑
//
// Summary: 智能体团队编辑
func (client *Client) UpdateBlockchainBotIotagentAgentteam(request *UpdateBlockchainBotIotagentAgentteamRequest) (_result *UpdateBlockchainBotIotagentAgentteamResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotagentAgentteamResponse{}
	_body, _err := client.UpdateBlockchainBotIotagentAgentteamEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体团队编辑
//
// Summary: 智能体团队编辑
func (client *Client) UpdateBlockchainBotIotagentAgentteamEx(request *UpdateBlockchainBotIotagentAgentteamRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotagentAgentteamResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotagentAgentteamResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agentteam.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体详情
//
// Summary: 智能体详情
func (client *Client) DetailBlockchainBotIotagentAgent(request *DetailBlockchainBotIotagentAgentRequest) (_result *DetailBlockchainBotIotagentAgentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DetailBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DetailBlockchainBotIotagentAgentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体详情
//
// Summary: 智能体详情
func (client *Client) DetailBlockchainBotIotagentAgentEx(request *DetailBlockchainBotIotagentAgentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DetailBlockchainBotIotagentAgentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DetailBlockchainBotIotagentAgentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.agent.detail"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: session创建
//
// Summary: session创建
func (client *Client) CreateBlockchainBotIotagentSession(request *CreateBlockchainBotIotagentSessionRequest) (_result *CreateBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotagentSessionResponse{}
	_body, _err := client.CreateBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: session创建
//
// Summary: session创建
func (client *Client) CreateBlockchainBotIotagentSessionEx(request *CreateBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: seesion名字修改
//
// Summary: seesion名字修改
func (client *Client) RenameBlockchainBotIotagentSession(request *RenameBlockchainBotIotagentSessionRequest) (_result *RenameBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RenameBlockchainBotIotagentSessionResponse{}
	_body, _err := client.RenameBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: seesion名字修改
//
// Summary: seesion名字修改
func (client *Client) RenameBlockchainBotIotagentSessionEx(request *RenameBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RenameBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RenameBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.rename"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: session删除
//
// Summary: session删除
func (client *Client) DeleteBlockchainBotIotagentSession(request *DeleteBlockchainBotIotagentSessionRequest) (_result *DeleteBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DeleteBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: session删除
//
// Summary: session删除
func (client *Client) DeleteBlockchainBotIotagentSessionEx(request *DeleteBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: session对话历史
//
// Summary: session对话历史
func (client *Client) HistoryBlockchainBotIotagentSession(request *HistoryBlockchainBotIotagentSessionRequest) (_result *HistoryBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &HistoryBlockchainBotIotagentSessionResponse{}
	_body, _err := client.HistoryBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: session对话历史
//
// Summary: session对话历史
func (client *Client) HistoryBlockchainBotIotagentSessionEx(request *HistoryBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *HistoryBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &HistoryBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.history"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: session 列表
//
// Summary: session 列表
func (client *Client) ListBlockchainBotIotagentSession(request *ListBlockchainBotIotagentSessionRequest) (_result *ListBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotagentSessionResponse{}
	_body, _err := client.ListBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: session 列表
//
// Summary: session 列表
func (client *Client) ListBlockchainBotIotagentSessionEx(request *ListBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
//
// Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
func (client *Client) ChatBlockchainBotIotagentSession(request *ChatBlockchainBotIotagentSessionRequest) (_result *ChatBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ChatBlockchainBotIotagentSessionResponse{}
	_body, _err := client.ChatBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
//
// Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
func (client *Client) ChatBlockchainBotIotagentSessionEx(request *ChatBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ChatBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ChatBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.chat"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 会话打断
//
// Summary: 会话打断
func (client *Client) InterruptBlockchainBotIotagentSession(request *InterruptBlockchainBotIotagentSessionRequest) (_result *InterruptBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &InterruptBlockchainBotIotagentSessionResponse{}
	_body, _err := client.InterruptBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 会话打断
//
// Summary: 会话打断
func (client *Client) InterruptBlockchainBotIotagentSessionEx(request *InterruptBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *InterruptBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &InterruptBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.interrupt"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 智能体消息/指令推送
//
// Summary: 智能体消息/指令推送
func (client *Client) PushBlockchainBotIotagentMessage(request *PushBlockchainBotIotagentMessageRequest) (_result *PushBlockchainBotIotagentMessageResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushBlockchainBotIotagentMessageResponse{}
	_body, _err := client.PushBlockchainBotIotagentMessageEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 智能体消息/指令推送
//
// Summary: 智能体消息/指令推送
func (client *Client) PushBlockchainBotIotagentMessageEx(request *PushBlockchainBotIotagentMessageRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushBlockchainBotIotagentMessageResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PushBlockchainBotIotagentMessageResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.message.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询智能体消息/指令推送状态
//
// Summary: 查询智能体消息/指令推送状态
func (client *Client) QuerypushstatusBlockchainBotIotagentMessage(request *QuerypushstatusBlockchainBotIotagentMessageRequest) (_result *QuerypushstatusBlockchainBotIotagentMessageResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QuerypushstatusBlockchainBotIotagentMessageResponse{}
	_body, _err := client.QuerypushstatusBlockchainBotIotagentMessageEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询智能体消息/指令推送状态
//
// Summary: 查询智能体消息/指令推送状态
func (client *Client) QuerypushstatusBlockchainBotIotagentMessageEx(request *QuerypushstatusBlockchainBotIotagentMessageRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QuerypushstatusBlockchainBotIotagentMessageResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QuerypushstatusBlockchainBotIotagentMessageResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.message.querypushstatus"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: session下的文件列表
//
// Summary: session下的文件列表
func (client *Client) ListfilesBlockchainBotIotagentSession(request *ListfilesBlockchainBotIotagentSessionRequest) (_result *ListfilesBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListfilesBlockchainBotIotagentSessionResponse{}
	_body, _err := client.ListfilesBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: session下的文件列表
//
// Summary: session下的文件列表
func (client *Client) ListfilesBlockchainBotIotagentSessionEx(request *ListfilesBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListfilesBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListfilesBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.listfiles"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 文件下载
//
// Summary: 文件下载
func (client *Client) FliedownloadBlockchainBotIotagentSession(request *FliedownloadBlockchainBotIotagentSessionRequest) (_result *FliedownloadBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FliedownloadBlockchainBotIotagentSessionResponse{}
	_body, _err := client.FliedownloadBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 文件下载
//
// Summary: 文件下载
func (client *Client) FliedownloadBlockchainBotIotagentSessionEx(request *FliedownloadBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *FliedownloadBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &FliedownloadBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.fliedownload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 文件预览
//
// Summary: 文件预览
func (client *Client) FilepreviewBlockchainBotIotagentSession(request *FilepreviewBlockchainBotIotagentSessionRequest) (_result *FilepreviewBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FilepreviewBlockchainBotIotagentSessionResponse{}
	_body, _err := client.FilepreviewBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 文件预览
//
// Summary: 文件预览
func (client *Client) FilepreviewBlockchainBotIotagentSessionEx(request *FilepreviewBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *FilepreviewBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &FilepreviewBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.filepreview"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 插件接口
//
// Summary: 插件接口
func (client *Client) PushBlockchainBotIotagentAudioscribe(request *PushBlockchainBotIotagentAudioscribeRequest) (_result *PushBlockchainBotIotagentAudioscribeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushBlockchainBotIotagentAudioscribeResponse{}
	_body, _err := client.PushBlockchainBotIotagentAudioscribeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 插件接口
//
// Summary: 插件接口
func (client *Client) PushBlockchainBotIotagentAudioscribeEx(request *PushBlockchainBotIotagentAudioscribeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushBlockchainBotIotagentAudioscribeResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("blockchain.bot.iotagent.audioscribe.push"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			pushBlockchainBotIotagentAudioscribeResponse := &PushBlockchainBotIotagentAudioscribeResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = pushBlockchainBotIotagentAudioscribeResponse
			return _result, _err
		}

		uploadHeaders := antchainutil.ParseUploadHeaders(uploadResp.UploadHeaders)
		_err = antchainutil.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl)
		if _err != nil {
			return _result, _err
		}
		request.FileId = uploadResp.FileId
		request.FileObject = nil
	}

	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PushBlockchainBotIotagentAudioscribeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.audioscribe.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 插件通用HTTP接口
//
// Summary: 插件通用HTTP接口
func (client *Client) ExecBlockchainBotIotagentPlugin(request *ExecBlockchainBotIotagentPluginRequest) (_result *ExecBlockchainBotIotagentPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecBlockchainBotIotagentPluginResponse{}
	_body, _err := client.ExecBlockchainBotIotagentPluginEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 插件通用HTTP接口
//
// Summary: 插件通用HTTP接口
func (client *Client) ExecBlockchainBotIotagentPluginEx(request *ExecBlockchainBotIotagentPluginRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecBlockchainBotIotagentPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecBlockchainBotIotagentPluginResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.plugin.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 文件上传
//
// Summary: 文件上传
func (client *Client) PushBlockchainBotIotagentWorkspace(request *PushBlockchainBotIotagentWorkspaceRequest) (_result *PushBlockchainBotIotagentWorkspaceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushBlockchainBotIotagentWorkspaceResponse{}
	_body, _err := client.PushBlockchainBotIotagentWorkspaceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 文件上传
//
// Summary: 文件上传
func (client *Client) PushBlockchainBotIotagentWorkspaceEx(request *PushBlockchainBotIotagentWorkspaceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushBlockchainBotIotagentWorkspaceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PushBlockchainBotIotagentWorkspaceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.workspace.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 文件上传确认
//
// Summary: 文件上传确认
func (client *Client) ConfirmBlockchainBotIotagentWorkspace(request *ConfirmBlockchainBotIotagentWorkspaceRequest) (_result *ConfirmBlockchainBotIotagentWorkspaceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ConfirmBlockchainBotIotagentWorkspaceResponse{}
	_body, _err := client.ConfirmBlockchainBotIotagentWorkspaceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 文件上传确认
//
// Summary: 文件上传确认
func (client *Client) ConfirmBlockchainBotIotagentWorkspaceEx(request *ConfirmBlockchainBotIotagentWorkspaceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ConfirmBlockchainBotIotagentWorkspaceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ConfirmBlockchainBotIotagentWorkspaceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.workspace.confirm"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询设备的云音乐登录状态及用户/VIP 信息。
//
// Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
func (client *Client) StatusBlockchainBotIotagentMusic(request *StatusBlockchainBotIotagentMusicRequest) (_result *StatusBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StatusBlockchainBotIotagentMusicResponse{}
	_body, _err := client.StatusBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询设备的云音乐登录状态及用户/VIP 信息。
//
// Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
func (client *Client) StatusBlockchainBotIotagentMusicEx(request *StatusBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StatusBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StatusBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.status"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
//
// Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
func (client *Client) LoginurlBlockchainBotIotagentMusic(request *LoginurlBlockchainBotIotagentMusicRequest) (_result *LoginurlBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &LoginurlBlockchainBotIotagentMusicResponse{}
	_body, _err := client.LoginurlBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
//
// Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
func (client *Client) LoginurlBlockchainBotIotagentMusicEx(request *LoginurlBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *LoginurlBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &LoginurlBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.loginurl"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询云音乐播放历史
//
// Summary: 查询云音乐播放历史
func (client *Client) PlayhistoryBlockchainBotIotagentMusic(request *PlayhistoryBlockchainBotIotagentMusicRequest) (_result *PlayhistoryBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PlayhistoryBlockchainBotIotagentMusicResponse{}
	_body, _err := client.PlayhistoryBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询云音乐播放历史
//
// Summary: 查询云音乐播放历史
func (client *Client) PlayhistoryBlockchainBotIotagentMusicEx(request *PlayhistoryBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PlayhistoryBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PlayhistoryBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.playhistory"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 分页查询红心歌曲
//
// Summary: 分页查询红心歌曲
func (client *Client) FavoritesBlockchainBotIotagentMusic(request *FavoritesBlockchainBotIotagentMusicRequest) (_result *FavoritesBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FavoritesBlockchainBotIotagentMusicResponse{}
	_body, _err := client.FavoritesBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 分页查询红心歌曲
//
// Summary: 分页查询红心歌曲
func (client *Client) FavoritesBlockchainBotIotagentMusicEx(request *FavoritesBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *FavoritesBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &FavoritesBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.favorites"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询指定歌曲的歌词。
//
// Summary: 查询指定歌曲的歌词。
func (client *Client) LyricsBlockchainBotIotagentMusic(request *LyricsBlockchainBotIotagentMusicRequest) (_result *LyricsBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &LyricsBlockchainBotIotagentMusicResponse{}
	_body, _err := client.LyricsBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询指定歌曲的歌词。
//
// Summary: 查询指定歌曲的歌词。
func (client *Client) LyricsBlockchainBotIotagentMusicEx(request *LyricsBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *LyricsBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &LyricsBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.lyrics"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 对一首歌进行红心/取消红心操作。
//
// Summary: 对一首歌进行红心/取消红心操作。
func (client *Client) LikeBlockchainBotIotagentMusic(request *LikeBlockchainBotIotagentMusicRequest) (_result *LikeBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &LikeBlockchainBotIotagentMusicResponse{}
	_body, _err := client.LikeBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 对一首歌进行红心/取消红心操作。
//
// Summary: 对一首歌进行红心/取消红心操作。
func (client *Client) LikeBlockchainBotIotagentMusicEx(request *LikeBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *LikeBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &LikeBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.like"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 退出云音乐登录，清理 token
//
// Summary: 退出云音乐登录，清理 token
func (client *Client) LogoutBlockchainBotIotagentMusic(request *LogoutBlockchainBotIotagentMusicRequest) (_result *LogoutBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &LogoutBlockchainBotIotagentMusicResponse{}
	_body, _err := client.LogoutBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 退出云音乐登录，清理 token
//
// Summary: 退出云音乐登录，清理 token
func (client *Client) LogoutBlockchainBotIotagentMusicEx(request *LogoutBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *LogoutBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &LogoutBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.logout"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 云音乐回调接口
//
// Summary: 云音乐回调接口
func (client *Client) CallbackBlockchainBotIotagentMusic(request *CallbackBlockchainBotIotagentMusicRequest) (_result *CallbackBlockchainBotIotagentMusicResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CallbackBlockchainBotIotagentMusicResponse{}
	_body, _err := client.CallbackBlockchainBotIotagentMusicEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 云音乐回调接口
//
// Summary: 云音乐回调接口
func (client *Client) CallbackBlockchainBotIotagentMusicEx(request *CallbackBlockchainBotIotagentMusicRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CallbackBlockchainBotIotagentMusicResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CallbackBlockchainBotIotagentMusicResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.music.callback"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
//
// Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
func (client *Client) UsageBlockchainBotIotagentSession(request *UsageBlockchainBotIotagentSessionRequest) (_result *UsageBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UsageBlockchainBotIotagentSessionResponse{}
	_body, _err := client.UsageBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
//
// Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
func (client *Client) UsageBlockchainBotIotagentSessionEx(request *UsageBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UsageBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UsageBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.usage"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 会话上下文处理操作
//
// Summary: 会话上下文处理操作
func (client *Client) ActionBlockchainBotIotagentSessioncontext(request *ActionBlockchainBotIotagentSessioncontextRequest) (_result *ActionBlockchainBotIotagentSessioncontextResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ActionBlockchainBotIotagentSessioncontextResponse{}
	_body, _err := client.ActionBlockchainBotIotagentSessioncontextEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 会话上下文处理操作
//
// Summary: 会话上下文处理操作
func (client *Client) ActionBlockchainBotIotagentSessioncontextEx(request *ActionBlockchainBotIotagentSessioncontextRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ActionBlockchainBotIotagentSessioncontextResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ActionBlockchainBotIotagentSessioncontextResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.sessioncontext.action"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询上下文压缩操作结果
//
// Summary: 查询上下文压缩操作结果
func (client *Client) QueryBlockchainBotIotagentSessioncontextaction(request *QueryBlockchainBotIotagentSessioncontextactionRequest) (_result *QueryBlockchainBotIotagentSessioncontextactionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotIotagentSessioncontextactionResponse{}
	_body, _err := client.QueryBlockchainBotIotagentSessioncontextactionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询上下文压缩操作结果
//
// Summary: 查询上下文压缩操作结果
func (client *Client) QueryBlockchainBotIotagentSessioncontextactionEx(request *QueryBlockchainBotIotagentSessioncontextactionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotIotagentSessioncontextactionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotIotagentSessioncontextactionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.sessioncontextaction.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
//
// Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
func (client *Client) QueryBlockchainBotAgentDailysummary(request *QueryBlockchainBotAgentDailysummaryRequest) (_result *QueryBlockchainBotAgentDailysummaryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryBlockchainBotAgentDailysummaryResponse{}
	_body, _err := client.QueryBlockchainBotAgentDailysummaryEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
//
// Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
func (client *Client) QueryBlockchainBotAgentDailysummaryEx(request *QueryBlockchainBotAgentDailysummaryRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryBlockchainBotAgentDailysummaryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryBlockchainBotAgentDailysummaryResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.agent.dailysummary.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
//
// Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
func (client *Client) GenerateBlockchainBotAgentDailysummary(request *GenerateBlockchainBotAgentDailysummaryRequest) (_result *GenerateBlockchainBotAgentDailysummaryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GenerateBlockchainBotAgentDailysummaryResponse{}
	_body, _err := client.GenerateBlockchainBotAgentDailysummaryEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
//
// Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
func (client *Client) GenerateBlockchainBotAgentDailysummaryEx(request *GenerateBlockchainBotAgentDailysummaryRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GenerateBlockchainBotAgentDailysummaryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GenerateBlockchainBotAgentDailysummaryResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.agent.dailysummary.generate"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
//
// Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
func (client *Client) TrajectoryBlockchainBotIotagentSession(request *TrajectoryBlockchainBotIotagentSessionRequest) (_result *TrajectoryBlockchainBotIotagentSessionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TrajectoryBlockchainBotIotagentSessionResponse{}
	_body, _err := client.TrajectoryBlockchainBotIotagentSessionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
//
// Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
func (client *Client) TrajectoryBlockchainBotIotagentSessionEx(request *TrajectoryBlockchainBotIotagentSessionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *TrajectoryBlockchainBotIotagentSessionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &TrajectoryBlockchainBotIotagentSessionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.trajectory"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询单轮/操作的执行步骤详情，展开执行树
//
// Summary: 查询单轮/操作的执行步骤详情，展开执行树
func (client *Client) StepsBlockchainBotIotagentSessionTrajectory(request *StepsBlockchainBotIotagentSessionTrajectoryRequest) (_result *StepsBlockchainBotIotagentSessionTrajectoryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StepsBlockchainBotIotagentSessionTrajectoryResponse{}
	_body, _err := client.StepsBlockchainBotIotagentSessionTrajectoryEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询单轮/操作的执行步骤详情，展开执行树
//
// Summary: 查询单轮/操作的执行步骤详情，展开执行树
func (client *Client) StepsBlockchainBotIotagentSessionTrajectoryEx(request *StepsBlockchainBotIotagentSessionTrajectoryRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StepsBlockchainBotIotagentSessionTrajectoryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StepsBlockchainBotIotagentSessionTrajectoryResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.trajectory.steps"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
//
// Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
func (client *Client) UploadurlBlockchainBotIotagentFiles(request *UploadurlBlockchainBotIotagentFilesRequest) (_result *UploadurlBlockchainBotIotagentFilesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadurlBlockchainBotIotagentFilesResponse{}
	_body, _err := client.UploadurlBlockchainBotIotagentFilesEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
//
// Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
func (client *Client) UploadurlBlockchainBotIotagentFilesEx(request *UploadurlBlockchainBotIotagentFilesRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadurlBlockchainBotIotagentFilesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadurlBlockchainBotIotagentFilesResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.files.uploadurl"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
//
// Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
func (client *Client) ConfirmBlockchainBotIotagentFiles(request *ConfirmBlockchainBotIotagentFilesRequest) (_result *ConfirmBlockchainBotIotagentFilesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ConfirmBlockchainBotIotagentFilesResponse{}
	_body, _err := client.ConfirmBlockchainBotIotagentFilesEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
//
// Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
func (client *Client) ConfirmBlockchainBotIotagentFilesEx(request *ConfirmBlockchainBotIotagentFilesRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ConfirmBlockchainBotIotagentFilesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ConfirmBlockchainBotIotagentFilesResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.files.confirm"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
//
// Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
func (client *Client) FileurlBlockchainBotIotagentFiles(request *FileurlBlockchainBotIotagentFilesRequest) (_result *FileurlBlockchainBotIotagentFilesResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FileurlBlockchainBotIotagentFilesResponse{}
	_body, _err := client.FileurlBlockchainBotIotagentFilesEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
//
// Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
func (client *Client) FileurlBlockchainBotIotagentFilesEx(request *FileurlBlockchainBotIotagentFilesRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *FileurlBlockchainBotIotagentFilesResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &FileurlBlockchainBotIotagentFilesResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.files.fileurl"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
//
// Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
func (client *Client) MountBlockchainBotIotagentKb(request *MountBlockchainBotIotagentKbRequest) (_result *MountBlockchainBotIotagentKbResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &MountBlockchainBotIotagentKbResponse{}
	_body, _err := client.MountBlockchainBotIotagentKbEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
//
// Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
func (client *Client) MountBlockchainBotIotagentKbEx(request *MountBlockchainBotIotagentKbRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *MountBlockchainBotIotagentKbResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &MountBlockchainBotIotagentKbResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.kb.mount"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
//
// Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
func (client *Client) UnmountBlockchainBotIotagentKb(request *UnmountBlockchainBotIotagentKbRequest) (_result *UnmountBlockchainBotIotagentKbResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UnmountBlockchainBotIotagentKbResponse{}
	_body, _err := client.UnmountBlockchainBotIotagentKbEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
//
// Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
func (client *Client) UnmountBlockchainBotIotagentKbEx(request *UnmountBlockchainBotIotagentKbRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UnmountBlockchainBotIotagentKbResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UnmountBlockchainBotIotagentKbResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.kb.unmount"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
//
// Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
func (client *Client) ListBlockchainBotIotagentKb(request *ListBlockchainBotIotagentKbRequest) (_result *ListBlockchainBotIotagentKbResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotagentKbResponse{}
	_body, _err := client.ListBlockchainBotIotagentKbEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
//
// Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
func (client *Client) ListBlockchainBotIotagentKbEx(request *ListBlockchainBotIotagentKbRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotagentKbResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotagentKbResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.kb.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
//
// Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
func (client *Client) ListBlockchainBotIotagentModel(request *ListBlockchainBotIotagentModelRequest) (_result *ListBlockchainBotIotagentModelResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotagentModelResponse{}
	_body, _err := client.ListBlockchainBotIotagentModelEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
//
// Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
func (client *Client) ListBlockchainBotIotagentModelEx(request *ListBlockchainBotIotagentModelRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotagentModelResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotagentModelResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.model.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
//
// Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
func (client *Client) UpdateBlockchainBotIotagentTask(request *UpdateBlockchainBotIotagentTaskRequest) (_result *UpdateBlockchainBotIotagentTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotagentTaskResponse{}
	_body, _err := client.UpdateBlockchainBotIotagentTaskEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
//
// Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
func (client *Client) UpdateBlockchainBotIotagentTaskEx(request *UpdateBlockchainBotIotagentTaskRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotagentTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotagentTaskResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.task.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
//
// Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
func (client *Client) DeleteBlockchainBotIotagentTask(request *DeleteBlockchainBotIotagentTaskRequest) (_result *DeleteBlockchainBotIotagentTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotagentTaskResponse{}
	_body, _err := client.DeleteBlockchainBotIotagentTaskEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
//
// Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
func (client *Client) DeleteBlockchainBotIotagentTaskEx(request *DeleteBlockchainBotIotagentTaskRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotagentTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotagentTaskResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.task.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
//
// Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
func (client *Client) ListBlockchainBotIotagentTask(request *ListBlockchainBotIotagentTaskRequest) (_result *ListBlockchainBotIotagentTaskResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotagentTaskResponse{}
	_body, _err := client.ListBlockchainBotIotagentTaskEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
//
// Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
func (client *Client) ListBlockchainBotIotagentTaskEx(request *ListBlockchainBotIotagentTaskRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotagentTaskResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotagentTaskResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.task.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
//
// Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
func (client *Client) UsageBlockchainBotIotagentSessionTurn(request *UsageBlockchainBotIotagentSessionTurnRequest) (_result *UsageBlockchainBotIotagentSessionTurnResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UsageBlockchainBotIotagentSessionTurnResponse{}
	_body, _err := client.UsageBlockchainBotIotagentSessionTurnEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
//
// Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
func (client *Client) UsageBlockchainBotIotagentSessionTurnEx(request *UsageBlockchainBotIotagentSessionTurnRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UsageBlockchainBotIotagentSessionTurnResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UsageBlockchainBotIotagentSessionTurnResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotagent.session.turn.usage"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
//
// Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
func (client *Client) QuerycontractBlockchainBotAiotdatalinkAntfinanceassistant(request *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) (_result *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
//
// Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
func (client *Client) QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QuerycontractBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.aiotdatalink.antfinanceassistant.querycontract"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
//
// Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
func (client *Client) SigncontractBlockchainBotAiotdatalinkAntfinanceassistant(request *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest) (_result *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.SigncontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
//
// Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
func (client *Client) SigncontractBlockchainBotAiotdatalinkAntfinanceassistantEx(request *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SigncontractBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.aiotdatalink.antfinanceassistant.signcontract"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
//
// Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
func (client *Client) ChatBlockchainBotAiotdatalinkAntfinanceassistant(request *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest) (_result *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.ChatBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
//
// Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
func (client *Client) ChatBlockchainBotAiotdatalinkAntfinanceassistantEx(request *ChatBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ChatBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.aiotdatalink.antfinanceassistant.chat"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
//
// Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
func (client *Client) StreamchatBlockchainBotAiotdatalinkAntfinanceassistant(request *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest) (_result *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.StreamchatBlockchainBotAiotdatalinkAntfinanceassistantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
//
// Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
func (client *Client) StreamchatBlockchainBotAiotdatalinkAntfinanceassistantEx(request *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StreamchatBlockchainBotAiotdatalinkAntfinanceassistantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.aiotdatalink.antfinanceassistant.streamchat"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: P01 创建产品，一次性返回明文产品密钥
//
// Summary: P01 创建产品，一次性返回明文产品密钥
func (client *Client) CreateBlockchainBotIotsuccessProduct(request *CreateBlockchainBotIotsuccessProductRequest) (_result *CreateBlockchainBotIotsuccessProductResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.CreateBlockchainBotIotsuccessProductEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: P01 创建产品，一次性返回明文产品密钥
//
// Summary: P01 创建产品，一次性返回明文产品密钥
func (client *Client) CreateBlockchainBotIotsuccessProductEx(request *CreateBlockchainBotIotsuccessProductRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotsuccessProductResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: P02 产品详情，不含产品密钥
//
// Summary: P02 产品详情，不含产品密钥
func (client *Client) DetailBlockchainBotIotsuccessProduct(request *DetailBlockchainBotIotsuccessProductRequest) (_result *DetailBlockchainBotIotsuccessProductResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DetailBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.DetailBlockchainBotIotsuccessProductEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: P02 产品详情，不含产品密钥
//
// Summary: P02 产品详情，不含产品密钥
func (client *Client) DetailBlockchainBotIotsuccessProductEx(request *DetailBlockchainBotIotsuccessProductRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DetailBlockchainBotIotsuccessProductResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DetailBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.detail"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: P03 更新产品，至少一个可更新字段
//
// Summary: P03 更新产品，至少一个可更新字段
func (client *Client) UpdateBlockchainBotIotsuccessProduct(request *UpdateBlockchainBotIotsuccessProductRequest) (_result *UpdateBlockchainBotIotsuccessProductResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.UpdateBlockchainBotIotsuccessProductEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: P03 更新产品，至少一个可更新字段
//
// Summary: P03 更新产品，至少一个可更新字段
func (client *Client) UpdateBlockchainBotIotsuccessProductEx(request *UpdateBlockchainBotIotsuccessProductRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotsuccessProductResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: P04 当前租户产品列表
//
// Summary: P04 当前租户产品列表
func (client *Client) ListBlockchainBotIotsuccessProduct(request *ListBlockchainBotIotsuccessProductRequest) (_result *ListBlockchainBotIotsuccessProductResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: P04 当前租户产品列表
//
// Summary: P04 当前租户产品列表
func (client *Client) ListBlockchainBotIotsuccessProductEx(request *ListBlockchainBotIotsuccessProductRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: P05 可选品类与服务形态、入网及激活组合
//
// Summary: P05 可选品类与服务形态、入网及激活组合
func (client *Client) ListBlockchainBotIotsuccessProductCategory(request *ListBlockchainBotIotsuccessProductCategoryRequest) (_result *ListBlockchainBotIotsuccessProductCategoryResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductCategoryResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductCategoryEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: P05 可选品类与服务形态、入网及激活组合
//
// Summary: P05 可选品类与服务形态、入网及激活组合
func (client *Client) ListBlockchainBotIotsuccessProductCategoryEx(request *ListBlockchainBotIotsuccessProductCategoryRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductCategoryResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductCategoryResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.category.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T01 只读全局模板基线
//
// Summary: T01 只读全局模板基线
func (client *Client) ListBlockchainBotIotsuccessProductTemplateGlobal(request *ListBlockchainBotIotsuccessProductTemplateGlobalRequest) (_result *ListBlockchainBotIotsuccessProductTemplateGlobalResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductTemplateGlobalResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductTemplateGlobalEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T01 只读全局模板基线
//
// Summary: T01 只读全局模板基线
func (client *Client) ListBlockchainBotIotsuccessProductTemplateGlobalEx(request *ListBlockchainBotIotsuccessProductTemplateGlobalRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductTemplateGlobalResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductTemplateGlobalResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.global.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T02 从零或全局模板创建产品模板
//
// Summary: T02 从零或全局模板创建产品模板
func (client *Client) CreateBlockchainBotIotsuccessProductTemplate(request *CreateBlockchainBotIotsuccessProductTemplateRequest) (_result *CreateBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.CreateBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T02 从零或全局模板创建产品模板
//
// Summary: T02 从零或全局模板创建产品模板
func (client *Client) CreateBlockchainBotIotsuccessProductTemplateEx(request *CreateBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T03 产品模板列表与默认标记
//
// Summary: T03 产品模板列表与默认标记
func (client *Client) ListBlockchainBotIotsuccessProductTemplate(request *ListBlockchainBotIotsuccessProductTemplateRequest) (_result *ListBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T03 产品模板列表与默认标记
//
// Summary: T03 产品模板列表与默认标记
func (client *Client) ListBlockchainBotIotsuccessProductTemplateEx(request *ListBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T04 模板全部配置
//
// Summary: T04 模板全部配置
func (client *Client) DetailBlockchainBotIotsuccessProductTemplate(request *DetailBlockchainBotIotsuccessProductTemplateRequest) (_result *DetailBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DetailBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DetailBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T04 模板全部配置
//
// Summary: T04 模板全部配置
func (client *Client) DetailBlockchainBotIotsuccessProductTemplateEx(request *DetailBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DetailBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DetailBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.detail"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T05 更新模板语言、音色、角色、模型及语音参数
//
// Summary: T05 更新模板语言、音色、角色、模型及语音参数
func (client *Client) UpdateBlockchainBotIotsuccessProductTemplate(request *UpdateBlockchainBotIotsuccessProductTemplateRequest) (_result *UpdateBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.UpdateBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T05 更新模板语言、音色、角色、模型及语音参数
//
// Summary: T05 更新模板语言、音色、角色、模型及语音参数
func (client *Client) UpdateBlockchainBotIotsuccessProductTemplateEx(request *UpdateBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T06 默认模板需先切换，最后一个模板不可删
//
// Summary: T06 默认模板需先切换，最后一个模板不可删
func (client *Client) DeleteBlockchainBotIotsuccessProductTemplate(request *DeleteBlockchainBotIotsuccessProductTemplateRequest) (_result *DeleteBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DeleteBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T06 默认模板需先切换，最后一个模板不可删
//
// Summary: T06 默认模板需先切换，最后一个模板不可删
func (client *Client) DeleteBlockchainBotIotsuccessProductTemplateEx(request *DeleteBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T07 设置唯一默认，只影响新激活设备
//
// Summary: T07 设置唯一默认，只影响新激活设备
func (client *Client) DefaultBlockchainBotIotsuccessProductTemplate(request *DefaultBlockchainBotIotsuccessProductTemplateRequest) (_result *DefaultBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DefaultBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DefaultBlockchainBotIotsuccessProductTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T07 设置唯一默认，只影响新激活设备
//
// Summary: T07 设置唯一默认，只影响新激活设备
func (client *Client) DefaultBlockchainBotIotsuccessProductTemplateEx(request *DefaultBlockchainBotIotsuccessProductTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DefaultBlockchainBotIotsuccessProductTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DefaultBlockchainBotIotsuccessProductTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.template.default"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T08 按语言筛选可选音色
//
// Summary: T08 按语言筛选可选音色
func (client *Client) ListBlockchainBotIotsuccessProductVoice(request *ListBlockchainBotIotsuccessProductVoiceRequest) (_result *ListBlockchainBotIotsuccessProductVoiceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductVoiceResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductVoiceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T08 按语言筛选可选音色
//
// Summary: T08 按语言筛选可选音色
func (client *Client) ListBlockchainBotIotsuccessProductVoiceEx(request *ListBlockchainBotIotsuccessProductVoiceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductVoiceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductVoiceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.voice.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: T09 按产品授权和地区筛选模型
//
// Summary: T09 按产品授权和地区筛选模型
func (client *Client) ListBlockchainBotIotsuccessProductModel(request *ListBlockchainBotIotsuccessProductModelRequest) (_result *ListBlockchainBotIotsuccessProductModelResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductModelResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductModelEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: T09 按产品授权和地区筛选模型
//
// Summary: T09 按产品授权和地区筛选模型
func (client *Client) ListBlockchainBotIotsuccessProductModelEx(request *ListBlockchainBotIotsuccessProductModelRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductModelResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductModelResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.model.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G01 官方、本租户及显式授权插件目录
//
// Summary: G01 官方、本租户及显式授权插件目录
func (client *Client) ListBlockchainBotIotsuccessProductPluginStore(request *ListBlockchainBotIotsuccessProductPluginStoreRequest) (_result *ListBlockchainBotIotsuccessProductPluginStoreResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductPluginStoreResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductPluginStoreEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G01 官方、本租户及显式授权插件目录
//
// Summary: G01 官方、本租户及显式授权插件目录
func (client *Client) ListBlockchainBotIotsuccessProductPluginStoreEx(request *ListBlockchainBotIotsuccessProductPluginStoreRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductPluginStoreResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductPluginStoreResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.plugin.store.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G02 产品已绑定插件与生效状态
//
// Summary: G02 产品已绑定插件与生效状态
func (client *Client) ListBlockchainBotIotsuccessProductPluginBinding(request *ListBlockchainBotIotsuccessProductPluginBindingRequest) (_result *ListBlockchainBotIotsuccessProductPluginBindingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductPluginBindingResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductPluginBindingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G02 产品已绑定插件与生效状态
//
// Summary: G02 产品已绑定插件与生效状态
func (client *Client) ListBlockchainBotIotsuccessProductPluginBindingEx(request *ListBlockchainBotIotsuccessProductPluginBindingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductPluginBindingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductPluginBindingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.plugin.binding.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
//
// Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
func (client *Client) BindBlockchainBotIotsuccessProductPlugin(request *BindBlockchainBotIotsuccessProductPluginRequest) (_result *BindBlockchainBotIotsuccessProductPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BindBlockchainBotIotsuccessProductPluginResponse{}
	_body, _err := client.BindBlockchainBotIotsuccessProductPluginEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
//
// Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
func (client *Client) BindBlockchainBotIotsuccessProductPluginEx(request *BindBlockchainBotIotsuccessProductPluginRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *BindBlockchainBotIotsuccessProductPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &BindBlockchainBotIotsuccessProductPluginResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.plugin.bind"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G04 高风险解绑，必须显式confirm=true
//
// Summary: G04 高风险解绑，必须显式confirm=true
func (client *Client) UnbindBlockchainBotIotsuccessProductPlugin(request *UnbindBlockchainBotIotsuccessProductPluginRequest) (_result *UnbindBlockchainBotIotsuccessProductPluginResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UnbindBlockchainBotIotsuccessProductPluginResponse{}
	_body, _err := client.UnbindBlockchainBotIotsuccessProductPluginEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G04 高风险解绑，必须显式confirm=true
//
// Summary: G04 高风险解绑，必须显式confirm=true
func (client *Client) UnbindBlockchainBotIotsuccessProductPluginEx(request *UnbindBlockchainBotIotsuccessProductPluginRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UnbindBlockchainBotIotsuccessProductPluginResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UnbindBlockchainBotIotsuccessProductPluginResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.plugin.unbind"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G05 上传并解析Skill包，返回现有插件创建结果
//
// Summary: G05 上传并解析Skill包，返回现有插件创建结果
func (client *Client) UploadBlockchainBotIotsuccessProductSkill(request *UploadBlockchainBotIotsuccessProductSkillRequest) (_result *UploadBlockchainBotIotsuccessProductSkillResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadBlockchainBotIotsuccessProductSkillResponse{}
	_body, _err := client.UploadBlockchainBotIotsuccessProductSkillEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G05 上传并解析Skill包，返回现有插件创建结果
//
// Summary: G05 上传并解析Skill包，返回现有插件创建结果
func (client *Client) UploadBlockchainBotIotsuccessProductSkillEx(request *UploadBlockchainBotIotsuccessProductSkillRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadBlockchainBotIotsuccessProductSkillResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadBlockchainBotIotsuccessProductSkillResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.skill.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G06 按pluginId查询已有Skill资产状态
//
// Summary: G06 按pluginId查询已有Skill资产状态
func (client *Client) StatusBlockchainBotIotsuccessProductSkill(request *StatusBlockchainBotIotsuccessProductSkillRequest) (_result *StatusBlockchainBotIotsuccessProductSkillResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StatusBlockchainBotIotsuccessProductSkillResponse{}
	_body, _err := client.StatusBlockchainBotIotsuccessProductSkillEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G06 按pluginId查询已有Skill资产状态
//
// Summary: G06 按pluginId查询已有Skill资产状态
func (client *Client) StatusBlockchainBotIotsuccessProductSkillEx(request *StatusBlockchainBotIotsuccessProductSkillRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StatusBlockchainBotIotsuccessProductSkillResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StatusBlockchainBotIotsuccessProductSkillResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.skill.status"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G07 创建MCP站点，保存前校验
//
// Summary: G07 创建MCP站点，保存前校验
func (client *Client) CreateBlockchainBotIotsuccessProductMcp(request *CreateBlockchainBotIotsuccessProductMcpRequest) (_result *CreateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.CreateBlockchainBotIotsuccessProductMcpEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G07 创建MCP站点，保存前校验
//
// Summary: G07 创建MCP站点，保存前校验
func (client *Client) CreateBlockchainBotIotsuccessProductMcpEx(request *CreateBlockchainBotIotsuccessProductMcpRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.mcp.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G08 更新本租户MCP，headers整体替换，省略保持
//
// Summary: G08 更新本租户MCP，headers整体替换，省略保持
func (client *Client) UpdateBlockchainBotIotsuccessProductMcp(request *UpdateBlockchainBotIotsuccessProductMcpRequest) (_result *UpdateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.UpdateBlockchainBotIotsuccessProductMcpEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G08 更新本租户MCP，headers整体替换，省略保持
//
// Summary: G08 更新本租户MCP，headers整体替换，省略保持
func (client *Client) UpdateBlockchainBotIotsuccessProductMcpEx(request *UpdateBlockchainBotIotsuccessProductMcpRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.mcp.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G09 被产品或智能体引用不可删除
//
// Summary: G09 被产品或智能体引用不可删除
func (client *Client) DeleteBlockchainBotIotsuccessProductMcp(request *DeleteBlockchainBotIotsuccessProductMcpRequest) (_result *DeleteBlockchainBotIotsuccessProductMcpResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.DeleteBlockchainBotIotsuccessProductMcpEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G09 被产品或智能体引用不可删除
//
// Summary: G09 被产品或智能体引用不可删除
func (client *Client) DeleteBlockchainBotIotsuccessProductMcpEx(request *DeleteBlockchainBotIotsuccessProductMcpRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotsuccessProductMcpResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.mcp.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: G10 校验wss可达与鉴权，不持久化输入
//
// Summary: G10 校验wss可达与鉴权，不持久化输入
func (client *Client) ValidateBlockchainBotIotsuccessProductMcp(request *ValidateBlockchainBotIotsuccessProductMcpRequest) (_result *ValidateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ValidateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.ValidateBlockchainBotIotsuccessProductMcpEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: G10 校验wss可达与鉴权，不持久化输入
//
// Summary: G10 校验wss可达与鉴权，不持久化输入
func (client *Client) ValidateBlockchainBotIotsuccessProductMcpEx(request *ValidateBlockchainBotIotsuccessProductMcpRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ValidateBlockchainBotIotsuccessProductMcpResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ValidateBlockchainBotIotsuccessProductMcpResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.mcp.validate"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: D01 调用已有设备导入，返回成功/已有/无效名单
//
// Summary: D01 调用已有设备导入，返回成功/已有/无效名单
func (client *Client) ImportBlockchainBotIotsuccessProductDevice(request *ImportBlockchainBotIotsuccessProductDeviceRequest) (_result *ImportBlockchainBotIotsuccessProductDeviceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ImportBlockchainBotIotsuccessProductDeviceResponse{}
	_body, _err := client.ImportBlockchainBotIotsuccessProductDeviceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: D01 调用已有设备导入，返回成功/已有/无效名单
//
// Summary: D01 调用已有设备导入，返回成功/已有/无效名单
func (client *Client) ImportBlockchainBotIotsuccessProductDeviceEx(request *ImportBlockchainBotIotsuccessProductDeviceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ImportBlockchainBotIotsuccessProductDeviceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ImportBlockchainBotIotsuccessProductDeviceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.device.import"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: D02 按产品和MAC查询当前注册状态
//
// Summary: D02 按产品和MAC查询当前注册状态
func (client *Client) StatusBlockchainBotIotsuccessProductDeviceImport(request *StatusBlockchainBotIotsuccessProductDeviceImportRequest) (_result *StatusBlockchainBotIotsuccessProductDeviceImportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StatusBlockchainBotIotsuccessProductDeviceImportResponse{}
	_body, _err := client.StatusBlockchainBotIotsuccessProductDeviceImportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: D02 按产品和MAC查询当前注册状态
//
// Summary: D02 按产品和MAC查询当前注册状态
func (client *Client) StatusBlockchainBotIotsuccessProductDeviceImportEx(request *StatusBlockchainBotIotsuccessProductDeviceImportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StatusBlockchainBotIotsuccessProductDeviceImportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StatusBlockchainBotIotsuccessProductDeviceImportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.device.import.status"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K01 创建知识库
//
// Summary: K01 创建知识库
func (client *Client) CreateBlockchainBotIotsuccessProductKnowledgebase(request *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest) (_result *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.CreateBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K01 创建知识库
//
// Summary: K01 创建知识库
func (client *Client) CreateBlockchainBotIotsuccessProductKnowledgebaseEx(request *CreateBlockchainBotIotsuccessProductKnowledgebaseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K02 按名称类型分页
//
// Summary: K02 按名称类型分页
func (client *Client) ListBlockchainBotIotsuccessProductKnowledgebase(request *ListBlockchainBotIotsuccessProductKnowledgebaseRequest) (_result *ListBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K02 按名称类型分页
//
// Summary: K02 按名称类型分页
func (client *Client) ListBlockchainBotIotsuccessProductKnowledgebaseEx(request *ListBlockchainBotIotsuccessProductKnowledgebaseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K03 基本信息、内容统计、关联产品
//
// Summary: K03 基本信息、内容统计、关联产品
func (client *Client) DetailBlockchainBotIotsuccessProductKnowledgebase(request *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest) (_result *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DetailBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DetailBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K03 基本信息、内容统计、关联产品
//
// Summary: K03 基本信息、内容统计、关联产品
func (client *Client) DetailBlockchainBotIotsuccessProductKnowledgebaseEx(request *DetailBlockchainBotIotsuccessProductKnowledgebaseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DetailBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DetailBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.detail"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K04 更新名称描述
//
// Summary: K04 更新名称描述
func (client *Client) UpdateBlockchainBotIotsuccessProductKnowledgebase(request *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest) (_result *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.UpdateBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K04 更新名称描述
//
// Summary: K04 更新名称描述
func (client *Client) UpdateBlockchainBotIotsuccessProductKnowledgebaseEx(request *UpdateBlockchainBotIotsuccessProductKnowledgebaseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K05 被产品绑定不可删
//
// Summary: K05 被产品绑定不可删
func (client *Client) DeleteBlockchainBotIotsuccessProductKnowledgebase(request *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest) (_result *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DeleteBlockchainBotIotsuccessProductKnowledgebaseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K05 被产品绑定不可删
//
// Summary: K05 被产品绑定不可删
func (client *Client) DeleteBlockchainBotIotsuccessProductKnowledgebaseEx(request *DeleteBlockchainBotIotsuccessProductKnowledgebaseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotsuccessProductKnowledgebaseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K06 创建已有知识文档并交给现有解析链
//
// Summary: K06 创建已有知识文档并交给现有解析链
func (client *Client) UploadBlockchainBotIotsuccessProductKnowledgebaseContent(request *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest) (_result *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.UploadBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K06 创建已有知识文档并交给现有解析链
//
// Summary: K06 创建已有知识文档并交给现有解析链
func (client *Client) UploadBlockchainBotIotsuccessProductKnowledgebaseContentEx(request *UploadBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.content.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K07 按kbId/docId查询已有文档解析状态
//
// Summary: K07 按kbId/docId查询已有文档解析状态
func (client *Client) StatusBlockchainBotIotsuccessProductKnowledgebaseContent(request *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest) (_result *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.StatusBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K07 按kbId/docId查询已有文档解析状态
//
// Summary: K07 按kbId/docId查询已有文档解析状态
func (client *Client) StatusBlockchainBotIotsuccessProductKnowledgebaseContentEx(request *StatusBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StatusBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.content.status"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K08 调用已有文档删除与索引清理
//
// Summary: K08 调用已有文档删除与索引清理
func (client *Client) DeleteBlockchainBotIotsuccessProductKnowledgebaseContent(request *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest) (_result *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.DeleteBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K08 调用已有文档删除与索引清理
//
// Summary: K08 调用已有文档删除与索引清理
func (client *Client) DeleteBlockchainBotIotsuccessProductKnowledgebaseContentEx(request *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.content.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K09 关键词、意图、实体组合触发
//
// Summary: K09 关键词、意图、实体组合触发
func (client *Client) SetBlockchainBotIotsuccessProductKnowledgebaseTrigger(request *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest) (_result *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse{}
	_body, _err := client.SetBlockchainBotIotsuccessProductKnowledgebaseTriggerEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K09 关键词、意图、实体组合触发
//
// Summary: K09 关键词、意图、实体组合触发
func (client *Client) SetBlockchainBotIotsuccessProductKnowledgebaseTriggerEx(request *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SetBlockchainBotIotsuccessProductKnowledgebaseTriggerResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.trigger.set"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K10 已生效版本召回测试
//
// Summary: K10 已生效版本召回测试
func (client *Client) TestBlockchainBotIotsuccessProductKnowledgebaseRecall(request *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest) (_result *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse{}
	_body, _err := client.TestBlockchainBotIotsuccessProductKnowledgebaseRecallEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K10 已生效版本召回测试
//
// Summary: K10 已生效版本召回测试
func (client *Client) TestBlockchainBotIotsuccessProductKnowledgebaseRecallEx(request *TestBlockchainBotIotsuccessProductKnowledgebaseRecallRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &TestBlockchainBotIotsuccessProductKnowledgebaseRecallResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.recall.test"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: Q01 License码、激活状态、设备、消耗与剩余
//
// Summary: Q01 License码、激活状态、设备、消耗与剩余
func (client *Client) ListBlockchainBotIotsuccessProductLicense(request *ListBlockchainBotIotsuccessProductLicenseRequest) (_result *ListBlockchainBotIotsuccessProductLicenseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductLicenseResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductLicenseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: Q01 License码、激活状态、设备、消耗与剩余
//
// Summary: Q01 License码、激活状态、设备、消耗与剩余
func (client *Client) ListBlockchainBotIotsuccessProductLicenseEx(request *ListBlockchainBotIotsuccessProductLicenseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductLicenseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductLicenseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.license.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: Q02 额度总览，带单位和数据时间
//
// Summary: Q02 额度总览，带单位和数据时间
func (client *Client) OverviewBlockchainBotIotsuccessProductQuota(request *OverviewBlockchainBotIotsuccessProductQuotaRequest) (_result *OverviewBlockchainBotIotsuccessProductQuotaResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &OverviewBlockchainBotIotsuccessProductQuotaResponse{}
	_body, _err := client.OverviewBlockchainBotIotsuccessProductQuotaEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: Q02 额度总览，带单位和数据时间
//
// Summary: Q02 额度总览，带单位和数据时间
func (client *Client) OverviewBlockchainBotIotsuccessProductQuotaEx(request *OverviewBlockchainBotIotsuccessProductQuotaRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *OverviewBlockchainBotIotsuccessProductQuotaResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &OverviewBlockchainBotIotsuccessProductQuotaResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.quota.overview"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
//
// Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
func (client *Client) ListBlockchainBotIotsuccessProductQuotaConsumption(request *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest) (_result *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductQuotaConsumptionResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductQuotaConsumptionEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
//
// Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
func (client *Client) ListBlockchainBotIotsuccessProductQuotaConsumptionEx(request *ListBlockchainBotIotsuccessProductQuotaConsumptionRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductQuotaConsumptionResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductQuotaConsumptionResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.quota.consumption.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: D02 按产品和MAC查询当前注册状态
//
// Summary: D02 按产品和MAC查询当前注册状态
func (client *Client) StatusBlockchainBotIoaProductDeviceImport(request *StatusBlockchainBotIoaProductDeviceImportRequest) (_result *StatusBlockchainBotIoaProductDeviceImportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StatusBlockchainBotIoaProductDeviceImportResponse{}
	_body, _err := client.StatusBlockchainBotIoaProductDeviceImportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: D02 按产品和MAC查询当前注册状态
//
// Summary: D02 按产品和MAC查询当前注册状态
func (client *Client) StatusBlockchainBotIoaProductDeviceImportEx(request *StatusBlockchainBotIoaProductDeviceImportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *StatusBlockchainBotIoaProductDeviceImportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &StatusBlockchainBotIoaProductDeviceImportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.ioa.product.device.import.status"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: K10 按知识库分页查询文档列表（含解析状态）
//
// Summary: K10 按知识库分页查询文档列表（含解析状态）
func (client *Client) ListBlockchainBotIotsuccessProductKnowledgebaseContent(request *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest) (_result *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.ListBlockchainBotIotsuccessProductKnowledgebaseContentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: K10 按知识库分页查询文档列表（含解析状态）
//
// Summary: K10 按知识库分页查询文档列表（含解析状态）
func (client *Client) ListBlockchainBotIotsuccessProductKnowledgebaseContentEx(request *ListBlockchainBotIotsuccessProductKnowledgebaseContentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListBlockchainBotIotsuccessProductKnowledgebaseContentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("blockchain.bot.iotsuccess.product.knowledgebase.content.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建HTTP PUT提交的文件上传
//
// Summary: 文件上传创建
func (client *Client) CreateAntcloudGatewayxFileUpload(request *CreateAntcloudGatewayxFileUploadRequest) (_result *CreateAntcloudGatewayxFileUploadResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntcloudGatewayxFileUploadResponse{}
	_body, _err := client.CreateAntcloudGatewayxFileUploadEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建HTTP PUT提交的文件上传
//
// Summary: 文件上传创建
func (client *Client) CreateAntcloudGatewayxFileUploadEx(request *CreateAntcloudGatewayxFileUploadRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntcloudGatewayxFileUploadResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntcloudGatewayxFileUploadResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.gatewayx.file.upload.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

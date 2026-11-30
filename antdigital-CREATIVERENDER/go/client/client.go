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

// DataPart represents a structured blob.
type DataPart struct {
	// A JSON object containing arbitrary data.
	// example:
	//
	// data
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s DataPart) String() string {
	return tea.Prettify(s)
}

func (s DataPart) GoString() string {
	return s.String()
}

func (s *DataPart) SetData(v string) *DataPart {
	s.Data = &v
	return s
}

// Part represents a container for a section of communication content.
type Part struct {
	// the string content of the text part.
	// example:
	//
	// content
	Text *string `json:"text,omitempty" xml:"text,omitempty"`
	// The structured data content.
	Data *DataPart `json:"data,omitempty" xml:"data,omitempty"`
}

func (s Part) String() string {
	return tea.Prettify(s)
}

func (s Part) GoString() string {
	return s.String()
}

func (s *Part) SetText(v string) *Part {
	s.Text = &v
	return s
}

func (s *Part) SetData(v *DataPart) *Part {
	s.Data = v
	return s
}

// Message is one unit of communication between client and server.
type Message struct {
	// Parts is the container of the message content.
	Parts []*Part `json:"parts,omitempty" xml:"parts,omitempty" type:"Repeated"`
	// Identifies the sender of the message.
	// USER role refers to communication from the client to the server.
	// AGENT role refers to communication from the server to the client.
	// example:
	//
	// USER
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The context id of the message. This is optional and if set, the message will be associated with the given context(a specific conversation or session).
	// example:
	//
	// contextid
	ContextId *string `json:"context_id,omitempty" xml:"context_id,omitempty"`
}

func (s Message) String() string {
	return tea.Prettify(s)
}

func (s Message) GoString() string {
	return s.String()
}

func (s *Message) SetParts(v []*Part) *Message {
	s.Parts = v
	return s
}

func (s *Message) SetRole(v string) *Message {
	s.Role = &v
	return s
}

func (s *Message) SetContextId(v string) *Message {
	s.ContextId = &v
	return s
}

// 分镜信息
type Shot struct {
	// 分镜编号
	// example:
	//
	// 1
	ShotNumber *int64 `json:"shot_number,omitempty" xml:"shot_number,omitempty" require:"true"`
	// 分镜时间
	// example:
	//
	// 8
	ShotDuration *int64 `json:"shot_duration,omitempty" xml:"shot_duration,omitempty" require:"true"`
	// 分镜详情
	// example:
	//
	// 镜头1 [0-2s] 深夜后厨
	ShotDetail *string `json:"shot_detail,omitempty" xml:"shot_detail,omitempty" require:"true"`
}

func (s Shot) String() string {
	return tea.Prettify(s)
}

func (s Shot) GoString() string {
	return s.String()
}

func (s *Shot) SetShotNumber(v int64) *Shot {
	s.ShotNumber = &v
	return s
}

func (s *Shot) SetShotDuration(v int64) *Shot {
	s.ShotDuration = &v
	return s
}

func (s *Shot) SetShotDetail(v string) *Shot {
	s.ShotDetail = &v
	return s
}

// 基金长图分段当前快照，包含头图和正文段图及其版本信息。
type LongImageSegment struct {
	// 全局唯一的分段业务 ID。
	// example:
	//
	// LS_xxx
	SegmentId *string `json:"segment_id,omitempty" xml:"segment_id,omitempty"`
	// 分段类型：BANNER 为长图头图；CONTENT 为正文段图。
	// example:
	//
	// BANNER
	SegmentType *string `json:"segment_type,omitempty" xml:"segment_type,omitempty"`
	// 展示顺序，从 0 开始；头图固定为 0，正文从 1 开始，值越小越靠前。
	// example:
	//
	// 0
	SortNo *int64 `json:"sort_no,omitempty" xml:"sort_no,omitempty"`
	// 首次生成该分段使用的原文，后续编辑或回滚不会修改。
	// example:
	//
	// 基金投资亮点
	SourceText *string `json:"source_text,omitempty" xml:"source_text,omitempty"`
	// 当前分段版本 ID；仅在 current_status 为 SUCCESS 时可作为子图编辑来源。
	// example:
	//
	// LV_xxx
	CurrentVersionId *string `json:"current_version_id,omitempty" xml:"current_version_id,omitempty"`
	// 当前版本状态：PROCESSING、SUCCESS、FAILED、CONFLICT。
	// example:
	//
	// SUCCESS
	CurrentStatus *string `json:"current_status,omitempty" xml:"current_status,omitempty"`
	// 当前版本的图片地址。
	// example:
	//
	// https://example.com/segment.png
	CurrentImageUrl *string `json:"current_image_url,omitempty" xml:"current_image_url,omitempty"`
	// 最近可用的成功版本 ID，可作为子图编辑来源；没有成功版本时为空。
	// example:
	//
	// LV_xxx
	LastSuccessVersionId *string `json:"last_success_version_id,omitempty" xml:"last_success_version_id,omitempty"`
	// last_success_version_id 对应的图片地址；没有成功成果时为空。
	// example:
	//
	// https://example.com/segment.png
	LastSuccessImageUrl *string `json:"last_success_image_url,omitempty" xml:"last_success_image_url,omitempty"`
}

func (s LongImageSegment) String() string {
	return tea.Prettify(s)
}

func (s LongImageSegment) GoString() string {
	return s.String()
}

func (s *LongImageSegment) SetSegmentId(v string) *LongImageSegment {
	s.SegmentId = &v
	return s
}

func (s *LongImageSegment) SetSegmentType(v string) *LongImageSegment {
	s.SegmentType = &v
	return s
}

func (s *LongImageSegment) SetSortNo(v int64) *LongImageSegment {
	s.SortNo = &v
	return s
}

func (s *LongImageSegment) SetSourceText(v string) *LongImageSegment {
	s.SourceText = &v
	return s
}

func (s *LongImageSegment) SetCurrentVersionId(v string) *LongImageSegment {
	s.CurrentVersionId = &v
	return s
}

func (s *LongImageSegment) SetCurrentStatus(v string) *LongImageSegment {
	s.CurrentStatus = &v
	return s
}

func (s *LongImageSegment) SetCurrentImageUrl(v string) *LongImageSegment {
	s.CurrentImageUrl = &v
	return s
}

func (s *LongImageSegment) SetLastSuccessVersionId(v string) *LongImageSegment {
	s.LastSuccessVersionId = &v
	return s
}

func (s *LongImageSegment) SetLastSuccessImageUrl(v string) *LongImageSegment {
	s.LastSuccessImageUrl = &v
	return s
}

// 模版引用
type CreativeTemplateAssetRef struct {
	// 与 prompt 里的 @{商品图,ref-01} 对应
	// example:
	//
	// ref-01
	EntityId *string `json:"entity_id,omitempty" xml:"entity_id,omitempty" require:"true"`
	// 对应列表类型：`IMAGE`、`AUDIO` 或 VIDEO
	// example:
	//
	// IMAGE
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty" require:"true"`
	// 来源类型：`MATERIAL`、`AFTS`、`OSS` 或 URL
	// example:
	//
	// MATERIAL
	SourceType *string `json:"source_type,omitempty" xml:"source_type,omitempty" require:"true"`
	// 来源定位值；`sourceType=MATERIAL` 时填平台素材 ID
	// example:
	//
	// material-image-demo-001
	Path *string `json:"path,omitempty" xml:"path,omitempty" require:"true"`
	// 用途提示，可省略
	// example:
	//
	// 参考商品外观
	UsageHint *string `json:"usage_hint,omitempty" xml:"usage_hint,omitempty"`
}

func (s CreativeTemplateAssetRef) String() string {
	return tea.Prettify(s)
}

func (s CreativeTemplateAssetRef) GoString() string {
	return s.String()
}

func (s *CreativeTemplateAssetRef) SetEntityId(v string) *CreativeTemplateAssetRef {
	s.EntityId = &v
	return s
}

func (s *CreativeTemplateAssetRef) SetMaterialType(v string) *CreativeTemplateAssetRef {
	s.MaterialType = &v
	return s
}

func (s *CreativeTemplateAssetRef) SetSourceType(v string) *CreativeTemplateAssetRef {
	s.SourceType = &v
	return s
}

func (s *CreativeTemplateAssetRef) SetPath(v string) *CreativeTemplateAssetRef {
	s.Path = &v
	return s
}

func (s *CreativeTemplateAssetRef) SetUsageHint(v string) *CreativeTemplateAssetRef {
	s.UsageHint = &v
	return s
}

// Artifacts represent task outputs.
type Artifact struct {
	// The content of the artifact. Must contain at least one part.
	Parts []*Part `json:"parts,omitempty" xml:"parts,omitempty" type:"Repeated"`
}

func (s Artifact) String() string {
	return tea.Prettify(s)
}

func (s Artifact) GoString() string {
	return s.String()
}

func (s *Artifact) SetParts(v []*Part) *Artifact {
	s.Parts = v
	return s
}

// A container for the status of a task
type TaskStatus struct {
	// The current state of this task.
	// example:
	//
	// TASK_STATE_COMPLETED
	State *string `json:"state,omitempty" xml:"state,omitempty" require:"true"`
	// A message associated with the status.
	Message *Message `json:"message,omitempty" xml:"message,omitempty" require:"true"`
}

func (s TaskStatus) String() string {
	return tea.Prettify(s)
}

func (s TaskStatus) GoString() string {
	return s.String()
}

func (s *TaskStatus) SetState(v string) *TaskStatus {
	s.State = &v
	return s
}

func (s *TaskStatus) SetMessage(v *Message) *TaskStatus {
	s.Message = v
	return s
}

// 分镜
type Storyboard struct {
	// 分镜id集合
	// example:
	//
	// ["shot-001"]
	ShotIds []*string `json:"shot_ids,omitempty" xml:"shot_ids,omitempty" require:"true" type:"Repeated"`
	// 分镜集合
	// example:
	//
	// undefined
	Shots []*Shot `json:"shots,omitempty" xml:"shots,omitempty" require:"true" type:"Repeated"`
}

func (s Storyboard) String() string {
	return tea.Prettify(s)
}

func (s Storyboard) GoString() string {
	return s.String()
}

func (s *Storyboard) SetShotIds(v []*string) *Storyboard {
	s.ShotIds = v
	return s
}

func (s *Storyboard) SetShots(v []*Shot) *Storyboard {
	s.Shots = v
	return s
}

// 素材模版数据
type MaterialTemplateData struct {
	// prompt
	// example:
	//
	// 参考 @{商品图,ref-01}，先拍全景，再切近景
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 生图模型id
	// example:
	//
	// image-model-demo
	ImageModelId *string `json:"image_model_id,omitempty" xml:"image_model_id,omitempty"`
	// 生视频模型id
	// example:
	//
	// video-model-demo
	VideoModelId *string `json:"video_model_id,omitempty" xml:"video_model_id,omitempty"`
	// 参考图片列表
	// example:
	//
	// undefined
	ImageRefs []*CreativeTemplateAssetRef `json:"image_refs,omitempty" xml:"image_refs,omitempty" type:"Repeated"`
	// 参考音频列表
	// example:
	//
	// undefined
	VoiceRefs []*CreativeTemplateAssetRef `json:"voice_refs,omitempty" xml:"voice_refs,omitempty" type:"Repeated"`
	// 参考视频列表
	// example:
	//
	// undefined
	VideoRefs []*CreativeTemplateAssetRef `json:"video_refs,omitempty" xml:"video_refs,omitempty" type:"Repeated"`
}

func (s MaterialTemplateData) String() string {
	return tea.Prettify(s)
}

func (s MaterialTemplateData) GoString() string {
	return s.String()
}

func (s *MaterialTemplateData) SetPrompt(v string) *MaterialTemplateData {
	s.Prompt = &v
	return s
}

func (s *MaterialTemplateData) SetImageModelId(v string) *MaterialTemplateData {
	s.ImageModelId = &v
	return s
}

func (s *MaterialTemplateData) SetVideoModelId(v string) *MaterialTemplateData {
	s.VideoModelId = &v
	return s
}

func (s *MaterialTemplateData) SetImageRefs(v []*CreativeTemplateAssetRef) *MaterialTemplateData {
	s.ImageRefs = v
	return s
}

func (s *MaterialTemplateData) SetVoiceRefs(v []*CreativeTemplateAssetRef) *MaterialTemplateData {
	s.VoiceRefs = v
	return s
}

func (s *MaterialTemplateData) SetVideoRefs(v []*CreativeTemplateAssetRef) *MaterialTemplateData {
	s.VideoRefs = v
	return s
}

// 参考样式素材引用
type CreativeAssetRef struct {
	// 素材来源
	// example:
	//
	// URL
	SourceType *string `json:"source_type,omitempty" xml:"source_type,omitempty" require:"true"`
	// 素材ID，只有素材来源于creative的素材库中才需要填入
	// example:
	//
	// 5bf62f7dd73b4efa8dea7a2665cd2173
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty"`
	// 可公网访问的素材url地址
	// example:
	//
	// https://mdn.alipayobjects.com/wofi_creative/afts/file/80mwSruGUE4AAAAAAAAAAAAA-FZ4AQJr
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// 使用提示
	// example:
	//
	// 二维码保持清晰
	UsageHint *string `json:"usage_hint,omitempty" xml:"usage_hint,omitempty"`
}

func (s CreativeAssetRef) String() string {
	return tea.Prettify(s)
}

func (s CreativeAssetRef) GoString() string {
	return s.String()
}

func (s *CreativeAssetRef) SetSourceType(v string) *CreativeAssetRef {
	s.SourceType = &v
	return s
}

func (s *CreativeAssetRef) SetMaterialId(v string) *CreativeAssetRef {
	s.MaterialId = &v
	return s
}

func (s *CreativeAssetRef) SetUrl(v string) *CreativeAssetRef {
	s.Url = &v
	return s
}

func (s *CreativeAssetRef) SetUsageHint(v string) *CreativeAssetRef {
	s.UsageHint = &v
	return s
}

// 视频输出结果
type VideoOutput struct {
	// 产物类型
	// example:
	//
	// video
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 可下载的视频地址
	// example:
	//
	// https://example.com/result.mp4
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// 产物 ID
	// example:
	//
	// video-001
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// 实际视频时长，单位秒
	// example:
	//
	// 15
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// URL 过期时间，毫秒时间戳；能确定时返回
	// example:
	//
	// 1790000000000
	ExpireTime *int64 `json:"expire_time,omitempty" xml:"expire_time,omitempty"`
}

func (s VideoOutput) String() string {
	return tea.Prettify(s)
}

func (s VideoOutput) GoString() string {
	return s.String()
}

func (s *VideoOutput) SetType(v string) *VideoOutput {
	s.Type = &v
	return s
}

func (s *VideoOutput) SetUrl(v string) *VideoOutput {
	s.Url = &v
	return s
}

func (s *VideoOutput) SetId(v string) *VideoOutput {
	s.Id = &v
	return s
}

func (s *VideoOutput) SetDuration(v int64) *VideoOutput {
	s.Duration = &v
	return s
}

func (s *VideoOutput) SetExpireTime(v int64) *VideoOutput {
	s.ExpireTime = &v
	return s
}

// ASSISTANT 消息特有信息
type AssistantExtra struct {
	// 任务id
	// example:
	//
	// M_d3f7859e845a4ed58bedc446fec32427
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 生图状态
	// example:
	//
	// PROCESSING
	RenderStatus *string `json:"render_status,omitempty" xml:"render_status,omitempty"`
	// 生图结果
	// example:
	//
	// undefined
	ResultUrl []*string `json:"result_url,omitempty" xml:"result_url,omitempty" type:"Repeated"`
	// 基金长图子图列表，仅在 return_sub_images 为 true 且长图生成完成时返回。
	// example:
	//
	// undefined
	SubImages []*LongImageSegment `json:"sub_images,omitempty" xml:"sub_images,omitempty" type:"Repeated"`
}

func (s AssistantExtra) String() string {
	return tea.Prettify(s)
}

func (s AssistantExtra) GoString() string {
	return s.String()
}

func (s *AssistantExtra) SetTaskId(v string) *AssistantExtra {
	s.TaskId = &v
	return s
}

func (s *AssistantExtra) SetRenderStatus(v string) *AssistantExtra {
	s.RenderStatus = &v
	return s
}

func (s *AssistantExtra) SetResultUrl(v []*string) *AssistantExtra {
	s.ResultUrl = v
	return s
}

func (s *AssistantExtra) SetSubImages(v []*LongImageSegment) *AssistantExtra {
	s.SubImages = v
	return s
}

// 视频多模态参考素材。source_type 支持 MATERIAL/AFTS/URL；URL 时 path 为外部可访问地址。entity_id 与 prompt 中 @{名称,entityId} 绑定。
type CreativeVideoAssetRef struct {
	// prompt 中 @{名称,entityId} 对应的实体 ID；同一实体可跨图片、音频、视频复用。
	// example:
	//
	// e-44b6e1086a08
	EntityId *string `json:"entity_id,omitempty" xml:"entity_id,omitempty" require:"true"`
	// 素材类型：IMAGE、AUDIO、VIDEO。
	// example:
	//
	// VIDEO
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty" require:"true"`
	// 素材来源：MATERIAL（素材库）、AFTS（本地上传）、URL（外部可访问地址）。OpenAPI 支持 URL，与 input_elements 一致；后端需解析/转存后再交算法。
	// example:
	//
	// URL
	SourceType *string `json:"source_type,omitempty" xml:"source_type,omitempty" require:"true"`
	// 由 source_type 决定：MATERIAL 传 materialId；AFTS 传 /creative/file/upload 返回的 fileId；URL 传外部可访问的绝对 http/https URL。
	// example:
	//
	// https://example.com/ref.mp4
	Path *string `json:"path,omitempty" xml:"path,omitempty" require:"true"`
	// 前端展示名称，不作为生成校验依据。
	// example:
	//
	// 小王
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 文件大小快照，单位字节；AFTS 来源必填，由前端传入。
	// example:
	//
	// 1048576
	SizeBytes *int64 `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	// 音视频时长快照，单位秒；AFTS 音频、视频必填。
	// example:
	//
	// 5.06
	DurationSeconds *int64 `json:"duration_seconds,omitempty" xml:"duration_seconds,omitempty"`
	// 视频缩略图 AFTS 文件 ID，可由 /creative/file/upload 返回的 fileId 提供。
	// example:
	//
	// thumb-file-id
	ThumbnailFileId *string `json:"thumbnail_file_id,omitempty" xml:"thumbnail_file_id,omitempty"`
}

func (s CreativeVideoAssetRef) String() string {
	return tea.Prettify(s)
}

func (s CreativeVideoAssetRef) GoString() string {
	return s.String()
}

func (s *CreativeVideoAssetRef) SetEntityId(v string) *CreativeVideoAssetRef {
	s.EntityId = &v
	return s
}

func (s *CreativeVideoAssetRef) SetMaterialType(v string) *CreativeVideoAssetRef {
	s.MaterialType = &v
	return s
}

func (s *CreativeVideoAssetRef) SetSourceType(v string) *CreativeVideoAssetRef {
	s.SourceType = &v
	return s
}

func (s *CreativeVideoAssetRef) SetPath(v string) *CreativeVideoAssetRef {
	s.Path = &v
	return s
}

func (s *CreativeVideoAssetRef) SetName(v string) *CreativeVideoAssetRef {
	s.Name = &v
	return s
}

func (s *CreativeVideoAssetRef) SetSizeBytes(v int64) *CreativeVideoAssetRef {
	s.SizeBytes = &v
	return s
}

func (s *CreativeVideoAssetRef) SetDurationSeconds(v int64) *CreativeVideoAssetRef {
	s.DurationSeconds = &v
	return s
}

func (s *CreativeVideoAssetRef) SetThumbnailFileId(v string) *CreativeVideoAssetRef {
	s.ThumbnailFileId = &v
	return s
}

// map结构体
type MapStruct struct {
	// 生图数量
	// example:
	//
	// generationCount
	Key *string `json:"key,omitempty" xml:"key,omitempty" require:"true"`
	// key对应的值
	// example:
	//
	// 1
	Value *string `json:"value,omitempty" xml:"value,omitempty" require:"true"`
}

func (s MapStruct) String() string {
	return tea.Prettify(s)
}

func (s MapStruct) GoString() string {
	return s.String()
}

func (s *MapStruct) SetKey(v string) *MapStruct {
	s.Key = &v
	return s
}

func (s *MapStruct) SetValue(v string) *MapStruct {
	s.Value = &v
	return s
}

// 素材
type CreativeMaterial struct {
	// Creative 行业产品代码：FUND / RETAIL，查询时缺省为 RETAIL
	// example:
	//
	// RETAIL
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty"`
	// 素材ID
	// example:
	//
	// d55ad74641ce8895ad1321e8b36c4d70
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty"`
	// 素材类型，如 IMAGE / ANIMATION / FONT
	// example:
	//
	// IMAGE
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty"`
	// 素材形式（SINGLE/PACKAGE）
	// example:
	//
	// SINGLE
	MaterialForm *string `json:"material_form,omitempty" xml:"material_form,omitempty"`
	// 父素材ID
	// example:
	//
	// c96a7673a96a4178809f6c0f4da40558
	ParentMaterialId *string `json:"parent_material_id,omitempty" xml:"parent_material_id,omitempty"`
	// 是否为封面
	// example:
	//
	// false
	Cover *bool `json:"cover,omitempty" xml:"cover,omitempty"`
	// 素材名称
	// example:
	//
	// 海报
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 素材文件URL
	// example:
	//
	// creative/20260909/sample.jpg
	FileUrl *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	// 宽度（像素）
	// example:
	//
	// 1080
	Width *int64 `json:"width,omitempty" xml:"width,omitempty"`
	// 高度（像素）
	// example:
	//
	// 1920
	Height *int64 `json:"height,omitempty" xml:"height,omitempty"`
	// 字体族名（仅 FONT 类型）
	// example:
	//
	// DEMO_FONT
	FontFamily *string `json:"font_family,omitempty" xml:"font_family,omitempty"`
	// 使用场景
	// example:
	//
	// BANNER
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 素材用途：REFERENCE_STYLE=参考样式，INPUT_ELEMENT=输入元素
	// example:
	//
	// REFERENCE_STYLE
	MaterialUsage *string `json:"material_usage,omitempty" xml:"material_usage,omitempty"`
	// RETAIL
	// example:
	//
	// 行业
	Industry *string `json:"industry,omitempty" xml:"industry,omitempty"`
	// 投放平台，多个值使用英文逗号分隔
	// example:
	//
	// ALIPAY
	PublishPlatforms *string `json:"publish_platforms,omitempty" xml:"publish_platforms,omitempty"`
	// 尺寸类型（16:9、9:16、1:1、4:3、3:4、OTHER）
	// example:
	//
	// 9:16
	MaterialSizeType *string `json:"material_size_type,omitempty" xml:"material_size_type,omitempty"`
	// 空间类型：PERSONAL / ENTERPRISE
	// example:
	//
	// ENTERPRISE
	SpaceType *string `json:"space_type,omitempty" xml:"space_type,omitempty"`
	// 所有者名称
	// example:
	//
	// name
	OwnerName *string `json:"owner_name,omitempty" xml:"owner_name,omitempty"`
	// 创建时间，格式 yyyy-MM-dd HH:mm:ss
	// example:
	//
	// 2026-09-21 12:00:00
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty"`
}

func (s CreativeMaterial) String() string {
	return tea.Prettify(s)
}

func (s CreativeMaterial) GoString() string {
	return s.String()
}

func (s *CreativeMaterial) SetProductCode(v string) *CreativeMaterial {
	s.ProductCode = &v
	return s
}

func (s *CreativeMaterial) SetMaterialId(v string) *CreativeMaterial {
	s.MaterialId = &v
	return s
}

func (s *CreativeMaterial) SetMaterialType(v string) *CreativeMaterial {
	s.MaterialType = &v
	return s
}

func (s *CreativeMaterial) SetMaterialForm(v string) *CreativeMaterial {
	s.MaterialForm = &v
	return s
}

func (s *CreativeMaterial) SetParentMaterialId(v string) *CreativeMaterial {
	s.ParentMaterialId = &v
	return s
}

func (s *CreativeMaterial) SetCover(v bool) *CreativeMaterial {
	s.Cover = &v
	return s
}

func (s *CreativeMaterial) SetName(v string) *CreativeMaterial {
	s.Name = &v
	return s
}

func (s *CreativeMaterial) SetFileUrl(v string) *CreativeMaterial {
	s.FileUrl = &v
	return s
}

func (s *CreativeMaterial) SetWidth(v int64) *CreativeMaterial {
	s.Width = &v
	return s
}

func (s *CreativeMaterial) SetHeight(v int64) *CreativeMaterial {
	s.Height = &v
	return s
}

func (s *CreativeMaterial) SetFontFamily(v string) *CreativeMaterial {
	s.FontFamily = &v
	return s
}

func (s *CreativeMaterial) SetScene(v string) *CreativeMaterial {
	s.Scene = &v
	return s
}

func (s *CreativeMaterial) SetMaterialUsage(v string) *CreativeMaterial {
	s.MaterialUsage = &v
	return s
}

func (s *CreativeMaterial) SetIndustry(v string) *CreativeMaterial {
	s.Industry = &v
	return s
}

func (s *CreativeMaterial) SetPublishPlatforms(v string) *CreativeMaterial {
	s.PublishPlatforms = &v
	return s
}

func (s *CreativeMaterial) SetMaterialSizeType(v string) *CreativeMaterial {
	s.MaterialSizeType = &v
	return s
}

func (s *CreativeMaterial) SetSpaceType(v string) *CreativeMaterial {
	s.SpaceType = &v
	return s
}

func (s *CreativeMaterial) SetOwnerName(v string) *CreativeMaterial {
	s.OwnerName = &v
	return s
}

func (s *CreativeMaterial) SetGmtCreate(v string) *CreativeMaterial {
	s.GmtCreate = &v
	return s
}

// Task is the core unit of action for A2A. It has a current status and when results are created for the task they are stored in the artifact.
type Task struct {
	// Unique identifier (e.g. UUID) for the task, generated by the server for a new task.
	// example:
	//
	// 6c7a3d8f9e544c5ab3e17f2a1b9c4e8d
	Id *string `json:"id,omitempty" xml:"id,omitempty" require:"true"`
	// Unique identifier (e.g. UUID) for the contextual collection of interactions (tasks and messages). Created by the A2A server.
	// example:
	//
	// contextid
	ContextId *string `json:"context_id,omitempty" xml:"context_id,omitempty"`
	// The current status of a Task, including state and a message.
	Status *TaskStatus `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// A set of output artifacts for a Task.
	Artifacts []*Artifact `json:"artifacts,omitempty" xml:"artifacts,omitempty" require:"true" type:"Repeated"`
}

func (s Task) String() string {
	return tea.Prettify(s)
}

func (s Task) GoString() string {
	return s.String()
}

func (s *Task) SetId(v string) *Task {
	s.Id = &v
	return s
}

func (s *Task) SetContextId(v string) *Task {
	s.ContextId = &v
	return s
}

func (s *Task) SetStatus(v *TaskStatus) *Task {
	s.Status = v
	return s
}

func (s *Task) SetArtifacts(v []*Artifact) *Task {
	s.Artifacts = v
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

type ExecAntcloudMarketingagentChatCreativeRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 会话ID，如需支持多轮对话，需要传入之前的会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 服务类型（默认IMAGE_RENDER）
	EntryType *string `json:"entry_type,omitempty" xml:"entry_type,omitempty"`
	// 表达用户意图
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 参考样式
	ReferenceStyle *CreativeAssetRef `json:"reference_style,omitempty" xml:"reference_style,omitempty"`
	// 输入元素
	InputElements []*CreativeAssetRef `json:"input_elements,omitempty" xml:"input_elements,omitempty" type:"Repeated"`
	// 使用场景
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 生图宽度
	Width *int64 `json:"width,omitempty" xml:"width,omitempty"`
	// 生图高度
	Height *int64 `json:"height,omitempty" xml:"height,omitempty"`
	// 扩展参数
	ExtraParams []*MapStruct `json:"extra_params,omitempty" xml:"extra_params,omitempty" type:"Repeated"`
}

func (s ExecAntcloudMarketingagentChatCreativeRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentChatCreativeRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetSessionId(v string) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetEntryType(v string) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.EntryType = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetPrompt(v string) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetReferenceStyle(v *CreativeAssetRef) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.ReferenceStyle = v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetInputElements(v []*CreativeAssetRef) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.InputElements = v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetScene(v string) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.Scene = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetWidth(v int64) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.Width = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetHeight(v int64) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.Height = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeRequest) SetExtraParams(v []*MapStruct) *ExecAntcloudMarketingagentChatCreativeRequest {
	s.ExtraParams = v
	return s
}

type ExecAntcloudMarketingagentChatCreativeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 消息ID
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 所属会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 消息角色
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// 消息状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 消息内容
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// ASSISTANT消息的额外信息
	AssistantExtra *AssistantExtra `json:"assistant_extra,omitempty" xml:"assistant_extra,omitempty"`
}

func (s ExecAntcloudMarketingagentChatCreativeResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentChatCreativeResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetResultCode(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetMessageId(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.MessageId = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetSessionId(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetRole(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.Role = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetStatus(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.Status = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetContent(v string) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.Content = &v
	return s
}

func (s *ExecAntcloudMarketingagentChatCreativeResponse) SetAssistantExtra(v *AssistantExtra) *ExecAntcloudMarketingagentChatCreativeResponse {
	s.AssistantExtra = v
	return s
}

type ExecAntcloudMarketingagentCreativeChatRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 会话ID，如需支持多轮对话，需要传入之前的会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 服务类型（默认IMAGE_RENDER）
	EntryType *string `json:"entry_type,omitempty" xml:"entry_type,omitempty"`
	// 表达用户意图
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 参考样式
	ReferenceStyle *CreativeAssetRef `json:"reference_style,omitempty" xml:"reference_style,omitempty"`
	// 输入元素
	InputElements []*AssistantExtra `json:"input_elements,omitempty" xml:"input_elements,omitempty" type:"Repeated"`
	// 使用场景
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 生图宽度
	Width *int64 `json:"width,omitempty" xml:"width,omitempty"`
	// 生图高度
	Height *int64 `json:"height,omitempty" xml:"height,omitempty"`
	// 额外参数
	ExtraParams []*MapStruct `json:"extra_params,omitempty" xml:"extra_params,omitempty" type:"Repeated"`
	// 产品码
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeChatRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeChatRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetSessionId(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetEntryType(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.EntryType = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetReferenceStyle(v *CreativeAssetRef) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.ReferenceStyle = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetInputElements(v []*AssistantExtra) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.InputElements = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetScene(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.Scene = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetWidth(v int64) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.Width = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetHeight(v int64) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.Height = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetExtraParams(v []*MapStruct) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.ExtraParams = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetProductCode(v string) *ExecAntcloudMarketingagentCreativeChatRequest {
	s.ProductCode = &v
	return s
}

type ExecAntcloudMarketingagentCreativeChatResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 消息ID
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 所属会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 消息角色
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// 消息状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 消息内容
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// ASSISTANT消息的额外信息
	AssistantExtra *AssistantExtra `json:"assistant_extra,omitempty" xml:"assistant_extra,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeChatResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeChatResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetMessageId(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.MessageId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetSessionId(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetRole(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.Role = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.Status = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetContent(v string) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.Content = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeChatResponse) SetAssistantExtra(v *AssistantExtra) *ExecAntcloudMarketingagentCreativeChatResponse {
	s.AssistantExtra = v
	return s
}

type QueryAntcloudMarketingagentCreativeResultRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 消息ID
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty" require:"true"`
	// 是否返回基金长图的子图列表，默认 false。为 true 时，在长图生成完成后返回 assistant_extra.sub_images；不影响长图生成流程。
	ReturnSubImages *bool `json:"return_sub_images,omitempty" xml:"return_sub_images,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeResultRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeResultRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeResultRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeResultRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultRequest) SetMessageId(v string) *QueryAntcloudMarketingagentCreativeResultRequest {
	s.MessageId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultRequest) SetReturnSubImages(v bool) *QueryAntcloudMarketingagentCreativeResultRequest {
	s.ReturnSubImages = &v
	return s
}

type QueryAntcloudMarketingagentCreativeResultResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 消息ID
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 消息状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 消息内容
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// agent消息扩展信息
	AssistantExtra *AssistantExtra `json:"assistant_extra,omitempty" xml:"assistant_extra,omitempty"`
	// 当前会话的 Credit 计费总数
	TotalCredit *string `json:"total_credit,omitempty" xml:"total_credit,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeResultResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeResultResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetSessionId(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.SessionId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetMessageId(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.MessageId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetContent(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.Content = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetAssistantExtra(v *AssistantExtra) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.AssistantExtra = v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeResultResponse) SetTotalCredit(v string) *QueryAntcloudMarketingagentCreativeResultResponse {
	s.TotalCredit = &v
	return s
}

type QueryAntcloudMarketingagentTaskCreditRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 从问数接口返回trace_id值
	TraceId *string `json:"trace_id,omitempty" xml:"trace_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentTaskCreditRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentTaskCreditRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentTaskCreditRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentTaskCreditRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentTaskCreditRequest) SetTraceId(v string) *QueryAntcloudMarketingagentTaskCreditRequest {
	s.TraceId = &v
	return s
}

type QueryAntcloudMarketingagentTaskCreditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// credit消耗
	Credits *string `json:"credits,omitempty" xml:"credits,omitempty"`
}

func (s QueryAntcloudMarketingagentTaskCreditResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentTaskCreditResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentTaskCreditResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentTaskCreditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentTaskCreditResponse) SetResultCode(v string) *QueryAntcloudMarketingagentTaskCreditResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentTaskCreditResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentTaskCreditResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentTaskCreditResponse) SetCredits(v string) *QueryAntcloudMarketingagentTaskCreditResponse {
	s.Credits = &v
	return s
}

type QueryAntcloudMarketingagentCreativeMaterialRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 页码，从1开始
	PageNum *int64 `json:"page_num,omitempty" xml:"page_num,omitempty"`
	// 每页条数
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// Creative 行业产品代码：FUND / RETAIL，查询时缺省为 RETAIL
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty"`
	// 空间类型：PERSONAL / ENTERPRISE
	SpaceType *string `json:"space_type,omitempty" xml:"space_type,omitempty"`
	// 素材类型，如 IMAGE / ANIMATION / FONT
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty"`
	// 使用场景
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 素材用途：REFERENCE_STYLE=参考样式，INPUT_ELEMENT=输入元素
	MaterialUsage *string `json:"material_usage,omitempty" xml:"material_usage,omitempty"`
	// 行业
	Industry *string `json:"industry,omitempty" xml:"industry,omitempty"`
	// 投放平台，支持多选，多个值使用英文逗号分隔
	PublishPlatforms *string `json:"publish_platforms,omitempty" xml:"publish_platforms,omitempty"`
	// 尺寸类型（16:9、9:16、1:1、4:3、3:4、OTHER）
	MaterialSizeType *string `json:"material_size_type,omitempty" xml:"material_size_type,omitempty"`
	// 搜索关键词
	Keyword *string `json:"keyword,omitempty" xml:"keyword,omitempty"`
	// 是否平铺展示（true 时展开素材包子素材，不返回素材包父记录）
	Flatten *bool `json:"flatten,omitempty" xml:"flatten,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeMaterialRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeMaterialRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetPageNum(v int64) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.PageNum = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetPageSize(v int64) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.PageSize = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetProductCode(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.ProductCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetSpaceType(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.SpaceType = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetMaterialType(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialType = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetScene(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.Scene = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetMaterialUsage(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialUsage = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetIndustry(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.Industry = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetPublishPlatforms(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.PublishPlatforms = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetMaterialSizeType(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialSizeType = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetKeyword(v string) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.Keyword = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialRequest) SetFlatten(v bool) *QueryAntcloudMarketingagentCreativeMaterialRequest {
	s.Flatten = &v
	return s
}

type QueryAntcloudMarketingagentCreativeMaterialResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 总记录数
	TotalCount *int64 `json:"total_count,omitempty" xml:"total_count,omitempty"`
	// 当前页码
	PageNum *int64 `json:"page_num,omitempty" xml:"page_num,omitempty"`
	// 每页条数
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty"`
	// 总页数
	PageCount *int64 `json:"page_count,omitempty" xml:"page_count,omitempty"`
	// 当前页素材列表
	Materials []*CreativeMaterial `json:"materials,omitempty" xml:"materials,omitempty" type:"Repeated"`
}

func (s QueryAntcloudMarketingagentCreativeMaterialResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeMaterialResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetTotalCount(v int64) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.TotalCount = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetPageNum(v int64) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.PageNum = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetPageSize(v int64) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.PageSize = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetPageCount(v int64) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.PageCount = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialResponse) SetMaterials(v []*CreativeMaterial) *QueryAntcloudMarketingagentCreativeMaterialResponse {
	s.Materials = v
	return s
}

type ExecAntcloudMarketingagentCreativeVideoRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 视频描述，文生视频、图生视频均不能为空
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 参考图片，最多 5 张；不传或空数组表示文生视频
	InputElements []*CreativeAssetRef `json:"input_elements,omitempty" xml:"input_elements,omitempty" type:"Repeated"`
	// 模型标识，不传使用服务端默认模型；可用值需与上游确认
	Model *string `json:"model,omitempty" xml:"model,omitempty"`
	// STORE_VISIT_VIDEO：探店视频；PRODUCT_PROMOTION_VIDEO：带货视频
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 支持 9:16、1:1、16:9、4:3、3:4，默认 9:16
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// 视频时长，单位秒，4～30 的整数，默认 15
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// 分辨率，支持 480、720、1080，默认 720
	Resolution *int64 `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// 是否生成音频，默认 true
	GenerateAudio *bool `json:"generate_audio,omitempty" xml:"generate_audio,omitempty"`
	// 是否扩写脚本，默认true
	ExpandScript *bool `json:"expand_script,omitempty" xml:"expand_script,omitempty"`
	// 是否生成字幕，默认 true
	GenerateSubtitle *bool `json:"generate_subtitle,omitempty" xml:"generate_subtitle,omitempty"`
	// 统一多模态参考素材；entity_id 与 prompt 中 @{名称,entityId} 对应。source_type 支持 MATERIAL、AFTS、URL；URL 时 path 传外部可访问的绝对 URL，与 input_elements 的外部 URL 用法一致。后端需校验 URL 并解析/转存供算法访问。与 input_elements 不可同时非空；支持图片、音频、视频及跨模态实体绑定。纯音频输入不支持，音频+视频可用。
	MediaRefs []*CreativeVideoAssetRef `json:"media_refs,omitempty" xml:"media_refs,omitempty" type:"Repeated"`
}

func (s ExecAntcloudMarketingagentCreativeVideoRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeVideoRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetInputElements(v []*CreativeAssetRef) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.InputElements = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetModel(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Model = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetScene(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Scene = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetRatio(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Ratio = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetDuration(v int64) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Duration = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetResolution(v int64) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.Resolution = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetGenerateAudio(v bool) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.GenerateAudio = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetExpandScript(v bool) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.ExpandScript = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetGenerateSubtitle(v bool) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.GenerateSubtitle = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetMediaRefs(v []*CreativeVideoAssetRef) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.MediaRefs = v
	return s
}

type ExecAntcloudMarketingagentCreativeVideoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 本服务分配的稳定任务 ID，用于查询
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 视频任务状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeVideoResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeVideoResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeVideoResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeVideoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeVideoResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeVideoResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoResponse) SetTaskId(v string) *ExecAntcloudMarketingagentCreativeVideoResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeVideoResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentCreativeVideoRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 创建接口返回的任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeVideoRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeVideoRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeVideoRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeVideoRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeVideoRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeVideoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 视频任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PENDING、PROCESSING、COMPLETED、FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 视频产物列表
	Outputs []*VideoOutput `json:"outputs,omitempty" xml:"outputs,omitempty" type:"Repeated"`
	// 扩写后的脚本，上游提供时返回
	Script *string `json:"script,omitempty" xml:"script,omitempty"`
	// 视频耗费credits
	Credits *string `json:"credits,omitempty" xml:"credits,omitempty"`
	// 任务失败原因
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeVideoResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeVideoResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetOutputs(v []*VideoOutput) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.Outputs = v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetScript(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.Script = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetCredits(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.Credits = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeVideoResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentCreativeVideoResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentCreativeImageeditRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 产品代码，当前仅支持 FUND（基金）。
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty" require:"true"`
	// 来源子图成功版本 ID，必须属于当前调用用户及租户；可使用子图列表中的成功版本或上一轮编辑成功返回的新版本。
	SegmentVersionId *string `json:"segment_version_id,omitempty" xml:"segment_version_id,omitempty" require:"true"`
	// 本轮图片修改要求，不能为空。源图和输出宽高由服务端根据来源版本解析。
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentCreativeImageeditRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeImageeditRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeImageeditRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeImageeditRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditRequest) SetProductCode(v string) *ExecAntcloudMarketingagentCreativeImageeditRequest {
	s.ProductCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditRequest) SetSegmentVersionId(v string) *ExecAntcloudMarketingagentCreativeImageeditRequest {
	s.SegmentVersionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeImageeditRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentCreativeImageeditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 本次子图编辑任务的独立消息 ID，用于调用子图编辑查询接口获取进度和结果。
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 本次编辑新建的版本 ID。任务提交成功不代表图片生成成功；查询确认成功后可作为下一轮修改来源。
	SegmentVersionId *string `json:"segment_version_id,omitempty" xml:"segment_version_id,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeImageeditResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeImageeditResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeImageeditResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeImageeditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeImageeditResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeImageeditResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditResponse) SetMessageId(v string) *ExecAntcloudMarketingagentCreativeImageeditResponse {
	s.MessageId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeImageeditResponse) SetSegmentVersionId(v string) *ExecAntcloudMarketingagentCreativeImageeditResponse {
	s.SegmentVersionId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeImageeditRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 子图编辑接口返回的独立消息 ID，必须属于当前调用用户及租户。
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeImageeditRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeImageeditRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeImageeditRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeImageeditRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditRequest) SetMessageId(v string) *QueryAntcloudMarketingagentCreativeImageeditRequest {
	s.MessageId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeImageeditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 本次子图编辑任务的独立消息 ID。
	MessageId *string `json:"message_id,omitempty" xml:"message_id,omitempty"`
	// 本次编辑生成的新版本 ID，任务成功后可作为下一轮编辑的来源版本。
	SegmentVersionId *string `json:"segment_version_id,omitempty" xml:"segment_version_id,omitempty"`
	// 任务状态：PROCESSING（处理中）、COMPLETED（成功）、FAILED（失败）。查询接口调用成功不代表任务生成成功。
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 编辑成功后的图片地址，仅在 status 为 COMPLETED 时返回。
	ResultUrl *string `json:"result_url,omitempty" xml:"result_url,omitempty"`
	// 编辑失败原因，在 status 为 FAILED 时返回。
	FailReason *string `json:"fail_reason,omitempty" xml:"fail_reason,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeImageeditResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeImageeditResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetMessageId(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.MessageId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetSegmentVersionId(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.SegmentVersionId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetResultUrl(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.ResultUrl = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeImageeditResponse) SetFailReason(v string) *QueryAntcloudMarketingagentCreativeImageeditResponse {
	s.FailReason = &v
	return s
}

type ExecAntcloudMarketingagentFileUploadRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentFileUploadRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentFileUploadRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentFileUploadRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentFileUploadRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadRequest) SetFileObject(v io.Reader) *ExecAntcloudMarketingagentFileUploadRequest {
	s.FileObject = v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadRequest) SetFileObjectName(v string) *ExecAntcloudMarketingagentFileUploadRequest {
	s.FileObjectName = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadRequest) SetFileId(v string) *ExecAntcloudMarketingagentFileUploadRequest {
	s.FileId = &v
	return s
}

type ExecAntcloudMarketingagentFileUploadResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 上传后的 AFTS 文件 ID
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// OSS 对象路径
	OssFilePath *string `json:"oss_file_path,omitempty" xml:"oss_file_path,omitempty"`
	// 图片访问地址，可用于视频生成 input_elements[].url
	AccessUrl *string `json:"access_url,omitempty" xml:"access_url,omitempty"`
}

func (s ExecAntcloudMarketingagentFileUploadResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentFileUploadResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetResultCode(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetFileId(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.FileId = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetOssFilePath(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.OssFilePath = &v
	return s
}

func (s *ExecAntcloudMarketingagentFileUploadResponse) SetAccessUrl(v string) *ExecAntcloudMarketingagentFileUploadResponse {
	s.AccessUrl = &v
	return s
}

type ExecAntcloudMarketingagentCreativeScriptRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 待扩写的原始脚本或简要描述，复用现有文生视频的脚本扩写逻辑
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentCreativeScriptRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeScriptRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeScriptRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeScriptRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeScriptRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentCreativeScriptResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本扩写任务标识，用于查询扩写任务
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 脚本扩写任务状态，沿用现有任务状态体系
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeScriptResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeScriptResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeScriptResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeScriptResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeScriptResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeScriptResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptResponse) SetTaskId(v string) *ExecAntcloudMarketingagentCreativeScriptResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeScriptResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentCreativeScriptRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 发起脚本扩写接口返回的任务标识
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeScriptRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeScriptRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeScriptRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeScriptRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeScriptRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeScriptResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本扩写任务标识，用于查询扩写任务
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 脚本扩写任务状态，沿用现有任务状态体系
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 扩写后的脚本文本，任务成功时返回
	ExpandedScript *string `json:"expanded_script,omitempty" xml:"expanded_script,omitempty"`
	// 脚本扩写任务失败码，失败时返回
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 脚本扩写任务失败原因，失败时返回
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeScriptResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeScriptResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetExpandedScript(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ExpandedScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetErrorCode(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ErrorCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentCreativeScriptResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentCreativeScriptexpandRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 待扩写的原始脚本或简要描述
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentCreativeScriptexpandRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeScriptexpandRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeScriptexpandRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeScriptexpandRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentCreativeScriptexpandResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本扩写任务标识，用于查询
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 脚本扩写任务状态，沿用现有任务状态体系
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeScriptexpandResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeScriptexpandResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandResponse) SetTaskId(v string) *ExecAntcloudMarketingagentCreativeScriptexpandResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeScriptexpandResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeScriptexpandResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentCreativeScriptexpandRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 发起脚本扩写接口返回的任务标识
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeScriptexpandRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeScriptexpandRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeScriptexpandRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeScriptexpandRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeScriptexpandResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本扩写任务标识，用于查询
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 脚本扩写任务状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 扩写后的脚本文本，成功时返回
	ExpandedScript *string `json:"expanded_script,omitempty" xml:"expanded_script,omitempty"`
	// 任务失败码，失败时返回
	ErrorCode *string `json:"error_code,omitempty" xml:"error_code,omitempty"`
	// 任务失败原因，失败时返回
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeScriptexpandResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeScriptexpandResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetExpandedScript(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ExpandedScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetErrorCode(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ErrorCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeScriptexpandResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentCreativeScriptexpandResponse {
	s.ErrorMessage = &v
	return s
}

type QueryAntcloudMarketingagentCreativeTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 模板素材ID，对应creative_material.material_id；仅支持当前租户有权访问的图片或视频参考模板
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeTemplateRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeTemplateRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeTemplateRequest) SetTemplateId(v string) *QueryAntcloudMarketingagentCreativeTemplateRequest {
	s.TemplateId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板提示词，前端可据此回填生成输入
	TemplatePrompt *string `json:"template_prompt,omitempty" xml:"template_prompt,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeTemplateResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeTemplateResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeTemplateResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeTemplateResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeTemplateResponse) SetTemplatePrompt(v string) *QueryAntcloudMarketingagentCreativeTemplateResponse {
	s.TemplatePrompt = &v
	return s
}

type ExecAntcloudMarketingagentCreativeStoryboardRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 拆解要求
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 模型
	VideoModel *string `json:"video_model,omitempty" xml:"video_model,omitempty"`
	// 画幅
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// 分辨率
	Resolution *int64 `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// 原视频+替换图片
	MediaRefs *CreativeAssetRef `json:"media_refs,omitempty" xml:"media_refs,omitempty" require:"true"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 画布ID
	CanvasId *string `json:"canvas_id,omitempty" xml:"canvas_id,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeStoryboardRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeStoryboardRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetFileObject(v io.Reader) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileObject = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetFileObjectName(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileObjectName = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetFileId(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetVideoModel(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.VideoModel = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetRatio(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.Ratio = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetResolution(v int64) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.Resolution = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetMediaRefs(v *CreativeAssetRef) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.MediaRefs = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetSessionId(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardRequest) SetCanvasId(v string) *ExecAntcloudMarketingagentCreativeStoryboardRequest {
	s.CanvasId = &v
	return s
}

type ExecAntcloudMarketingagentCreativeStoryboardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 拆解任务ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 会话ID，需要回传
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// PROCESSING受理成功/FAILED参数被拒
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeStoryboardResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeStoryboardResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetTaskId(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetSessionId(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeStoryboardResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeStoryboardResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentCreativeStoryboardRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 拆解任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeStoryboardRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeStoryboardRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeStoryboardRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardRequest) SetFileObject(v io.Reader) *QueryAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileObject = v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardRequest) SetFileObjectName(v string) *QueryAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileObjectName = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardRequest) SetFileId(v string) *QueryAntcloudMarketingagentCreativeStoryboardRequest {
	s.FileId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeStoryboardRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeStoryboardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING/COMPLETED/FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 剧集id
	EpisodeId *string `json:"episode_id,omitempty" xml:"episode_id,omitempty"`
	// 拆解详情
	AnalysisDetail *string `json:"analysis_detail,omitempty" xml:"analysis_detail,omitempty"`
	// 原片分镜
	OriginalStoryboards *string `json:"original_storyboards,omitempty" xml:"original_storyboards,omitempty"`
	// 新分镜脚本
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty"`
	// 本阶段费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
	CreditStatus *string `json:"credit_status,omitempty" xml:"credit_status,omitempty"`
	// 终态任务耗时（秒）
	TaskDurationSeconds *int64 `json:"task_duration_seconds,omitempty" xml:"task_duration_seconds,omitempty"`
	// FAILED 时返回的失败原因（脱敏文案）
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeStoryboardResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeStoryboardResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetEpisodeId(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.EpisodeId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetAnalysisDetail(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.AnalysisDetail = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetOriginalStoryboards(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.OriginalStoryboards = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetNewStoryboardScript(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.NewStoryboardScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetCreditStatus(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.CreditStatus = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetTaskDurationSeconds(v int64) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.TaskDurationSeconds = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeStoryboardResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentCreativeStoryboardResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentCreativeRemakeRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 阶段一 task_id（= 阶段一 messageId），后端据此反查阶段一全部快照
	StoryboardMessageId *string `json:"storyboard_message_id,omitempty" xml:"storyboard_message_id,omitempty" require:"true"`
	// 用户编辑后的新分镜脚本（纯字符串）；
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty" require:"true"`
	// 拆解返回的会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 画布id
	CanvasId *string `json:"canvas_id,omitempty" xml:"canvas_id,omitempty"`
	// 本轮 USER 消息展示文案
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeRemakeRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeRemakeRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetFileObject(v io.Reader) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.FileObject = v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetFileObjectName(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.FileObjectName = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetFileId(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.FileId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetStoryboardMessageId(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.StoryboardMessageId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetNewStoryboardScript(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.NewStoryboardScript = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetSessionId(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetCanvasId(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.CanvasId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeRequest) SetPrompt(v string) *ExecAntcloudMarketingagentCreativeRemakeRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentCreativeRemakeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 生视频任务id（内部 messageId
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentCreativeRemakeResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentCreativeRemakeResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentCreativeRemakeResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentCreativeRemakeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeResponse) SetResultCode(v string) *ExecAntcloudMarketingagentCreativeRemakeResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentCreativeRemakeResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeResponse) SetTaskId(v string) *ExecAntcloudMarketingagentCreativeRemakeResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeRemakeResponse) SetStatus(v string) *ExecAntcloudMarketingagentCreativeRemakeResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentCreativeRemakeRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 生视频返回的task_id回传
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeRemakeRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeRemakeRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeRemakeRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeRemakeRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeRequest) SetFileObject(v io.Reader) *QueryAntcloudMarketingagentCreativeRemakeRequest {
	s.FileObject = v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeRequest) SetFileObjectName(v string) *QueryAntcloudMarketingagentCreativeRemakeRequest {
	s.FileObjectName = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeRequest) SetFileId(v string) *QueryAntcloudMarketingagentCreativeRemakeRequest {
	s.FileId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeRemakeRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeRemakeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING / COMPLETED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 视频产物列表，COMPLETED 时返回非空列表。
	Outputs *VideoOutput `json:"outputs,omitempty" xml:"outputs,omitempty"`
	// 本阶段视频费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
	CreditStatus *string `json:"credit_status,omitempty" xml:"credit_status,omitempty"`
	// 终态耗时（秒）
	TaskDurationSeconds *int64 `json:"task_duration_seconds,omitempty" xml:"task_duration_seconds,omitempty"`
	// FAILED 时返回的失败原因（脱敏文案）；
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeRemakeResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeRemakeResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetOutputs(v *VideoOutput) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.Outputs = v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetCreditStatus(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.CreditStatus = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetTaskDurationSeconds(v int64) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.TaskDurationSeconds = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeRemakeResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentCreativeRemakeResponse {
	s.ErrorMessage = &v
	return s
}

type PushAntcloudMarketingagentCreativeMaterialRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 产品类型
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty" require:"true"`
	// 素材用途
	MaterialUsage *string `json:"material_usage,omitempty" xml:"material_usage,omitempty" require:"true"`
	// 素材形式（单个素材还是素材包）
	MaterialForm *string `json:"material_form,omitempty" xml:"material_form,omitempty" require:"true"`
	// 素材文件格式
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty" require:"true"`
	// 素材空间类型（平台空间、企业空间、个人空间），不同空间下权限不一样
	SpaceType *string `json:"space_type,omitempty" xml:"space_type,omitempty" require:"true"`
	// 后续要做 AI 解析就要传,单文件音视频时长
	DurationSeconds *string `json:"duration_seconds,omitempty" xml:"duration_seconds,omitempty"`
	// 素材名， 不传用文件名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 使用场景编码
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// 行业编码
	Industry *string `json:"industry,omitempty" xml:"industry,omitempty"`
	// 多个投放平台编码用英文逗号分隔
	PublishPlatforms *string `json:"publish_platforms,omitempty" xml:"publish_platforms,omitempty"`
	// 生图模板复用时回填的提示词；仅 GENERATION_TEMPLATE 使用
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
	// 单文件视频缩略图 AFTS fileId
	ThumbnailFileid *string `json:"thumbnail_fileid,omitempty" xml:"thumbnail_fileid,omitempty"`
	// 封面文件下标，从 0 开始；素材包默认 0
	CoverIndex *int64 `json:"cover_index,omitempty" xml:"cover_index,omitempty"`
	// 视频缩略图的受管 OSS 路径
	ThumbnailOssPath *string `json:"thumbnail_oss_path,omitempty" xml:"thumbnail_oss_path,omitempty"`
	// 逐文件媒体信息，传 JSON 数组字符串；素材包的时长和缩略图从这里取
	Metadata *string `json:"metadata,omitempty" xml:"metadata,omitempty"`
	// 从生成结果保存时必传
	SourceMessageId *string `json:"source_message_id,omitempty" xml:"source_message_id,omitempty"`
	// 1，选第二个生成结果；默认 0
	SourceResultIndex *int64 `json:"source_result_index,omitempty" xml:"source_result_index,omitempty"`
	// 来源消息保存时必传；普通上传选填
	TemplateData *MaterialTemplateData `json:"template_data,omitempty" xml:"template_data,omitempty"`
	// 模版json
	ItemTemplatesJson *string `json:"item_templates_json,omitempty" xml:"item_templates_json,omitempty"`
}

func (s PushAntcloudMarketingagentCreativeMaterialRequest) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeMaterialRequest) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetAuthToken(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.AuthToken = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetFileObject(v io.Reader) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.FileObject = v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetFileObjectName(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.FileObjectName = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetFileId(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.FileId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetProductCode(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.ProductCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetMaterialUsage(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialUsage = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetMaterialForm(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialForm = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetMaterialType(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.MaterialType = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetSpaceType(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.SpaceType = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetDurationSeconds(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.DurationSeconds = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetName(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.Name = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetScene(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.Scene = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetIndustry(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.Industry = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetPublishPlatforms(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.PublishPlatforms = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetPrompt(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.Prompt = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetThumbnailFileid(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.ThumbnailFileid = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetCoverIndex(v int64) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.CoverIndex = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetThumbnailOssPath(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.ThumbnailOssPath = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetMetadata(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.Metadata = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetSourceMessageId(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.SourceMessageId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetSourceResultIndex(v int64) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.SourceResultIndex = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetTemplateData(v *MaterialTemplateData) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.TemplateData = v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialRequest) SetItemTemplatesJson(v string) *PushAntcloudMarketingagentCreativeMaterialRequest {
	s.ItemTemplatesJson = &v
	return s
}

type PushAntcloudMarketingagentCreativeMaterialResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 素材id
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty"`
	// 产品码
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty"`
	// 素材格式类型
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty"`
	// 素材形式（素材包还是单素材）
	MaterialForm *string `json:"material_form,omitempty" xml:"material_form,omitempty"`
	// 名称
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 素材大小
	SizeBytes *int64 `json:"size_bytes,omitempty" xml:"size_bytes,omitempty"`
	// 文件url
	FileUrl *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	// 模版元数据
	TemplateData *MaterialTemplateData `json:"template_data,omitempty" xml:"template_data,omitempty"`
	// 时长，单位秒
	DurationSeconds *string `json:"duration_seconds,omitempty" xml:"duration_seconds,omitempty"`
}

func (s PushAntcloudMarketingagentCreativeMaterialResponse) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeMaterialResponse) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetReqMsgId(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetResultCode(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.ResultCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetResultMsg(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetMaterialId(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.MaterialId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetProductCode(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.ProductCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetMaterialType(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.MaterialType = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetMaterialForm(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.MaterialForm = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetName(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.Name = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetSizeBytes(v int64) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.SizeBytes = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetFileUrl(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.FileUrl = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetTemplateData(v *MaterialTemplateData) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.TemplateData = v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialResponse) SetDurationSeconds(v string) *PushAntcloudMarketingagentCreativeMaterialResponse {
	s.DurationSeconds = &v
	return s
}

type ExecAntcloudMarketingagentTemplateAnalysisRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 视频素材id
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty" require:"true"`
	// 本次操作幂等键，最多64字符
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentTemplateAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentTemplateAnalysisRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetFileObject(v io.Reader) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileObject = v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetFileObjectName(v string) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileObjectName = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetFileId(v string) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileId = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetMaterialId(v string) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.MaterialId = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisRequest) SetRequestId(v string) *ExecAntcloudMarketingagentTemplateAnalysisRequest {
	s.RequestId = &v
	return s
}

type ExecAntcloudMarketingagentTemplateAnalysisResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING（受理成功）/ FAILED（参数被拒）
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentTemplateAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentTemplateAnalysisResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentTemplateAnalysisResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisResponse) SetResultCode(v string) *ExecAntcloudMarketingagentTemplateAnalysisResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentTemplateAnalysisResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisResponse) SetTaskId(v string) *ExecAntcloudMarketingagentTemplateAnalysisResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentTemplateAnalysisResponse) SetStatus(v string) *ExecAntcloudMarketingagentTemplateAnalysisResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentTemplateAnalysisRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentTemplateAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentTemplateAnalysisRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentTemplateAnalysisRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisRequest) SetFileObject(v io.Reader) *QueryAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileObject = v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisRequest) SetFileObjectName(v string) *QueryAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileObjectName = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisRequest) SetFileId(v string) *QueryAntcloudMarketingagentTemplateAnalysisRequest {
	s.FileId = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisRequest) SetTaskId(v string) *QueryAntcloudMarketingagentTemplateAnalysisRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentTemplateAnalysisResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PENDING / PROCESSING / COMPLETED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 拆解详情
	AnalysisDetail *string `json:"analysis_detail,omitempty" xml:"analysis_detail,omitempty"`
	// 原片逐镜拆解
	OriginalStoryboards *string `json:"original_storyboards,omitempty" xml:"original_storyboards,omitempty"`
	// 新分镜脚本
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty"`
	// 本次费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
	CreditStatus *string `json:"credit_status,omitempty" xml:"credit_status,omitempty"`
	// FAILED 时返回的脱敏失败文案
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentTemplateAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentTemplateAnalysisResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetResultCode(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetTaskId(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetStatus(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetAnalysisDetail(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.AnalysisDetail = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetOriginalStoryboards(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.OriginalStoryboards = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetNewStoryboardScript(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.NewStoryboardScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetCreditStatus(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.CreditStatus = &v
	return s
}

func (s *QueryAntcloudMarketingagentTemplateAnalysisResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentTemplateAnalysisResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentVideoStoryboardRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 拆解要求
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 模型
	VideoModel *string `json:"video_model,omitempty" xml:"video_model,omitempty"`
	// 画幅
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// 分辨率
	Resolution *int64 `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// 替换图片（可空）
	MediaRefs []*CreativeVideoAssetRef `json:"media_refs,omitempty" xml:"media_refs,omitempty" require:"true" type:"Repeated"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// 原视频
	OriginVideo *CreativeVideoAssetRef `json:"origin_video,omitempty" xml:"origin_video,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentVideoStoryboardRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideoStoryboardRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetPrompt(v string) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetVideoModel(v string) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.VideoModel = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetRatio(v string) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.Ratio = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetResolution(v int64) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.Resolution = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetMediaRefs(v []*CreativeVideoAssetRef) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.MediaRefs = v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetSessionId(v string) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardRequest) SetOriginVideo(v *CreativeVideoAssetRef) *ExecAntcloudMarketingagentVideoStoryboardRequest {
	s.OriginVideo = v
	return s
}

type ExecAntcloudMarketingagentVideoStoryboardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 会话ID
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
	// PROCESSING受理成功/FAILED参数被拒
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentVideoStoryboardResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideoStoryboardResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetResultCode(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetTaskId(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetSessionId(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoStoryboardResponse) SetStatus(v string) *ExecAntcloudMarketingagentVideoStoryboardResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentVideoStoryboardRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 拆解任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentVideoStoryboardRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideoStoryboardRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideoStoryboardRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentVideoStoryboardRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardRequest) SetTaskId(v string) *QueryAntcloudMarketingagentVideoStoryboardRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentVideoStoryboardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING/COMPLETED/FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 剧集id
	EpisodeId *string `json:"episode_id,omitempty" xml:"episode_id,omitempty"`
	// 拆解详情
	AnalysisDetail *string `json:"analysis_detail,omitempty" xml:"analysis_detail,omitempty"`
	// 原片分镜
	OriginalStoryboards *string `json:"original_storyboards,omitempty" xml:"original_storyboards,omitempty"`
	// 新分镜脚本
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty"`
	// 本阶段费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// FAILED 时返回的失败原因（脱敏文案）
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentVideoStoryboardResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideoStoryboardResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetResultCode(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetTaskId(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetStatus(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetEpisodeId(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.EpisodeId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetAnalysisDetail(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.AnalysisDetail = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetOriginalStoryboards(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.OriginalStoryboards = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetNewStoryboardScript(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.NewStoryboardScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoStoryboardResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentVideoStoryboardResponse {
	s.ErrorMessage = &v
	return s
}

type QueryAntcloudMarketingagentVideoRemakeRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 生视频返回的task_id回传
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentVideoRemakeRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideoRemakeRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideoRemakeRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentVideoRemakeRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeRequest) SetTaskId(v string) *QueryAntcloudMarketingagentVideoRemakeRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentVideoRemakeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 视频产物列表，COMPLETED 时返回非空列表。
	Outputs *VideoOutput `json:"outputs,omitempty" xml:"outputs,omitempty"`
	// PROCESSING / COMPLETED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 本阶段视频费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// FAILED 时返回的失败原因（脱敏文案）；
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentVideoRemakeResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideoRemakeResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetResultCode(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetTaskId(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetOutputs(v *VideoOutput) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.Outputs = v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetStatus(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideoRemakeResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentVideoRemakeResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentVideoRemakeRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 阶段一 task_id（= 阶段一 messageId）
	StoryboardMessageId *string `json:"storyboard_message_id,omitempty" xml:"storyboard_message_id,omitempty" require:"true"`
	// 用户编辑后的新分镜脚本（纯字符串）；
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty" require:"true"`
	// 拆解返回的会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 本轮 USER 消息展示文案
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
}

func (s ExecAntcloudMarketingagentVideoRemakeRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideoRemakeRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideoRemakeRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentVideoRemakeRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeRequest) SetStoryboardMessageId(v string) *ExecAntcloudMarketingagentVideoRemakeRequest {
	s.StoryboardMessageId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeRequest) SetNewStoryboardScript(v string) *ExecAntcloudMarketingagentVideoRemakeRequest {
	s.NewStoryboardScript = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeRequest) SetSessionId(v string) *ExecAntcloudMarketingagentVideoRemakeRequest {
	s.SessionId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeRequest) SetPrompt(v string) *ExecAntcloudMarketingagentVideoRemakeRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentVideoRemakeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 生视频任务id（内部 messageId
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentVideoRemakeResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideoRemakeResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideoRemakeResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentVideoRemakeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeResponse) SetResultCode(v string) *ExecAntcloudMarketingagentVideoRemakeResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentVideoRemakeResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeResponse) SetTaskId(v string) *ExecAntcloudMarketingagentVideoRemakeResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideoRemakeResponse) SetStatus(v string) *ExecAntcloudMarketingagentVideoRemakeResponse {
	s.Status = &v
	return s
}

type ExecAntcloudMarketingagentVideotemplateAnalysisRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 本次操作幂等键，最多64字符
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty" require:"true"`
	// 原视频
	OriginVideo *CreativeVideoAssetRef `json:"origin_video,omitempty" xml:"origin_video,omitempty" require:"true"`
}

func (s ExecAntcloudMarketingagentVideotemplateAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideotemplateAnalysisRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisRequest) SetRequestId(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisRequest {
	s.RequestId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisRequest) SetOriginVideo(v *CreativeVideoAssetRef) *ExecAntcloudMarketingagentVideotemplateAnalysisRequest {
	s.OriginVideo = v
	return s
}

type ExecAntcloudMarketingagentVideotemplateAnalysisResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING（受理成功）/ FAILED（参数被拒）
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentVideotemplateAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentVideotemplateAnalysisResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisResponse) SetResultCode(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisResponse) SetTaskId(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentVideotemplateAnalysisResponse) SetStatus(v string) *ExecAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentVideotemplateAnalysisRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentVideotemplateAnalysisRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideotemplateAnalysisRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisRequest) SetTaskId(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentVideotemplateAnalysisResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id回显
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PENDING / PROCESSING / COMPLETED / FAILED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 开场钩子/整体风格/整体节奏/BGM卡点/情绪曲线/字幕节奏/CTA/卡点时间轴(秒)/口播旁白，换行拼接；空项显示 -
	AnalysisDetail *string `json:"analysis_detail,omitempty" xml:"analysis_detail,omitempty"`
	// 原片逐镜拆解
	OriginalStoryboards *string `json:"original_storyboards,omitempty" xml:"original_storyboards,omitempty"`
	// 新分镜脚本
	NewStoryboardScript *string `json:"new_storyboard_script,omitempty" xml:"new_storyboard_script,omitempty"`
	// 本次费用
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// FAILED 时返回的脱敏失败文案
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentVideotemplateAnalysisResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentVideotemplateAnalysisResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetResultCode(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetTaskId(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetStatus(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetAnalysisDetail(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.AnalysisDetail = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetOriginalStoryboards(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.OriginalStoryboards = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetNewStoryboardScript(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.NewStoryboardScript = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentVideotemplateAnalysisResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentVideotemplateAnalysisResponse {
	s.ErrorMessage = &v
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
				"sdk_version":      tea.String("2.2.5"),
				"_prod_code":       tea.String("CREATIVERENDER"),
				"_prod_channel":    tea.String("default"),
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
// Description: 创意素材中心chat生图接口
//
// Summary: 创意素材中心chat生图接口
func (client *Client) ExecAntcloudMarketingagentChatCreative(request *ExecAntcloudMarketingagentChatCreativeRequest) (_result *ExecAntcloudMarketingagentChatCreativeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentChatCreativeResponse{}
	_body, _err := client.ExecAntcloudMarketingagentChatCreativeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创意素材中心chat生图接口
//
// Summary: 创意素材中心chat生图接口
func (client *Client) ExecAntcloudMarketingagentChatCreativeEx(request *ExecAntcloudMarketingagentChatCreativeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentChatCreativeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentChatCreativeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.chat.creative.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创意素材chat接口
//
// Summary: 创意素材chat接口
func (client *Client) ExecAntcloudMarketingagentCreativeChat(request *ExecAntcloudMarketingagentCreativeChatRequest) (_result *ExecAntcloudMarketingagentCreativeChatResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeChatResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeChatEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创意素材chat接口
//
// Summary: 创意素材chat接口
func (client *Client) ExecAntcloudMarketingagentCreativeChatEx(request *ExecAntcloudMarketingagentCreativeChatRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeChatResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentCreativeChatResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.chat.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: chat结果查询接口
//
// Summary: chat结果查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeResult(request *QueryAntcloudMarketingagentCreativeResultRequest) (_result *QueryAntcloudMarketingagentCreativeResultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeResultResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeResultEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: chat结果查询接口
//
// Summary: chat结果查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeResultEx(request *QueryAntcloudMarketingagentCreativeResultRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeResultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeResultResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.result.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: credit查询
//
// Summary: credit查询
func (client *Client) QueryAntcloudMarketingagentTaskCredit(request *QueryAntcloudMarketingagentTaskCreditRequest) (_result *QueryAntcloudMarketingagentTaskCreditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentTaskCreditResponse{}
	_body, _err := client.QueryAntcloudMarketingagentTaskCreditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: credit查询
//
// Summary: credit查询
func (client *Client) QueryAntcloudMarketingagentTaskCreditEx(request *QueryAntcloudMarketingagentTaskCreditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentTaskCreditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentTaskCreditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.task.credit.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 素材查询接口
//
// Summary: 素材查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeMaterial(request *QueryAntcloudMarketingagentCreativeMaterialRequest) (_result *QueryAntcloudMarketingagentCreativeMaterialResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeMaterialResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 素材查询接口
//
// Summary: 素材查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeMaterialEx(request *QueryAntcloudMarketingagentCreativeMaterialRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeMaterialResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeMaterialResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.material.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: AI视频生成接口
//
// Summary: AI视频生成接口
func (client *Client) ExecAntcloudMarketingagentCreativeVideo(request *ExecAntcloudMarketingagentCreativeVideoRequest) (_result *ExecAntcloudMarketingagentCreativeVideoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeVideoResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeVideoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: AI视频生成接口
//
// Summary: AI视频生成接口
func (client *Client) ExecAntcloudMarketingagentCreativeVideoEx(request *ExecAntcloudMarketingagentCreativeVideoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeVideoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentCreativeVideoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.video.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 视频任务查询接口
//
// Summary: 视频任务查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeVideo(request *QueryAntcloudMarketingagentCreativeVideoRequest) (_result *QueryAntcloudMarketingagentCreativeVideoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeVideoResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeVideoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 视频任务查询接口
//
// Summary: 视频任务查询接口
func (client *Client) QueryAntcloudMarketingagentCreativeVideoEx(request *QueryAntcloudMarketingagentCreativeVideoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeVideoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeVideoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.video.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
//
// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
func (client *Client) ExecAntcloudMarketingagentCreativeImageedit(request *ExecAntcloudMarketingagentCreativeImageeditRequest) (_result *ExecAntcloudMarketingagentCreativeImageeditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeImageeditResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
//
// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
func (client *Client) ExecAntcloudMarketingagentCreativeImageeditEx(request *ExecAntcloudMarketingagentCreativeImageeditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeImageeditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentCreativeImageeditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.imageedit.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
//
// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
func (client *Client) QueryAntcloudMarketingagentCreativeImageedit(request *QueryAntcloudMarketingagentCreativeImageeditRequest) (_result *QueryAntcloudMarketingagentCreativeImageeditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeImageeditResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
//
// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
func (client *Client) QueryAntcloudMarketingagentCreativeImageeditEx(request *QueryAntcloudMarketingagentCreativeImageeditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeImageeditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeImageeditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.imageedit.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
//
// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
func (client *Client) ExecAntcloudMarketingagentFileUpload(request *ExecAntcloudMarketingagentFileUploadRequest) (_result *ExecAntcloudMarketingagentFileUploadResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentFileUploadResponse{}
	_body, _err := client.ExecAntcloudMarketingagentFileUploadEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
//
// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
func (client *Client) ExecAntcloudMarketingagentFileUploadEx(request *ExecAntcloudMarketingagentFileUploadRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentFileUploadResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.file.upload.exec"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			execAntcloudMarketingagentFileUploadResponse := &ExecAntcloudMarketingagentFileUploadResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = execAntcloudMarketingagentFileUploadResponse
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
	_result = &ExecAntcloudMarketingagentFileUploadResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.file.upload.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
//
// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
func (client *Client) ExecAntcloudMarketingagentCreativeScript(request *ExecAntcloudMarketingagentCreativeScriptRequest) (_result *ExecAntcloudMarketingagentCreativeScriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeScriptResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeScriptEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
//
// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
func (client *Client) ExecAntcloudMarketingagentCreativeScriptEx(request *ExecAntcloudMarketingagentCreativeScriptRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeScriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentCreativeScriptResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.script.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
//
// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
func (client *Client) QueryAntcloudMarketingagentCreativeScript(request *QueryAntcloudMarketingagentCreativeScriptRequest) (_result *QueryAntcloudMarketingagentCreativeScriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeScriptResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeScriptEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
//
// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
func (client *Client) QueryAntcloudMarketingagentCreativeScriptEx(request *QueryAntcloudMarketingagentCreativeScriptRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeScriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeScriptResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.script.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
//
// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
func (client *Client) ExecAntcloudMarketingagentCreativeScriptexpand(request *ExecAntcloudMarketingagentCreativeScriptexpandRequest) (_result *ExecAntcloudMarketingagentCreativeScriptexpandResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeScriptexpandResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
//
// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
func (client *Client) ExecAntcloudMarketingagentCreativeScriptexpandEx(request *ExecAntcloudMarketingagentCreativeScriptexpandRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeScriptexpandResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentCreativeScriptexpandResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.scriptexpand.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
//
// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
func (client *Client) QueryAntcloudMarketingagentCreativeScriptexpand(request *QueryAntcloudMarketingagentCreativeScriptexpandRequest) (_result *QueryAntcloudMarketingagentCreativeScriptexpandResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeScriptexpandResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
//
// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
func (client *Client) QueryAntcloudMarketingagentCreativeScriptexpandEx(request *QueryAntcloudMarketingagentCreativeScriptexpandRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeScriptexpandResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeScriptexpandResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.scriptexpand.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
//
// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
func (client *Client) QueryAntcloudMarketingagentCreativeTemplate(request *QueryAntcloudMarketingagentCreativeTemplateRequest) (_result *QueryAntcloudMarketingagentCreativeTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeTemplateResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
//
// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
func (client *Client) QueryAntcloudMarketingagentCreativeTemplateEx(request *QueryAntcloudMarketingagentCreativeTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.template.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 传入视频和修改图片以及要求返回拆解任务id
//
// Summary: 传入视频和修改图片以及要求返回拆解任务id
func (client *Client) ExecAntcloudMarketingagentCreativeStoryboard(request *ExecAntcloudMarketingagentCreativeStoryboardRequest) (_result *ExecAntcloudMarketingagentCreativeStoryboardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeStoryboardResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 传入视频和修改图片以及要求返回拆解任务id
//
// Summary: 传入视频和修改图片以及要求返回拆解任务id
func (client *Client) ExecAntcloudMarketingagentCreativeStoryboardEx(request *ExecAntcloudMarketingagentCreativeStoryboardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeStoryboardResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.storyboard.exec"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			execAntcloudMarketingagentCreativeStoryboardResponse := &ExecAntcloudMarketingagentCreativeStoryboardResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = execAntcloudMarketingagentCreativeStoryboardResponse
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
	_result = &ExecAntcloudMarketingagentCreativeStoryboardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.storyboard.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询拆解任务结果
//
// Summary: 查询拆解任务结果
func (client *Client) QueryAntcloudMarketingagentCreativeStoryboard(request *QueryAntcloudMarketingagentCreativeStoryboardRequest) (_result *QueryAntcloudMarketingagentCreativeStoryboardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeStoryboardResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询拆解任务结果
//
// Summary: 查询拆解任务结果
func (client *Client) QueryAntcloudMarketingagentCreativeStoryboardEx(request *QueryAntcloudMarketingagentCreativeStoryboardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeStoryboardResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.storyboard.query"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			queryAntcloudMarketingagentCreativeStoryboardResponse := &QueryAntcloudMarketingagentCreativeStoryboardResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = queryAntcloudMarketingagentCreativeStoryboardResponse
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
	_result = &QueryAntcloudMarketingagentCreativeStoryboardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.storyboard.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 根据拆解结果和新分镜生成视频
//
// Summary: 根据拆解结果和新分镜生成视频
func (client *Client) ExecAntcloudMarketingagentCreativeRemake(request *ExecAntcloudMarketingagentCreativeRemakeRequest) (_result *ExecAntcloudMarketingagentCreativeRemakeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentCreativeRemakeResponse{}
	_body, _err := client.ExecAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 根据拆解结果和新分镜生成视频
//
// Summary: 根据拆解结果和新分镜生成视频
func (client *Client) ExecAntcloudMarketingagentCreativeRemakeEx(request *ExecAntcloudMarketingagentCreativeRemakeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentCreativeRemakeResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.remake.exec"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			execAntcloudMarketingagentCreativeRemakeResponse := &ExecAntcloudMarketingagentCreativeRemakeResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = execAntcloudMarketingagentCreativeRemakeResponse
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
	_result = &ExecAntcloudMarketingagentCreativeRemakeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.remake.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询复刻视频生成结果
//
// Summary: 查询复刻视频生成结果
func (client *Client) QueryAntcloudMarketingagentCreativeRemake(request *QueryAntcloudMarketingagentCreativeRemakeRequest) (_result *QueryAntcloudMarketingagentCreativeRemakeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeRemakeResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询复刻视频生成结果
//
// Summary: 查询复刻视频生成结果
func (client *Client) QueryAntcloudMarketingagentCreativeRemakeEx(request *QueryAntcloudMarketingagentCreativeRemakeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeRemakeResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.remake.query"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			queryAntcloudMarketingagentCreativeRemakeResponse := &QueryAntcloudMarketingagentCreativeRemakeResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = queryAntcloudMarketingagentCreativeRemakeResponse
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
	_result = &QueryAntcloudMarketingagentCreativeRemakeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.remake.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 素材上传接口
//
// Summary: 素材上传接口
func (client *Client) PushAntcloudMarketingagentCreativeMaterial(request *PushAntcloudMarketingagentCreativeMaterialRequest) (_result *PushAntcloudMarketingagentCreativeMaterialResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushAntcloudMarketingagentCreativeMaterialResponse{}
	_body, _err := client.PushAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 素材上传接口
//
// Summary: 素材上传接口
func (client *Client) PushAntcloudMarketingagentCreativeMaterialEx(request *PushAntcloudMarketingagentCreativeMaterialRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushAntcloudMarketingagentCreativeMaterialResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.material.push"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			pushAntcloudMarketingagentCreativeMaterialResponse := &PushAntcloudMarketingagentCreativeMaterialResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = pushAntcloudMarketingagentCreativeMaterialResponse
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
	_result = &PushAntcloudMarketingagentCreativeMaterialResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.material.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 视频解析
//
// Summary: 视频解析
func (client *Client) ExecAntcloudMarketingagentTemplateAnalysis(request *ExecAntcloudMarketingagentTemplateAnalysisRequest) (_result *ExecAntcloudMarketingagentTemplateAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentTemplateAnalysisResponse{}
	_body, _err := client.ExecAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 视频解析
//
// Summary: 视频解析
func (client *Client) ExecAntcloudMarketingagentTemplateAnalysisEx(request *ExecAntcloudMarketingagentTemplateAnalysisRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentTemplateAnalysisResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.template.analysis.exec"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			execAntcloudMarketingagentTemplateAnalysisResponse := &ExecAntcloudMarketingagentTemplateAnalysisResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = execAntcloudMarketingagentTemplateAnalysisResponse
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
	_result = &ExecAntcloudMarketingagentTemplateAnalysisResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.template.analysis.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 视频拆解查询
//
// Summary: 视频拆解查询
func (client *Client) QueryAntcloudMarketingagentTemplateAnalysis(request *QueryAntcloudMarketingagentTemplateAnalysisRequest) (_result *QueryAntcloudMarketingagentTemplateAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentTemplateAnalysisResponse{}
	_body, _err := client.QueryAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 视频拆解查询
//
// Summary: 视频拆解查询
func (client *Client) QueryAntcloudMarketingagentTemplateAnalysisEx(request *QueryAntcloudMarketingagentTemplateAnalysisRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentTemplateAnalysisResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.template.analysis.query"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			queryAntcloudMarketingagentTemplateAnalysisResponse := &QueryAntcloudMarketingagentTemplateAnalysisResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = queryAntcloudMarketingagentTemplateAnalysisResponse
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
	_result = &QueryAntcloudMarketingagentTemplateAnalysisResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.template.analysis.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 传入视频和修改图片以及要求返回拆解任务id
//
// Summary: 传入视频和修改图片以及要求返回拆解任务id
func (client *Client) ExecAntcloudMarketingagentVideoStoryboard(request *ExecAntcloudMarketingagentVideoStoryboardRequest) (_result *ExecAntcloudMarketingagentVideoStoryboardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentVideoStoryboardResponse{}
	_body, _err := client.ExecAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 传入视频和修改图片以及要求返回拆解任务id
//
// Summary: 传入视频和修改图片以及要求返回拆解任务id
func (client *Client) ExecAntcloudMarketingagentVideoStoryboardEx(request *ExecAntcloudMarketingagentVideoStoryboardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentVideoStoryboardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentVideoStoryboardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.video.storyboard.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询拆解任务结果
//
// Summary: 查询拆解任务结果
func (client *Client) QueryAntcloudMarketingagentVideoStoryboard(request *QueryAntcloudMarketingagentVideoStoryboardRequest) (_result *QueryAntcloudMarketingagentVideoStoryboardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentVideoStoryboardResponse{}
	_body, _err := client.QueryAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询拆解任务结果
//
// Summary: 查询拆解任务结果
func (client *Client) QueryAntcloudMarketingagentVideoStoryboardEx(request *QueryAntcloudMarketingagentVideoStoryboardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentVideoStoryboardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentVideoStoryboardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.video.storyboard.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询复刻视频生成结果
//
// Summary: 查询复刻视频生成结果
func (client *Client) QueryAntcloudMarketingagentVideoRemake(request *QueryAntcloudMarketingagentVideoRemakeRequest) (_result *QueryAntcloudMarketingagentVideoRemakeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentVideoRemakeResponse{}
	_body, _err := client.QueryAntcloudMarketingagentVideoRemakeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询复刻视频生成结果
//
// Summary: 查询复刻视频生成结果
func (client *Client) QueryAntcloudMarketingagentVideoRemakeEx(request *QueryAntcloudMarketingagentVideoRemakeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentVideoRemakeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentVideoRemakeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.video.remake.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 根据拆解结果和新分镜生成视频
//
// Summary: 根据拆解结果和新分镜生成视频
func (client *Client) ExecAntcloudMarketingagentVideoRemake(request *ExecAntcloudMarketingagentVideoRemakeRequest) (_result *ExecAntcloudMarketingagentVideoRemakeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentVideoRemakeResponse{}
	_body, _err := client.ExecAntcloudMarketingagentVideoRemakeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 根据拆解结果和新分镜生成视频
//
// Summary: 根据拆解结果和新分镜生成视频
func (client *Client) ExecAntcloudMarketingagentVideoRemakeEx(request *ExecAntcloudMarketingagentVideoRemakeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentVideoRemakeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentVideoRemakeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.video.remake.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: AI视频解析
//
// Summary: AI视频解析
func (client *Client) ExecAntcloudMarketingagentVideotemplateAnalysis(request *ExecAntcloudMarketingagentVideotemplateAnalysisRequest) (_result *ExecAntcloudMarketingagentVideotemplateAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentVideotemplateAnalysisResponse{}
	_body, _err := client.ExecAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: AI视频解析
//
// Summary: AI视频解析
func (client *Client) ExecAntcloudMarketingagentVideotemplateAnalysisEx(request *ExecAntcloudMarketingagentVideotemplateAnalysisRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentVideotemplateAnalysisResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentVideotemplateAnalysisResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.videotemplate.analysis.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 视频拆解查询结果
//
// Summary: 视频拆解查询结果
func (client *Client) QueryAntcloudMarketingagentVideotemplateAnalysis(request *QueryAntcloudMarketingagentVideotemplateAnalysisRequest) (_result *QueryAntcloudMarketingagentVideotemplateAnalysisResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentVideotemplateAnalysisResponse{}
	_body, _err := client.QueryAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 视频拆解查询结果
//
// Summary: 视频拆解查询结果
func (client *Client) QueryAntcloudMarketingagentVideotemplateAnalysisEx(request *QueryAntcloudMarketingagentVideotemplateAnalysisRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentVideotemplateAnalysisResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentVideotemplateAnalysisResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.videotemplate.analysis.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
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

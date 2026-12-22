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

// 镜头引用的素材切片
type ShotClip struct {
	ClipId   *string `json:"clip_id,omitempty" xml:"clip_id,omitempty"`
	FrameUrl *string `json:"frame_url,omitempty" xml:"frame_url,omitempty"`
}

func (s ShotClip) String() string {
	return tea.Prettify(s)
}

func (s ShotClip) GoString() string {
	return s.String()
}

func (s *ShotClip) SetClipId(v string) *ShotClip {
	s.ClipId = &v
	return s
}

func (s *ShotClip) SetFrameUrl(v string) *ShotClip {
	s.FrameUrl = &v
	return s
}

// 素材切片信息
type Clip struct {
	ClipId     *string `json:"clip_id,omitempty" xml:"clip_id,omitempty"`
	FrameUrl   *string `json:"frame_url,omitempty" xml:"frame_url,omitempty"`
	InSec      *int64  `json:"in_sec,omitempty" xml:"in_sec,omitempty"`
	OutSec     *int64  `json:"out_sec,omitempty" xml:"out_sec,omitempty"`
	Caption    *string `json:"caption,omitempty" xml:"caption,omitempty"`
	AesScore   *int64  `json:"aes_score,omitempty" xml:"aes_score,omitempty"`
	SubjectTag *string `json:"subject_tag,omitempty" xml:"subject_tag,omitempty"`
	CutBy      *string `json:"cut_by,omitempty" xml:"cut_by,omitempty"`
}

func (s Clip) String() string {
	return tea.Prettify(s)
}

func (s Clip) GoString() string {
	return s.String()
}

func (s *Clip) SetClipId(v string) *Clip {
	s.ClipId = &v
	return s
}

func (s *Clip) SetFrameUrl(v string) *Clip {
	s.FrameUrl = &v
	return s
}

func (s *Clip) SetInSec(v int64) *Clip {
	s.InSec = &v
	return s
}

func (s *Clip) SetOutSec(v int64) *Clip {
	s.OutSec = &v
	return s
}

func (s *Clip) SetCaption(v string) *Clip {
	s.Caption = &v
	return s
}

func (s *Clip) SetAesScore(v int64) *Clip {
	s.AesScore = &v
	return s
}

func (s *Clip) SetSubjectTag(v string) *Clip {
	s.SubjectTag = &v
	return s
}

func (s *Clip) SetCutBy(v string) *Clip {
	s.CutBy = &v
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

// 逐镜脚本
type Shot struct {
	ShotNumber *int64      `json:"shot_number,omitempty" xml:"shot_number,omitempty"`
	MediaId    *string     `json:"media_id,omitempty" xml:"media_id,omitempty"`
	ShotDetail *string     `json:"shot_detail,omitempty" xml:"shot_detail,omitempty"`
	Clips      []*ShotClip `json:"clips,omitempty" xml:"clips,omitempty" type:"Repeated"`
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

func (s *Shot) SetMediaId(v string) *Shot {
	s.MediaId = &v
	return s
}

func (s *Shot) SetShotDetail(v string) *Shot {
	s.ShotDetail = &v
	return s
}

func (s *Shot) SetClips(v []*ShotClip) *Shot {
	s.Clips = v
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

// 逐素材解析结果
type MediaItem struct {
	MediaId      *string `json:"media_id,omitempty" xml:"media_id,omitempty"`
	EntityId     *string `json:"entity_id,omitempty" xml:"entity_id,omitempty"`
	Type         *string `json:"type,omitempty" xml:"type,omitempty"`
	MediaUrl     *string `json:"media_url,omitempty" xml:"media_url,omitempty"`
	MediaCaption *string `json:"media_caption,omitempty" xml:"media_caption,omitempty"`
	Usable       *bool   `json:"usable,omitempty" xml:"usable,omitempty"`
	Optimize     *string `json:"optimize,omitempty" xml:"optimize,omitempty"`
	EvalResult   *string `json:"eval_result,omitempty" xml:"eval_result,omitempty"`
	Weight       *int64  `json:"weight,omitempty" xml:"weight,omitempty"`
	Clips        []*Clip `json:"clips,omitempty" xml:"clips,omitempty" type:"Repeated"`
}

func (s MediaItem) String() string {
	return tea.Prettify(s)
}

func (s MediaItem) GoString() string {
	return s.String()
}

func (s *MediaItem) SetMediaId(v string) *MediaItem {
	s.MediaId = &v
	return s
}

func (s *MediaItem) SetEntityId(v string) *MediaItem {
	s.EntityId = &v
	return s
}

func (s *MediaItem) SetType(v string) *MediaItem {
	s.Type = &v
	return s
}

func (s *MediaItem) SetMediaUrl(v string) *MediaItem {
	s.MediaUrl = &v
	return s
}

func (s *MediaItem) SetMediaCaption(v string) *MediaItem {
	s.MediaCaption = &v
	return s
}

func (s *MediaItem) SetUsable(v bool) *MediaItem {
	s.Usable = &v
	return s
}

func (s *MediaItem) SetOptimize(v string) *MediaItem {
	s.Optimize = &v
	return s
}

func (s *MediaItem) SetEvalResult(v string) *MediaItem {
	s.EvalResult = &v
	return s
}

func (s *MediaItem) SetWeight(v int64) *MediaItem {
	s.Weight = &v
	return s
}

func (s *MediaItem) SetClips(v []*Clip) *MediaItem {
	s.Clips = v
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

// 素材解析汇总
type MediaReport struct {
	ImageCount *int64       `json:"image_count,omitempty" xml:"image_count,omitempty"`
	VideoCount *int64       `json:"video_count,omitempty" xml:"video_count,omitempty"`
	AudioCount *int64       `json:"audio_count,omitempty" xml:"audio_count,omitempty"`
	Items      []*MediaItem `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s MediaReport) String() string {
	return tea.Prettify(s)
}

func (s MediaReport) GoString() string {
	return s.String()
}

func (s *MediaReport) SetImageCount(v int64) *MediaReport {
	s.ImageCount = &v
	return s
}

func (s *MediaReport) SetVideoCount(v int64) *MediaReport {
	s.VideoCount = &v
	return s
}

func (s *MediaReport) SetAudioCount(v int64) *MediaReport {
	s.AudioCount = &v
	return s
}

func (s *MediaReport) SetItems(v []*MediaItem) *MediaReport {
	s.Items = v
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
	// 实体id
	// example:
	//
	// e_xxx
	EntityId *string `json:"entity_id,omitempty" xml:"entity_id,omitempty" require:"true"`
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

func (s *CreativeAssetRef) SetEntityId(v string) *CreativeAssetRef {
	s.EntityId = &v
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

// 未生成成片的脚本
type FailedScript struct {
	ScriptIndex  *int64  `json:"script_index,omitempty" xml:"script_index,omitempty"`
	Status       *string `json:"status,omitempty" xml:"status,omitempty"`
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s FailedScript) String() string {
	return tea.Prettify(s)
}

func (s FailedScript) GoString() string {
	return s.String()
}

func (s *FailedScript) SetScriptIndex(v int64) *FailedScript {
	s.ScriptIndex = &v
	return s
}

func (s *FailedScript) SetStatus(v string) *FailedScript {
	s.Status = &v
	return s
}

func (s *FailedScript) SetErrorMessage(v string) *FailedScript {
	s.ErrorMessage = &v
	return s
}

// 混剪脚本
type MixScript struct {
	ScriptIndex  *int64  `json:"script_index,omitempty" xml:"script_index,omitempty"`
	Summary      *string `json:"summary,omitempty" xml:"summary,omitempty"`
	NeedOriginal *bool   `json:"need_original,omitempty" xml:"need_original,omitempty"`
	Direction    *string `json:"direction,omitempty" xml:"direction,omitempty"`
	Shots        []*Shot `json:"shots,omitempty" xml:"shots,omitempty" type:"Repeated"`
}

func (s MixScript) String() string {
	return tea.Prettify(s)
}

func (s MixScript) GoString() string {
	return s.String()
}

func (s *MixScript) SetScriptIndex(v int64) *MixScript {
	s.ScriptIndex = &v
	return s
}

func (s *MixScript) SetSummary(v string) *MixScript {
	s.Summary = &v
	return s
}

func (s *MixScript) SetNeedOriginal(v bool) *MixScript {
	s.NeedOriginal = &v
	return s
}

func (s *MixScript) SetDirection(v string) *MixScript {
	s.Direction = &v
	return s
}

func (s *MixScript) SetShots(v []*Shot) *MixScript {
	s.Shots = v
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
	InputElements []*CreativeAssetRef `json:"input_elements,omitempty" xml:"input_elements,omitempty" type:"Repeated"`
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

func (s *ExecAntcloudMarketingagentCreativeChatRequest) SetInputElements(v []*CreativeAssetRef) *ExecAntcloudMarketingagentCreativeChatRequest {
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
	// 是否开启花字
	FancyText *bool `json:"fancy_text,omitempty" xml:"fancy_text,omitempty"`
	// 视频风格，可选值为 AI_RECOMMEND（AI推荐，默认）、FOOD_BLOGGER（美食博主风）、LIFE_RECORD（生活记录风）、QUALITY_STORE_VISIT（品质探店风）。
	VideoStyle *string `json:"video_style,omitempty" xml:"video_style,omitempty"`
	// 配音人设，可选值为 AI_RECOMMEND（AI推荐，默认）、LIVELY_FEMALE（活泼小姐姐）、WARM_FEMALE（温暖女声）、STEADY_MALE（沉稳男声）。
	VoicePersona *string `json:"voice_persona,omitempty" xml:"voice_persona,omitempty"`
	// 背景音乐模式，支持 AI_RECOMMEND（AI 推荐，默认）、NONE（无背景音乐）和 CUSTOM（指定风格）。CUSTOM 时必须传 bgm_style，其余模式不能传 bgm_style。
	BgmMode *string `json:"bgm_mode,omitempty" xml:"bgm_mode,omitempty"`
	// 背景音乐风格，仅在 bgm_mode 为 CUSTOM 时必填。支持 LIGHT_WARM（轻快温暖）、FRESH_NATURAL（清新自然）、ENERGETIC（活力动感）、SOOTHING（舒缓治愈）、QUALITY_ATMOSPHERE（质感氛围）。
	BgmStyle *string `json:"bgm_style,omitempty" xml:"bgm_style,omitempty"`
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

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetFancyText(v bool) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.FancyText = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetVideoStyle(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.VideoStyle = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetVoicePersona(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.VoicePersona = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetBgmMode(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.BgmMode = &v
	return s
}

func (s *ExecAntcloudMarketingagentCreativeVideoRequest) SetBgmStyle(v string) *ExecAntcloudMarketingagentCreativeVideoRequest {
	s.BgmStyle = &v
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
	// 素材用途，必填，二选一。INPUT_ELEMENT（输入元素）用于登记创作时直接使用的素材，例如商品原图。REFERENCE_STYLE（参考样式）用于登记供创作时参考风格或构图的素材，例如参考海报。
	MaterialUsage *string `json:"material_usage,omitempty" xml:"material_usage,omitempty" require:"true"`
	// 固定传 SINGLE，每次登记一个文件。
	MaterialForm *string `json:"material_form,omitempty" xml:"material_form,omitempty" require:"true"`
	// 素材文件类型，须与上传文件的扩展名匹配。可选 IMAGE（图片）、VIDEO（视频）、FONT（字体）、ANIMATION（动画）、AUDIO（音频）。
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty" require:"true"`
	// 素材登记的目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需具备对应空间的素材管理权限。
	SpaceType *string `json:"space_type,omitempty" xml:"space_type,omitempty" require:"true"`
	// 后续要做 AI 解析就要传,单文件音视频时长
	DurationSeconds *string `json:"duration_seconds,omitempty" xml:"duration_seconds,omitempty"`
	// 素材名， 不传用文件名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 素材使用场景，可省略。填写时选一个编码。
	// 图片与营销场景可选 PRODUCT_IMAGE（商品主图）、PRODUCT_DETAIL_IMAGE（商品详情图）、PRODUCT_ORIGINAL_IMAGE（商品原图）、BANNER（横幅／店招）、SHORT_VIDEO_COVER（自媒体封面）、POSTER（海报／营销活动图）、DIGITAL_HUMAN_IMAGE（数字人形象）、STORE_LOGO（店招／标志）、VIDEO_STICKER（直播贴片）、IMG_OPT（图片优化）。
	// 基金长图与卡片可选 FUND_LONG_IMAGE（基金长图）、SHELF_CARD（货架卡）、FULL_SCREEN_CARD（霸屏卡）、DIRECT_CARD（直达卡）。
	// 视频业务场景可选 GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
	// 其他取值有 FONT（字体）、AUDIO（音频）、VIDEO（视频）、IP_IMAGE（IP 形象）、BRAND_VI（品牌视觉识别）、QR_CODE（二维码）、OTHER（其他）。
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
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

type PushAntcloudMarketingagentCreativeMaterialResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 素材id
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty"`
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

type PushAntcloudMarketingagentCreativeMaterialtemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// Creative 产品编码。可选 RETAIL（零售）或 FUND（基金）。
	ProductCode *string `json:"product_code,omitempty" xml:"product_code,omitempty" require:"true"`
	// 固定传 VIDEO。支持 MP4、MOV、WEBM，文件扩展名须与类型一致，单文件最大 100 MiB。
	MaterialType *string `json:"material_type,omitempty" xml:"material_type,omitempty" require:"true"`
	// 目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需要对应空间的素材管理权限。
	SpaceType *string `json:"space_type,omitempty" xml:"space_type,omitempty" require:"true"`
	// 视频实际时长，必填。以秒为单位传十进制字符串，取值大于 0 且不超过 30，支持小数。
	DurationSeconds *string `json:"duration_seconds,omitempty" xml:"duration_seconds,omitempty" require:"true"`
	// 每次上传视频均必填，由调用方生成，最多 64 个字符。同一用户在同一租户重试同一次上传时沿用原值，以复用原任务。新文件或新请求使用新值。
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty" require:"true"`
	// 模板展示名称。省略时使用上传文件的原文件名。
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 选填一个视频场景。GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
}

func (s PushAntcloudMarketingagentCreativeMaterialtemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeMaterialtemplateRequest) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetAuthToken(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetFileObject(v io.Reader) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.FileObject = v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetFileObjectName(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.FileObjectName = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetFileId(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.FileId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetProductCode(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.ProductCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetMaterialType(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.MaterialType = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetSpaceType(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.SpaceType = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetDurationSeconds(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.DurationSeconds = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetRequestId(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.RequestId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetName(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.Name = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) SetScene(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.Scene = &v
	return s
}

type PushAntcloudMarketingagentCreativeMaterialtemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 上传受理后唯一的业务出参。调用 antcloud.marketingagent.creative.materialtemplate.query 查询任务。查询确认处理成功并将模板存为参考素材后，才返回可引用的 material_id。上传时不登记参考素材。
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s PushAntcloudMarketingagentCreativeMaterialtemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeMaterialtemplateResponse) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateResponse) SetReqMsgId(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateResponse) SetResultCode(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateResponse) SetResultMsg(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeMaterialtemplateResponse) SetTaskId(v string) *PushAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeMaterialtemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 模板上传接口 antcloud.marketingagent.creative.materialtemplate.push 受理视频 AI 解析后返回的任务 ID。仅原发起用户在同一租户下可查询。任务不存在、无权访问或来源不符时统一返回 NOT_FOUND。
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentCreativeMaterialtemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeMaterialtemplateRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest) SetTaskId(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentCreativeMaterialtemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// PENDING（排队中）、PROCESSING（处理中）、FAILED（处理失败）、SUBMIT_UNKNOWN（提交结果待核查，请勿重复提交）。查询时确认任务处理成功后，才存为参考素材；保存成功返回 COMPLETED 和 material_id。其他状态只返回 status。
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 仅当 status 为 COMPLETED 时返回。查询确认处理成功后，将模板存为参考素材（REFERENCE_STYLE）所得的素材 ID，可用于后续创作引用。按 task_id 仅保存一份，重复或并发查询均复用同一 material_id。
	MaterialId *string `json:"material_id,omitempty" xml:"material_id,omitempty"`
}

func (s QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) SetResultCode(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) SetStatus(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse) SetMaterialId(v string) *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse {
	s.MaterialId = &v
	return s
}

type ExecAntcloudMarketingagentMixScriptRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 混剪主题描述；引用素材使用 @{名称,entityId}，保留原始换行
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty" require:"true"`
	// 混剪场景：THEME（主题编排）/ REMAKE（复刻混剪）
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 参与混剪的素材列表，至少 1 项，可为图片、视频、音频
	MediaRefs []*CreativeVideoAssetRef `json:"media_refs,omitempty" xml:"media_refs,omitempty" require:"true" type:"Repeated"`
	// REMAKE 场景必填且 material_type 必须为 VIDEO；THEME 场景不能传
	RefVideo *CreativeVideoAssetRef `json:"ref_video,omitempty" xml:"ref_video,omitempty"`
	// 生成脚本条数，1~20，默认 5
	VideoCount *int64 `json:"video_count,omitempty" xml:"video_count,omitempty"`
	// 单条成片目标时长，10~60 秒，默认 15
	Duration *int64 `json:"duration,omitempty" xml:"duration,omitempty"`
	// 画幅，默认 9:16
	Ratio *string `json:"ratio,omitempty" xml:"ratio,omitempty"`
	// 分辨率档位 480 / 720 / 1080，默认 720
	Resolution *int64 `json:"resolution,omitempty" xml:"resolution,omitempty"`
	// 是否生成配音，默认 true
	GenerateAudio *bool `json:"generate_audio,omitempty" xml:"generate_audio,omitempty"`
	// 是否生成字幕，默认 true；显式传 false 才关闭
	GenerateSubtitle *bool `json:"generate_subtitle,omitempty" xml:"generate_subtitle,omitempty"`
	// 配音人设：AI_RECOMMEND（默认）/ STEADY_MALE / WARM_FEMALE / LIVELY_FEMALE
	VoicePersona *string `json:"voice_persona,omitempty" xml:"voice_persona,omitempty"`
	// 背景音乐模式：AI_RECOMMEND（默认）/ CUSTOM / NONE
	BgmMode *string `json:"bgm_mode,omitempty" xml:"bgm_mode,omitempty"`
	// bgm_mode=CUSTOM 时必填：LIGHT_WARM / FRESH_NATURAL / ENERGETIC / SOOTHING / QUALITY_ATMOSPHERE
	BgmStyle *string `json:"bgm_style,omitempty" xml:"bgm_style,omitempty"`
	// 视频模型 ID；不传由服务端按配置选择默认模型
	VideoModel *string `json:"video_model,omitempty" xml:"video_model,omitempty"`
}

func (s ExecAntcloudMarketingagentMixScriptRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixScriptRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetPrompt(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.Prompt = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetScene(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.Scene = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetMediaRefs(v []*CreativeVideoAssetRef) *ExecAntcloudMarketingagentMixScriptRequest {
	s.MediaRefs = v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetRefVideo(v *CreativeVideoAssetRef) *ExecAntcloudMarketingagentMixScriptRequest {
	s.RefVideo = v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetVideoCount(v int64) *ExecAntcloudMarketingagentMixScriptRequest {
	s.VideoCount = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetDuration(v int64) *ExecAntcloudMarketingagentMixScriptRequest {
	s.Duration = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetRatio(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.Ratio = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetResolution(v int64) *ExecAntcloudMarketingagentMixScriptRequest {
	s.Resolution = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetGenerateAudio(v bool) *ExecAntcloudMarketingagentMixScriptRequest {
	s.GenerateAudio = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetGenerateSubtitle(v bool) *ExecAntcloudMarketingagentMixScriptRequest {
	s.GenerateSubtitle = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetVoicePersona(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.VoicePersona = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetBgmMode(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.BgmMode = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetBgmStyle(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.BgmStyle = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptRequest) SetVideoModel(v string) *ExecAntcloudMarketingagentMixScriptRequest {
	s.VideoModel = &v
	return s
}

type ExecAntcloudMarketingagentMixScriptResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本任务标识，用于查询脚本和后续重生成、出片；按不透明字符串原样保存
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentMixScriptResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixScriptResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixScriptResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentMixScriptResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptResponse) SetResultCode(v string) *ExecAntcloudMarketingagentMixScriptResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentMixScriptResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptResponse) SetTaskId(v string) *ExecAntcloudMarketingagentMixScriptResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixScriptResponse) SetStatus(v string) *ExecAntcloudMarketingagentMixScriptResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentMixScriptRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// mix.script.exec 或 mix.regenerate.exec 返回的脚本 task_id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentMixScriptRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentMixScriptRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentMixScriptRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentMixScriptRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptRequest) SetTaskId(v string) *QueryAntcloudMarketingagentMixScriptRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentMixScriptResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 脚本任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 脚本版本；首次为 1，每次重生成加 1
	ScriptVersion *int64 `json:"script_version,omitempty" xml:"script_version,omitempty"`
	// 本次任务生成脚本条数
	VideoCount *int64 `json:"video_count,omitempty" xml:"video_count,omitempty"`
	// 素材解析汇总
	MediaReport *MediaReport `json:"media_report,omitempty" xml:"media_report,omitempty"`
	// 混剪脚本列表
	Scripts []*MixScript `json:"scripts,omitempty" xml:"scripts,omitempty" type:"Repeated"`
	// 复刻场景的参考视频拆解详情；THEME 为空或不返回
	AnalysisDetail *string `json:"analysis_detail,omitempty" xml:"analysis_detail,omitempty"`
	// 复刻场景的原片逐镜拆解；THEME 为空或不返回
	OriginalStoryboards *string `json:"original_storyboards,omitempty" xml:"original_storyboards,omitempty"`
	// 本次脚本阶段费用，整数；向上取整，未知时不返回
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentMixScriptResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentMixScriptResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetResultCode(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetTaskId(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetStatus(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetScriptVersion(v int64) *QueryAntcloudMarketingagentMixScriptResponse {
	s.ScriptVersion = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetVideoCount(v int64) *QueryAntcloudMarketingagentMixScriptResponse {
	s.VideoCount = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetMediaReport(v *MediaReport) *QueryAntcloudMarketingagentMixScriptResponse {
	s.MediaReport = v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetScripts(v []*MixScript) *QueryAntcloudMarketingagentMixScriptResponse {
	s.Scripts = v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetAnalysisDetail(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.AnalysisDetail = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetOriginalStoryboards(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.OriginalStoryboards = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentMixScriptResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixScriptResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentMixScriptResponse {
	s.ErrorMessage = &v
	return s
}

type ExecAntcloudMarketingagentMixRegenerateRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 作为基底的脚本任务 ID；须为当前最新已完成脚本
	ScriptTaskId *string `json:"script_task_id,omitempty" xml:"script_task_id,omitempty" require:"true"`
	// all（全部重写）/ partial（局部重写）
	RegenScope *string `json:"regen_scope,omitempty" xml:"regen_scope,omitempty" require:"true"`
	// partial 时必填，从 1 开始、不可重复，且必须存在于脚本快照；all 时不能传
	ScriptIndexes []*int64 `json:"script_indexes,omitempty" xml:"script_indexes,omitempty" type:"Repeated"`
	// 重写方向，例如“更强调价格优势，节奏更快”
	OptimizationDirection *string `json:"optimization_direction,omitempty" xml:"optimization_direction,omitempty"`
	// 新的主题描述；不传沿用基底脚本的主题
	Prompt *string `json:"prompt,omitempty" xml:"prompt,omitempty"`
}

func (s ExecAntcloudMarketingagentMixRegenerateRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixRegenerateRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetScriptTaskId(v string) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.ScriptTaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetRegenScope(v string) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.RegenScope = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetScriptIndexes(v []*int64) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.ScriptIndexes = v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetOptimizationDirection(v string) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.OptimizationDirection = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateRequest) SetPrompt(v string) *ExecAntcloudMarketingagentMixRegenerateRequest {
	s.Prompt = &v
	return s
}

type ExecAntcloudMarketingagentMixRegenerateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 新的脚本任务标识，用于查询脚本和后续重生成、出片
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentMixRegenerateResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixRegenerateResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixRegenerateResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentMixRegenerateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateResponse) SetResultCode(v string) *ExecAntcloudMarketingagentMixRegenerateResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentMixRegenerateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateResponse) SetTaskId(v string) *ExecAntcloudMarketingagentMixRegenerateResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRegenerateResponse) SetStatus(v string) *ExecAntcloudMarketingagentMixRegenerateResponse {
	s.Status = &v
	return s
}

type ExecAntcloudMarketingagentMixRenderRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 已完成的脚本任务 ID
	ScriptTaskId *string `json:"script_task_id,omitempty" xml:"script_task_id,omitempty" require:"true"`
	// 要出片的脚本序号，从 1 开始、不可重复且必须存在于脚本快照；不传为全量出片
	ScriptIndexes []*int64 `json:"script_indexes,omitempty" xml:"script_indexes,omitempty" type:"Repeated"`
}

func (s ExecAntcloudMarketingagentMixRenderRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixRenderRequest) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixRenderRequest) SetAuthToken(v string) *ExecAntcloudMarketingagentMixRenderRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderRequest) SetScriptTaskId(v string) *ExecAntcloudMarketingagentMixRenderRequest {
	s.ScriptTaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderRequest) SetScriptIndexes(v []*int64) *ExecAntcloudMarketingagentMixRenderRequest {
	s.ScriptIndexes = v
	return s
}

type ExecAntcloudMarketingagentMixRenderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 视频渲染任务标识，用于查询
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ExecAntcloudMarketingagentMixRenderResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntcloudMarketingagentMixRenderResponse) GoString() string {
	return s.String()
}

func (s *ExecAntcloudMarketingagentMixRenderResponse) SetReqMsgId(v string) *ExecAntcloudMarketingagentMixRenderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderResponse) SetResultCode(v string) *ExecAntcloudMarketingagentMixRenderResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderResponse) SetResultMsg(v string) *ExecAntcloudMarketingagentMixRenderResponse {
	s.ResultMsg = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderResponse) SetTaskId(v string) *ExecAntcloudMarketingagentMixRenderResponse {
	s.TaskId = &v
	return s
}

func (s *ExecAntcloudMarketingagentMixRenderResponse) SetStatus(v string) *ExecAntcloudMarketingagentMixRenderResponse {
	s.Status = &v
	return s
}

type QueryAntcloudMarketingagentMixRenderRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// mix.render.exec 返回的渲染 task_id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntcloudMarketingagentMixRenderRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentMixRenderRequest) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentMixRenderRequest) SetAuthToken(v string) *QueryAntcloudMarketingagentMixRenderRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderRequest) SetTaskId(v string) *QueryAntcloudMarketingagentMixRenderRequest {
	s.TaskId = &v
	return s
}

type QueryAntcloudMarketingagentMixRenderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 渲染任务 ID
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
	// PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 成功生成的成片列表，按脚本序号升序返回
	Outputs []*VideoOutput `json:"outputs,omitempty" xml:"outputs,omitempty" type:"Repeated"`
	// 未生成成片的脚本列表
	FailedScripts []*FailedScript `json:"failed_scripts,omitempty" xml:"failed_scripts,omitempty" type:"Repeated"`
	// 成功生成视频条数
	GeneratedCount *int64 `json:"generated_count,omitempty" xml:"generated_count,omitempty"`
	// 仅本次渲染阶段费用，整数；向上取整，未知时不返回
	CurrentCredit *int64 `json:"current_credit,omitempty" xml:"current_credit,omitempty"`
	// FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
	ErrorMessage *string `json:"error_message,omitempty" xml:"error_message,omitempty"`
}

func (s QueryAntcloudMarketingagentMixRenderResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntcloudMarketingagentMixRenderResponse) GoString() string {
	return s.String()
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetReqMsgId(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetResultCode(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetResultMsg(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetTaskId(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.TaskId = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetStatus(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.Status = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetOutputs(v []*VideoOutput) *QueryAntcloudMarketingagentMixRenderResponse {
	s.Outputs = v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetFailedScripts(v []*FailedScript) *QueryAntcloudMarketingagentMixRenderResponse {
	s.FailedScripts = v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetGeneratedCount(v int64) *QueryAntcloudMarketingagentMixRenderResponse {
	s.GeneratedCount = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetCurrentCredit(v int64) *QueryAntcloudMarketingagentMixRenderResponse {
	s.CurrentCredit = &v
	return s
}

func (s *QueryAntcloudMarketingagentMixRenderResponse) SetErrorMessage(v string) *QueryAntcloudMarketingagentMixRenderResponse {
	s.ErrorMessage = &v
	return s
}

type InitAntcloudMarketingagentCreativeChunkRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 文件名
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 文件总字节数
	TotalBytes *int64 `json:"total_bytes,omitempty" xml:"total_bytes,omitempty" require:"true"`
	// 调用方幂等请求ID
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty" require:"true"`
}

func (s InitAntcloudMarketingagentCreativeChunkRequest) String() string {
	return tea.Prettify(s)
}

func (s InitAntcloudMarketingagentCreativeChunkRequest) GoString() string {
	return s.String()
}

func (s *InitAntcloudMarketingagentCreativeChunkRequest) SetAuthToken(v string) *InitAntcloudMarketingagentCreativeChunkRequest {
	s.AuthToken = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkRequest) SetFileName(v string) *InitAntcloudMarketingagentCreativeChunkRequest {
	s.FileName = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkRequest) SetTotalBytes(v int64) *InitAntcloudMarketingagentCreativeChunkRequest {
	s.TotalBytes = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkRequest) SetRequestId(v string) *InitAntcloudMarketingagentCreativeChunkRequest {
	s.RequestId = &v
	return s
}

type InitAntcloudMarketingagentCreativeChunkResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 已上传分片序号列表（从0开始）
	UploadedIndices []*int64 `json:"uploaded_indices,omitempty" xml:"uploaded_indices,omitempty" type:"Repeated"`
	// 分片上传会话ID
	UploadId *string `json:"upload_id,omitempty" xml:"upload_id,omitempty"`
	// 每片字节数（默认8MiB）
	ChunkSize *int64 `json:"chunk_size,omitempty" xml:"chunk_size,omitempty"`
	// 总分片数
	TotalChunks *int64 `json:"total_chunks,omitempty" xml:"total_chunks,omitempty"`
	// 会话状态：ACTIVE/COMPLETED/EXPIRED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s InitAntcloudMarketingagentCreativeChunkResponse) String() string {
	return tea.Prettify(s)
}

func (s InitAntcloudMarketingagentCreativeChunkResponse) GoString() string {
	return s.String()
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetReqMsgId(v string) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.ReqMsgId = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetResultCode(v string) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.ResultCode = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetResultMsg(v string) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.ResultMsg = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetUploadedIndices(v []*int64) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.UploadedIndices = v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetUploadId(v string) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.UploadId = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetChunkSize(v int64) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.ChunkSize = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetTotalChunks(v int64) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.TotalChunks = &v
	return s
}

func (s *InitAntcloudMarketingagentCreativeChunkResponse) SetStatus(v string) *InitAntcloudMarketingagentCreativeChunkResponse {
	s.Status = &v
	return s
}

type PushAntcloudMarketingagentCreativeChunkRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 分片上传会话ID
	UploadId *string `json:"upload_id,omitempty" xml:"upload_id,omitempty" require:"true"`
	// 分片序号（从0开始）
	Index *int64 `json:"index,omitempty" xml:"index,omitempty" require:"true"`
}

func (s PushAntcloudMarketingagentCreativeChunkRequest) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeChunkRequest) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetAuthToken(v string) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.AuthToken = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetFileObject(v io.Reader) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.FileObject = v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetFileObjectName(v string) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.FileObjectName = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetFileId(v string) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.FileId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetUploadId(v string) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.UploadId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkRequest) SetIndex(v int64) *PushAntcloudMarketingagentCreativeChunkRequest {
	s.Index = &v
	return s
}

type PushAntcloudMarketingagentCreativeChunkResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 已接收分片数
	ReceivedChunks *int64 `json:"received_chunks,omitempty" xml:"received_chunks,omitempty"`
	// 总分片数
	TotalChunks *int64 `json:"total_chunks,omitempty" xml:"total_chunks,omitempty"`
}

func (s PushAntcloudMarketingagentCreativeChunkResponse) String() string {
	return tea.Prettify(s)
}

func (s PushAntcloudMarketingagentCreativeChunkResponse) GoString() string {
	return s.String()
}

func (s *PushAntcloudMarketingagentCreativeChunkResponse) SetReqMsgId(v string) *PushAntcloudMarketingagentCreativeChunkResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkResponse) SetResultCode(v string) *PushAntcloudMarketingagentCreativeChunkResponse {
	s.ResultCode = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkResponse) SetResultMsg(v string) *PushAntcloudMarketingagentCreativeChunkResponse {
	s.ResultMsg = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkResponse) SetReceivedChunks(v int64) *PushAntcloudMarketingagentCreativeChunkResponse {
	s.ReceivedChunks = &v
	return s
}

func (s *PushAntcloudMarketingagentCreativeChunkResponse) SetTotalChunks(v int64) *PushAntcloudMarketingagentCreativeChunkResponse {
	s.TotalChunks = &v
	return s
}

type SaveAntcloudMarketingagentCreativeChunkRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 分片上传会话ID
	UploadId *string `json:"upload_id,omitempty" xml:"upload_id,omitempty" require:"true"`
}

func (s SaveAntcloudMarketingagentCreativeChunkRequest) String() string {
	return tea.Prettify(s)
}

func (s SaveAntcloudMarketingagentCreativeChunkRequest) GoString() string {
	return s.String()
}

func (s *SaveAntcloudMarketingagentCreativeChunkRequest) SetAuthToken(v string) *SaveAntcloudMarketingagentCreativeChunkRequest {
	s.AuthToken = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkRequest) SetUploadId(v string) *SaveAntcloudMarketingagentCreativeChunkRequest {
	s.UploadId = &v
	return s
}

type SaveAntcloudMarketingagentCreativeChunkResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// AFTS文件ID
	FileId *string `json:"file_id,omitempty" xml:"file_id,omitempty"`
	// 最终OSS文件路径
	OssFilePath *string `json:"oss_file_path,omitempty" xml:"oss_file_path,omitempty"`
	// 文件访问地址
	AccessUrl *string `json:"access_url,omitempty" xml:"access_url,omitempty"`
}

func (s SaveAntcloudMarketingagentCreativeChunkResponse) String() string {
	return tea.Prettify(s)
}

func (s SaveAntcloudMarketingagentCreativeChunkResponse) GoString() string {
	return s.String()
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetReqMsgId(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetResultCode(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.ResultCode = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetResultMsg(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.ResultMsg = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetFileId(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.FileId = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetOssFilePath(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.OssFilePath = &v
	return s
}

func (s *SaveAntcloudMarketingagentCreativeChunkResponse) SetAccessUrl(v string) *SaveAntcloudMarketingagentCreativeChunkResponse {
	s.AccessUrl = &v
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
				"sdk_version":      tea.String("2.2.16"),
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
// Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
//
// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
func (client *Client) PushAntcloudMarketingagentCreativeMaterialtemplate(request *PushAntcloudMarketingagentCreativeMaterialtemplateRequest) (_result *PushAntcloudMarketingagentCreativeMaterialtemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushAntcloudMarketingagentCreativeMaterialtemplateResponse{}
	_body, _err := client.PushAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
//
// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
func (client *Client) PushAntcloudMarketingagentCreativeMaterialtemplateEx(request *PushAntcloudMarketingagentCreativeMaterialtemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushAntcloudMarketingagentCreativeMaterialtemplateResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.materialtemplate.push"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			pushAntcloudMarketingagentCreativeMaterialtemplateResponse := &PushAntcloudMarketingagentCreativeMaterialtemplateResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = pushAntcloudMarketingagentCreativeMaterialtemplateResponse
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
	_result = &PushAntcloudMarketingagentCreativeMaterialtemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.materialtemplate.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
//
// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
func (client *Client) QueryAntcloudMarketingagentCreativeMaterialtemplate(request *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest) (_result *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentCreativeMaterialtemplateResponse{}
	_body, _err := client.QueryAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
//
// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
func (client *Client) QueryAntcloudMarketingagentCreativeMaterialtemplateEx(request *QueryAntcloudMarketingagentCreativeMaterialtemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentCreativeMaterialtemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentCreativeMaterialtemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.materialtemplate.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
//
// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
func (client *Client) ExecAntcloudMarketingagentMixScript(request *ExecAntcloudMarketingagentMixScriptRequest) (_result *ExecAntcloudMarketingagentMixScriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentMixScriptResponse{}
	_body, _err := client.ExecAntcloudMarketingagentMixScriptEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
//
// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
func (client *Client) ExecAntcloudMarketingagentMixScriptEx(request *ExecAntcloudMarketingagentMixScriptRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentMixScriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentMixScriptResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.mix.script.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
//
// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
func (client *Client) QueryAntcloudMarketingagentMixScript(request *QueryAntcloudMarketingagentMixScriptRequest) (_result *QueryAntcloudMarketingagentMixScriptResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentMixScriptResponse{}
	_body, _err := client.QueryAntcloudMarketingagentMixScriptEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
//
// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
func (client *Client) QueryAntcloudMarketingagentMixScriptEx(request *QueryAntcloudMarketingagentMixScriptRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentMixScriptResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentMixScriptResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.mix.script.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
//
// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
func (client *Client) ExecAntcloudMarketingagentMixRegenerate(request *ExecAntcloudMarketingagentMixRegenerateRequest) (_result *ExecAntcloudMarketingagentMixRegenerateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentMixRegenerateResponse{}
	_body, _err := client.ExecAntcloudMarketingagentMixRegenerateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
//
// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
func (client *Client) ExecAntcloudMarketingagentMixRegenerateEx(request *ExecAntcloudMarketingagentMixRegenerateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentMixRegenerateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentMixRegenerateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.mix.regenerate.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
//
// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
func (client *Client) ExecAntcloudMarketingagentMixRender(request *ExecAntcloudMarketingagentMixRenderRequest) (_result *ExecAntcloudMarketingagentMixRenderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntcloudMarketingagentMixRenderResponse{}
	_body, _err := client.ExecAntcloudMarketingagentMixRenderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
//
// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
func (client *Client) ExecAntcloudMarketingagentMixRenderEx(request *ExecAntcloudMarketingagentMixRenderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntcloudMarketingagentMixRenderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntcloudMarketingagentMixRenderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.mix.render.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
//
// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
func (client *Client) QueryAntcloudMarketingagentMixRender(request *QueryAntcloudMarketingagentMixRenderRequest) (_result *QueryAntcloudMarketingagentMixRenderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntcloudMarketingagentMixRenderResponse{}
	_body, _err := client.QueryAntcloudMarketingagentMixRenderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
//
// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
func (client *Client) QueryAntcloudMarketingagentMixRenderEx(request *QueryAntcloudMarketingagentMixRenderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntcloudMarketingagentMixRenderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntcloudMarketingagentMixRenderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.mix.render.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：初始化上传会话
//
// Summary: OSS Multipart 分片上传：初始化上传会话
func (client *Client) InitAntcloudMarketingagentCreativeChunk(request *InitAntcloudMarketingagentCreativeChunkRequest) (_result *InitAntcloudMarketingagentCreativeChunkResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &InitAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.InitAntcloudMarketingagentCreativeChunkEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：初始化上传会话
//
// Summary: OSS Multipart 分片上传：初始化上传会话
func (client *Client) InitAntcloudMarketingagentCreativeChunkEx(request *InitAntcloudMarketingagentCreativeChunkRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *InitAntcloudMarketingagentCreativeChunkResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &InitAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.chunk.init"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：提交单个分片
//
// Summary: OSS Multipart 分片上传：提交单个分片
func (client *Client) PushAntcloudMarketingagentCreativeChunk(request *PushAntcloudMarketingagentCreativeChunkRequest) (_result *PushAntcloudMarketingagentCreativeChunkResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PushAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.PushAntcloudMarketingagentCreativeChunkEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：提交单个分片
//
// Summary: OSS Multipart 分片上传：提交单个分片
func (client *Client) PushAntcloudMarketingagentCreativeChunkEx(request *PushAntcloudMarketingagentCreativeChunkRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PushAntcloudMarketingagentCreativeChunkResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antcloud.marketingagent.creative.chunk.push"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			pushAntcloudMarketingagentCreativeChunkResponse := &PushAntcloudMarketingagentCreativeChunkResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = pushAntcloudMarketingagentCreativeChunkResponse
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
	_result = &PushAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.chunk.push"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：合并并确认完成
//
// Summary: OSS Multipart 分片上传：合并并确认完成
func (client *Client) SaveAntcloudMarketingagentCreativeChunk(request *SaveAntcloudMarketingagentCreativeChunkRequest) (_result *SaveAntcloudMarketingagentCreativeChunkResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SaveAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.SaveAntcloudMarketingagentCreativeChunkEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: OSS Multipart 分片上传：合并并确认完成
//
// Summary: OSS Multipart 分片上传：合并并确认完成
func (client *Client) SaveAntcloudMarketingagentCreativeChunkEx(request *SaveAntcloudMarketingagentCreativeChunkRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SaveAntcloudMarketingagentCreativeChunkResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SaveAntcloudMarketingagentCreativeChunkResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antcloud.marketingagent.creative.chunk.save"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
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

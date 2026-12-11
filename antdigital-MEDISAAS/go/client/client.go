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

// 拒绝明细列表（仅 rejected > 0 时返回）
type Errors struct {
	// 在 dataList 中的位置（0-based），方便定位是哪条数据出了问题
	// example:
	//
	// 1
	Index *int64 `json:"index,omitempty" xml:"index,omitempty" require:"true"`
	// 被拒绝数据的 dataId
	// example:
	//
	// xxx
	Dataid *string `json:"dataid,omitempty" xml:"dataid,omitempty" require:"true"`
	// 拒绝原因
	// example:
	//
	// xxx
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true"`
}

func (s Errors) String() string {
	return tea.Prettify(s)
}

func (s Errors) GoString() string {
	return s.String()
}

func (s *Errors) SetIndex(v int64) *Errors {
	s.Index = &v
	return s
}

func (s *Errors) SetDataid(v string) *Errors {
	s.Dataid = &v
	return s
}

func (s *Errors) SetReason(v string) *Errors {
	s.Reason = &v
	return s
}

// 拒绝明细
type RejectDetail struct {
	// 在 dataList 中的位置(0-based)
	// example:
	//
	// 1
	Index *int64 `json:"index,omitempty" xml:"index,omitempty" require:"true"`
	// 被拒绝数据的 dataId
	// example:
	//
	// xxx
	Dataid *string `json:"dataid,omitempty" xml:"dataid,omitempty" require:"true"`
	// 拒绝原因
	// example:
	//
	// xxxx
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true"`
}

func (s RejectDetail) String() string {
	return tea.Prettify(s)
}

func (s RejectDetail) GoString() string {
	return s.String()
}

func (s *RejectDetail) SetIndex(v int64) *RejectDetail {
	s.Index = &v
	return s
}

func (s *RejectDetail) SetDataid(v string) *RejectDetail {
	s.Dataid = &v
	return s
}

func (s *RejectDetail) SetReason(v string) *RejectDetail {
	s.Reason = &v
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

type QueryAntdigitalIntellidoctorHealthreportReportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 客户侧租户 Code
	CustomCode *string `json:"custom_code,omitempty" xml:"custom_code,omitempty" require:"true"`
	// 报告日期，report_type为daily:20260824;weekly:202617;monthly:202608;yearly:2026
	ReportDate *string `json:"report_date,omitempty" xml:"report_date,omitempty" require:"true"`
	// 报告类型,日/周/月/年报:daily / weekly / monthly / yearly
	ReportType *string `json:"report_type,omitempty" xml:"report_type,omitempty" require:"true"`
	// 设备ID
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
}

func (s QueryAntdigitalIntellidoctorHealthreportReportRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorHealthreportReportRequest) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetAuthToken(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetProductInstanceId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetUserId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.UserId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetCustomCode(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.CustomCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetReportDate(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ReportDate = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetReportType(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ReportType = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetDeviceId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.DeviceId = &v
	return s
}

type QueryAntdigitalIntellidoctorHealthreportReportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 响应状态
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// 响应码
	Code *int64 `json:"code,omitempty" xml:"code,omitempty"`
}

func (s QueryAntdigitalIntellidoctorHealthreportReportResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorHealthreportReportResponse) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetReqMsgId(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetResultCode(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetResultMsg(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetSuccess(v bool) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.Success = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetCode(v int64) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.Code = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthReportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户Code
	Customcode *string `json:"customcode,omitempty" xml:"customcode,omitempty" require:"true"`
	// 终端用户ID
	Userid *string `json:"userid,omitempty" xml:"userid,omitempty" require:"true"`
	// 物模型数据列表，JSON 数组字符串
	Datalist *string `json:"datalist,omitempty" xml:"datalist,omitempty" require:"true"`
	// 用户设定的语言, 默认为zh-Hans即简体中文, 当前只支持zh-Hans和en
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// 时区
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// 所在地
	Location *string `json:"location,omitempty" xml:"location,omitempty"`
}

func (s ImportAntdigitalIntellidoctorHealthReportRequest) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthReportRequest) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetAuthToken(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.AuthToken = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetProductInstanceId(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetCustomcode(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Customcode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetUserid(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Userid = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetDatalist(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Datalist = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetLanguage(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Language = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetTimezone(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Timezone = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetLocation(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Location = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthReportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 成功接收入库的数据条数
	Accepted *int64 `json:"accepted,omitempty" xml:"accepted,omitempty"`
	// 校验不通过被拒绝条数
	Rejected *int64 `json:"rejected,omitempty" xml:"rejected,omitempty"`
	// 拒绝明细列表（仅 rejected > 0 时返回）
	Errors *string `json:"errors,omitempty" xml:"errors,omitempty"`
}

func (s ImportAntdigitalIntellidoctorHealthReportResponse) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthReportResponse) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetReqMsgId(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetResultCode(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ResultCode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetResultMsg(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ResultMsg = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetAccepted(v int64) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Accepted = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetRejected(v int64) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Rejected = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetErrors(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Errors = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthInsightsRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户Code
	Customcode *string `json:"customcode,omitempty" xml:"customcode,omitempty" require:"true"`
	// 终端用户ID
	Userid *string `json:"userid,omitempty" xml:"userid,omitempty" require:"true"`
	// 物模型数据列表，JSON 数组字符串
	Datalist *string `json:"datalist,omitempty" xml:"datalist,omitempty" require:"true"`
	// 设备 ID
	Deviceid *string `json:"deviceid,omitempty" xml:"deviceid,omitempty"`
}

func (s ImportAntdigitalIntellidoctorHealthInsightsRequest) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthInsightsRequest) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetAuthToken(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.AuthToken = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetProductInstanceId(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetCustomcode(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.Customcode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetUserid(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.Userid = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetDatalist(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.Datalist = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsRequest) SetDeviceid(v string) *ImportAntdigitalIntellidoctorHealthInsightsRequest {
	s.Deviceid = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthInsightsResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 成功接收入库的数据条数
	Accepted *int64 `json:"accepted,omitempty" xml:"accepted,omitempty"`
	// 校验不通过被拒绝条数
	Rejected *int64 `json:"rejected,omitempty" xml:"rejected,omitempty"`
	// 拒绝明细列表（仅 rejected > 0 时返回）
	Errors []*RejectDetail `json:"errors,omitempty" xml:"errors,omitempty" type:"Repeated"`
}

func (s ImportAntdigitalIntellidoctorHealthInsightsResponse) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthInsightsResponse) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetReqMsgId(v string) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetResultCode(v string) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.ResultCode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetResultMsg(v string) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.ResultMsg = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetAccepted(v int64) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.Accepted = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetRejected(v int64) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.Rejected = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthInsightsResponse) SetErrors(v []*RejectDetail) *ImportAntdigitalIntellidoctorHealthInsightsResponse {
	s.Errors = v
	return s
}

type QueryAntdigitalIntellidoctorOcrKnowledgeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// string
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
}

func (s QueryAntdigitalIntellidoctorOcrKnowledgeRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorOcrKnowledgeRequest) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) SetAuthToken(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) SetProductInstanceId(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) SetFileObject(v io.Reader) *QueryAntdigitalIntellidoctorOcrKnowledgeRequest {
	s.FileObject = v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) SetFileObjectName(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeRequest {
	s.FileObjectName = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) SetFileId(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeRequest {
	s.FileId = &v
	return s
}

type QueryAntdigitalIntellidoctorOcrKnowledgeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 消息
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s QueryAntdigitalIntellidoctorOcrKnowledgeResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorOcrKnowledgeResponse) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeResponse) SetReqMsgId(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeResponse) SetResultCode(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeResponse) SetResultMsg(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorOcrKnowledgeResponse) SetMessage(v string) *QueryAntdigitalIntellidoctorOcrKnowledgeResponse {
	s.Message = &v
	return s
}

type QueryAntdigitalIntellidoctorKnowledgeOcrRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 文件id，多文件以,分割
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 用户id
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty"`
	// 会话id
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty" require:"true"`
	// 当前轮次消息id
	MsgId *string `json:"msg_id,omitempty" xml:"msg_id,omitempty" require:"true"`
	// 问题
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// 客户侧租户Code
	CustomCode *string `json:"custom_code,omitempty" xml:"custom_code,omitempty" require:"true"`
	// 设备ID
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
	// 文件类型，对应服务场景
	FileType *string `json:"file_type,omitempty" xml:"file_type,omitempty" require:"true"`
}

func (s QueryAntdigitalIntellidoctorKnowledgeOcrRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorKnowledgeOcrRequest) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetAuthToken(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetProductInstanceId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetFileObject(v io.Reader) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.FileObject = v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetFileObjectName(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.FileObjectName = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetFileId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.FileId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetUserId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.UserId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetSessionId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.SessionId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetMsgId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.MsgId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetQuery(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.Query = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetCustomCode(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.CustomCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetDeviceId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.DeviceId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) SetFileType(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrRequest {
	s.FileType = &v
	return s
}

type QueryAntdigitalIntellidoctorKnowledgeOcrResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 消息
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
}

func (s QueryAntdigitalIntellidoctorKnowledgeOcrResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorKnowledgeOcrResponse) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrResponse) SetReqMsgId(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrResponse) SetResultCode(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrResponse) SetResultMsg(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorKnowledgeOcrResponse) SetMessage(v string) *QueryAntdigitalIntellidoctorKnowledgeOcrResponse {
	s.Message = &v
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
				"sdk_version":      tea.String("1.2.4"),
				"_prod_code":       tea.String("MEDISAAS"),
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
// Description: 健康报告查询接口
//
// Summary: 健康报告查询接口
func (client *Client) QueryAntdigitalIntellidoctorHealthreportReport(request *QueryAntdigitalIntellidoctorHealthreportReportRequest) (_result *QueryAntdigitalIntellidoctorHealthreportReportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntdigitalIntellidoctorHealthreportReportResponse{}
	_body, _err := client.QueryAntdigitalIntellidoctorHealthreportReportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 健康报告查询接口
//
// Summary: 健康报告查询接口
func (client *Client) QueryAntdigitalIntellidoctorHealthreportReportEx(request *QueryAntdigitalIntellidoctorHealthreportReportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntdigitalIntellidoctorHealthreportReportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntdigitalIntellidoctorHealthreportReportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.healthreport.report.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 健康报告采集接口
//
// Summary: 健康报告采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthReport(request *ImportAntdigitalIntellidoctorHealthReportRequest) (_result *ImportAntdigitalIntellidoctorHealthReportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ImportAntdigitalIntellidoctorHealthReportResponse{}
	_body, _err := client.ImportAntdigitalIntellidoctorHealthReportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 健康报告采集接口
//
// Summary: 健康报告采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthReportEx(request *ImportAntdigitalIntellidoctorHealthReportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ImportAntdigitalIntellidoctorHealthReportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ImportAntdigitalIntellidoctorHealthReportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.health.report.import"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 健康报告数据采集接口
//
// Summary: 健康报告数据采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthInsights(request *ImportAntdigitalIntellidoctorHealthInsightsRequest) (_result *ImportAntdigitalIntellidoctorHealthInsightsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ImportAntdigitalIntellidoctorHealthInsightsResponse{}
	_body, _err := client.ImportAntdigitalIntellidoctorHealthInsightsEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 健康报告数据采集接口
//
// Summary: 健康报告数据采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthInsightsEx(request *ImportAntdigitalIntellidoctorHealthInsightsRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ImportAntdigitalIntellidoctorHealthInsightsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ImportAntdigitalIntellidoctorHealthInsightsResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.health.insights.import"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: Maas图片识别接口
//
// Summary: Maas图片识别接口
func (client *Client) QueryAntdigitalIntellidoctorOcrKnowledge(request *QueryAntdigitalIntellidoctorOcrKnowledgeRequest) (_result *QueryAntdigitalIntellidoctorOcrKnowledgeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntdigitalIntellidoctorOcrKnowledgeResponse{}
	_body, _err := client.QueryAntdigitalIntellidoctorOcrKnowledgeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: Maas图片识别接口
//
// Summary: Maas图片识别接口
func (client *Client) QueryAntdigitalIntellidoctorOcrKnowledgeEx(request *QueryAntdigitalIntellidoctorOcrKnowledgeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntdigitalIntellidoctorOcrKnowledgeResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antdigital.intellidoctor.ocr.knowledge.query"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			queryAntdigitalIntellidoctorOcrKnowledgeResponse := &QueryAntdigitalIntellidoctorOcrKnowledgeResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = queryAntdigitalIntellidoctorOcrKnowledgeResponse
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
	_result = &QueryAntdigitalIntellidoctorOcrKnowledgeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.ocr.knowledge.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: Maas多模态知识问答接口
//
// Summary: Maas多模态知识问答接口
func (client *Client) QueryAntdigitalIntellidoctorKnowledgeOcr(request *QueryAntdigitalIntellidoctorKnowledgeOcrRequest) (_result *QueryAntdigitalIntellidoctorKnowledgeOcrResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntdigitalIntellidoctorKnowledgeOcrResponse{}
	_body, _err := client.QueryAntdigitalIntellidoctorKnowledgeOcrEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: Maas多模态知识问答接口
//
// Summary: Maas多模态知识问答接口
func (client *Client) QueryAntdigitalIntellidoctorKnowledgeOcrEx(request *QueryAntdigitalIntellidoctorKnowledgeOcrRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntdigitalIntellidoctorKnowledgeOcrResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntdigitalIntellidoctorKnowledgeOcrResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.knowledge.ocr.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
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

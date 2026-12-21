// This file is auto-generated, don't edit it. Thanks.
package client

import (
	rpcutil "github.com/alibabacloud-go/tea-rpc-utils/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	antchainutil "github.com/antchain-openapi-sdk-go/antchain-util/service"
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

// 商品明细
type OrderItem struct {
	// 商品ID
	// example:
	//
	// SKU001
	ItemId *string `json:"item_id,omitempty" xml:"item_id,omitempty" require:"true"`
	// 数量
	// example:
	//
	// 2
	Quantity *int64 `json:"quantity,omitempty" xml:"quantity,omitempty" require:"true"`
}

func (s OrderItem) String() string {
	return tea.Prettify(s)
}

func (s OrderItem) GoString() string {
	return s.String()
}

func (s *OrderItem) SetItemId(v string) *OrderItem {
	s.ItemId = &v
	return s
}

func (s *OrderItem) SetQuantity(v int64) *OrderItem {
	s.Quantity = &v
	return s
}

// x
type OrderItemX struct {
	// a
	// example:
	//
	// 1
	A *string `json:"a,omitempty" xml:"a,omitempty" require:"true"`
}

func (s OrderItemX) String() string {
	return tea.Prettify(s)
}

func (s OrderItemX) GoString() string {
	return s.String()
}

func (s *OrderItemX) SetA(v string) *OrderItemX {
	s.A = &v
	return s
}

type CreateBusinessOrderzzzRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderNo *string `json:"order_no,omitempty" xml:"order_no,omitempty" require:"true"`
}

func (s CreateBusinessOrderzzzRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderzzzRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderzzzRequest) SetAuthToken(v string) *CreateBusinessOrderzzzRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderzzzRequest) SetProductInstanceId(v string) *CreateBusinessOrderzzzRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderzzzRequest) SetOrderNo(v string) *CreateBusinessOrderzzzRequest {
	s.OrderNo = &v
	return s
}

type CreateBusinessOrderzzzResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单ID
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
}

func (s CreateBusinessOrderzzzResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderzzzResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderzzzResponse) SetReqMsgId(v string) *CreateBusinessOrderzzzResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderzzzResponse) SetResultCode(v string) *CreateBusinessOrderzzzResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderzzzResponse) SetResultMsg(v string) *CreateBusinessOrderzzzResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderzzzResponse) SetOrderId(v string) *CreateBusinessOrderzzzResponse {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderpppRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s CreateBusinessOrderpppRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderpppRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderpppRequest) SetAuthToken(v string) *CreateBusinessOrderpppRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderpppRequest) SetProductInstanceId(v string) *CreateBusinessOrderpppRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderpppRequest) SetTimeout(v string) *CreateBusinessOrderpppRequest {
	s.Timeout = &v
	return s
}

type CreateBusinessOrderpppResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s CreateBusinessOrderpppResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderpppResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderpppResponse) SetReqMsgId(v string) *CreateBusinessOrderpppResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderpppResponse) SetResultCode(v string) *CreateBusinessOrderpppResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderpppResponse) SetResultMsg(v string) *CreateBusinessOrderpppResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderpppResponse) SetMsg(v string) *CreateBusinessOrderpppResponse {
	s.Msg = &v
	return s
}

func (s *CreateBusinessOrderpppResponse) SetStatus(v string) *CreateBusinessOrderpppResponse {
	s.Status = &v
	return s
}

type ApiaCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApiaCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApiaCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApiaCliCreateRequest) SetAuthToken(v string) *ApiaCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApiaCliCreateRequest) SetProductInstanceId(v string) *ApiaCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApiaCliCreateRequest) SetTimeout(v string) *ApiaCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApiaCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApiaCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApiaCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApiaCliCreateResponse) SetReqMsgId(v string) *ApiaCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApiaCliCreateResponse) SetResultCode(v string) *ApiaCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApiaCliCreateResponse) SetResultMsg(v string) *ApiaCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApiaCliCreateResponse) SetMsg(v string) *ApiaCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApiaCliCreateResponse) SetStatus(v string) *ApiaCliCreateResponse {
	s.Status = &v
	return s
}

type ApibCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApibCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApibCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApibCliCreateRequest) SetAuthToken(v string) *ApibCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApibCliCreateRequest) SetProductInstanceId(v string) *ApibCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApibCliCreateRequest) SetTimeout(v string) *ApibCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApibCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApibCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApibCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApibCliCreateResponse) SetReqMsgId(v string) *ApibCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApibCliCreateResponse) SetResultCode(v string) *ApibCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApibCliCreateResponse) SetResultMsg(v string) *ApibCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApibCliCreateResponse) SetMsg(v string) *ApibCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApibCliCreateResponse) SetStatus(v string) *ApibCliCreateResponse {
	s.Status = &v
	return s
}

type ApicCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApicCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApicCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApicCliCreateRequest) SetAuthToken(v string) *ApicCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApicCliCreateRequest) SetProductInstanceId(v string) *ApicCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApicCliCreateRequest) SetTimeout(v string) *ApicCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApicCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApicCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApicCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApicCliCreateResponse) SetReqMsgId(v string) *ApicCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApicCliCreateResponse) SetResultCode(v string) *ApicCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApicCliCreateResponse) SetResultMsg(v string) *ApicCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApicCliCreateResponse) SetMsg(v string) *ApicCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApicCliCreateResponse) SetStatus(v string) *ApicCliCreateResponse {
	s.Status = &v
	return s
}

type ApieCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApieCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApieCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApieCliCreateRequest) SetAuthToken(v string) *ApieCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApieCliCreateRequest) SetProductInstanceId(v string) *ApieCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApieCliCreateRequest) SetTimeout(v string) *ApieCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApieCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApieCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApieCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApieCliCreateResponse) SetReqMsgId(v string) *ApieCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApieCliCreateResponse) SetResultCode(v string) *ApieCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApieCliCreateResponse) SetResultMsg(v string) *ApieCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApieCliCreateResponse) SetMsg(v string) *ApieCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApieCliCreateResponse) SetStatus(v string) *ApieCliCreateResponse {
	s.Status = &v
	return s
}

type CreateBusinessOrderaaaRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderaaaRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderaaaRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderaaaRequest) SetAuthToken(v string) *CreateBusinessOrderaaaRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderaaaRequest) SetProductInstanceId(v string) *CreateBusinessOrderaaaRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderaaaRequest) SetOrderId(v string) *CreateBusinessOrderaaaRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderaaaResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderaaaResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderaaaResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderaaaResponse) SetReqMsgId(v string) *CreateBusinessOrderaaaResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderaaaResponse) SetResultCode(v string) *CreateBusinessOrderaaaResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderaaaResponse) SetResultMsg(v string) *CreateBusinessOrderaaaResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderaaaResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderaaaResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderbbbRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderbbbRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderbbbRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderbbbRequest) SetAuthToken(v string) *CreateBusinessOrderbbbRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderbbbRequest) SetProductInstanceId(v string) *CreateBusinessOrderbbbRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderbbbRequest) SetOrderId(v string) *CreateBusinessOrderbbbRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderbbbResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderbbbResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderbbbResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderbbbResponse) SetReqMsgId(v string) *CreateBusinessOrderbbbResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderbbbResponse) SetResultCode(v string) *CreateBusinessOrderbbbResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderbbbResponse) SetResultMsg(v string) *CreateBusinessOrderbbbResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderbbbResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderbbbResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrdereeeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrdereeeRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdereeeRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdereeeRequest) SetAuthToken(v string) *CreateBusinessOrdereeeRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrdereeeRequest) SetProductInstanceId(v string) *CreateBusinessOrdereeeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrdereeeRequest) SetOrderId(v string) *CreateBusinessOrdereeeRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrdereeeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrdereeeResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdereeeResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdereeeResponse) SetReqMsgId(v string) *CreateBusinessOrdereeeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrdereeeResponse) SetResultCode(v string) *CreateBusinessOrdereeeResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrdereeeResponse) SetResultMsg(v string) *CreateBusinessOrdereeeResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrdereeeResponse) SetItemList(v []*OrderItem) *CreateBusinessOrdereeeResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderdddRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderdddRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderdddRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderdddRequest) SetAuthToken(v string) *CreateBusinessOrderdddRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderdddRequest) SetProductInstanceId(v string) *CreateBusinessOrderdddRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderdddRequest) SetOrderId(v string) *CreateBusinessOrderdddRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderdddResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderdddResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderdddResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderdddResponse) SetReqMsgId(v string) *CreateBusinessOrderdddResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderdddResponse) SetResultCode(v string) *CreateBusinessOrderdddResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderdddResponse) SetResultMsg(v string) *CreateBusinessOrderdddResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderdddResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderdddResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderabcRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderabcRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderabcRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderabcRequest) SetAuthToken(v string) *CreateBusinessOrderabcRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderabcRequest) SetProductInstanceId(v string) *CreateBusinessOrderabcRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderabcRequest) SetOrderId(v string) *CreateBusinessOrderabcRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderabcResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderabcResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderabcResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderabcResponse) SetReqMsgId(v string) *CreateBusinessOrderabcResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderabcResponse) SetResultCode(v string) *CreateBusinessOrderabcResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderabcResponse) SetResultMsg(v string) *CreateBusinessOrderabcResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderabcResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderabcResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderfffRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderfffRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderfffRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderfffRequest) SetAuthToken(v string) *CreateBusinessOrderfffRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderfffRequest) SetProductInstanceId(v string) *CreateBusinessOrderfffRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderfffRequest) SetOrderId(v string) *CreateBusinessOrderfffRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderfffResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderfffResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderfffResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderfffResponse) SetReqMsgId(v string) *CreateBusinessOrderfffResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderfffResponse) SetResultCode(v string) *CreateBusinessOrderfffResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderfffResponse) SetResultMsg(v string) *CreateBusinessOrderfffResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderfffResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderfffResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrdergggRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrdergggRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdergggRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdergggRequest) SetAuthToken(v string) *CreateBusinessOrdergggRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrdergggRequest) SetProductInstanceId(v string) *CreateBusinessOrdergggRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrdergggRequest) SetOrderId(v string) *CreateBusinessOrdergggRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrdergggResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrdergggResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdergggResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdergggResponse) SetReqMsgId(v string) *CreateBusinessOrdergggResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrdergggResponse) SetResultCode(v string) *CreateBusinessOrdergggResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrdergggResponse) SetResultMsg(v string) *CreateBusinessOrdergggResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrdergggResponse) SetItemList(v []*OrderItem) *CreateBusinessOrdergggResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderhRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderhRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderhRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderhRequest) SetAuthToken(v string) *CreateBusinessOrderhRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderhRequest) SetProductInstanceId(v string) *CreateBusinessOrderhRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderhRequest) SetOrderId(v string) *CreateBusinessOrderhRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderhResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderhResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderhResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderhResponse) SetReqMsgId(v string) *CreateBusinessOrderhResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderhResponse) SetResultCode(v string) *CreateBusinessOrderhResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderhResponse) SetResultMsg(v string) *CreateBusinessOrderhResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderhResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderhResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderiRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderiRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderiRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderiRequest) SetAuthToken(v string) *CreateBusinessOrderiRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderiRequest) SetProductInstanceId(v string) *CreateBusinessOrderiRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderiRequest) SetOrderId(v string) *CreateBusinessOrderiRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderiResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderiResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderiResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderiResponse) SetReqMsgId(v string) *CreateBusinessOrderiResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderiResponse) SetResultCode(v string) *CreateBusinessOrderiResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderiResponse) SetResultMsg(v string) *CreateBusinessOrderiResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderiResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderiResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderjRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderjRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderjRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderjRequest) SetAuthToken(v string) *CreateBusinessOrderjRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderjRequest) SetProductInstanceId(v string) *CreateBusinessOrderjRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderjRequest) SetOrderId(v string) *CreateBusinessOrderjRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderjResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderjResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderjResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderjResponse) SetReqMsgId(v string) *CreateBusinessOrderjResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderjResponse) SetResultCode(v string) *CreateBusinessOrderjResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderjResponse) SetResultMsg(v string) *CreateBusinessOrderjResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderjResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderjResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderkRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderkRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderkRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderkRequest) SetAuthToken(v string) *CreateBusinessOrderkRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderkRequest) SetProductInstanceId(v string) *CreateBusinessOrderkRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderkRequest) SetOrderId(v string) *CreateBusinessOrderkRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderkResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderkResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderkResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderkResponse) SetReqMsgId(v string) *CreateBusinessOrderkResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderkResponse) SetResultCode(v string) *CreateBusinessOrderkResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderkResponse) SetResultMsg(v string) *CreateBusinessOrderkResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderkResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderkResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderlRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderlRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderlRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderlRequest) SetAuthToken(v string) *CreateBusinessOrderlRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderlRequest) SetProductInstanceId(v string) *CreateBusinessOrderlRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderlRequest) SetOrderId(v string) *CreateBusinessOrderlRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderlResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderlResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderlResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderlResponse) SetReqMsgId(v string) *CreateBusinessOrderlResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderlResponse) SetResultCode(v string) *CreateBusinessOrderlResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderlResponse) SetResultMsg(v string) *CreateBusinessOrderlResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderlResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderlResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderoRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderoRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderoRequest) SetAuthToken(v string) *CreateBusinessOrderoRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderoRequest) SetProductInstanceId(v string) *CreateBusinessOrderoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderoRequest) SetOrderId(v string) *CreateBusinessOrderoRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderoResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderoResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderoResponse) SetReqMsgId(v string) *CreateBusinessOrderoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderoResponse) SetResultCode(v string) *CreateBusinessOrderoResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderoResponse) SetResultMsg(v string) *CreateBusinessOrderoResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderoResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderoResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderrRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderrRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderrRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderrRequest) SetAuthToken(v string) *CreateBusinessOrderrRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderrRequest) SetProductInstanceId(v string) *CreateBusinessOrderrRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderrRequest) SetOrderId(v string) *CreateBusinessOrderrRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderrResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderrResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderrResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderrResponse) SetReqMsgId(v string) *CreateBusinessOrderrResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderrResponse) SetResultCode(v string) *CreateBusinessOrderrResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderrResponse) SetResultMsg(v string) *CreateBusinessOrderrResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderrResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderrResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrdersRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrdersRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdersRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdersRequest) SetAuthToken(v string) *CreateBusinessOrdersRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrdersRequest) SetProductInstanceId(v string) *CreateBusinessOrdersRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrdersRequest) SetOrderId(v string) *CreateBusinessOrdersRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrdersResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrdersResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdersResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdersResponse) SetReqMsgId(v string) *CreateBusinessOrdersResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrdersResponse) SetResultCode(v string) *CreateBusinessOrdersResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrdersResponse) SetResultMsg(v string) *CreateBusinessOrdersResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrdersResponse) SetItemList(v []*OrderItem) *CreateBusinessOrdersResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrdertRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrdertRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdertRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdertRequest) SetAuthToken(v string) *CreateBusinessOrdertRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrdertRequest) SetProductInstanceId(v string) *CreateBusinessOrdertRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrdertRequest) SetOrderId(v string) *CreateBusinessOrdertRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrdertResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrdertResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdertResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdertResponse) SetReqMsgId(v string) *CreateBusinessOrdertResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrdertResponse) SetResultCode(v string) *CreateBusinessOrdertResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrdertResponse) SetResultMsg(v string) *CreateBusinessOrdertResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrdertResponse) SetItemList(v []*OrderItem) *CreateBusinessOrdertResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderuRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderuRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderuRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderuRequest) SetAuthToken(v string) *CreateBusinessOrderuRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderuRequest) SetProductInstanceId(v string) *CreateBusinessOrderuRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderuRequest) SetOrderId(v string) *CreateBusinessOrderuRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderuResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderuResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderuResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderuResponse) SetReqMsgId(v string) *CreateBusinessOrderuResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderuResponse) SetResultCode(v string) *CreateBusinessOrderuResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderuResponse) SetResultMsg(v string) *CreateBusinessOrderuResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderuResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderuResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrdervRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 订单名称
	OrderName *string `json:"order_name,omitempty" xml:"order_name,omitempty" require:"true"`
	// 订单金额
	OrderAmount *int64 `json:"order_amount,omitempty" xml:"order_amount,omitempty"`
	// 订单名称
	OrderNamez *string `json:"order_namez,omitempty" xml:"order_namez,omitempty" require:"true"`
}

func (s CreateBusinessOrdervRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdervRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdervRequest) SetAuthToken(v string) *CreateBusinessOrdervRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrdervRequest) SetProductInstanceId(v string) *CreateBusinessOrdervRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrdervRequest) SetOrderId(v string) *CreateBusinessOrdervRequest {
	s.OrderId = &v
	return s
}

func (s *CreateBusinessOrdervRequest) SetOrderName(v string) *CreateBusinessOrdervRequest {
	s.OrderName = &v
	return s
}

func (s *CreateBusinessOrdervRequest) SetOrderAmount(v int64) *CreateBusinessOrdervRequest {
	s.OrderAmount = &v
	return s
}

func (s *CreateBusinessOrdervRequest) SetOrderNamez(v string) *CreateBusinessOrdervRequest {
	s.OrderNamez = &v
	return s
}

type CreateBusinessOrdervResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrdervResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrdervResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrdervResponse) SetReqMsgId(v string) *CreateBusinessOrdervResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrdervResponse) SetResultCode(v string) *CreateBusinessOrdervResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrdervResponse) SetResultMsg(v string) *CreateBusinessOrdervResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrdervResponse) SetItemList(v []*OrderItem) *CreateBusinessOrdervResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderwRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderwRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderwRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderwRequest) SetAuthToken(v string) *CreateBusinessOrderwRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderwRequest) SetProductInstanceId(v string) *CreateBusinessOrderwRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderwRequest) SetOrderId(v string) *CreateBusinessOrderwRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderwResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderwResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderwResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderwResponse) SetReqMsgId(v string) *CreateBusinessOrderwResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderwResponse) SetResultCode(v string) *CreateBusinessOrderwResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderwResponse) SetResultMsg(v string) *CreateBusinessOrderwResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderwResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderwResponse {
	s.ItemList = v
	return s
}

type CreateBusinessOrderyRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreateBusinessOrderyRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderyRequest) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderyRequest) SetAuthToken(v string) *CreateBusinessOrderyRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateBusinessOrderyRequest) SetProductInstanceId(v string) *CreateBusinessOrderyRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateBusinessOrderyRequest) SetOrderId(v string) *CreateBusinessOrderyRequest {
	s.OrderId = &v
	return s
}

type CreateBusinessOrderyResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreateBusinessOrderyResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateBusinessOrderyResponse) GoString() string {
	return s.String()
}

func (s *CreateBusinessOrderyResponse) SetReqMsgId(v string) *CreateBusinessOrderyResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateBusinessOrderyResponse) SetResultCode(v string) *CreateBusinessOrderyResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateBusinessOrderyResponse) SetResultMsg(v string) *CreateBusinessOrderyResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateBusinessOrderyResponse) SetItemList(v []*OrderItem) *CreateBusinessOrderyResponse {
	s.ItemList = v
	return s
}

type CreatezBusinessOrderRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单编号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
}

func (s CreatezBusinessOrderRequest) String() string {
	return tea.Prettify(s)
}

func (s CreatezBusinessOrderRequest) GoString() string {
	return s.String()
}

func (s *CreatezBusinessOrderRequest) SetAuthToken(v string) *CreatezBusinessOrderRequest {
	s.AuthToken = &v
	return s
}

func (s *CreatezBusinessOrderRequest) SetProductInstanceId(v string) *CreatezBusinessOrderRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreatezBusinessOrderRequest) SetOrderId(v string) *CreatezBusinessOrderRequest {
	s.OrderId = &v
	return s
}

type CreatezBusinessOrderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商品明细
	ItemList []*OrderItem `json:"item_list,omitempty" xml:"item_list,omitempty" type:"Repeated"`
}

func (s CreatezBusinessOrderResponse) String() string {
	return tea.Prettify(s)
}

func (s CreatezBusinessOrderResponse) GoString() string {
	return s.String()
}

func (s *CreatezBusinessOrderResponse) SetReqMsgId(v string) *CreatezBusinessOrderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreatezBusinessOrderResponse) SetResultCode(v string) *CreatezBusinessOrderResponse {
	s.ResultCode = &v
	return s
}

func (s *CreatezBusinessOrderResponse) SetResultMsg(v string) *CreatezBusinessOrderResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreatezBusinessOrderResponse) SetItemList(v []*OrderItem) *CreatezBusinessOrderResponse {
	s.ItemList = v
	return s
}

type ApifCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApifCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApifCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApifCliCreateRequest) SetAuthToken(v string) *ApifCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApifCliCreateRequest) SetProductInstanceId(v string) *ApifCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApifCliCreateRequest) SetTimeout(v string) *ApifCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApifCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApifCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApifCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApifCliCreateResponse) SetReqMsgId(v string) *ApifCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApifCliCreateResponse) SetResultCode(v string) *ApifCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApifCliCreateResponse) SetResultMsg(v string) *ApifCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApifCliCreateResponse) SetMsg(v string) *ApifCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApifCliCreateResponse) SetStatus(v string) *ApifCliCreateResponse {
	s.Status = &v
	return s
}

type ApigCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApigCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApigCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApigCliCreateRequest) SetAuthToken(v string) *ApigCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApigCliCreateRequest) SetProductInstanceId(v string) *ApigCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApigCliCreateRequest) SetTimeout(v string) *ApigCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApigCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApigCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApigCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApigCliCreateResponse) SetReqMsgId(v string) *ApigCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApigCliCreateResponse) SetResultCode(v string) *ApigCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApigCliCreateResponse) SetResultMsg(v string) *ApigCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApigCliCreateResponse) SetMsg(v string) *ApigCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApigCliCreateResponse) SetStatus(v string) *ApigCliCreateResponse {
	s.Status = &v
	return s
}

type ApiCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApiCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApiCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApiCliCreateRequest) SetAuthToken(v string) *ApiCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApiCliCreateRequest) SetProductInstanceId(v string) *ApiCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApiCliCreateRequest) SetTimeout(v string) *ApiCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApiCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApiCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApiCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApiCliCreateResponse) SetReqMsgId(v string) *ApiCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApiCliCreateResponse) SetResultCode(v string) *ApiCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApiCliCreateResponse) SetResultMsg(v string) *ApiCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApiCliCreateResponse) SetMsg(v string) *ApiCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApiCliCreateResponse) SetStatus(v string) *ApiCliCreateResponse {
	s.Status = &v
	return s
}

type ApihCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApihCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApihCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApihCliCreateRequest) SetAuthToken(v string) *ApihCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApihCliCreateRequest) SetProductInstanceId(v string) *ApihCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApihCliCreateRequest) SetTimeout(v string) *ApihCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApihCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApihCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApihCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApihCliCreateResponse) SetReqMsgId(v string) *ApihCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApihCliCreateResponse) SetResultCode(v string) *ApihCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApihCliCreateResponse) SetResultMsg(v string) *ApihCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApihCliCreateResponse) SetMsg(v string) *ApihCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApihCliCreateResponse) SetStatus(v string) *ApihCliCreateResponse {
	s.Status = &v
	return s
}

type ApiiCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApiiCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApiiCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApiiCliCreateRequest) SetAuthToken(v string) *ApiiCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApiiCliCreateRequest) SetProductInstanceId(v string) *ApiiCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApiiCliCreateRequest) SetTimeout(v string) *ApiiCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApiiCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApiiCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApiiCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApiiCliCreateResponse) SetReqMsgId(v string) *ApiiCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApiiCliCreateResponse) SetResultCode(v string) *ApiiCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApiiCliCreateResponse) SetResultMsg(v string) *ApiiCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApiiCliCreateResponse) SetMsg(v string) *ApiiCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApiiCliCreateResponse) SetStatus(v string) *ApiiCliCreateResponse {
	s.Status = &v
	return s
}

type ApijCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApijCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApijCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApijCliCreateRequest) SetAuthToken(v string) *ApijCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApijCliCreateRequest) SetProductInstanceId(v string) *ApijCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApijCliCreateRequest) SetTimeout(v string) *ApijCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApijCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApijCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApijCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApijCliCreateResponse) SetReqMsgId(v string) *ApijCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApijCliCreateResponse) SetResultCode(v string) *ApijCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApijCliCreateResponse) SetResultMsg(v string) *ApijCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApijCliCreateResponse) SetMsg(v string) *ApijCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApijCliCreateResponse) SetStatus(v string) *ApijCliCreateResponse {
	s.Status = &v
	return s
}

type ApikCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
	// 姓名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 年龄
	Age *int64 `json:"age,omitempty" xml:"age,omitempty"`
}

func (s ApikCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApikCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApikCliCreateRequest) SetAuthToken(v string) *ApikCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApikCliCreateRequest) SetProductInstanceId(v string) *ApikCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApikCliCreateRequest) SetTimeout(v string) *ApikCliCreateRequest {
	s.Timeout = &v
	return s
}

func (s *ApikCliCreateRequest) SetName(v string) *ApikCliCreateRequest {
	s.Name = &v
	return s
}

func (s *ApikCliCreateRequest) SetAge(v int64) *ApikCliCreateRequest {
	s.Age = &v
	return s
}

type ApikCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApikCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApikCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApikCliCreateResponse) SetReqMsgId(v string) *ApikCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApikCliCreateResponse) SetResultCode(v string) *ApikCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApikCliCreateResponse) SetResultMsg(v string) *ApikCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApikCliCreateResponse) SetMsg(v string) *ApikCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApikCliCreateResponse) SetStatus(v string) *ApikCliCreateResponse {
	s.Status = &v
	return s
}

type ApilCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
	// 姓名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 年龄
	Age *int64 `json:"age,omitempty" xml:"age,omitempty"`
}

func (s ApilCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApilCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApilCliCreateRequest) SetAuthToken(v string) *ApilCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApilCliCreateRequest) SetProductInstanceId(v string) *ApilCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApilCliCreateRequest) SetTimeout(v string) *ApilCliCreateRequest {
	s.Timeout = &v
	return s
}

func (s *ApilCliCreateRequest) SetName(v string) *ApilCliCreateRequest {
	s.Name = &v
	return s
}

func (s *ApilCliCreateRequest) SetAge(v int64) *ApilCliCreateRequest {
	s.Age = &v
	return s
}

type ApilCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApilCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApilCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApilCliCreateResponse) SetReqMsgId(v string) *ApilCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApilCliCreateResponse) SetResultCode(v string) *ApilCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApilCliCreateResponse) SetResultMsg(v string) *ApilCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApilCliCreateResponse) SetMsg(v string) *ApilCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApilCliCreateResponse) SetStatus(v string) *ApilCliCreateResponse {
	s.Status = &v
	return s
}

type ApimCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
	// 姓名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 年龄
	Age *int64 `json:"age,omitempty" xml:"age,omitempty"`
}

func (s ApimCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApimCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApimCliCreateRequest) SetAuthToken(v string) *ApimCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApimCliCreateRequest) SetProductInstanceId(v string) *ApimCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApimCliCreateRequest) SetTimeout(v string) *ApimCliCreateRequest {
	s.Timeout = &v
	return s
}

func (s *ApimCliCreateRequest) SetName(v string) *ApimCliCreateRequest {
	s.Name = &v
	return s
}

func (s *ApimCliCreateRequest) SetAge(v int64) *ApimCliCreateRequest {
	s.Age = &v
	return s
}

type ApimCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApimCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApimCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApimCliCreateResponse) SetReqMsgId(v string) *ApimCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApimCliCreateResponse) SetResultCode(v string) *ApimCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApimCliCreateResponse) SetResultMsg(v string) *ApimCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApimCliCreateResponse) SetMsg(v string) *ApimCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApimCliCreateResponse) SetStatus(v string) *ApimCliCreateResponse {
	s.Status = &v
	return s
}

type ApinCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApinCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApinCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApinCliCreateRequest) SetAuthToken(v string) *ApinCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApinCliCreateRequest) SetProductInstanceId(v string) *ApinCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApinCliCreateRequest) SetTimeout(v string) *ApinCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApinCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApinCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApinCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApinCliCreateResponse) SetReqMsgId(v string) *ApinCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApinCliCreateResponse) SetResultCode(v string) *ApinCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApinCliCreateResponse) SetResultMsg(v string) *ApinCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApinCliCreateResponse) SetMsg(v string) *ApinCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApinCliCreateResponse) SetStatus(v string) *ApinCliCreateResponse {
	s.Status = &v
	return s
}

type ApioCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
	// 姓名
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 年龄
	Age *int64 `json:"age,omitempty" xml:"age,omitempty"`
}

func (s ApioCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApioCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApioCliCreateRequest) SetAuthToken(v string) *ApioCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApioCliCreateRequest) SetProductInstanceId(v string) *ApioCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApioCliCreateRequest) SetTimeout(v string) *ApioCliCreateRequest {
	s.Timeout = &v
	return s
}

func (s *ApioCliCreateRequest) SetName(v string) *ApioCliCreateRequest {
	s.Name = &v
	return s
}

func (s *ApioCliCreateRequest) SetAge(v int64) *ApioCliCreateRequest {
	s.Age = &v
	return s
}

type ApioCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 结果描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 结果码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApioCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApioCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApioCliCreateResponse) SetReqMsgId(v string) *ApioCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApioCliCreateResponse) SetResultCode(v string) *ApioCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApioCliCreateResponse) SetResultMsg(v string) *ApioCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApioCliCreateResponse) SetMsg(v string) *ApioCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApioCliCreateResponse) SetStatus(v string) *ApioCliCreateResponse {
	s.Status = &v
	return s
}

type ApiaManualCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
	// param
	Param *OrderItem `json:"param,omitempty" xml:"param,omitempty"`
}

func (s ApiaManualCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApiaManualCreateRequest) GoString() string {
	return s.String()
}

func (s *ApiaManualCreateRequest) SetAuthToken(v string) *ApiaManualCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApiaManualCreateRequest) SetProductInstanceId(v string) *ApiaManualCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApiaManualCreateRequest) SetTimeout(v string) *ApiaManualCreateRequest {
	s.Timeout = &v
	return s
}

func (s *ApiaManualCreateRequest) SetParam(v *OrderItem) *ApiaManualCreateRequest {
	s.Param = v
	return s
}

type ApiaManualCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 状态码
	Stauts *string `json:"stauts,omitempty" xml:"stauts,omitempty"`
}

func (s ApiaManualCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApiaManualCreateResponse) GoString() string {
	return s.String()
}

func (s *ApiaManualCreateResponse) SetReqMsgId(v string) *ApiaManualCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApiaManualCreateResponse) SetResultCode(v string) *ApiaManualCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApiaManualCreateResponse) SetResultMsg(v string) *ApiaManualCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApiaManualCreateResponse) SetMsg(v string) *ApiaManualCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApiaManualCreateResponse) SetStauts(v string) *ApiaManualCreateResponse {
	s.Stauts = &v
	return s
}

type CreateJzqCliRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s CreateJzqCliRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateJzqCliRequest) GoString() string {
	return s.String()
}

func (s *CreateJzqCliRequest) SetAuthToken(v string) *CreateJzqCliRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateJzqCliRequest) SetProductInstanceId(v string) *CreateJzqCliRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateJzqCliRequest) SetTimeout(v string) *CreateJzqCliRequest {
	s.Timeout = &v
	return s
}

type CreateJzqCliResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 状态描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 状态码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s CreateJzqCliResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateJzqCliResponse) GoString() string {
	return s.String()
}

func (s *CreateJzqCliResponse) SetReqMsgId(v string) *CreateJzqCliResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateJzqCliResponse) SetResultCode(v string) *CreateJzqCliResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateJzqCliResponse) SetResultMsg(v string) *CreateJzqCliResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateJzqCliResponse) SetMsg(v string) *CreateJzqCliResponse {
	s.Msg = &v
	return s
}

func (s *CreateJzqCliResponse) SetStatus(v string) *CreateJzqCliResponse {
	s.Status = &v
	return s
}

type ApiJzqCliCreateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 超时时间
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty" require:"true"`
}

func (s ApiJzqCliCreateRequest) String() string {
	return tea.Prettify(s)
}

func (s ApiJzqCliCreateRequest) GoString() string {
	return s.String()
}

func (s *ApiJzqCliCreateRequest) SetAuthToken(v string) *ApiJzqCliCreateRequest {
	s.AuthToken = &v
	return s
}

func (s *ApiJzqCliCreateRequest) SetProductInstanceId(v string) *ApiJzqCliCreateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApiJzqCliCreateRequest) SetTimeout(v string) *ApiJzqCliCreateRequest {
	s.Timeout = &v
	return s
}

type ApiJzqCliCreateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 状态描述
	Msg *string `json:"msg,omitempty" xml:"msg,omitempty"`
	// 状态码
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ApiJzqCliCreateResponse) String() string {
	return tea.Prettify(s)
}

func (s ApiJzqCliCreateResponse) GoString() string {
	return s.String()
}

func (s *ApiJzqCliCreateResponse) SetReqMsgId(v string) *ApiJzqCliCreateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApiJzqCliCreateResponse) SetResultCode(v string) *ApiJzqCliCreateResponse {
	s.ResultCode = &v
	return s
}

func (s *ApiJzqCliCreateResponse) SetResultMsg(v string) *ApiJzqCliCreateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApiJzqCliCreateResponse) SetMsg(v string) *ApiJzqCliCreateResponse {
	s.Msg = &v
	return s
}

func (s *ApiJzqCliCreateResponse) SetStatus(v string) *ApiJzqCliCreateResponse {
	s.Status = &v
	return s
}

type AsdasAsdwDfdsfRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
}

func (s AsdasAsdwDfdsfRequest) String() string {
	return tea.Prettify(s)
}

func (s AsdasAsdwDfdsfRequest) GoString() string {
	return s.String()
}

func (s *AsdasAsdwDfdsfRequest) SetAuthToken(v string) *AsdasAsdwDfdsfRequest {
	s.AuthToken = &v
	return s
}

func (s *AsdasAsdwDfdsfRequest) SetProductInstanceId(v string) *AsdasAsdwDfdsfRequest {
	s.ProductInstanceId = &v
	return s
}

type AsdasAsdwDfdsfResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s AsdasAsdwDfdsfResponse) String() string {
	return tea.Prettify(s)
}

func (s AsdasAsdwDfdsfResponse) GoString() string {
	return s.String()
}

func (s *AsdasAsdwDfdsfResponse) SetReqMsgId(v string) *AsdasAsdwDfdsfResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AsdasAsdwDfdsfResponse) SetResultCode(v string) *AsdasAsdwDfdsfResponse {
	s.ResultCode = &v
	return s
}

func (s *AsdasAsdwDfdsfResponse) SetResultMsg(v string) *AsdasAsdwDfdsfResponse {
	s.ResultMsg = &v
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
				"sdk_version":      tea.String("1.0.27"),
				"_prod_code":       tea.String("CLIPRODUCT"),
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
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderzzz(request *CreateBusinessOrderzzzRequest) (_result *CreateBusinessOrderzzzResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderzzzResponse{}
	_body, _err := client.CreateBusinessOrderzzzEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderzzzEx(request *CreateBusinessOrderzzzRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderzzzResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderzzzResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderzzz.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderppp(request *CreateBusinessOrderpppRequest) (_result *CreateBusinessOrderpppResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderpppResponse{}
	_body, _err := client.CreateBusinessOrderpppEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderpppEx(request *CreateBusinessOrderpppRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderpppResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderpppResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderppp.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApiaCliCreate(request *ApiaCliCreateRequest) (_result *ApiaCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApiaCliCreateResponse{}
	_body, _err := client.ApiaCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApiaCliCreateEx(request *ApiaCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApiaCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApiaCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apia"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApibCliCreate(request *ApibCliCreateRequest) (_result *ApibCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApibCliCreateResponse{}
	_body, _err := client.ApibCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApibCliCreateEx(request *ApibCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApibCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApibCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apib"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApicCliCreate(request *ApicCliCreateRequest) (_result *ApicCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApicCliCreateResponse{}
	_body, _err := client.ApicCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApicCliCreateEx(request *ApicCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApicCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApicCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apic"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApieCliCreate(request *ApieCliCreateRequest) (_result *ApieCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApieCliCreateResponse{}
	_body, _err := client.ApieCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口A
//
// Summary: cli创建测试接口A
func (client *Client) ApieCliCreateEx(request *ApieCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApieCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApieCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apie"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderaaa(request *CreateBusinessOrderaaaRequest) (_result *CreateBusinessOrderaaaResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderaaaResponse{}
	_body, _err := client.CreateBusinessOrderaaaEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderaaaEx(request *CreateBusinessOrderaaaRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderaaaResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderaaaResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderaaa.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderbbb(request *CreateBusinessOrderbbbRequest) (_result *CreateBusinessOrderbbbResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderbbbResponse{}
	_body, _err := client.CreateBusinessOrderbbbEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderbbbEx(request *CreateBusinessOrderbbbRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderbbbResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderbbbResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderbbb.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdereee(request *CreateBusinessOrdereeeRequest) (_result *CreateBusinessOrdereeeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrdereeeResponse{}
	_body, _err := client.CreateBusinessOrdereeeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdereeeEx(request *CreateBusinessOrdereeeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrdereeeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrdereeeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.ordereee.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderddd(request *CreateBusinessOrderdddRequest) (_result *CreateBusinessOrderdddResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderdddResponse{}
	_body, _err := client.CreateBusinessOrderdddEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderdddEx(request *CreateBusinessOrderdddRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderdddResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderdddResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderddd.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderabc(request *CreateBusinessOrderabcRequest) (_result *CreateBusinessOrderabcResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderabcResponse{}
	_body, _err := client.CreateBusinessOrderabcEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderabcEx(request *CreateBusinessOrderabcRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderabcResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderabcResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderabc.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderfff(request *CreateBusinessOrderfffRequest) (_result *CreateBusinessOrderfffResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderfffResponse{}
	_body, _err := client.CreateBusinessOrderfffEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderfffEx(request *CreateBusinessOrderfffRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderfffResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderfffResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderfff.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderggg(request *CreateBusinessOrdergggRequest) (_result *CreateBusinessOrdergggResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrdergggResponse{}
	_body, _err := client.CreateBusinessOrdergggEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdergggEx(request *CreateBusinessOrdergggRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrdergggResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrdergggResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderggg.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderh(request *CreateBusinessOrderhRequest) (_result *CreateBusinessOrderhResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderhResponse{}
	_body, _err := client.CreateBusinessOrderhEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderhEx(request *CreateBusinessOrderhRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderhResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderhResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderh.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderi(request *CreateBusinessOrderiRequest) (_result *CreateBusinessOrderiResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderiResponse{}
	_body, _err := client.CreateBusinessOrderiEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderiEx(request *CreateBusinessOrderiRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderiResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderiResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderi.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderj(request *CreateBusinessOrderjRequest) (_result *CreateBusinessOrderjResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderjResponse{}
	_body, _err := client.CreateBusinessOrderjEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderjEx(request *CreateBusinessOrderjRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderjResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderjResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderj.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderk(request *CreateBusinessOrderkRequest) (_result *CreateBusinessOrderkResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderkResponse{}
	_body, _err := client.CreateBusinessOrderkEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderkEx(request *CreateBusinessOrderkRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderkResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderkResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderk.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderl(request *CreateBusinessOrderlRequest) (_result *CreateBusinessOrderlResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderlResponse{}
	_body, _err := client.CreateBusinessOrderlEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderlEx(request *CreateBusinessOrderlRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderlResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderlResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderl.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdero(request *CreateBusinessOrderoRequest) (_result *CreateBusinessOrderoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderoResponse{}
	_body, _err := client.CreateBusinessOrderoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderoEx(request *CreateBusinessOrderoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.ordero.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderr(request *CreateBusinessOrderrRequest) (_result *CreateBusinessOrderrResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderrResponse{}
	_body, _err := client.CreateBusinessOrderrEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderrEx(request *CreateBusinessOrderrRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderrResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderrResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderr.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrders(request *CreateBusinessOrdersRequest) (_result *CreateBusinessOrdersResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrdersResponse{}
	_body, _err := client.CreateBusinessOrdersEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdersEx(request *CreateBusinessOrdersRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrdersResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrdersResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orders.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdert(request *CreateBusinessOrdertRequest) (_result *CreateBusinessOrdertResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrdertResponse{}
	_body, _err := client.CreateBusinessOrdertEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdertEx(request *CreateBusinessOrdertRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrdertResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrdertResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.ordert.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderu(request *CreateBusinessOrderuRequest) (_result *CreateBusinessOrderuResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderuResponse{}
	_body, _err := client.CreateBusinessOrderuEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderuEx(request *CreateBusinessOrderuRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderuResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderuResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderu.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderv(request *CreateBusinessOrdervRequest) (_result *CreateBusinessOrdervResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrdervResponse{}
	_body, _err := client.CreateBusinessOrdervEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdervEx(request *CreateBusinessOrdervRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrdervResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrdervResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderv.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderw(request *CreateBusinessOrderwRequest) (_result *CreateBusinessOrderwResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderwResponse{}
	_body, _err := client.CreateBusinessOrderwEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderwEx(request *CreateBusinessOrderwRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderwResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderwResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.orderw.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrdery(request *CreateBusinessOrderyRequest) (_result *CreateBusinessOrderyResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateBusinessOrderyResponse{}
	_body, _err := client.CreateBusinessOrderyEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreateBusinessOrderyEx(request *CreateBusinessOrderyRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateBusinessOrderyResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateBusinessOrderyResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.ordery.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreatezBusinessOrder(request *CreatezBusinessOrderRequest) (_result *CreatezBusinessOrderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreatezBusinessOrderResponse{}
	_body, _err := client.CreatezBusinessOrderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建订单
//
// Summary: 创建订单
func (client *Client) CreatezBusinessOrderEx(request *CreatezBusinessOrderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreatezBusinessOrderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreatezBusinessOrderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.business.order.createz"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口D
//
// Summary: cli创建测试接口D
func (client *Client) ApifCliCreate(request *ApifCliCreateRequest) (_result *ApifCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApifCliCreateResponse{}
	_body, _err := client.ApifCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口D
//
// Summary: cli创建测试接口D
func (client *Client) ApifCliCreateEx(request *ApifCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApifCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApifCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apif"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口G
//
// Summary: cli创建测试接口G
func (client *Client) ApigCliCreate(request *ApigCliCreateRequest) (_result *ApigCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApigCliCreateResponse{}
	_body, _err := client.ApigCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口G
//
// Summary: cli创建测试接口G
func (client *Client) ApigCliCreateEx(request *ApigCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApigCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApigCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apig"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口G
//
// Summary: cli创建测试接口G
func (client *Client) ApiCliCreate(request *ApiCliCreateRequest) (_result *ApiCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApiCliCreateResponse{}
	_body, _err := client.ApiCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口G
//
// Summary: cli创建测试接口G
func (client *Client) ApiCliCreateEx(request *ApiCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApiCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApiCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.api"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口h
//
// Summary: cli创建测试接口h
func (client *Client) ApihCliCreate(request *ApihCliCreateRequest) (_result *ApihCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApihCliCreateResponse{}
	_body, _err := client.ApihCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口h
//
// Summary: cli创建测试接口h
func (client *Client) ApihCliCreateEx(request *ApihCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApihCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApihCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apih"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口i
//
// Summary: cli创建测试接口i
func (client *Client) ApiiCliCreate(request *ApiiCliCreateRequest) (_result *ApiiCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApiiCliCreateResponse{}
	_body, _err := client.ApiiCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口i
//
// Summary: cli创建测试接口i
func (client *Client) ApiiCliCreateEx(request *ApiiCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApiiCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApiiCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apii"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口j
//
// Summary: cli创建测试接口j
func (client *Client) ApijCliCreate(request *ApijCliCreateRequest) (_result *ApijCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApijCliCreateResponse{}
	_body, _err := client.ApijCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口j
//
// Summary: cli创建测试接口j
func (client *Client) ApijCliCreateEx(request *ApijCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApijCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApijCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apij"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口K
//
// Summary: cli创建测试接口K
func (client *Client) ApikCliCreate(request *ApikCliCreateRequest) (_result *ApikCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApikCliCreateResponse{}
	_body, _err := client.ApikCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口K
//
// Summary: cli创建测试接口K
func (client *Client) ApikCliCreateEx(request *ApikCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApikCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApikCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apik"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口L
//
// Summary: cli创建测试接口L
func (client *Client) ApilCliCreate(request *ApilCliCreateRequest) (_result *ApilCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApilCliCreateResponse{}
	_body, _err := client.ApilCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口L
//
// Summary: cli创建测试接口L
func (client *Client) ApilCliCreateEx(request *ApilCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApilCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApilCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apil"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口M
//
// Summary: cli创建测试接口M
func (client *Client) ApimCliCreate(request *ApimCliCreateRequest) (_result *ApimCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApimCliCreateResponse{}
	_body, _err := client.ApimCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口M
//
// Summary: cli创建测试接口M
func (client *Client) ApimCliCreateEx(request *ApimCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApimCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApimCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apim"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口N
//
// Summary: cli创建测试接口N
func (client *Client) ApinCliCreate(request *ApinCliCreateRequest) (_result *ApinCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApinCliCreateResponse{}
	_body, _err := client.ApinCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口N
//
// Summary: cli创建测试接口N
func (client *Client) ApinCliCreateEx(request *ApinCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApinCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApinCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apin"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口O
//
// Summary: cli创建测试接口O
func (client *Client) ApioCliCreate(request *ApioCliCreateRequest) (_result *ApioCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApioCliCreateResponse{}
	_body, _err := client.ApioCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建测试接口O
//
// Summary: cli创建测试接口O
func (client *Client) ApioCliCreateEx(request *ApioCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApioCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApioCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.cli.create.apio"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: test
//
// Summary: test
func (client *Client) ApiaManualCreate(request *ApiaManualCreateRequest) (_result *ApiaManualCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApiaManualCreateResponse{}
	_body, _err := client.ApiaManualCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: test
//
// Summary: test
func (client *Client) ApiaManualCreateEx(request *ApiaManualCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApiaManualCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApiaManualCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.manual.create.apia"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 0811创建接口
//
// Summary: 0811创建接口
func (client *Client) CreateJzqCli(request *CreateJzqCliRequest) (_result *CreateJzqCliResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateJzqCliResponse{}
	_body, _err := client.CreateJzqCliEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 0811创建接口
//
// Summary: 0811创建接口
func (client *Client) CreateJzqCliEx(request *CreateJzqCliRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateJzqCliResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateJzqCliResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.jzq.cli.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: cli创建接口
//
// Summary: cli创建接口
func (client *Client) ApiJzqCliCreate(request *ApiJzqCliCreateRequest) (_result *ApiJzqCliCreateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApiJzqCliCreateResponse{}
	_body, _err := client.ApiJzqCliCreateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: cli创建接口
//
// Summary: cli创建接口
func (client *Client) ApiJzqCliCreateEx(request *ApiJzqCliCreateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApiJzqCliCreateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApiJzqCliCreateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.jzq.cli.create.api"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: aaa
//
// Summary: aaa
func (client *Client) AsdasAsdwDfdsf(request *AsdasAsdwDfdsfRequest) (_result *AsdasAsdwDfdsfResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AsdasAsdwDfdsfResponse{}
	_body, _err := client.AsdasAsdwDfdsfEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: aaa
//
// Summary: aaa
func (client *Client) AsdasAsdwDfdsfEx(request *AsdasAsdwDfdsfRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AsdasAsdwDfdsfResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AsdasAsdwDfdsfResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.cliproduct.asdw.dfdsf.asdas"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

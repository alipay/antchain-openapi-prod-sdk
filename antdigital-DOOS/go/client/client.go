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

// test
type TestParamC struct {
	// string_param
	// example:
	//
	// string_param
	StringParam *string `json:"string_param,omitempty" xml:"string_param,omitempty"`
	// number_param
	// example:
	//
	// 1
	NumberParam *int64 `json:"number_param,omitempty" xml:"number_param,omitempty"`
	// boolean_param
	// example:
	//
	// true, false
	BooleanParam *bool `json:"boolean_param,omitempty" xml:"boolean_param,omitempty"`
	// date_param
	// example:
	//
	// 2018-10-10T10:10:00Z
	DateParam *string `json:"date_param,omitempty" xml:"date_param,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// string
	ArrayParam []*string `json:"array_param,omitempty" xml:"array_param,omitempty" type:"Repeated"`
}

func (s TestParamC) String() string {
	return tea.Prettify(s)
}

func (s TestParamC) GoString() string {
	return s.String()
}

func (s *TestParamC) SetStringParam(v string) *TestParamC {
	s.StringParam = &v
	return s
}

func (s *TestParamC) SetNumberParam(v int64) *TestParamC {
	s.NumberParam = &v
	return s
}

func (s *TestParamC) SetBooleanParam(v bool) *TestParamC {
	s.BooleanParam = &v
	return s
}

func (s *TestParamC) SetDateParam(v string) *TestParamC {
	s.DateParam = &v
	return s
}

func (s *TestParamC) SetArrayParam(v []*string) *TestParamC {
	s.ArrayParam = v
	return s
}

// test for edit
type TestParamB struct {
	// string_param
	// example:
	//
	// string_param
	StringParam *string `json:"string_param,omitempty" xml:"string_param,omitempty"`
	// number_param
	// example:
	//
	// 1
	NumberParam *int64 `json:"number_param,omitempty" xml:"number_param,omitempty"`
	// boolean_param
	// example:
	//
	// true, false
	BooleanParam *bool `json:"boolean_param,omitempty" xml:"boolean_param,omitempty"`
	// date_param
	// example:
	//
	// 2018-10-10T10:10:00Z
	DateParam *string `json:"date_param,omitempty" xml:"date_param,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// struct_param
	StructParam *TestParamC `json:"struct_param,omitempty" xml:"struct_param,omitempty" require:"true"`
	// aa
	// example:
	//
	// 3000
	StructListB *TestParamC `json:"struct_list_b,omitempty" xml:"struct_list_b,omitempty"`
}

func (s TestParamB) String() string {
	return tea.Prettify(s)
}

func (s TestParamB) GoString() string {
	return s.String()
}

func (s *TestParamB) SetStringParam(v string) *TestParamB {
	s.StringParam = &v
	return s
}

func (s *TestParamB) SetNumberParam(v int64) *TestParamB {
	s.NumberParam = &v
	return s
}

func (s *TestParamB) SetBooleanParam(v bool) *TestParamB {
	s.BooleanParam = &v
	return s
}

func (s *TestParamB) SetDateParam(v string) *TestParamB {
	s.DateParam = &v
	return s
}

func (s *TestParamB) SetStructParam(v *TestParamC) *TestParamB {
	s.StructParam = v
	return s
}

func (s *TestParamB) SetStructListB(v *TestParamC) *TestParamB {
	s.StructListB = v
	return s
}

// 返回结果测试类-11
type ResultTest struct {
	// 姓名
	// example:
	//
	// 张三
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ResultTest) String() string {
	return tea.Prettify(s)
}

func (s ResultTest) GoString() string {
	return s.String()
}

func (s *ResultTest) SetName(v string) *ResultTest {
	s.Name = &v
	return s
}

// test for edit
type TestParamA struct {
	// string_param
	// example:
	//
	// string_param
	StringParam *string `json:"string_param,omitempty" xml:"string_param,omitempty"`
	// number_param
	// example:
	//
	// 1
	NumberParam *int64 `json:"number_param,omitempty" xml:"number_param,omitempty"`
	// boolean_param
	// example:
	//
	// true, false
	BooleanParam *bool `json:"boolean_param,omitempty" xml:"boolean_param,omitempty"`
	// date_param
	// example:
	//
	// 2018-10-10T10:10:00Z
	DateParam *string `json:"date_param,omitempty" xml:"date_param,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// struct_parama
	StructParama *TestParamB `json:"struct_parama,omitempty" xml:"struct_parama,omitempty" require:"true"`
	// 结构体列表a
	// example:
	//
	// undefined
	StructListA []*TestParamB `json:"struct_list_a,omitempty" xml:"struct_list_a,omitempty" type:"Repeated"`
}

func (s TestParamA) String() string {
	return tea.Prettify(s)
}

func (s TestParamA) GoString() string {
	return s.String()
}

func (s *TestParamA) SetStringParam(v string) *TestParamA {
	s.StringParam = &v
	return s
}

func (s *TestParamA) SetNumberParam(v int64) *TestParamA {
	s.NumberParam = &v
	return s
}

func (s *TestParamA) SetBooleanParam(v bool) *TestParamA {
	s.BooleanParam = &v
	return s
}

func (s *TestParamA) SetDateParam(v string) *TestParamA {
	s.DateParam = &v
	return s
}

func (s *TestParamA) SetStructParama(v *TestParamB) *TestParamA {
	s.StructParama = v
	return s
}

func (s *TestParamA) SetStructListA(v []*TestParamB) *TestParamA {
	s.StructListA = v
	return s
}

// 测试11-22
type TestParams struct {
	// a
	// example:
	//
	// undefined
	Parameter *TestParamA `json:"parameter,omitempty" xml:"parameter,omitempty"`
	// string
	// example:
	//
	// string
	String_ *string `json:"string,omitempty" xml:"string,omitempty"`
}

func (s TestParams) String() string {
	return tea.Prettify(s)
}

func (s TestParams) GoString() string {
	return s.String()
}

func (s *TestParams) SetParameter(v *TestParamA) *TestParams {
	s.Parameter = v
	return s
}

func (s *TestParams) SetString_(v string) *TestParams {
	s.String_ = &v
	return s
}

// aa
type OrderA struct {
	// aa
	// example:
	//
	// a
	Aaa *string `json:"aaa,omitempty" xml:"aaa,omitempty"`
}

func (s OrderA) String() string {
	return tea.Prettify(s)
}

func (s OrderA) GoString() string {
	return s.String()
}

func (s *OrderA) SetAaa(v string) *OrderA {
	s.Aaa = &v
	return s
}

// mcp验证使用结构体
type McpTestStruct struct {
	// string入参
	// example:
	//
	// string入参
	StructString *string `json:"struct_string,omitempty" xml:"struct_string,omitempty" require:"true"`
	// number入参
	// example:
	//
	// 100
	StructNumber *int64 `json:"struct_number,omitempty" xml:"struct_number,omitempty" require:"true"`
	// boolean入参
	// example:
	//
	// true
	StructBoolean *bool `json:"struct_boolean,omitempty" xml:"struct_boolean,omitempty" require:"true"`
	// date入参
	// example:
	//
	// 2026-09-16 10:00:00
	StructDate *string `json:"struct_date,omitempty" xml:"struct_date,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// list_string入参
	// example:
	//
	// ["VIP","新用户"]
	StructList []*string `json:"struct_list,omitempty" xml:"struct_list,omitempty" require:"true" type:"Repeated"`
	// struct入参
	// example:
	//
	// undefined
	StructStruct *ResultTest `json:"struct_struct,omitempty" xml:"struct_struct,omitempty" require:"true"`
}

func (s McpTestStruct) String() string {
	return tea.Prettify(s)
}

func (s McpTestStruct) GoString() string {
	return s.String()
}

func (s *McpTestStruct) SetStructString(v string) *McpTestStruct {
	s.StructString = &v
	return s
}

func (s *McpTestStruct) SetStructNumber(v int64) *McpTestStruct {
	s.StructNumber = &v
	return s
}

func (s *McpTestStruct) SetStructBoolean(v bool) *McpTestStruct {
	s.StructBoolean = &v
	return s
}

func (s *McpTestStruct) SetStructDate(v string) *McpTestStruct {
	s.StructDate = &v
	return s
}

func (s *McpTestStruct) SetStructList(v []*string) *McpTestStruct {
	s.StructList = v
	return s
}

func (s *McpTestStruct) SetStructStruct(v *ResultTest) *McpTestStruct {
	s.StructStruct = v
	return s
}

// aaa
type CreateStructA struct {
	// 超时时间
	// example:
	//
	// 3000
	Timeouta *string `json:"timeouta,omitempty" xml:"timeouta,omitempty"`
}

func (s CreateStructA) String() string {
	return tea.Prettify(s)
}

func (s CreateStructA) GoString() string {
	return s.String()
}

func (s *CreateStructA) SetTimeouta(v string) *CreateStructA {
	s.Timeouta = &v
	return s
}

// InitPack
type InitPack struct {
	// 2022-11-07 14:48
	// example:
	//
	// 2022-11-07 14:48
	Time *string `json:"time,omitempty" xml:"time,omitempty"`
	// wanyi
	// example:
	//
	// wanyi
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// 1
	// example:
	//
	// 1
	Count *int64 `json:"count,omitempty" xml:"count,omitempty"`
}

func (s InitPack) String() string {
	return tea.Prettify(s)
}

func (s InitPack) GoString() string {
	return s.String()
}

func (s *InitPack) SetTime(v string) *InitPack {
	s.Time = &v
	return s
}

func (s *InitPack) SetOperator(v string) *InitPack {
	s.Operator = &v
	return s
}

func (s *InitPack) SetCount(v int64) *InitPack {
	s.Count = &v
	return s
}

// a
type SumBean struct {
	// 1
	// example:
	//
	// 1
	A *int64 `json:"a,omitempty" xml:"a,omitempty"`
}

func (s SumBean) String() string {
	return tea.Prettify(s)
}

func (s SumBean) GoString() string {
	return s.String()
}

func (s *SumBean) SetA(v int64) *SumBean {
	s.A = &v
	return s
}

// a
type TestDemo struct {
	// a
	// example:
	//
	// a
	Timeout *string `json:"timeout,omitempty" xml:"timeout,omitempty"`
}

func (s TestDemo) String() string {
	return tea.Prettify(s)
}

func (s TestDemo) GoString() string {
	return s.String()
}

func (s *TestDemo) SetTimeout(v string) *TestDemo {
	s.Timeout = &v
	return s
}

// Demo类1
type DemoClass struct {
	// 字符串测试
	// example:
	//
	// some string
	SomeString *string `json:"some_string,omitempty" xml:"some_string,omitempty" require:"true"`
	// 日期测试
	// example:
	//
	// 3
	SomeDate *string `json:"some_date,omitempty" xml:"some_date,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// Boolean测试
	// example:
	//
	// true
	SomeBoolean *bool `json:"some_boolean,omitempty" xml:"some_boolean,omitempty" require:"true"`
	// 整数测试
	// example:
	//
	// 3
	SomeInt *int64 `json:"some_int,omitempty" xml:"some_int,omitempty" require:"true" maximum:"2000" minimum:"1"`
	// 列表测试
	SomeList []*string `json:"some_list,omitempty" xml:"some_list,omitempty" require:"true" type:"Repeated"`
}

func (s DemoClass) String() string {
	return tea.Prettify(s)
}

func (s DemoClass) GoString() string {
	return s.String()
}

func (s *DemoClass) SetSomeString(v string) *DemoClass {
	s.SomeString = &v
	return s
}

func (s *DemoClass) SetSomeDate(v string) *DemoClass {
	s.SomeDate = &v
	return s
}

func (s *DemoClass) SetSomeBoolean(v bool) *DemoClass {
	s.SomeBoolean = &v
	return s
}

func (s *DemoClass) SetSomeInt(v int64) *DemoClass {
	s.SomeInt = &v
	return s
}

func (s *DemoClass) SetSomeList(v []*string) *DemoClass {
	s.SomeList = v
	return s
}

// DEMOSDK结构体A·edit for test18
type DemosdkStructA struct {
	// 【公司名称】
	// example:
	//
	// xx公司
	CompanyName *string `json:"company_name,omitempty" xml:"company_name,omitempty"`
	// 【业务类型】
	// example:
	//
	// 运营
	ProductMainClass *string `json:"product_main_class,omitempty" xml:"product_main_class,omitempty"`
	// 【公司地址】
	// example:
	//
	// xx市xx区
	CompanyAddress *string `json:"company_address,omitempty" xml:"company_address,omitempty"`
	// 【联系人】
	// example:
	//
	// 张三
	ContactName *string `json:"contact_name,omitempty" xml:"contact_name,omitempty"`
	// 【联系人手机号】
	// example:
	//
	// 13688888888
	ContactMobile *string `json:"contact_mobile,omitempty" xml:"contact_mobile,omitempty"`
}

func (s DemosdkStructA) String() string {
	return tea.Prettify(s)
}

func (s DemosdkStructA) GoString() string {
	return s.String()
}

func (s *DemosdkStructA) SetCompanyName(v string) *DemosdkStructA {
	s.CompanyName = &v
	return s
}

func (s *DemosdkStructA) SetProductMainClass(v string) *DemosdkStructA {
	s.ProductMainClass = &v
	return s
}

func (s *DemosdkStructA) SetCompanyAddress(v string) *DemosdkStructA {
	s.CompanyAddress = &v
	return s
}

func (s *DemosdkStructA) SetContactName(v string) *DemosdkStructA {
	s.ContactName = &v
	return s
}

func (s *DemosdkStructA) SetContactMobile(v string) *DemosdkStructA {
	s.ContactMobile = &v
	return s
}

type AsdAntchainDemosdkAsdwDdfRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
}

func (s AsdAntchainDemosdkAsdwDdfRequest) String() string {
	return tea.Prettify(s)
}

func (s AsdAntchainDemosdkAsdwDdfRequest) GoString() string {
	return s.String()
}

func (s *AsdAntchainDemosdkAsdwDdfRequest) SetAuthToken(v string) *AsdAntchainDemosdkAsdwDdfRequest {
	s.AuthToken = &v
	return s
}

func (s *AsdAntchainDemosdkAsdwDdfRequest) SetProductInstanceId(v string) *AsdAntchainDemosdkAsdwDdfRequest {
	s.ProductInstanceId = &v
	return s
}

type AsdAntchainDemosdkAsdwDdfResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s AsdAntchainDemosdkAsdwDdfResponse) String() string {
	return tea.Prettify(s)
}

func (s AsdAntchainDemosdkAsdwDdfResponse) GoString() string {
	return s.String()
}

func (s *AsdAntchainDemosdkAsdwDdfResponse) SetReqMsgId(v string) *AsdAntchainDemosdkAsdwDdfResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AsdAntchainDemosdkAsdwDdfResponse) SetResultCode(v string) *AsdAntchainDemosdkAsdwDdfResponse {
	s.ResultCode = &v
	return s
}

func (s *AsdAntchainDemosdkAsdwDdfResponse) SetResultMsg(v string) *AsdAntchainDemosdkAsdwDdfResponse {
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
				"sdk_version":      tea.String("1.0.1"),
				"_prod_code":       tea.String("DOOS"),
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
// Description: aaa
//
// Summary: aaa
func (client *Client) AsdAntchainDemosdkAsdwDdf(request *AsdAntchainDemosdkAsdwDdfRequest) (_result *AsdAntchainDemosdkAsdwDdfResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AsdAntchainDemosdkAsdwDdfResponse{}
	_body, _err := client.AsdAntchainDemosdkAsdwDdfEx(request, headers, runtime)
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
func (client *Client) AsdAntchainDemosdkAsdwDdfEx(request *AsdAntchainDemosdkAsdwDdfRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AsdAntchainDemosdkAsdwDdfResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AsdAntchainDemosdkAsdwDdfResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.demosdk.asdw.ddf.asd"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

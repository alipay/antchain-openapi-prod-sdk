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

// 文件信息
type FileInfo struct {
	// 文件名称
	// example:
	//
	// asasd.jpg
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// 文件key
	// example:
	//
	// adadqweqw12sads1
	FileKey *string `json:"file_key,omitempty" xml:"file_key,omitempty" require:"true"`
}

func (s FileInfo) String() string {
	return tea.Prettify(s)
}

func (s FileInfo) GoString() string {
	return s.String()
}

func (s *FileInfo) SetFileName(v string) *FileInfo {
	s.FileName = &v
	return s
}

func (s *FileInfo) SetFileKey(v string) *FileInfo {
	s.FileKey = &v
	return s
}

// 单期明细
type SingleTermDetail struct {
	// 期数
	// example:
	//
	// 1
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" require:"true" minimum:"1"`
	// 支付金额
	// example:
	//
	// 1
	PayAmount *int64 `json:"pay_amount,omitempty" xml:"pay_amount,omitempty" require:"true" minimum:"1"`
}

func (s SingleTermDetail) String() string {
	return tea.Prettify(s)
}

func (s SingleTermDetail) GoString() string {
	return s.String()
}

func (s *SingleTermDetail) SetPeriodNum(v int64) *SingleTermDetail {
	s.PeriodNum = &v
	return s
}

func (s *SingleTermDetail) SetPayAmount(v int64) *SingleTermDetail {
	s.PayAmount = &v
	return s
}

// 站点信息
type SiteInfo struct {
	// 小程序id
	// example:
	//
	// 123456789
	TinyAppId *string `json:"tiny_app_id,omitempty" xml:"tiny_app_id,omitempty"`
	// 站点名称
	// example:
	//
	// 站点名称
	SiteName *string `json:"site_name,omitempty" xml:"site_name,omitempty"`
	//
	// 截图照片
	// example:
	//
	// c6c0c7a1-b9d5-4e5d-b9d4-9eed39f00e65.jpg
	ScreenshotFile *FileInfo `json:"screenshot_file,omitempty" xml:"screenshot_file,omitempty"`
	// 站点地址
	// example:
	//
	// https://open.alipay.com
	SiteUrl *string `json:"site_url,omitempty" xml:"site_url,omitempty"`
	// 站点类型
	// 网站: 01
	// APP: 02
	// 服务窗: 03
	// 公众号: 04
	// 其他: 05
	// 支付宝小程序: 06
	// 手机网站/H5: 07
	// example:
	//
	// 02
	SiteType *string `json:"site_type,omitempty" xml:"site_type,omitempty"`
}

func (s SiteInfo) String() string {
	return tea.Prettify(s)
}

func (s SiteInfo) GoString() string {
	return s.String()
}

func (s *SiteInfo) SetTinyAppId(v string) *SiteInfo {
	s.TinyAppId = &v
	return s
}

func (s *SiteInfo) SetSiteName(v string) *SiteInfo {
	s.SiteName = &v
	return s
}

func (s *SiteInfo) SetScreenshotFile(v *FileInfo) *SiteInfo {
	s.ScreenshotFile = v
	return s
}

func (s *SiteInfo) SetSiteUrl(v string) *SiteInfo {
	s.SiteUrl = &v
	return s
}

func (s *SiteInfo) SetSiteType(v string) *SiteInfo {
	s.SiteType = &v
	return s
}

// 公司信息
type CompanyInfo struct {
	// 营业执照文件信息
	BusinessLicenseFile *FileInfo `json:"business_license_file,omitempty" xml:"business_license_file,omitempty" require:"true"`
	// 证件是否长期有效
	// true：长期，false：非长期
	// payChannel =JDPAY必填
	// example:
	//
	// true, false
	BusinessLicenseCertExpireFlag *bool `json:"business_license_cert_expire_flag,omitempty" xml:"business_license_cert_expire_flag,omitempty"`
	// 证件有效期开始日期(payChannel =JDPAY)
	// 1.certExpireFlag=false时必填，时间格式:yyyy-MM-dd
	// 2. 商户为企业个体户时，无论certExpireFlag是否长期，该字段均必填
	// example:
	//
	// 2024-10-17
	BusinessLicenseCertEffectDate *string `json:"business_license_cert_effect_date,omitempty" xml:"business_license_cert_effect_date,omitempty"`
	// 证件有效期结束日期（payChannel =JDPAY选填参数）
	// certExpireFlag为false必填，时间格式：yyyy-MM-dd
	// example:
	//
	// 2024-10-17
	BusinessLicenseCertExpireDate *string `json:"business_license_cert_expire_date,omitempty" xml:"business_license_cert_expire_date,omitempty"`
	// 业务类型 枚举
	// example:
	//
	// 业务类型
	ProductMainClass *string `json:"product_main_class,omitempty" xml:"product_main_class,omitempty" require:"true"`
	// 公司名称
	// example:
	//
	// xx公司
	CompanyName *string `json:"company_name,omitempty" xml:"company_name,omitempty" require:"true"`
	// 公司别名
	// example:
	//
	// 公司别名
	CompanyAliasName *string `json:"company_alias_name,omitempty" xml:"company_alias_name,omitempty" require:"true"`
	// 公司数科租户id
	// example:
	//
	// ASSDDDAS
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 统一社会信用代码
	// example:
	//
	// 9121asd231231231231
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户类型： 01：企业；07：个体工商户
	// 默认不填为01
	// example:
	//
	// 01
	MerchantType *string `json:"merchant_type,omitempty" xml:"merchant_type,omitempty"`
	// 公司联系电话
	// example:
	//
	// 1231xx2322
	CompanyMobile *string `json:"company_mobile,omitempty" xml:"company_mobile,omitempty"`
	// 公司联系地址
	// example:
	//
	// xx市xx区
	CompanyAddress *string `json:"company_address,omitempty" xml:"company_address,omitempty"`
	// 联系人姓名
	// example:
	//
	// 李xx
	ContactName *string `json:"contact_name,omitempty" xml:"contact_name,omitempty" require:"true"`
	// 联系人手机号码
	// example:
	//
	// 132xx2312312
	ContactMobile *string `json:"contact_mobile,omitempty" xml:"contact_mobile,omitempty" require:"true"`
	// 联系地址-省份code(payChannel =JDPAY必填)
	// example:
	//
	// 430000
	ContactAddressProvinceCode *string `json:"contact_address_province_code,omitempty" xml:"contact_address_province_code,omitempty"`
	// 联系地址-省份名称（payChannel =JDPAY必填）
	// example:
	//
	// 浙江省
	ContactAddressProvinceName *string `json:"contact_address_province_name,omitempty" xml:"contact_address_province_name,omitempty"`
	// 联系地址-市code（payChannel =JDPAY必填）
	//
	// example:
	//
	// 403100
	ContactAddressCityCode *string `json:"contact_address_city_code,omitempty" xml:"contact_address_city_code,omitempty"`
	// 联系人地址-市名称（payChannel =JDPAY必填）
	// example:
	//
	// 杭州市
	ContactAddressCityName *string `json:"contact_address_city_name,omitempty" xml:"contact_address_city_name,omitempty"`
	// 联系人详细地址（payChannel =JDPAY必填）
	// example:
	//
	// 杭州市余杭区xxx
	ContactAddressDetail *string `json:"contact_address_detail,omitempty" xml:"contact_address_detail,omitempty"`
	// 联系人邮箱（pay_channel=JDPAY必填）
	// example:
	//
	// 123123122134@163.com
	ContactEmail *string `json:"contact_email,omitempty" xml:"contact_email,omitempty"`
	// 绑定企业支付宝账号（pay_channel=ALIPAY必填）
	// example:
	//
	// 绑定企业支付宝账号
	BindAlipayNo *string `json:"bind_alipay_no,omitempty" xml:"bind_alipay_no,omitempty"`
	// 结算企业支付宝账号（pay_channel=ALIPAY必填）
	// example:
	//
	// 结算企业支付宝账号
	SettleAlipayNo *string `json:"settle_alipay_no,omitempty" xml:"settle_alipay_no,omitempty"`
	// 绑定支付宝uid（pay_channel=ALIPAY必填）
	// example:
	//
	// 绑定支付宝uid
	BindAlipayUid *string `json:"bind_alipay_uid,omitempty" xml:"bind_alipay_uid,omitempty"`
	// 经营范围
	// payChannel =JDPAY必填
	// example:
	//
	// 经营租赁等业务
	BusinessScope *string `json:"business_scope,omitempty" xml:"business_scope,omitempty"`
	// 开户许可证（payChannel =JDPAY必填）
	//
	BankOpeningLicenseFile *FileInfo `json:"bank_opening_license_file,omitempty" xml:"bank_opening_license_file,omitempty"`
	// 商户和租赁平台合作协议图片（pay_channel=JDPAY必填）
	//
	CooperationAgreementFile *FileInfo `json:"cooperation_agreement_file,omitempty" xml:"cooperation_agreement_file,omitempty"`
}

func (s CompanyInfo) String() string {
	return tea.Prettify(s)
}

func (s CompanyInfo) GoString() string {
	return s.String()
}

func (s *CompanyInfo) SetBusinessLicenseFile(v *FileInfo) *CompanyInfo {
	s.BusinessLicenseFile = v
	return s
}

func (s *CompanyInfo) SetBusinessLicenseCertExpireFlag(v bool) *CompanyInfo {
	s.BusinessLicenseCertExpireFlag = &v
	return s
}

func (s *CompanyInfo) SetBusinessLicenseCertEffectDate(v string) *CompanyInfo {
	s.BusinessLicenseCertEffectDate = &v
	return s
}

func (s *CompanyInfo) SetBusinessLicenseCertExpireDate(v string) *CompanyInfo {
	s.BusinessLicenseCertExpireDate = &v
	return s
}

func (s *CompanyInfo) SetProductMainClass(v string) *CompanyInfo {
	s.ProductMainClass = &v
	return s
}

func (s *CompanyInfo) SetCompanyName(v string) *CompanyInfo {
	s.CompanyName = &v
	return s
}

func (s *CompanyInfo) SetCompanyAliasName(v string) *CompanyInfo {
	s.CompanyAliasName = &v
	return s
}

func (s *CompanyInfo) SetTenantId(v string) *CompanyInfo {
	s.TenantId = &v
	return s
}

func (s *CompanyInfo) SetMerchantId(v string) *CompanyInfo {
	s.MerchantId = &v
	return s
}

func (s *CompanyInfo) SetMerchantType(v string) *CompanyInfo {
	s.MerchantType = &v
	return s
}

func (s *CompanyInfo) SetCompanyMobile(v string) *CompanyInfo {
	s.CompanyMobile = &v
	return s
}

func (s *CompanyInfo) SetCompanyAddress(v string) *CompanyInfo {
	s.CompanyAddress = &v
	return s
}

func (s *CompanyInfo) SetContactName(v string) *CompanyInfo {
	s.ContactName = &v
	return s
}

func (s *CompanyInfo) SetContactMobile(v string) *CompanyInfo {
	s.ContactMobile = &v
	return s
}

func (s *CompanyInfo) SetContactAddressProvinceCode(v string) *CompanyInfo {
	s.ContactAddressProvinceCode = &v
	return s
}

func (s *CompanyInfo) SetContactAddressProvinceName(v string) *CompanyInfo {
	s.ContactAddressProvinceName = &v
	return s
}

func (s *CompanyInfo) SetContactAddressCityCode(v string) *CompanyInfo {
	s.ContactAddressCityCode = &v
	return s
}

func (s *CompanyInfo) SetContactAddressCityName(v string) *CompanyInfo {
	s.ContactAddressCityName = &v
	return s
}

func (s *CompanyInfo) SetContactAddressDetail(v string) *CompanyInfo {
	s.ContactAddressDetail = &v
	return s
}

func (s *CompanyInfo) SetContactEmail(v string) *CompanyInfo {
	s.ContactEmail = &v
	return s
}

func (s *CompanyInfo) SetBindAlipayNo(v string) *CompanyInfo {
	s.BindAlipayNo = &v
	return s
}

func (s *CompanyInfo) SetSettleAlipayNo(v string) *CompanyInfo {
	s.SettleAlipayNo = &v
	return s
}

func (s *CompanyInfo) SetBindAlipayUid(v string) *CompanyInfo {
	s.BindAlipayUid = &v
	return s
}

func (s *CompanyInfo) SetBusinessScope(v string) *CompanyInfo {
	s.BusinessScope = &v
	return s
}

func (s *CompanyInfo) SetBankOpeningLicenseFile(v *FileInfo) *CompanyInfo {
	s.BankOpeningLicenseFile = v
	return s
}

func (s *CompanyInfo) SetCooperationAgreementFile(v *FileInfo) *CompanyInfo {
	s.CooperationAgreementFile = v
	return s
}

// 经营分账收入模型
type OperationDivideTransInModel struct {
	// 分账收入方支付宝用户id, 支付宝2088id
	// example:
	//
	// 2088****1
	TransInUserId *string `json:"trans_in_user_id,omitempty" xml:"trans_in_user_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 分账金额，单位为分
	//
	// example:
	//
	// 100
	DivideAmount *int64 `json:"divide_amount,omitempty" xml:"divide_amount,omitempty" require:"true" minimum:"1"`
	// 分账描述
	// example:
	//
	// 分账给经营商
	Desc *string `json:"desc,omitempty" xml:"desc,omitempty" maxLength:"64" minLength:"1"`
}

func (s OperationDivideTransInModel) String() string {
	return tea.Prettify(s)
}

func (s OperationDivideTransInModel) GoString() string {
	return s.String()
}

func (s *OperationDivideTransInModel) SetTransInUserId(v string) *OperationDivideTransInModel {
	s.TransInUserId = &v
	return s
}

func (s *OperationDivideTransInModel) SetDivideAmount(v int64) *OperationDivideTransInModel {
	s.DivideAmount = &v
	return s
}

func (s *OperationDivideTransInModel) SetDesc(v string) *OperationDivideTransInModel {
	s.Desc = &v
	return s
}

// 资产订单信息
type AssetPackageOrderInfo struct {
	// 订单id
	// example:
	//
	// 123
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 订单状态
	// example:
	//
	// 123
	Status *string `json:"status,omitempty" xml:"status,omitempty" require:"true"`
	// 出包原因
	// example:
	//
	// 123
	OutReason *string `json:"out_reason,omitempty" xml:"out_reason,omitempty"`
	// 订单用信额度
	// example:
	//
	// 123
	OrderCreditLine *int64 `json:"order_credit_line,omitempty" xml:"order_credit_line,omitempty"`
	// 商户应还款金额
	// example:
	//
	// 123
	OrderMerchantRepaymentMoney *int64 `json:"order_merchant_repayment_money,omitempty" xml:"order_merchant_repayment_money,omitempty"`
	// 订单分账起始账期
	// example:
	//
	// 123
	DivideStartTermIndex *int64 `json:"divide_start_term_index,omitempty" xml:"divide_start_term_index,omitempty"`
}

func (s AssetPackageOrderInfo) String() string {
	return tea.Prettify(s)
}

func (s AssetPackageOrderInfo) GoString() string {
	return s.String()
}

func (s *AssetPackageOrderInfo) SetOrderId(v string) *AssetPackageOrderInfo {
	s.OrderId = &v
	return s
}

func (s *AssetPackageOrderInfo) SetStatus(v string) *AssetPackageOrderInfo {
	s.Status = &v
	return s
}

func (s *AssetPackageOrderInfo) SetOutReason(v string) *AssetPackageOrderInfo {
	s.OutReason = &v
	return s
}

func (s *AssetPackageOrderInfo) SetOrderCreditLine(v int64) *AssetPackageOrderInfo {
	s.OrderCreditLine = &v
	return s
}

func (s *AssetPackageOrderInfo) SetOrderMerchantRepaymentMoney(v int64) *AssetPackageOrderInfo {
	s.OrderMerchantRepaymentMoney = &v
	return s
}

func (s *AssetPackageOrderInfo) SetDivideStartTermIndex(v int64) *AssetPackageOrderInfo {
	s.DivideStartTermIndex = &v
	return s
}

// 分账关系绑定收入方信息
type DivideBindingTransInInfo struct {
	// 分账方支付宝pid
	// example:
	//
	// 2088123456789
	AlipayPid *string `json:"alipay_pid,omitempty" xml:"alipay_pid,omitempty" require:"true"`
}

func (s DivideBindingTransInInfo) String() string {
	return tea.Prettify(s)
}

func (s DivideBindingTransInInfo) GoString() string {
	return s.String()
}

func (s *DivideBindingTransInInfo) SetAlipayPid(v string) *DivideBindingTransInInfo {
	s.AlipayPid = &v
	return s
}

// 京东进件商家结算信息
type MerchantSettleInfo struct {
	// 结算银行卡账号
	// example:
	//
	// 123123122134
	BankNum *string `json:"bank_num,omitempty" xml:"bank_num,omitempty" require:"true"`
	// 联行号
	// example:
	//
	// 123123122134
	BankCnap *string `json:"bank_cnap,omitempty" xml:"bank_cnap,omitempty" require:"true"`
	// 结算账户类型
	// merchant_type=01企业时：ENTERPRISE
	// 03:民办非企业：ENTERPRISE
	// 07个体工商户时：PERSON或 ENTERPRISE
	// example:
	//
	// ENTERPRISE
	BankAccountType *string `json:"bank_account_type,omitempty" xml:"bank_account_type,omitempty" require:"true"`
	// 支行名称
	// example:
	//
	// 招商银行上海支行
	BankBranchName *string `json:"bank_branch_name,omitempty" xml:"bank_branch_name,omitempty"`
	// 银行名称
	// example:
	//
	// 招商银行
	BankName *string `json:"bank_name,omitempty" xml:"bank_name,omitempty"`
}

func (s MerchantSettleInfo) String() string {
	return tea.Prettify(s)
}

func (s MerchantSettleInfo) GoString() string {
	return s.String()
}

func (s *MerchantSettleInfo) SetBankNum(v string) *MerchantSettleInfo {
	s.BankNum = &v
	return s
}

func (s *MerchantSettleInfo) SetBankCnap(v string) *MerchantSettleInfo {
	s.BankCnap = &v
	return s
}

func (s *MerchantSettleInfo) SetBankAccountType(v string) *MerchantSettleInfo {
	s.BankAccountType = &v
	return s
}

func (s *MerchantSettleInfo) SetBankBranchName(v string) *MerchantSettleInfo {
	s.BankBranchName = &v
	return s
}

func (s *MerchantSettleInfo) SetBankName(v string) *MerchantSettleInfo {
	s.BankName = &v
	return s
}

// 签署链接结果
type SignUrlResult struct {
	// 签署（长）链接
	// example:
	//
	// https://xxxx.com
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// 签署短链接
	// example:
	//
	// https://xxxx.com
	ShortUrl *string `json:"short_url,omitempty" xml:"short_url,omitempty"`
	// 签署链接提示信息
	// example:
	//
	// 签署链接创建成功
	SignMsg *string `json:"sign_msg,omitempty" xml:"sign_msg,omitempty"`
}

func (s SignUrlResult) String() string {
	return tea.Prettify(s)
}

func (s SignUrlResult) GoString() string {
	return s.String()
}

func (s *SignUrlResult) SetUrl(v string) *SignUrlResult {
	s.Url = &v
	return s
}

func (s *SignUrlResult) SetShortUrl(v string) *SignUrlResult {
	s.ShortUrl = &v
	return s
}

func (s *SignUrlResult) SetSignMsg(v string) *SignUrlResult {
	s.SignMsg = &v
	return s
}

// 模板详情
type TemplateInfo struct {
	// 模板id
	// example:
	//
	// T20240712134030001693
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	// 模板版本，不传取最新模板
	// example:
	//
	// 1
	TemplateVersion *int64 `json:"template_version,omitempty" xml:"template_version,omitempty"`
	// 模板参数，JSON格式，其中key对应模板中的名称，value对应其要渲染的值
	// example:
	//
	// {"模板key":"模板value"}
	TemplateArgs *string `json:"template_args,omitempty" xml:"template_args,omitempty"`
	// 模板所属商户id
	// example:
	//
	// 91310101MA1FPCXA3G
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
}

func (s TemplateInfo) String() string {
	return tea.Prettify(s)
}

func (s TemplateInfo) GoString() string {
	return s.String()
}

func (s *TemplateInfo) SetTemplateId(v string) *TemplateInfo {
	s.TemplateId = &v
	return s
}

func (s *TemplateInfo) SetTemplateVersion(v int64) *TemplateInfo {
	s.TemplateVersion = &v
	return s
}

func (s *TemplateInfo) SetTemplateArgs(v string) *TemplateInfo {
	s.TemplateArgs = &v
	return s
}

func (s *TemplateInfo) SetMerchantId(v string) *TemplateInfo {
	s.MerchantId = &v
	return s
}

// 公司信息修改
type CompanyInfoUpdate struct {
	// 营业执照文件信息
	BusinessLicenseFile *FileInfo `json:"business_license_file,omitempty" xml:"business_license_file,omitempty"`
	// 业务类型 枚举
	// example:
	//
	// 业务类型
	ProductMainClass *string `json:"product_main_class,omitempty" xml:"product_main_class,omitempty"`
	// 公司名称
	// example:
	//
	// xx公司
	CompanyName *string `json:"company_name,omitempty" xml:"company_name,omitempty"`
	// 公司别名
	// example:
	//
	// 公司别名
	CompanyAliasName *string `json:"company_alias_name,omitempty" xml:"company_alias_name,omitempty"`
	// 公司数科租户id
	// example:
	//
	// ASSDDDAS
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 公司联系电话
	// example:
	//
	// 1231xx2322
	CompanyMobile *string `json:"company_mobile,omitempty" xml:"company_mobile,omitempty"`
	// 公司联系地址
	// example:
	//
	// xx市xx区
	CompanyAddress *string `json:"company_address,omitempty" xml:"company_address,omitempty"`
	// 联系人姓名
	// example:
	//
	// 李xx
	ContactName *string `json:"contact_name,omitempty" xml:"contact_name,omitempty"`
	// 联系人手机号码
	// example:
	//
	// 132xx2312312
	ContactMobile *string `json:"contact_mobile,omitempty" xml:"contact_mobile,omitempty"`
	// 商户类型： 01：企业；07：个体工商户 默认不填为01
	// example:
	//
	// 01
	MerchantType *string `json:"merchant_type,omitempty" xml:"merchant_type,omitempty"`
}

func (s CompanyInfoUpdate) String() string {
	return tea.Prettify(s)
}

func (s CompanyInfoUpdate) GoString() string {
	return s.String()
}

func (s *CompanyInfoUpdate) SetBusinessLicenseFile(v *FileInfo) *CompanyInfoUpdate {
	s.BusinessLicenseFile = v
	return s
}

func (s *CompanyInfoUpdate) SetProductMainClass(v string) *CompanyInfoUpdate {
	s.ProductMainClass = &v
	return s
}

func (s *CompanyInfoUpdate) SetCompanyName(v string) *CompanyInfoUpdate {
	s.CompanyName = &v
	return s
}

func (s *CompanyInfoUpdate) SetCompanyAliasName(v string) *CompanyInfoUpdate {
	s.CompanyAliasName = &v
	return s
}

func (s *CompanyInfoUpdate) SetTenantId(v string) *CompanyInfoUpdate {
	s.TenantId = &v
	return s
}

func (s *CompanyInfoUpdate) SetCompanyMobile(v string) *CompanyInfoUpdate {
	s.CompanyMobile = &v
	return s
}

func (s *CompanyInfoUpdate) SetCompanyAddress(v string) *CompanyInfoUpdate {
	s.CompanyAddress = &v
	return s
}

func (s *CompanyInfoUpdate) SetContactName(v string) *CompanyInfoUpdate {
	s.ContactName = &v
	return s
}

func (s *CompanyInfoUpdate) SetContactMobile(v string) *CompanyInfoUpdate {
	s.ContactMobile = &v
	return s
}

func (s *CompanyInfoUpdate) SetMerchantType(v string) *CompanyInfoUpdate {
	s.MerchantType = &v
	return s
}

// 签署人账户
type SignAccount struct {
	// 公司统一社会信用代码（userType=ORGANIZATION必传）
	// example:
	//
	// 91310101MA1FPCXA3G
	CompanyId *string `json:"company_id,omitempty" xml:"company_id,omitempty"`
	// 公司角色（userType=ORGANIZATION必传） MERCHANT=商户;FINANCIER=资方
	// example:
	//
	// MERCHANT
	CompanyRole *string `json:"company_role,omitempty" xml:"company_role,omitempty"`
	// 用户姓名（userType=PERSON必传，需要RSA加密）
	// example:
	//
	// RSA(用户姓名)
	UserName *string `json:"user_name,omitempty" xml:"user_name,omitempty"`
	// 用户身份证号（userType=PERSON必传，需要RSA加密）
	// example:
	//
	// RSA(用户身份证号)
	UserIdNumber *string `json:"user_id_number,omitempty" xml:"user_id_number,omitempty"`
	// 签署人类型，PERSON=个人;ORGANIZATION=机构
	// example:
	//
	// PERSON
	UserType *string `json:"user_type,omitempty" xml:"user_type,omitempty" require:"true"`
	// 用户邮箱（userType=PERSON必传，需要RSA加密）
	// example:
	//
	// RSA(用户邮箱)
	UserEmail *string `json:"user_email,omitempty" xml:"user_email,omitempty"`
	// 用户手机号（userType=PERSON必传，需要RSA加密）
	// example:
	//
	// RSA(用户手机号)
	UserMobile *string `json:"user_mobile,omitempty" xml:"user_mobile,omitempty"`
	// 签署标签（对应模版配置中的tag）
	// example:
	//
	// jiafang
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty" require:"true"`
	// 是否获取签署链接
	// example:
	//
	// true, false
	GetSignUrl *bool `json:"get_sign_url,omitempty" xml:"get_sign_url,omitempty"`
}

func (s SignAccount) String() string {
	return tea.Prettify(s)
}

func (s SignAccount) GoString() string {
	return s.String()
}

func (s *SignAccount) SetCompanyId(v string) *SignAccount {
	s.CompanyId = &v
	return s
}

func (s *SignAccount) SetCompanyRole(v string) *SignAccount {
	s.CompanyRole = &v
	return s
}

func (s *SignAccount) SetUserName(v string) *SignAccount {
	s.UserName = &v
	return s
}

func (s *SignAccount) SetUserIdNumber(v string) *SignAccount {
	s.UserIdNumber = &v
	return s
}

func (s *SignAccount) SetUserType(v string) *SignAccount {
	s.UserType = &v
	return s
}

func (s *SignAccount) SetUserEmail(v string) *SignAccount {
	s.UserEmail = &v
	return s
}

func (s *SignAccount) SetUserMobile(v string) *SignAccount {
	s.UserMobile = &v
	return s
}

func (s *SignAccount) SetTag(v string) *SignAccount {
	s.Tag = &v
	return s
}

func (s *SignAccount) SetGetSignUrl(v bool) *SignAccount {
	s.GetSignUrl = &v
	return s
}

// 用信订单信息
type CreditUtilizationOrder struct {
	// 123
	// example:
	//
	// 123
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"6"`
	// 订单用信额度，单位为分
	// example:
	//
	// 100
	OrderCreditLine *int64 `json:"order_credit_line,omitempty" xml:"order_credit_line,omitempty" require:"true" minimum:"1"`
	// 订单商户应还金额，单位为分
	// example:
	//
	// 100
	OrderMerchantRepaymentMoney *int64 `json:"order_merchant_repayment_money,omitempty" xml:"order_merchant_repayment_money,omitempty" require:"true" minimum:"1"`
	// 分账起始日期
	// example:
	//
	// 1
	DivideStartTermIndex *int64 `json:"divide_start_term_index,omitempty" xml:"divide_start_term_index,omitempty" require:"true" minimum:"1"`
}

func (s CreditUtilizationOrder) String() string {
	return tea.Prettify(s)
}

func (s CreditUtilizationOrder) GoString() string {
	return s.String()
}

func (s *CreditUtilizationOrder) SetOrderId(v string) *CreditUtilizationOrder {
	s.OrderId = &v
	return s
}

func (s *CreditUtilizationOrder) SetOrderCreditLine(v int64) *CreditUtilizationOrder {
	s.OrderCreditLine = &v
	return s
}

func (s *CreditUtilizationOrder) SetOrderMerchantRepaymentMoney(v int64) *CreditUtilizationOrder {
	s.OrderMerchantRepaymentMoney = &v
	return s
}

func (s *CreditUtilizationOrder) SetDivideStartTermIndex(v int64) *CreditUtilizationOrder {
	s.DivideStartTermIndex = &v
	return s
}

// 商户控股信息（京东商户进件）
type MerchantHoldingInfo struct {
	// 控股类型名称
	// 企业股东:ENTERPRISE_SHAREHOLDER
	// 个人股东:PERSONAL_SHAREHOLDER
	// example:
	//
	// ENTERPRISE_SHAREHOLDER
	HoldingTypeName *string `json:"holding_type_name,omitempty" xml:"holding_type_name,omitempty" require:"true"`
	// 控股公司名称
	// example:
	//
	// xxx公司
	HoldingCompany *string `json:"holding_company,omitempty" xml:"holding_company,omitempty" require:"true"`
	// 证件号码
	// example:
	//
	// 91301010101010101A
	CertificateNumber *string `json:"certificate_number,omitempty" xml:"certificate_number,omitempty" require:"true"`
	// 证件是否长期有效
	// 长期true，
	// 否则false
	// example:
	//
	// true, false
	LongDate *bool `json:"long_date,omitempty" xml:"long_date,omitempty" require:"true"`
	// 失效时间
	// 商户控股信息longdate为true 时，可为空 ，格式YYYY-MM-DD
	// example:
	//
	// 2022-10-10
	ExpireDate *string `json:"expire_date,omitempty" xml:"expire_date,omitempty"`
}

func (s MerchantHoldingInfo) String() string {
	return tea.Prettify(s)
}

func (s MerchantHoldingInfo) GoString() string {
	return s.String()
}

func (s *MerchantHoldingInfo) SetHoldingTypeName(v string) *MerchantHoldingInfo {
	s.HoldingTypeName = &v
	return s
}

func (s *MerchantHoldingInfo) SetHoldingCompany(v string) *MerchantHoldingInfo {
	s.HoldingCompany = &v
	return s
}

func (s *MerchantHoldingInfo) SetCertificateNumber(v string) *MerchantHoldingInfo {
	s.CertificateNumber = &v
	return s
}

func (s *MerchantHoldingInfo) SetLongDate(v bool) *MerchantHoldingInfo {
	s.LongDate = &v
	return s
}

func (s *MerchantHoldingInfo) SetExpireDate(v string) *MerchantHoldingInfo {
	s.ExpireDate = &v
	return s
}

// 主动支付单据
type ActivePayOrder struct {
	// 支付宝支付订单号，用于拉起主动支付页面
	// example:
	//
	// f28038577d664015bfc1034c4a125121
	TradeNo *string `json:"trade_no,omitempty" xml:"trade_no,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 状态
	// INIT：交易创建
	// FAILED：付款失败
	// SUCCESS：付款成功
	// example:
	//
	// INIT
	TradeStatus *string `json:"trade_status,omitempty" xml:"trade_status,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 状态原因码
	// example:
	//
	// TIMEOUT
	StatusReasonCode *string `json:"status_reason_code,omitempty" xml:"status_reason_code,omitempty" minLength:"1"`
	// 超时关闭
	// example:
	//
	// 状态原因描述
	StatusReasonMsg *string `json:"status_reason_msg,omitempty" xml:"status_reason_msg,omitempty" minLength:"1"`
	// 本次交易支付的订单金额，单位为分
	// 付款成功或付款成功之后的状态必填
	// example:
	//
	// 100
	TotalAmount *int64 `json:"total_amount,omitempty" xml:"total_amount,omitempty" minimum:"1"`
	// 用户在交易中支付的金额，单位为分
	// 付款成功的状态必填
	// example:
	//
	// 100
	PaidAmount *int64 `json:"paid_amount,omitempty" xml:"paid_amount,omitempty" minimum:"1"`
	// 商家在交易中实际收到的款项，单位为分
	// 付款成功的状态必填
	// example:
	//
	// 100
	ReceiptAmount *int64 `json:"receipt_amount,omitempty" xml:"receipt_amount,omitempty" minimum:"1"`
	// 交易支付时间
	// 付款成功的状态必填
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtPay *string `json:"gmt_pay,omitempty" xml:"gmt_pay,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 支付单据创建时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtCreate *string `json:"gmt_create,omitempty" xml:"gmt_create,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 多期合并支付明细
	MultiPayDetail []*SingleTermDetail `json:"multi_pay_detail,omitempty" xml:"multi_pay_detail,omitempty" type:"Repeated"`
}

func (s ActivePayOrder) String() string {
	return tea.Prettify(s)
}

func (s ActivePayOrder) GoString() string {
	return s.String()
}

func (s *ActivePayOrder) SetTradeNo(v string) *ActivePayOrder {
	s.TradeNo = &v
	return s
}

func (s *ActivePayOrder) SetTradeStatus(v string) *ActivePayOrder {
	s.TradeStatus = &v
	return s
}

func (s *ActivePayOrder) SetStatusReasonCode(v string) *ActivePayOrder {
	s.StatusReasonCode = &v
	return s
}

func (s *ActivePayOrder) SetStatusReasonMsg(v string) *ActivePayOrder {
	s.StatusReasonMsg = &v
	return s
}

func (s *ActivePayOrder) SetTotalAmount(v int64) *ActivePayOrder {
	s.TotalAmount = &v
	return s
}

func (s *ActivePayOrder) SetPaidAmount(v int64) *ActivePayOrder {
	s.PaidAmount = &v
	return s
}

func (s *ActivePayOrder) SetReceiptAmount(v int64) *ActivePayOrder {
	s.ReceiptAmount = &v
	return s
}

func (s *ActivePayOrder) SetGmtPay(v string) *ActivePayOrder {
	s.GmtPay = &v
	return s
}

func (s *ActivePayOrder) SetGmtCreate(v string) *ActivePayOrder {
	s.GmtCreate = &v
	return s
}

func (s *ActivePayOrder) SetMultiPayDetail(v []*SingleTermDetail) *ActivePayOrder {
	s.MultiPayDetail = v
	return s
}

// 应用信息
type ApplicationInfo struct {
	// 应用场景
	// MINI_APP 小程序
	// APP 自有app
	// ALL 两种都有
	// example:
	//
	// ALL
	ApplicationScene *string `json:"application_scene,omitempty" xml:"application_scene,omitempty"`
	// 小程序id
	// example:
	//
	// 小程序id
	TinyAppId *string `json:"tiny_app_id,omitempty" xml:"tiny_app_id,omitempty"`
	// 小程序名称
	// example:
	//
	// xx小程序
	SiteName *string `json:"site_name,omitempty" xml:"site_name,omitempty"`
	// 网站地址（pay_channel=ALIPAY必填）
	// example:
	//
	// http://asdasas.com
	SitUrl *string `json:"sit_url,omitempty" xml:"sit_url,omitempty"`
	// 商户名称。（pay_channel=ALIPAY必填）
	// 修改后的商户名称，将同步支付宝代扣签约页面字段展示
	//
	// example:
	//
	// xx商户
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty"`
	// 商户服务名称。（pay_channel=ALIPAY必填）
	// 修改后的商户服务名称，将同步支付宝代扣签约页面字段展示
	// example:
	//
	// xx商户服务
	MerchantServiceName *string `json:"merchant_service_name,omitempty" xml:"merchant_service_name,omitempty"`
	// 商户服务描述。（pay_channel=ALIPAY必填）
	// 修改后的商户服务描述，将同步支付宝代扣签约页面字段展示
	// example:
	//
	// xx服务描述
	MerchantServiceDesc *string `json:"merchant_service_desc,omitempty" xml:"merchant_service_desc,omitempty"`
	// 站点信息
	SiteInfo []*SiteInfo `json:"site_info,omitempty" xml:"site_info,omitempty" type:"Repeated"`
	// 应用市场
	// 当application_scene=APP且是京东进件，该字段必填
	// example:
	//
	// 应用市场
	AppStore *string `json:"app_store,omitempty" xml:"app_store,omitempty"`
}

func (s ApplicationInfo) String() string {
	return tea.Prettify(s)
}

func (s ApplicationInfo) GoString() string {
	return s.String()
}

func (s *ApplicationInfo) SetApplicationScene(v string) *ApplicationInfo {
	s.ApplicationScene = &v
	return s
}

func (s *ApplicationInfo) SetTinyAppId(v string) *ApplicationInfo {
	s.TinyAppId = &v
	return s
}

func (s *ApplicationInfo) SetSiteName(v string) *ApplicationInfo {
	s.SiteName = &v
	return s
}

func (s *ApplicationInfo) SetSitUrl(v string) *ApplicationInfo {
	s.SitUrl = &v
	return s
}

func (s *ApplicationInfo) SetMerchantName(v string) *ApplicationInfo {
	s.MerchantName = &v
	return s
}

func (s *ApplicationInfo) SetMerchantServiceName(v string) *ApplicationInfo {
	s.MerchantServiceName = &v
	return s
}

func (s *ApplicationInfo) SetMerchantServiceDesc(v string) *ApplicationInfo {
	s.MerchantServiceDesc = &v
	return s
}

func (s *ApplicationInfo) SetSiteInfo(v []*SiteInfo) *ApplicationInfo {
	s.SiteInfo = v
	return s
}

func (s *ApplicationInfo) SetAppStore(v string) *ApplicationInfo {
	s.AppStore = &v
	return s
}

// 分页查询对象
type PageQuery struct {
	// 页大小
	// example:
	//
	// 10
	PageSize *int64 `json:"page_size,omitempty" xml:"page_size,omitempty" require:"true"`
	// 当前页
	// example:
	//
	// 2
	PageIndex *int64 `json:"page_index,omitempty" xml:"page_index,omitempty" require:"true"`
}

func (s PageQuery) String() string {
	return tea.Prettify(s)
}

func (s PageQuery) GoString() string {
	return s.String()
}

func (s *PageQuery) SetPageSize(v int64) *PageQuery {
	s.PageSize = &v
	return s
}

func (s *PageQuery) SetPageIndex(v int64) *PageQuery {
	s.PageIndex = &v
	return s
}

// 应用信息修改
type ApplicationInfoUpdate struct {
	// 应用场景 MINI_APP 小程序 APP 自有app ALL 两种都有
	// example:
	//
	// ALL
	ApplicationScene *string `json:"application_scene,omitempty" xml:"application_scene,omitempty"`
	// 小程序id
	// example:
	//
	// 小程序id
	TinyAppId *string `json:"tiny_app_id,omitempty" xml:"tiny_app_id,omitempty"`
	// 小程序名称
	// example:
	//
	// xx小程序
	SiteName *string `json:"site_name,omitempty" xml:"site_name,omitempty"`
	// http://asdasas.com
	// example:
	//
	// http://asdasas.com
	SitUrl *string `json:"sit_url,omitempty" xml:"sit_url,omitempty"`
	// 商户名称。 修改后的商户名称，将同步支付宝代扣签约页面字段展示
	// example:
	//
	// xx商户
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty"`
	// 商户服务名称。 修改后的商户服务名称，将同步支付宝代扣签约页面字段展示
	// example:
	//
	// xx商户服务
	MerchantServiceName *string `json:"merchant_service_name,omitempty" xml:"merchant_service_name,omitempty"`
	// 商户服务描述。 修改后的商户服务描述，将同步支付宝代扣签约页面字段展示
	// example:
	//
	// xx服务描述
	MerchantServiceDesc *string `json:"merchant_service_desc,omitempty" xml:"merchant_service_desc,omitempty"`
	// 站点信息
	SiteInfo []*SiteInfo `json:"site_info,omitempty" xml:"site_info,omitempty" type:"Repeated"`
}

func (s ApplicationInfoUpdate) String() string {
	return tea.Prettify(s)
}

func (s ApplicationInfoUpdate) GoString() string {
	return s.String()
}

func (s *ApplicationInfoUpdate) SetApplicationScene(v string) *ApplicationInfoUpdate {
	s.ApplicationScene = &v
	return s
}

func (s *ApplicationInfoUpdate) SetTinyAppId(v string) *ApplicationInfoUpdate {
	s.TinyAppId = &v
	return s
}

func (s *ApplicationInfoUpdate) SetSiteName(v string) *ApplicationInfoUpdate {
	s.SiteName = &v
	return s
}

func (s *ApplicationInfoUpdate) SetSitUrl(v string) *ApplicationInfoUpdate {
	s.SitUrl = &v
	return s
}

func (s *ApplicationInfoUpdate) SetMerchantName(v string) *ApplicationInfoUpdate {
	s.MerchantName = &v
	return s
}

func (s *ApplicationInfoUpdate) SetMerchantServiceName(v string) *ApplicationInfoUpdate {
	s.MerchantServiceName = &v
	return s
}

func (s *ApplicationInfoUpdate) SetMerchantServiceDesc(v string) *ApplicationInfoUpdate {
	s.MerchantServiceDesc = &v
	return s
}

func (s *ApplicationInfoUpdate) SetSiteInfo(v []*SiteInfo) *ApplicationInfoUpdate {
	s.SiteInfo = v
	return s
}

// 法人信息
type LegalInfo struct {
	// 法人名称
	// example:
	//
	// 法人名称
	LegalName *string `json:"legal_name,omitempty" xml:"legal_name,omitempty" require:"true"`
	// 法人证件号
	// example:
	//
	// 法人证件号
	LegalCertNo *string `json:"legal_cert_no,omitempty" xml:"legal_cert_no,omitempty" require:"true"`
	// 法人证件正面（人像面）
	LegalCertFrontFile *FileInfo `json:"legal_cert_front_file,omitempty" xml:"legal_cert_front_file,omitempty" require:"true"`
	// 法人证件反面
	LegalCertBackFile *FileInfo `json:"legal_cert_back_file,omitempty" xml:"legal_cert_back_file,omitempty" require:"true"`
	// 法人证件是否长期有效（payChannel =JDPAY必填）
	// true：长期，false：非长期
	//
	// example:
	//
	// true, false
	LegalCertExpireFlag *bool `json:"legal_cert_expire_flag,omitempty" xml:"legal_cert_expire_flag,omitempty"`
	// 法人手机号（payChannel =JDPAY必填）
	// example:
	//
	// 15679375832
	LegalMobile *string `json:"legal_mobile,omitempty" xml:"legal_mobile,omitempty"`
	// 证件有效期开始日期（payChannel =JDPAY必填）
	// legalCertExpireFlag=false/true时都必填，时间格式:yyyy-MM-dd
	// example:
	//
	// 2025-10-31
	LegalEffectDate *string `json:"legal_effect_date,omitempty" xml:"legal_effect_date,omitempty"`
	// 证件有效期结束（payChannel =JDPAY选填）
	// legalCertExpireFlag=false时必填，时间格式:yyyy-MM-dd
	// example:
	//
	// 2025-10-31
	LegalExpireDate *string `json:"legal_expire_date,omitempty" xml:"legal_expire_date,omitempty"`
}

func (s LegalInfo) String() string {
	return tea.Prettify(s)
}

func (s LegalInfo) GoString() string {
	return s.String()
}

func (s *LegalInfo) SetLegalName(v string) *LegalInfo {
	s.LegalName = &v
	return s
}

func (s *LegalInfo) SetLegalCertNo(v string) *LegalInfo {
	s.LegalCertNo = &v
	return s
}

func (s *LegalInfo) SetLegalCertFrontFile(v *FileInfo) *LegalInfo {
	s.LegalCertFrontFile = v
	return s
}

func (s *LegalInfo) SetLegalCertBackFile(v *FileInfo) *LegalInfo {
	s.LegalCertBackFile = v
	return s
}

func (s *LegalInfo) SetLegalCertExpireFlag(v bool) *LegalInfo {
	s.LegalCertExpireFlag = &v
	return s
}

func (s *LegalInfo) SetLegalMobile(v string) *LegalInfo {
	s.LegalMobile = &v
	return s
}

func (s *LegalInfo) SetLegalEffectDate(v string) *LegalInfo {
	s.LegalEffectDate = &v
	return s
}

func (s *LegalInfo) SetLegalExpireDate(v string) *LegalInfo {
	s.LegalExpireDate = &v
	return s
}

// 单期取消模型
type SingleCancelModel struct {
	// 第几期
	// example:
	//
	// 1
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" require:"true" minimum:"1"`
	// 其他方式还款的时间
	// example:
	//
	// 2018-10-10T10:10:00Z
	GmtPay *string `json:"gmt_pay,omitempty" xml:"gmt_pay,omitempty" require:"true" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 取消订单某一期代扣计划中以其他方式还款金额，单位为分
	// example:
	//
	// 100
	PayOffAmount *int64 `json:"pay_off_amount,omitempty" xml:"pay_off_amount,omitempty" require:"true" minimum:"0"`
	// 变更其他方式还款WECHAT:微信; BANK:银行
	// ALIPAY:支付宝
	// CASH:现金
	// example:
	//
	// WECHAT
	PayOffType *string `json:"pay_off_type,omitempty" xml:"pay_off_type,omitempty" maxLength:"64"`
	// 通过其他方式还款单号;例如银行流水号或微信流水号
	// example:
	//
	// 1234
	PayOffNo *string `json:"pay_off_no,omitempty" xml:"pay_off_no,omitempty" maxLength:"64"`
	// 其他方式还款银行名称，还款方式为银行时必填
	// example:
	//
	// 中国银行
	PayOffBankName *string `json:"pay_off_bank_name,omitempty" xml:"pay_off_bank_name,omitempty" maxLength:"64"`
}

func (s SingleCancelModel) String() string {
	return tea.Prettify(s)
}

func (s SingleCancelModel) GoString() string {
	return s.String()
}

func (s *SingleCancelModel) SetPeriodNum(v int64) *SingleCancelModel {
	s.PeriodNum = &v
	return s
}

func (s *SingleCancelModel) SetGmtPay(v string) *SingleCancelModel {
	s.GmtPay = &v
	return s
}

func (s *SingleCancelModel) SetPayOffAmount(v int64) *SingleCancelModel {
	s.PayOffAmount = &v
	return s
}

func (s *SingleCancelModel) SetPayOffType(v string) *SingleCancelModel {
	s.PayOffType = &v
	return s
}

func (s *SingleCancelModel) SetPayOffNo(v string) *SingleCancelModel {
	s.PayOffNo = &v
	return s
}

func (s *SingleCancelModel) SetPayOffBankName(v string) *SingleCancelModel {
	s.PayOffBankName = &v
	return s
}

// 合同签署模板和渲染参数
type TemplateArgs struct {
	// 模板id
	// example:
	//
	// T1762152216
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	// 模板版本
	// example:
	//
	// 1
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty"`
	// 模板参数，JSON格式，其中key对应模板中的名称，value对应其要渲染的值
	// example:
	//
	// {"模板key":"模板value"}
	TemplateArgs *string `json:"template_args,omitempty" xml:"template_args,omitempty"`
}

func (s TemplateArgs) String() string {
	return tea.Prettify(s)
}

func (s TemplateArgs) GoString() string {
	return s.String()
}

func (s *TemplateArgs) SetTemplateId(v string) *TemplateArgs {
	s.TemplateId = &v
	return s
}

func (s *TemplateArgs) SetTemplateVersion(v string) *TemplateArgs {
	s.TemplateVersion = &v
	return s
}

func (s *TemplateArgs) SetTemplateArgs(v string) *TemplateArgs {
	s.TemplateArgs = &v
	return s
}

// 法人信息修改
type LegalInfoUpdate struct {
	// 法人名称
	// example:
	//
	// 法人名称
	LegalName *string `json:"legal_name,omitempty" xml:"legal_name,omitempty"`
	// 法人证件号
	// example:
	//
	// 法人证件号
	LegalCertNo *string `json:"legal_cert_no,omitempty" xml:"legal_cert_no,omitempty"`
	// 法人证件正面
	LegalCertFrontFile *FileInfo `json:"legal_cert_front_file,omitempty" xml:"legal_cert_front_file,omitempty"`
	// 法人证件反面
	LegalCertBackFile *FileInfo `json:"legal_cert_back_file,omitempty" xml:"legal_cert_back_file,omitempty"`
}

func (s LegalInfoUpdate) String() string {
	return tea.Prettify(s)
}

func (s LegalInfoUpdate) GoString() string {
	return s.String()
}

func (s *LegalInfoUpdate) SetLegalName(v string) *LegalInfoUpdate {
	s.LegalName = &v
	return s
}

func (s *LegalInfoUpdate) SetLegalCertNo(v string) *LegalInfoUpdate {
	s.LegalCertNo = &v
	return s
}

func (s *LegalInfoUpdate) SetLegalCertFrontFile(v *FileInfo) *LegalInfoUpdate {
	s.LegalCertFrontFile = v
	return s
}

func (s *LegalInfoUpdate) SetLegalCertBackFile(v *FileInfo) *LegalInfoUpdate {
	s.LegalCertBackFile = v
	return s
}

// 键值对
type NameValuePair struct {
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

func (s NameValuePair) String() string {
	return tea.Prettify(s)
}

func (s NameValuePair) GoString() string {
	return s.String()
}

func (s *NameValuePair) SetName(v string) *NameValuePair {
	s.Name = &v
	return s
}

func (s *NameValuePair) SetValue(v string) *NameValuePair {
	s.Value = &v
	return s
}

type SyncAntchainAtoTradeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 业务字段，具体传入信息需参考文档
	// 传入格式需为json字符串
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true"`
	// 接口执行类型
	//
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
}

func (s SyncAntchainAtoTradeRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeRequest) SetAuthToken(v string) *SyncAntchainAtoTradeRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradeRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradeRequest) SetBizContent(v string) *SyncAntchainAtoTradeRequest {
	s.BizContent = &v
	return s
}

func (s *SyncAntchainAtoTradeRequest) SetType(v string) *SyncAntchainAtoTradeRequest {
	s.Type = &v
	return s
}

type SyncAntchainAtoTradeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// resp信息
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s SyncAntchainAtoTradeResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeResponse) SetReqMsgId(v string) *SyncAntchainAtoTradeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradeResponse) SetResultCode(v string) *SyncAntchainAtoTradeResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradeResponse) SetResultMsg(v string) *SyncAntchainAtoTradeResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoTradeResponse) SetResponseData(v string) *SyncAntchainAtoTradeResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoTradeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 查询信息，必须遵循json字符串格式
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true"`
	// 接口类型
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
}

func (s GetAntchainAtoTradeRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeRequest) SetAuthToken(v string) *GetAntchainAtoTradeRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeRequest) SetBizContent(v string) *GetAntchainAtoTradeRequest {
	s.BizContent = &v
	return s
}

func (s *GetAntchainAtoTradeRequest) SetType(v string) *GetAntchainAtoTradeRequest {
	s.Type = &v
	return s
}

type GetAntchainAtoTradeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回的查询值
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeResponse) SetReqMsgId(v string) *GetAntchainAtoTradeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeResponse) SetResultCode(v string) *GetAntchainAtoTradeResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeResponse) SetResultMsg(v string) *GetAntchainAtoTradeResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeResponse) SetResponseData(v string) *GetAntchainAtoTradeResponse {
	s.ResponseData = &v
	return s
}

type CreateAntchainAtoRealpersonFacevrfRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 实人认证方案枚举
	// APP（客户端android/ios方案）
	// H5（网页）
	// ZFB（支付宝客户端H5方案）
	SolutionType *string `json:"solution_type,omitempty" xml:"solution_type,omitempty" require:"true"`
	// 真实姓名
	CertName *string `json:"cert_name,omitempty" xml:"cert_name,omitempty" require:"true"`
	// 证件号码
	CertNo *string `json:"cert_no,omitempty" xml:"cert_no,omitempty" require:"true"`
	// 身份信息来源类型
	// IDENTITY_CARD（身份证）
	CertType *string `json:"cert_type,omitempty" xml:"cert_type,omitempty" require:"true"`
	// 【solution_type=ZFB使用】
	// reserve（保存活体人脸 默认值）
	// never（不保存活体人脸）
	FaceReserveStrategy *string `json:"face_reserve_strategy,omitempty" xml:"face_reserve_strategy,omitempty"`
	// 【solution_type=ZFB使用】
	// 认证成功后需要跳转的地址
	ReturnUrl *string `json:"return_url,omitempty" xml:"return_url,omitempty"`
}

func (s CreateAntchainAtoRealpersonFacevrfRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoRealpersonFacevrfRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetAuthToken(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetProductInstanceId(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetSolutionType(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.SolutionType = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetCertName(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.CertName = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetCertNo(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.CertNo = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetCertType(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.CertType = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetFaceReserveStrategy(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.FaceReserveStrategy = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfRequest) SetReturnUrl(v string) *CreateAntchainAtoRealpersonFacevrfRequest {
	s.ReturnUrl = &v
	return s
}

type CreateAntchainAtoRealpersonFacevrfResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 请求唯一ID标识，为空则是异常
	RealPersonVerificationCode *string `json:"real_person_verification_code,omitempty" xml:"real_person_verification_code,omitempty"`
	// 【solution_type=H5 | ZFB返回】
	// 人脸核身url地址
	WebUrl *string `json:"web_url,omitempty" xml:"web_url,omitempty"`
}

func (s CreateAntchainAtoRealpersonFacevrfResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoRealpersonFacevrfResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoRealpersonFacevrfResponse) SetReqMsgId(v string) *CreateAntchainAtoRealpersonFacevrfResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfResponse) SetResultCode(v string) *CreateAntchainAtoRealpersonFacevrfResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfResponse) SetResultMsg(v string) *CreateAntchainAtoRealpersonFacevrfResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfResponse) SetRealPersonVerificationCode(v string) *CreateAntchainAtoRealpersonFacevrfResponse {
	s.RealPersonVerificationCode = &v
	return s
}

func (s *CreateAntchainAtoRealpersonFacevrfResponse) SetWebUrl(v string) *CreateAntchainAtoRealpersonFacevrfResponse {
	s.WebUrl = &v
	return s
}

type QueryAntchainAtoRealpersonFacevrfRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 可信实人认证的唯一标识
	RealPersonVerificationCode *string `json:"real_person_verification_code,omitempty" xml:"real_person_verification_code,omitempty" require:"true"`
}

func (s QueryAntchainAtoRealpersonFacevrfRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoRealpersonFacevrfRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoRealpersonFacevrfRequest) SetAuthToken(v string) *QueryAntchainAtoRealpersonFacevrfRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfRequest) SetProductInstanceId(v string) *QueryAntchainAtoRealpersonFacevrfRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfRequest) SetRealPersonVerificationCode(v string) *QueryAntchainAtoRealpersonFacevrfRequest {
	s.RealPersonVerificationCode = &v
	return s
}

type QueryAntchainAtoRealpersonFacevrfResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 实人认证结果
	// PROCESSING（初始化）
	// SUCCESS（认证通过）FAIL（认证不通过）
	CertifyState *string `json:"certify_state,omitempty" xml:"certify_state,omitempty"`
	// 【solution_type=H5 | APP 返回】
	// 本次认证是否存在安全风险
	// true(检测到安全风险)
	// false(未检测到安全风险)
	AttackFlag *string `json:"attack_flag,omitempty" xml:"attack_flag,omitempty"`
	// 【solution_type=H5 | APP 返回】
	// base64过后的二值化图片
	AlivePhoto *string `json:"alive_photo,omitempty" xml:"alive_photo,omitempty"`
}

func (s QueryAntchainAtoRealpersonFacevrfResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoRealpersonFacevrfResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetReqMsgId(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetResultCode(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetResultMsg(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetCertifyState(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.CertifyState = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetAttackFlag(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.AttackFlag = &v
	return s
}

func (s *QueryAntchainAtoRealpersonFacevrfResponse) SetAlivePhoto(v string) *QueryAntchainAtoRealpersonFacevrfResponse {
	s.AlivePhoto = &v
	return s
}

type AllAntchainAtoSignTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 合同类型，如果不传则返回所有
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	// 商户统一社会信用代码，SIT环境，非融必填
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" maxLength:"42"`
	// 查询融资类型时，需要传入资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
	// -FINANCE 融资
	// -NON_FINANCE 非融资
	FundType *string `json:"fund_type,omitempty" xml:"fund_type,omitempty"`
	// 模板id
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty"`
}

func (s AllAntchainAtoSignTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s AllAntchainAtoSignTemplateRequest) GoString() string {
	return s.String()
}

func (s *AllAntchainAtoSignTemplateRequest) SetAuthToken(v string) *AllAntchainAtoSignTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetProductInstanceId(v string) *AllAntchainAtoSignTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetContractType(v string) *AllAntchainAtoSignTemplateRequest {
	s.ContractType = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetMerchantId(v string) *AllAntchainAtoSignTemplateRequest {
	s.MerchantId = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetFundId(v string) *AllAntchainAtoSignTemplateRequest {
	s.FundId = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetFundType(v string) *AllAntchainAtoSignTemplateRequest {
	s.FundType = &v
	return s
}

func (s *AllAntchainAtoSignTemplateRequest) SetTemplateId(v string) *AllAntchainAtoSignTemplateRequest {
	s.TemplateId = &v
	return s
}

type AllAntchainAtoSignTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// List<JSONObject>格式内容
	TemplateList *string `json:"template_list,omitempty" xml:"template_list,omitempty"`
}

func (s AllAntchainAtoSignTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s AllAntchainAtoSignTemplateResponse) GoString() string {
	return s.String()
}

func (s *AllAntchainAtoSignTemplateResponse) SetReqMsgId(v string) *AllAntchainAtoSignTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AllAntchainAtoSignTemplateResponse) SetResultCode(v string) *AllAntchainAtoSignTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *AllAntchainAtoSignTemplateResponse) SetResultMsg(v string) *AllAntchainAtoSignTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *AllAntchainAtoSignTemplateResponse) SetTemplateList(v string) *AllAntchainAtoSignTemplateResponse {
	s.TemplateList = &v
	return s
}

type SubmitAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// CRED_PSN_CH_IDCARD大陆身份证
	UserIdType *string `json:"user_id_type,omitempty" xml:"user_id_type,omitempty"`
	// 用户证件号，需要采用RSA加密传输
	UserIdNumber *string `json:"user_id_number,omitempty" xml:"user_id_number,omitempty"`
	// 姓名，需要采用RSA加密传输
	UserName *string `json:"user_name,omitempty" xml:"user_name,omitempty"`
	// 用户手机号，可不传；传的话需要采用RSA加密传输
	UserMobile *string `json:"user_mobile,omitempty" xml:"user_mobile,omitempty"`
	// 用户的电子邮箱，可不传；传的话需要采用RSA加密传输
	UserEmail *string `json:"user_email,omitempty" xml:"user_email,omitempty"`
	// 签署有效期，时间戳，例如：new Date().getTime()
	SignValidity *string `json:"sign_validity,omitempty" xml:"sign_validity,omitempty"`
	// 1-短信；2-邮件
	FlowNotifyType *string `json:"flow_notify_type,omitempty" xml:"flow_notify_type,omitempty"`
	// 业务场景，电子合同签署协议的时候的标题
	BusinessScene *string `json:"business_scene,omitempty" xml:"business_scene,omitempty" require:"true"`
	// 签署完成跳转链接
	SignedRedirectUrl *string `json:"signed_redirect_url,omitempty" xml:"signed_redirect_url,omitempty"`
	// 签署的电子合同模板信息，JSONArray格式，可以传入多个templateId和templateArgs。注意templateArgs的格式为key-value，其中key为模板文件中表单域的名称，value为需要填充的值。
	TemplateList *string `json:"template_list,omitempty" xml:"template_list,omitempty" require:"true"`
	// 用户的支付宝uid
	AlipayUserId *string `json:"alipay_user_id,omitempty" xml:"alipay_user_id,omitempty" maxLength:"20" minLength:"12"`
	// 公司名称
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true" maxLength:"256" minLength:"2"`
	// 商户签署区域标识。对应在合同模板的机构签署区域中的tag值(如果合同模板的签署区域的tag值为空，则可以不传这个参数)。必须完全对应，否则在多方签署的情况下根据tag找到不到对应的签署机构，会出错。
	MerchantTag *string `json:"merchant_tag,omitempty" xml:"merchant_tag,omitempty" maxLength:"32" minLength:"0"`
	// 商户需要盖的印章ID
	MerchantSealId *string `json:"merchant_seal_id,omitempty" xml:"merchant_seal_id,omitempty"`
	// 电子合同签署顺序，如果只有1方企业签署，传入1即可。如果是多方，并且需要设置签署顺序，则需要将这个值以及thirdSigner中的signOrder做一个签署顺序。
	MerchantSignOrder *int64 `json:"merchant_sign_order,omitempty" xml:"merchant_sign_order,omitempty" maximum:"10000" minimum:"1"`
	// CRED_ORG_USCC：统一社会信用代码，CRED_ORG_REGCODE：工商注册号，只支持这两个值
	MerchantIdType *string `json:"merchant_id_type,omitempty" xml:"merchant_id_type,omitempty" require:"true" maxLength:"20" minLength:"6"`
	// 商户证件号，需要采用RSA加密传输
	MerchantIdNumber *string `json:"merchant_id_number,omitempty" xml:"merchant_id_number,omitempty" require:"true" maxLength:"1000" minLength:"4"`
	// 法人姓名，需要RSA加密传输
	MerchantLegalName *string `json:"merchant_legal_name,omitempty" xml:"merchant_legal_name,omitempty"`
	// 法人证件号，需要采用RSA加密传输
	MerchantLegalIdNumber *string `json:"merchant_legal_id_number,omitempty" xml:"merchant_legal_id_number,omitempty"`
	// 除商户以外的第三方签署信息，需要通过此字段传入，需要使用JSONArray格式。注意其中orgIdNumber、orgLegalName、orgLegalIdNumber需要RSA加密。
	ThirdSigner *string `json:"third_signer,omitempty" xml:"third_signer,omitempty" minLength:"0"`
	// 支付宝用户 open_id
	UserOpenId *string `json:"user_open_id,omitempty" xml:"user_open_id,omitempty" maxLength:"64" minLength:"16"`
	// 商户支付宝应用 id
	MerchantAppId *string `json:"merchant_app_id,omitempty" xml:"merchant_app_id,omitempty" maxLength:"32"`
	// 用户类型，个人或企业，默认是个人
	UserType *string `json:"user_type,omitempty" xml:"user_type,omitempty"`
	// (企业作为消费者时)公司名称
	UserOrgName *string `json:"user_org_name,omitempty" xml:"user_org_name,omitempty"`
	// (企业作为消费者时)公司证件类型
	UserOrgIdType *string `json:"user_org_id_type,omitempty" xml:"user_org_id_type,omitempty"`
	// (企业作为消费者时)公司证件号，无需加密
	UserOrgIdNumber *string `json:"user_org_id_number,omitempty" xml:"user_org_id_number,omitempty"`
	// 合并签署是否开启人脸识别（默认true-开启）,非合并签署无需设值
	NeedFace *bool `json:"need_face,omitempty" xml:"need_face,omitempty"`
	// 0-手绘签名
	// 1-模板印章签名
	// 多种类型时逗号分割，为空不限制
	SealType *string `json:"seal_type,omitempty" xml:"seal_type,omitempty"`
	// 代扣签约场景，JDbindCardH5：京东一键绑卡_H5；JDAPPSignH5：京东APP签约_H5
	WithholdSignScene *string `json:"withhold_sign_scene,omitempty" xml:"withhold_sign_scene,omitempty"`
}

func (s SubmitAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoSignFlowRequest) SetAuthToken(v string) *SubmitAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetOrderId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.OrderId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserIdType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserIdType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserIdNumber(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserName(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserName = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserMobile(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserMobile = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserEmail(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserEmail = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetSignValidity(v string) *SubmitAntchainAtoSignFlowRequest {
	s.SignValidity = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetFlowNotifyType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.FlowNotifyType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetBusinessScene(v string) *SubmitAntchainAtoSignFlowRequest {
	s.BusinessScene = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetSignedRedirectUrl(v string) *SubmitAntchainAtoSignFlowRequest {
	s.SignedRedirectUrl = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetTemplateList(v string) *SubmitAntchainAtoSignFlowRequest {
	s.TemplateList = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetAlipayUserId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.AlipayUserId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantName(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantName = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantTag(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantTag = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantSealId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantSealId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantSignOrder(v int64) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantSignOrder = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantIdType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantIdType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantIdNumber(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantLegalName(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantLegalName = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantLegalIdNumber(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantLegalIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetThirdSigner(v string) *SubmitAntchainAtoSignFlowRequest {
	s.ThirdSigner = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserOpenId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserOpenId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetMerchantAppId(v string) *SubmitAntchainAtoSignFlowRequest {
	s.MerchantAppId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserOrgName(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserOrgName = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserOrgIdType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserOrgIdType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetUserOrgIdNumber(v string) *SubmitAntchainAtoSignFlowRequest {
	s.UserOrgIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetNeedFace(v bool) *SubmitAntchainAtoSignFlowRequest {
	s.NeedFace = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetSealType(v string) *SubmitAntchainAtoSignFlowRequest {
	s.SealType = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowRequest) SetWithholdSignScene(v string) *SubmitAntchainAtoSignFlowRequest {
	s.WithholdSignScene = &v
	return s
}

type SubmitAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
	// 电子签署流程ID
	FlowId *string `json:"flow_id,omitempty" xml:"flow_id,omitempty"`
	// 签署用户ID
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty"`
	// 签署信息，包括短链接、长链接、小程序链接等。
	SignInfo *string `json:"sign_info,omitempty" xml:"sign_info,omitempty"`
}

func (s SubmitAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoSignFlowResponse) SetReqMsgId(v string) *SubmitAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetResultCode(v string) *SubmitAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetResultMsg(v string) *SubmitAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetSignNo(v string) *SubmitAntchainAtoSignFlowResponse {
	s.SignNo = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetFlowId(v string) *SubmitAntchainAtoSignFlowResponse {
	s.FlowId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetAccountId(v string) *SubmitAntchainAtoSignFlowResponse {
	s.AccountId = &v
	return s
}

func (s *SubmitAntchainAtoSignFlowResponse) SetSignInfo(v string) *SubmitAntchainAtoSignFlowResponse {
	s.SignInfo = &v
	return s
}

type GetAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
}

func (s GetAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoSignFlowRequest) SetAuthToken(v string) *GetAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *GetAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoSignFlowRequest) SetSignNo(v string) *GetAntchainAtoSignFlowRequest {
	s.SignNo = &v
	return s
}

type GetAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
	// 订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// 签署用户ID
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty"`
	// 状态：DRAFT - 草稿； SIGNING - 签署中； FINISH - 签署完成；UNDO - 撤销； TERMINATE - 终止； EXPIRE - 过期； REJECTED - 拒签； CANCELLED - 解约
	//
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 签署流程ID
	FlowId *string `json:"flow_id,omitempty" xml:"flow_id,omitempty"`
	// 签署文件列表，参考：
	// _[{"fileItemNo":"10090801000001699892007791144960","agreementType":"COMMON","fileName":"xxx合同","fileSize":228530,"signAccountId":"fe2eb3814c4e49edba2bc012f790771f","fileId":"2c7684461a0f4d33bc02f6d77f7b3937","downloadUrl":"https://dev.oss-cn-shanghai.aliyuncs.com/ag/ord/xxx/16939683744483057_%E6%B5%8B%E8%AF%95%E6%A8%A1%E6%9D%BF%E4%B9%8B%E5%8D%8F%E8%AE%AE%E7%AD%BE%E7%BD%B2%E8%AF%81%E6%98%8E.pdf?Expires=1693971989&OSSAccessKeyId=LTAI5tR3hHiaXPAh8YsY9Dce&Signature=i%2FfAgDem33guI%2F0KjIFj24XZNCc%3D"}]_
	DocList *string `json:"doc_list,omitempty" xml:"doc_list,omitempty"`
	// 业务场景，主要用于签署合同的标题描述
	BusinessScene *string `json:"business_scene,omitempty" xml:"business_scene,omitempty"`
	// 签署合同中的订单的uid。
	AlipayUserId *string `json:"alipay_user_id,omitempty" xml:"alipay_user_id,omitempty"`
	// 签署扩展信息，用于获取签署链接等。JSON格式字符串。
	SignInfo *string `json:"sign_info,omitempty" xml:"sign_info,omitempty"`
	// 发起人账户id
	InitiatorAccountId *string `json:"initiator_account_id,omitempty" xml:"initiator_account_id,omitempty"`
}

func (s GetAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoSignFlowResponse) SetReqMsgId(v string) *GetAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetResultCode(v string) *GetAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetResultMsg(v string) *GetAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetSignNo(v string) *GetAntchainAtoSignFlowResponse {
	s.SignNo = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetOrderId(v string) *GetAntchainAtoSignFlowResponse {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetAccountId(v string) *GetAntchainAtoSignFlowResponse {
	s.AccountId = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetStatus(v string) *GetAntchainAtoSignFlowResponse {
	s.Status = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetFlowId(v string) *GetAntchainAtoSignFlowResponse {
	s.FlowId = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetDocList(v string) *GetAntchainAtoSignFlowResponse {
	s.DocList = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetBusinessScene(v string) *GetAntchainAtoSignFlowResponse {
	s.BusinessScene = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetAlipayUserId(v string) *GetAntchainAtoSignFlowResponse {
	s.AlipayUserId = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetSignInfo(v string) *GetAntchainAtoSignFlowResponse {
	s.SignInfo = &v
	return s
}

func (s *GetAntchainAtoSignFlowResponse) SetInitiatorAccountId(v string) *GetAntchainAtoSignFlowResponse {
	s.InitiatorAccountId = &v
	return s
}

type CreateAntchainAtoWithholdSignRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
	// 支付宝商户id，使用签约能力前时候进行向平台申请
	AlipayMerchantId *string `json:"alipay_merchant_id,omitempty" xml:"alipay_merchant_id,omitempty" maxLength:"20"`
	// 支付宝商户名称，会展示在支付并签约界面
	AlipayMerchantName *string `json:"alipay_merchant_name,omitempty" xml:"alipay_merchant_name,omitempty" maxLength:"50"`
	// 支付宝商户服务名称，会展示在支付并签约界面
	AlipayMerchantServiceName *string `json:"alipay_merchant_service_name,omitempty" xml:"alipay_merchant_service_name,omitempty" maxLength:"50"`
	// 支付宝商户服务描述，会展示在支付并签约界面
	AlipayMerchantServiceDescription *string `json:"alipay_merchant_service_description,omitempty" xml:"alipay_merchant_service_description,omitempty" maxLength:"150"`
	// 支付宝uid，非必填。paychannel=JDPAY此字段无需传入，paychannel=ALIPAY，当订单创建及合同创建未传入时，此字段必填。否则要求此字段与订单创建或合同创建传入的uid一致。
	AlipayUserId *string `json:"alipay_user_id,omitempty" xml:"alipay_user_id,omitempty" maxLength:"128"`
	// paychannel=JDPAY时必传，商户跳转的数科h5签约业务地址。paychannel=ALIPAY，签约完成后的跳转地址，注意只有在h5跳转场景下才有意义其他场景通过方法回调处理业务；无需使用此字段。
	ReturnUrl *string `json:"return_url,omitempty" xml:"return_url,omitempty" maxLength:"256"`
	// 支付宝用户 open_id，非必填。paychannel=JDPAY此字段无需传入，paychannel=ALIPAY，当订单创建及合同创建未传入 alipay_user_id 以及 user_open_id 时，代扣阶段必须选择传入有效的alipay_user_id 或者 user_open_id(二选一)。
	UserOpenId *string `json:"user_open_id,omitempty" xml:"user_open_id,omitempty" maxLength:"128" minLength:"16"`
	// 商户支付宝应用 id。paychannel=JDPAY此字段无需传入，paychannel=ALIPAY，如果传入了 user_open_id，则此字段必传。
	MerchantAppId *string `json:"merchant_app_id,omitempty" xml:"merchant_app_id,omitempty" maxLength:"32"`
	// 代扣签约场景, 当payChannel=JDPAY时，该字段必填
	// JDbindCardH5：京东一键绑卡_H5
	// JDAPPSignH5：京东APP签约_H5
	//
	WithholdSignScene *string `json:"withhold_sign_scene,omitempty" xml:"withhold_sign_scene,omitempty"`
}

func (s CreateAntchainAtoWithholdSignRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdSignRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAuthToken(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetProductInstanceId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetOrderId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.OrderId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAlipayMerchantId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AlipayMerchantId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAlipayMerchantName(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AlipayMerchantName = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAlipayMerchantServiceName(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AlipayMerchantServiceName = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAlipayMerchantServiceDescription(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AlipayMerchantServiceDescription = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetAlipayUserId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.AlipayUserId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetReturnUrl(v string) *CreateAntchainAtoWithholdSignRequest {
	s.ReturnUrl = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetUserOpenId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.UserOpenId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetMerchantAppId(v string) *CreateAntchainAtoWithholdSignRequest {
	s.MerchantAppId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignRequest) SetWithholdSignScene(v string) *CreateAntchainAtoWithholdSignRequest {
	s.WithholdSignScene = &v
	return s
}

type CreateAntchainAtoWithholdSignResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签约字符串，当sign_str_type的值是H5_SIGN时，sign_str是h5签约地址，可以直接打开页面签约
	SignStr *string `json:"sign_str,omitempty" xml:"sign_str,omitempty"`
	// 签约字符串类型。SIGN_ONLY:仅签约;PAY_SIGN:支付并签约;H5_SIGN h5签约
	SignStrType *string `json:"sign_str_type,omitempty" xml:"sign_str_type,omitempty"`
}

func (s CreateAntchainAtoWithholdSignResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdSignResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdSignResponse) SetReqMsgId(v string) *CreateAntchainAtoWithholdSignResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignResponse) SetResultCode(v string) *CreateAntchainAtoWithholdSignResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignResponse) SetResultMsg(v string) *CreateAntchainAtoWithholdSignResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignResponse) SetSignStr(v string) *CreateAntchainAtoWithholdSignResponse {
	s.SignStr = &v
	return s
}

func (s *CreateAntchainAtoWithholdSignResponse) SetSignStrType(v string) *CreateAntchainAtoWithholdSignResponse {
	s.SignStrType = &v
	return s
}

type QueryAntchainAtoWithholdSignRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
}

func (s QueryAntchainAtoWithholdSignRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdSignRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdSignRequest) SetAuthToken(v string) *QueryAntchainAtoWithholdSignRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignRequest) SetProductInstanceId(v string) *QueryAntchainAtoWithholdSignRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignRequest) SetOrderId(v string) *QueryAntchainAtoWithholdSignRequest {
	s.OrderId = &v
	return s
}

type QueryAntchainAtoWithholdSignResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 协议当前状态
	// 1. UNSIGNED：未签约
	// 2. SIGNED：已签约；
	// 3. TERMINATED：已解约
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 协议签署时间
	SignTime *string `json:"sign_time,omitempty" xml:"sign_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 协议生效时间
	ValidTime *string `json:"valid_time,omitempty" xml:"valid_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 协议失效时间
	InvalidTime *string `json:"invalid_time,omitempty" xml:"invalid_time,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 代扣协议号
	AgreementNo *string `json:"agreement_no,omitempty" xml:"agreement_no,omitempty"`
	// 代扣签约场景
	// JDbindCardH5：京东一键绑卡_H5
	// JDAPPSignH5：京东APP签约_H5
	WithholdSignScene *string `json:"withhold_sign_scene,omitempty" xml:"withhold_sign_scene,omitempty"`
}

func (s QueryAntchainAtoWithholdSignResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdSignResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdSignResponse) SetReqMsgId(v string) *QueryAntchainAtoWithholdSignResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetResultCode(v string) *QueryAntchainAtoWithholdSignResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetResultMsg(v string) *QueryAntchainAtoWithholdSignResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetStatus(v string) *QueryAntchainAtoWithholdSignResponse {
	s.Status = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetSignTime(v string) *QueryAntchainAtoWithholdSignResponse {
	s.SignTime = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetValidTime(v string) *QueryAntchainAtoWithholdSignResponse {
	s.ValidTime = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetInvalidTime(v string) *QueryAntchainAtoWithholdSignResponse {
	s.InvalidTime = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetAgreementNo(v string) *QueryAntchainAtoWithholdSignResponse {
	s.AgreementNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdSignResponse) SetWithholdSignScene(v string) *QueryAntchainAtoWithholdSignResponse {
	s.WithholdSignScene = &v
	return s
}

type AuthAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 签署的电子合同ID
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true" maxLength:"64" minLength:"6"`
	// 签署区域的tag，和发起签署流程的机构的tag对应。
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty" maxLength:"32" minLength:"2"`
	// 电子合同签署服务返回的biz_flow_id
	BizFlowId *string `json:"biz_flow_id,omitempty" xml:"biz_flow_id,omitempty" maxLength:"64" minLength:"4"`
	// 电子合同签署服务的返回的account_id
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty" maxLength:"64" minLength:"4"`
}

func (s AuthAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoSignFlowRequest) SetAuthToken(v string) *AuthAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *AuthAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *AuthAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AuthAntchainAtoSignFlowRequest) SetSignNo(v string) *AuthAntchainAtoSignFlowRequest {
	s.SignNo = &v
	return s
}

func (s *AuthAntchainAtoSignFlowRequest) SetTag(v string) *AuthAntchainAtoSignFlowRequest {
	s.Tag = &v
	return s
}

func (s *AuthAntchainAtoSignFlowRequest) SetBizFlowId(v string) *AuthAntchainAtoSignFlowRequest {
	s.BizFlowId = &v
	return s
}

func (s *AuthAntchainAtoSignFlowRequest) SetAccountId(v string) *AuthAntchainAtoSignFlowRequest {
	s.AccountId = &v
	return s
}

type AuthAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署最后落签的签署区域id列表
	SignFieldIds *string `json:"sign_field_ids,omitempty" xml:"sign_field_ids,omitempty"`
	// 手动签署链接，区块链合同签署方式，企业未进行静默授权，会返回一个手动签署链接
	// 如果已授权或者不是区块链签署方式，该字段为空
	OrgSignUrl *string `json:"org_sign_url,omitempty" xml:"org_sign_url,omitempty"`
}

func (s AuthAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoSignFlowResponse) SetReqMsgId(v string) *AuthAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AuthAntchainAtoSignFlowResponse) SetResultCode(v string) *AuthAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *AuthAntchainAtoSignFlowResponse) SetResultMsg(v string) *AuthAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *AuthAntchainAtoSignFlowResponse) SetSignFieldIds(v string) *AuthAntchainAtoSignFlowResponse {
	s.SignFieldIds = &v
	return s
}

func (s *AuthAntchainAtoSignFlowResponse) SetOrgSignUrl(v string) *AuthAntchainAtoSignFlowResponse {
	s.OrgSignUrl = &v
	return s
}

type UnbindAntchainAtoWithholdSignRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
}

func (s UnbindAntchainAtoWithholdSignRequest) String() string {
	return tea.Prettify(s)
}

func (s UnbindAntchainAtoWithholdSignRequest) GoString() string {
	return s.String()
}

func (s *UnbindAntchainAtoWithholdSignRequest) SetAuthToken(v string) *UnbindAntchainAtoWithholdSignRequest {
	s.AuthToken = &v
	return s
}

func (s *UnbindAntchainAtoWithholdSignRequest) SetProductInstanceId(v string) *UnbindAntchainAtoWithholdSignRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UnbindAntchainAtoWithholdSignRequest) SetOrderId(v string) *UnbindAntchainAtoWithholdSignRequest {
	s.OrderId = &v
	return s
}

type UnbindAntchainAtoWithholdSignResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UnbindAntchainAtoWithholdSignResponse) String() string {
	return tea.Prettify(s)
}

func (s UnbindAntchainAtoWithholdSignResponse) GoString() string {
	return s.String()
}

func (s *UnbindAntchainAtoWithholdSignResponse) SetReqMsgId(v string) *UnbindAntchainAtoWithholdSignResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UnbindAntchainAtoWithholdSignResponse) SetResultCode(v string) *UnbindAntchainAtoWithholdSignResponse {
	s.ResultCode = &v
	return s
}

func (s *UnbindAntchainAtoWithholdSignResponse) SetResultMsg(v string) *UnbindAntchainAtoWithholdSignResponse {
	s.ResultMsg = &v
	return s
}

type CancelAntchainAtoWithholdPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 当发现跨天继续提交
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
	// 取消原因
	// RENTING_OUT:退租
	// RENTING_AND_RESALE:租转售
	//
	//
	CancelReason *string `json:"cancel_reason,omitempty" xml:"cancel_reason,omitempty" require:"true" maxLength:"64"`
}

func (s CancelAntchainAtoWithholdPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoWithholdPlanRequest) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoWithholdPlanRequest) SetAuthToken(v string) *CancelAntchainAtoWithholdPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *CancelAntchainAtoWithholdPlanRequest) SetProductInstanceId(v string) *CancelAntchainAtoWithholdPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CancelAntchainAtoWithholdPlanRequest) SetOrderId(v string) *CancelAntchainAtoWithholdPlanRequest {
	s.OrderId = &v
	return s
}

func (s *CancelAntchainAtoWithholdPlanRequest) SetCancelReason(v string) *CancelAntchainAtoWithholdPlanRequest {
	s.CancelReason = &v
	return s
}

type CancelAntchainAtoWithholdPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CancelAntchainAtoWithholdPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoWithholdPlanResponse) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoWithholdPlanResponse) SetReqMsgId(v string) *CancelAntchainAtoWithholdPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CancelAntchainAtoWithholdPlanResponse) SetResultCode(v string) *CancelAntchainAtoWithholdPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *CancelAntchainAtoWithholdPlanResponse) SetResultMsg(v string) *CancelAntchainAtoWithholdPlanResponse {
	s.ResultMsg = &v
	return s
}

type RepayAntchainAtoWithholdPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
	// 第几期，单期取消必填
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty"`
	// 取其他方式还款的时间，单期取消必填
	GmtPay *string `json:"gmt_pay,omitempty" xml:"gmt_pay,omitempty" pattern:"\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})"`
	// 取消订单某一期代扣计划中以其他方式还款金额，单位为分
	PayOffAmount *int64 `json:"pay_off_amount,omitempty" xml:"pay_off_amount,omitempty"`
	// 变更其他方式还款
	// WECHAT:微信;
	// BANK:银行
	// ALIPAY:支付宝
	PayOffType *string `json:"pay_off_type,omitempty" xml:"pay_off_type,omitempty" maxLength:"64"`
	// 通过其他方式还款单号;例如银行流水号或微信流水号
	PayOffNo *string `json:"pay_off_no,omitempty" xml:"pay_off_no,omitempty" maxLength:"64"`
	// 其他方式还款银行名称，还款方式为银行时必填
	PayOffBankName *string `json:"pay_off_bank_name,omitempty" xml:"pay_off_bank_name,omitempty" maxLength:"64"`
	// 操作，默认为单期取消；
	// 多期取消：MULTI_CANCEL
	// 单期取消：SINGLE_CANCEL
	Operation *string `json:"operation,omitempty" xml:"operation,omitempty" maxLength:"64" minLength:"0"`
	// 取消列表，多期取消必填
	CancelList []*SingleCancelModel `json:"cancel_list,omitempty" xml:"cancel_list,omitempty" type:"Repeated"`
}

func (s RepayAntchainAtoWithholdPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s RepayAntchainAtoWithholdPlanRequest) GoString() string {
	return s.String()
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetAuthToken(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetProductInstanceId(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetOrderId(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.OrderId = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetPeriodNum(v int64) *RepayAntchainAtoWithholdPlanRequest {
	s.PeriodNum = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetGmtPay(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.GmtPay = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetPayOffAmount(v int64) *RepayAntchainAtoWithholdPlanRequest {
	s.PayOffAmount = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetPayOffType(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.PayOffType = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetPayOffNo(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.PayOffNo = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetPayOffBankName(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.PayOffBankName = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetOperation(v string) *RepayAntchainAtoWithholdPlanRequest {
	s.Operation = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanRequest) SetCancelList(v []*SingleCancelModel) *RepayAntchainAtoWithholdPlanRequest {
	s.CancelList = v
	return s
}

type RepayAntchainAtoWithholdPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RepayAntchainAtoWithholdPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s RepayAntchainAtoWithholdPlanResponse) GoString() string {
	return s.String()
}

func (s *RepayAntchainAtoWithholdPlanResponse) SetReqMsgId(v string) *RepayAntchainAtoWithholdPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanResponse) SetResultCode(v string) *RepayAntchainAtoWithholdPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *RepayAntchainAtoWithholdPlanResponse) SetResultMsg(v string) *RepayAntchainAtoWithholdPlanResponse {
	s.ResultMsg = &v
	return s
}

type SubmitAntchainAtoFrontSignRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"64" minLength:"4"`
	// CRED_PSN_CH_IDCARD： 大陆身份证
	// CRED_PSN_CH_TWCARD：台湾来往大陆通行证
	// CRED_PSN_CH_MACAO"：澳门来往大陆通行证
	// CRED_PSN_CH_HONGKONG：香港来往大陆通行证
	// CRED_PSN_PASSPORT：护照
	UserIdType *string `json:"user_id_type,omitempty" xml:"user_id_type,omitempty" require:"true" maxLength:"40" minLength:"4"`
	// 用户证件号，需要采用RSA加密传输
	UserIdNumber *string `json:"user_id_number,omitempty" xml:"user_id_number,omitempty" require:"true"`
	// 姓名，需要采用RSA加密传输
	//
	UserName *string `json:"user_name,omitempty" xml:"user_name,omitempty" require:"true"`
	// 用户手机号，可不传；传的话需要采用RSA加密传输
	//
	UserMobile *string `json:"user_mobile,omitempty" xml:"user_mobile,omitempty"`
	// 用户的电子邮箱，可不传；传的话需要采用RSA加密传输
	//
	UserEmail *string `json:"user_email,omitempty" xml:"user_email,omitempty"`
	// 签署有效期，时间戳，例如：new Date().getTime()
	SignValidity *string `json:"sign_validity,omitempty" xml:"sign_validity,omitempty"`
	// 1-短信；2-邮件
	FlowNotifyType *string `json:"flow_notify_type,omitempty" xml:"flow_notify_type,omitempty"`
	// 业务场景，电子合同签署协议的时候的标题
	//
	BusinessScene *string `json:"business_scene,omitempty" xml:"business_scene,omitempty" require:"true" maxLength:"200" minLength:"2"`
	// 签署完成跳转链接
	//
	SignedRedirectUrl *string `json:"signed_redirect_url,omitempty" xml:"signed_redirect_url,omitempty"`
	// 签署的电子合同模板信息，JSONArray格式，可以传入多个templateId和templateArgs。注意templateArgs的格式为key-value，其中key为模板文件中表单域的名称，value为需要填充的值。
	TemplateList *string `json:"template_list,omitempty" xml:"template_list,omitempty" require:"true"`
	// 用户的支付宝uid
	AlipayUserId *string `json:"alipay_user_id,omitempty" xml:"alipay_user_id,omitempty" maxLength:"24" minLength:"4"`
	// 商户签署区域标识。对应在合同模板的机构签署区域中的tag值(如果合同模板的签署区域的tag值为空，则可以不传这个参数)。必须完全对应，否则在多方签署的情况下根据tag找到不到对应的签署机构，会出错。
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true"`
	// 商户签署区域标识。对应在合同模板的机构签署区域中的tag值(如果合同模板的签署区域的tag值为空，则可以不传这个参数)。必须完全对应，否则在多方签署的情况下根据tag找到不到对应的签署机构，会出错。
	MerchantTag *string `json:"merchant_tag,omitempty" xml:"merchant_tag,omitempty" maxLength:"32" minLength:"2"`
	// 电子合同签署顺序，如果只有1方企业签署，传入1即可。如果是多方，并且需要设置签署顺序，则需要将这个值以及thirdSigner中的signOrder做一个签署顺序。
	MerchantSignOrder *int64 `json:"merchant_sign_order,omitempty" xml:"merchant_sign_order,omitempty"`
	// 商户需要盖的印章ID
	MerchantSealId *string `json:"merchant_seal_id,omitempty" xml:"merchant_seal_id,omitempty"`
	// CRED_ORG_USCC：统一社会信用代码，
	// CRED_ORG_REGCODE：工商注册号，
	// 只支持这两个值
	MerchantIdType *string `json:"merchant_id_type,omitempty" xml:"merchant_id_type,omitempty" maxLength:"32" minLength:"4"`
	// 商户证件号，需要采用RSA加密传输
	MerchantIdNumber *string `json:"merchant_id_number,omitempty" xml:"merchant_id_number,omitempty"`
	// 法人姓名，需要RSA加密传输
	//
	MerchantLegalName *string `json:"merchant_legal_name,omitempty" xml:"merchant_legal_name,omitempty"`
	// 法人证件号，需要采用RSA加密传输
	//
	MerchantLegalIdNumber *string `json:"merchant_legal_id_number,omitempty" xml:"merchant_legal_id_number,omitempty"`
	// 除商户以外的第三方签署信息，需要通过此字段传入，需要使用JSONArray格式。注意其中orgIdNumber、orgLegalName、orgLegalIdNumber需要RSA加密。
	ThirdSigner *string `json:"third_signer,omitempty" xml:"third_signer,omitempty"`
	// 用户在支付宝开放平台下应用的 open_id
	UserOpenId *string `json:"user_open_id,omitempty" xml:"user_open_id,omitempty" maxLength:"64" minLength:"16"`
	// 商户支付宝应用 id
	MerchantAppId *string `json:"merchant_app_id,omitempty" xml:"merchant_app_id,omitempty" maxLength:"32"`
	// 用户类型，个人或企业，默认是个人
	UserType *string `json:"user_type,omitempty" xml:"user_type,omitempty"`
	// (企业作为消费者时)公司证件号，无需加密
	UserOrgIdNumber *string `json:"user_org_id_number,omitempty" xml:"user_org_id_number,omitempty"`
	// (企业作为消费者时)公司证件类型
	UserOrgIdType *string `json:"user_org_id_type,omitempty" xml:"user_org_id_type,omitempty"`
	// (企业作为消费者时)公司名称
	UserOrgName *string `json:"user_org_name,omitempty" xml:"user_org_name,omitempty"`
	// 合并签署是否开启人脸识别（默认true-开启）,非合并签署无需设值
	NeedFace *bool `json:"need_face,omitempty" xml:"need_face,omitempty"`
	// 0-手绘签名
	// 1-模板印章签名
	// 多种类型时逗号分割，为空不限制
	SealType *string `json:"seal_type,omitempty" xml:"seal_type,omitempty"`
	// 代扣签约场景，JDbindCardH5：京东一键绑卡_H5；JDAPPSignH5：京东APP签约_H5
	WithholdSignScene *string `json:"withhold_sign_scene,omitempty" xml:"withhold_sign_scene,omitempty"`
}

func (s SubmitAntchainAtoFrontSignRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoFrontSignRequest) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoFrontSignRequest) SetAuthToken(v string) *SubmitAntchainAtoFrontSignRequest {
	s.AuthToken = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetProductInstanceId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetOrderId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.OrderId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserIdType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserIdType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserIdNumber(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserName(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserName = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserMobile(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserMobile = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserEmail(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserEmail = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetSignValidity(v string) *SubmitAntchainAtoFrontSignRequest {
	s.SignValidity = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetFlowNotifyType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.FlowNotifyType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetBusinessScene(v string) *SubmitAntchainAtoFrontSignRequest {
	s.BusinessScene = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetSignedRedirectUrl(v string) *SubmitAntchainAtoFrontSignRequest {
	s.SignedRedirectUrl = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetTemplateList(v string) *SubmitAntchainAtoFrontSignRequest {
	s.TemplateList = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetAlipayUserId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.AlipayUserId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantName(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantName = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantTag(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantTag = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantSignOrder(v int64) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantSignOrder = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantSealId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantSealId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantIdType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantIdType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantIdNumber(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantLegalName(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantLegalName = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantLegalIdNumber(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantLegalIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetThirdSigner(v string) *SubmitAntchainAtoFrontSignRequest {
	s.ThirdSigner = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserOpenId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserOpenId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetMerchantAppId(v string) *SubmitAntchainAtoFrontSignRequest {
	s.MerchantAppId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserOrgIdNumber(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserOrgIdNumber = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserOrgIdType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserOrgIdType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetUserOrgName(v string) *SubmitAntchainAtoFrontSignRequest {
	s.UserOrgName = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetNeedFace(v bool) *SubmitAntchainAtoFrontSignRequest {
	s.NeedFace = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetSealType(v string) *SubmitAntchainAtoFrontSignRequest {
	s.SealType = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignRequest) SetWithholdSignScene(v string) *SubmitAntchainAtoFrontSignRequest {
	s.WithholdSignScene = &v
	return s
}

type SubmitAntchainAtoFrontSignResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署合同单号
	//
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
	// 电子签署流程ID
	//
	FlowId *string `json:"flow_id,omitempty" xml:"flow_id,omitempty"`
	// 签署用户ID
	//
	AccountId *string `json:"account_id,omitempty" xml:"account_id,omitempty"`
	// 签署信息，包括短链接、长链接、小程序链接等。
	SignInfo *string `json:"sign_info,omitempty" xml:"sign_info,omitempty"`
}

func (s SubmitAntchainAtoFrontSignResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoFrontSignResponse) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoFrontSignResponse) SetReqMsgId(v string) *SubmitAntchainAtoFrontSignResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetResultCode(v string) *SubmitAntchainAtoFrontSignResponse {
	s.ResultCode = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetResultMsg(v string) *SubmitAntchainAtoFrontSignResponse {
	s.ResultMsg = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetSignNo(v string) *SubmitAntchainAtoFrontSignResponse {
	s.SignNo = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetFlowId(v string) *SubmitAntchainAtoFrontSignResponse {
	s.FlowId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetAccountId(v string) *SubmitAntchainAtoFrontSignResponse {
	s.AccountId = &v
	return s
}

func (s *SubmitAntchainAtoFrontSignResponse) SetSignInfo(v string) *SubmitAntchainAtoFrontSignResponse {
	s.SignInfo = &v
	return s
}

type SyncAntchainAtoFrontTradeRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 类型
	// 1. orderFullInfo ， 订单所有信息同步
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// json.toString
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true"`
}

func (s SyncAntchainAtoFrontTradeRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFrontTradeRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFrontTradeRequest) SetAuthToken(v string) *SyncAntchainAtoFrontTradeRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeRequest) SetProductInstanceId(v string) *SyncAntchainAtoFrontTradeRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeRequest) SetType(v string) *SyncAntchainAtoFrontTradeRequest {
	s.Type = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeRequest) SetBizContent(v string) *SyncAntchainAtoFrontTradeRequest {
	s.BizContent = &v
	return s
}

type SyncAntchainAtoFrontTradeResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回信息
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s SyncAntchainAtoFrontTradeResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFrontTradeResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFrontTradeResponse) SetReqMsgId(v string) *SyncAntchainAtoFrontTradeResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeResponse) SetResultCode(v string) *SyncAntchainAtoFrontTradeResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeResponse) SetResultMsg(v string) *SyncAntchainAtoFrontTradeResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoFrontTradeResponse) SetResponseData(v string) *SyncAntchainAtoFrontTradeResponse {
	s.ResponseData = &v
	return s
}

type RetryAntchainAtoWithholdPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
	// 第几期
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" require:"true" minimum:"1"`
}

func (s RetryAntchainAtoWithholdPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdPlanRequest) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdPlanRequest) SetAuthToken(v string) *RetryAntchainAtoWithholdPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanRequest) SetProductInstanceId(v string) *RetryAntchainAtoWithholdPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanRequest) SetOrderId(v string) *RetryAntchainAtoWithholdPlanRequest {
	s.OrderId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanRequest) SetPeriodNum(v int64) *RetryAntchainAtoWithholdPlanRequest {
	s.PeriodNum = &v
	return s
}

type RetryAntchainAtoWithholdPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RetryAntchainAtoWithholdPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdPlanResponse) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdPlanResponse) SetReqMsgId(v string) *RetryAntchainAtoWithholdPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanResponse) SetResultCode(v string) *RetryAntchainAtoWithholdPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanResponse) SetResultMsg(v string) *RetryAntchainAtoWithholdPlanResponse {
	s.ResultMsg = &v
	return s
}

type ConfirmAntchainAtoWithholdSignasyncunsignRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 操作动作
	// 同意：AGREE
	// 拒绝：REFUSE
	Operate *string `json:"operate,omitempty" xml:"operate,omitempty" require:"true" maxLength:"16" minLength:"1"`
	// 拒绝原因码,商户拒绝时必填。
	// USER_OWE_MONEY：用户账户存在欠费订单
	// USER_IN_SERVICE：用户有进行的订单
	RefuseReasonCode *string `json:"refuse_reason_code,omitempty" xml:"refuse_reason_code,omitempty" maxLength:"16" minLength:"1"`
	// 用户欠款金额，单位为分
	// refuse_reason_code=USER_OWE_MONEY时必填
	UserOweMoney *int64 `json:"user_owe_money,omitempty" xml:"user_owe_money,omitempty" minimum:"1"`
	// 用户进行中的服务
	// refuse_reason_code=USER_IN_SERVICE时必填
	UserInService *string `json:"user_in_service,omitempty" xml:"user_in_service,omitempty" maxLength:"128" minLength:"1"`
}

func (s ConfirmAntchainAtoWithholdSignasyncunsignRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmAntchainAtoWithholdSignasyncunsignRequest) GoString() string {
	return s.String()
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetAuthToken(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.AuthToken = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetProductInstanceId(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetOrderId(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.OrderId = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetOperate(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.Operate = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetRefuseReasonCode(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.RefuseReasonCode = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetUserOweMoney(v int64) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.UserOweMoney = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignRequest) SetUserInService(v string) *ConfirmAntchainAtoWithholdSignasyncunsignRequest {
	s.UserInService = &v
	return s
}

type ConfirmAntchainAtoWithholdSignasyncunsignResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s ConfirmAntchainAtoWithholdSignasyncunsignResponse) String() string {
	return tea.Prettify(s)
}

func (s ConfirmAntchainAtoWithholdSignasyncunsignResponse) GoString() string {
	return s.String()
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignResponse) SetReqMsgId(v string) *ConfirmAntchainAtoWithholdSignasyncunsignResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignResponse) SetResultCode(v string) *ConfirmAntchainAtoWithholdSignasyncunsignResponse {
	s.ResultCode = &v
	return s
}

func (s *ConfirmAntchainAtoWithholdSignasyncunsignResponse) SetResultMsg(v string) *ConfirmAntchainAtoWithholdSignasyncunsignResponse {
	s.ResultMsg = &v
	return s
}

type UploadAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 返回的文件fileItemNo编号
	FileItemNo *string `json:"file_item_no,omitempty" xml:"file_item_no,omitempty" require:"true"`
	// 上传的pdf文件，需要以.pdf后缀结尾
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
}

func (s UploadAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoFundFlowRequest) SetAuthToken(v string) *UploadAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *UploadAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetMerchantId(v string) *UploadAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetOrderId(v string) *UploadAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetSignNo(v string) *UploadAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetFileItemNo(v string) *UploadAntchainAtoFundFlowRequest {
	s.FileItemNo = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetFileObject(v io.Reader) *UploadAntchainAtoFundFlowRequest {
	s.FileObject = v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetFileObjectName(v string) *UploadAntchainAtoFundFlowRequest {
	s.FileObjectName = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetFileId(v string) *UploadAntchainAtoFundFlowRequest {
	s.FileId = &v
	return s
}

func (s *UploadAntchainAtoFundFlowRequest) SetFundId(v string) *UploadAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

type UploadAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UploadAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoFundFlowResponse) SetReqMsgId(v string) *UploadAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoFundFlowResponse) SetResultCode(v string) *UploadAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoFundFlowResponse) SetResultMsg(v string) *UploadAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

type GetAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 合同类型
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
}

func (s GetAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundFlowRequest) SetAuthToken(v string) *GetAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *GetAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundFlowRequest) SetMerchantId(v string) *GetAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundFlowRequest) SetOrderId(v string) *GetAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundFlowRequest) SetContractType(v string) *GetAntchainAtoFundFlowRequest {
	s.ContractType = &v
	return s
}

func (s *GetAntchainAtoFundFlowRequest) SetFundId(v string) *GetAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

type GetAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// 需要落章的合同列表，需要status状态为FINISH可以落章
	ContractList *string `json:"contract_list,omitempty" xml:"contract_list,omitempty"`
}

func (s GetAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundFlowResponse) SetReqMsgId(v string) *GetAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundFlowResponse) SetResultCode(v string) *GetAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundFlowResponse) SetResultMsg(v string) *GetAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundFlowResponse) SetOrderId(v string) *GetAntchainAtoFundFlowResponse {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundFlowResponse) SetContractList(v string) *GetAntchainAtoFundFlowResponse {
	s.ContractList = &v
	return s
}

type RefuseAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 填写拒绝落章原因，如果同意则不用填写
	SignReason *string `json:"sign_reason,omitempty" xml:"sign_reason,omitempty"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
}

func (s RefuseAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s RefuseAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *RefuseAntchainAtoFundFlowRequest) SetAuthToken(v string) *RefuseAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *RefuseAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetMerchantId(v string) *RefuseAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetOrderId(v string) *RefuseAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetSignNo(v string) *RefuseAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetSignReason(v string) *RefuseAntchainAtoFundFlowRequest {
	s.SignReason = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowRequest) SetFundId(v string) *RefuseAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

type RefuseAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RefuseAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s RefuseAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *RefuseAntchainAtoFundFlowResponse) SetReqMsgId(v string) *RefuseAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowResponse) SetResultCode(v string) *RefuseAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *RefuseAntchainAtoFundFlowResponse) SetResultMsg(v string) *RefuseAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

type AuthAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 签署的电子合同ID
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 签署区域的tag，和发起签署流程的机构的tag对应
	Tag *string `json:"tag,omitempty" xml:"tag,omitempty" require:"true"`
}

func (s AuthAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoFundFlowRequest) SetAuthToken(v string) *AuthAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *AuthAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *AuthAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AuthAntchainAtoFundFlowRequest) SetMerchantId(v string) *AuthAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *AuthAntchainAtoFundFlowRequest) SetOrderId(v string) *AuthAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *AuthAntchainAtoFundFlowRequest) SetSignNo(v string) *AuthAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *AuthAntchainAtoFundFlowRequest) SetTag(v string) *AuthAntchainAtoFundFlowRequest {
	s.Tag = &v
	return s
}

type AuthAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署最后落签的签署区域id列表
	SignFieldIds *string `json:"sign_field_ids,omitempty" xml:"sign_field_ids,omitempty"`
}

func (s AuthAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoFundFlowResponse) SetReqMsgId(v string) *AuthAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AuthAntchainAtoFundFlowResponse) SetResultCode(v string) *AuthAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *AuthAntchainAtoFundFlowResponse) SetResultMsg(v string) *AuthAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *AuthAntchainAtoFundFlowResponse) SetSignFieldIds(v string) *AuthAntchainAtoFundFlowResponse {
	s.SignFieldIds = &v
	return s
}

type CreateAntchainAtoWithholdActivepayRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50"`
	// 第几期,当支付类型为PERFORMANCE或为空必填
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" minimum:"1"`
	// 支付类型
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty" maxLength:"64" minLength:"1"`
	// 支付渠道，非必填。可选值：JSAPI-JSAPI支付，APP-APP支付。默认值：JSAPI
	PayChannel *string `json:"pay_channel,omitempty" xml:"pay_channel,omitempty" maxLength:"64" minLength:"1"`
	// 支付金额，单位为分
	// 当支付类型非PERFORMANCE或为空必填
	PayAmount *int64 `json:"pay_amount,omitempty" xml:"pay_amount,omitempty" minimum:"1"`
	// 经营分账标识Y/N
	// 当pay_type=BUYOUT、PENALTY、MULTI_PAY必填。
	OperationDivideFlag *string `json:"operation_divide_flag,omitempty" xml:"operation_divide_flag,omitempty" maxLength:"1" minLength:"1"`
	// 当operation_divide_flag=Y 必填
	// 经营分账收入列表，最多10条，分账比例与正常限制一致。
	OperationDivideTransInList []*OperationDivideTransInModel `json:"operation_divide_trans_in_list,omitempty" xml:"operation_divide_trans_in_list,omitempty" type:"Repeated"`
	// 单期支付明细列表
	// 当pay_type=MULTI_PAY必填。
	MultiPayDetail []*SingleTermDetail `json:"multi_pay_detail,omitempty" xml:"multi_pay_detail,omitempty" type:"Repeated"`
	// 支付申请号，用于区分在一笔订单同一支付类型的多笔支付请求。
	// 当支付类型非MULTI_PAY或为空时必填
	PayApplyNo *int64 `json:"pay_apply_no,omitempty" xml:"pay_apply_no,omitempty" maximum:"10" minimum:"1"`
	// 回调地址
	ReturnUrl *string `json:"return_url,omitempty" xml:"return_url,omitempty"`
}

func (s CreateAntchainAtoWithholdActivepayRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdActivepayRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetAuthToken(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetProductInstanceId(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetOrderId(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.OrderId = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetPeriodNum(v int64) *CreateAntchainAtoWithholdActivepayRequest {
	s.PeriodNum = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetPayType(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.PayType = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetPayChannel(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.PayChannel = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetPayAmount(v int64) *CreateAntchainAtoWithholdActivepayRequest {
	s.PayAmount = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetOperationDivideFlag(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.OperationDivideFlag = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetOperationDivideTransInList(v []*OperationDivideTransInModel) *CreateAntchainAtoWithholdActivepayRequest {
	s.OperationDivideTransInList = v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetMultiPayDetail(v []*SingleTermDetail) *CreateAntchainAtoWithholdActivepayRequest {
	s.MultiPayDetail = v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetPayApplyNo(v int64) *CreateAntchainAtoWithholdActivepayRequest {
	s.PayApplyNo = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayRequest) SetReturnUrl(v string) *CreateAntchainAtoWithholdActivepayRequest {
	s.ReturnUrl = &v
	return s
}

type CreateAntchainAtoWithholdActivepayResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 支付宝支付订单号，用于拉起主动支付页面
	TradeNo *string `json:"trade_no,omitempty" xml:"trade_no,omitempty"`
	// 单据支付字符串
	// app场景：返回签名字符串
	// h5场景：返回支付链接
	OrderStr *string `json:"order_str,omitempty" xml:"order_str,omitempty"`
}

func (s CreateAntchainAtoWithholdActivepayResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdActivepayResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdActivepayResponse) SetReqMsgId(v string) *CreateAntchainAtoWithholdActivepayResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayResponse) SetResultCode(v string) *CreateAntchainAtoWithholdActivepayResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayResponse) SetResultMsg(v string) *CreateAntchainAtoWithholdActivepayResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayResponse) SetTradeNo(v string) *CreateAntchainAtoWithholdActivepayResponse {
	s.TradeNo = &v
	return s
}

func (s *CreateAntchainAtoWithholdActivepayResponse) SetOrderStr(v string) *CreateAntchainAtoWithholdActivepayResponse {
	s.OrderStr = &v
	return s
}

type QueryAntchainAtoWithholdActivepayRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 第几期,当支付类型为PERFORMANCE或为空必填
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" minimum:"1"`
	// 支付宝支付订单号，当传递此单号时，只会返回当前单据
	TradeNo *string `json:"trade_no,omitempty" xml:"trade_no,omitempty" maxLength:"64"`
	// 支付类型
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty" maxLength:"64" minLength:"1"`
	// 无用字段，无需关注
	PayChannel *string `json:"pay_channel,omitempty" xml:"pay_channel,omitempty" maxLength:"64"`
	// 支付申请号，用于区分在一笔订单同一支付类型的多笔支付请求。
	// 当支付类型非MULTI_PAY或为空时必填
	PayApplyNo *int64 `json:"pay_apply_no,omitempty" xml:"pay_apply_no,omitempty" minimum:"1"`
}

func (s QueryAntchainAtoWithholdActivepayRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdActivepayRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetAuthToken(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetProductInstanceId(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetOrderId(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.OrderId = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetPeriodNum(v int64) *QueryAntchainAtoWithholdActivepayRequest {
	s.PeriodNum = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetTradeNo(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.TradeNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetPayType(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.PayType = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetPayChannel(v string) *QueryAntchainAtoWithholdActivepayRequest {
	s.PayChannel = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayRequest) SetPayApplyNo(v int64) *QueryAntchainAtoWithholdActivepayRequest {
	s.PayApplyNo = &v
	return s
}

type QueryAntchainAtoWithholdActivepayResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 当前支付单
	CurrentOrder *ActivePayOrder `json:"current_order,omitempty" xml:"current_order,omitempty"`
	// 主动支付单列表，当不通过trade_no查询时有值
	Orders []*ActivePayOrder `json:"orders,omitempty" xml:"orders,omitempty" type:"Repeated"`
}

func (s QueryAntchainAtoWithholdActivepayResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdActivepayResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdActivepayResponse) SetReqMsgId(v string) *QueryAntchainAtoWithholdActivepayResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayResponse) SetResultCode(v string) *QueryAntchainAtoWithholdActivepayResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayResponse) SetResultMsg(v string) *QueryAntchainAtoWithholdActivepayResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayResponse) SetCurrentOrder(v *ActivePayOrder) *QueryAntchainAtoWithholdActivepayResponse {
	s.CurrentOrder = v
	return s
}

func (s *QueryAntchainAtoWithholdActivepayResponse) SetOrders(v []*ActivePayOrder) *QueryAntchainAtoWithholdActivepayResponse {
	s.Orders = v
	return s
}

type CancelAntchainAtoWithholdActivepayRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 第几期
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty"`
	// 支付宝支付订单号，当传递此单号时，只会取消指定单据号，不传递时取消当前代扣
	TradeNo *string `json:"trade_no,omitempty" xml:"trade_no,omitempty"`
	// 支付类型，默认履约
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty"`
	// 支付申请号，在多期支付场景必填
	PayApplyNo *int64 `json:"pay_apply_no,omitempty" xml:"pay_apply_no,omitempty"`
}

func (s CancelAntchainAtoWithholdActivepayRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoWithholdActivepayRequest) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetAuthToken(v string) *CancelAntchainAtoWithholdActivepayRequest {
	s.AuthToken = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetProductInstanceId(v string) *CancelAntchainAtoWithholdActivepayRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetOrderId(v string) *CancelAntchainAtoWithholdActivepayRequest {
	s.OrderId = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetPeriodNum(v int64) *CancelAntchainAtoWithholdActivepayRequest {
	s.PeriodNum = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetTradeNo(v string) *CancelAntchainAtoWithholdActivepayRequest {
	s.TradeNo = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetPayType(v string) *CancelAntchainAtoWithholdActivepayRequest {
	s.PayType = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayRequest) SetPayApplyNo(v int64) *CancelAntchainAtoWithholdActivepayRequest {
	s.PayApplyNo = &v
	return s
}

type CancelAntchainAtoWithholdActivepayResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 取消的单号
	TradeNo *string `json:"trade_no,omitempty" xml:"trade_no,omitempty"`
}

func (s CancelAntchainAtoWithholdActivepayResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoWithholdActivepayResponse) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoWithholdActivepayResponse) SetReqMsgId(v string) *CancelAntchainAtoWithholdActivepayResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayResponse) SetResultCode(v string) *CancelAntchainAtoWithholdActivepayResponse {
	s.ResultCode = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayResponse) SetResultMsg(v string) *CancelAntchainAtoWithholdActivepayResponse {
	s.ResultMsg = &v
	return s
}

func (s *CancelAntchainAtoWithholdActivepayResponse) SetTradeNo(v string) *CancelAntchainAtoWithholdActivepayResponse {
	s.TradeNo = &v
	return s
}

type CancelAntchainAtoFundPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 取消原因
	// ACTIVE_REDEEM:自主赎回
	// RENTING_OUT_REDEEM:退租赎回
	// RENTING_AND_RESALE_REDEEM:租转售赎回
	CancelReason *string `json:"cancel_reason,omitempty" xml:"cancel_reason,omitempty" require:"true"`
	// 融资单的资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" maxLength:"64"`
	// 操作
	Operation *string `json:"operation,omitempty" xml:"operation,omitempty" maxLength:"64"`
	// 赎回金额,单位为分,取消并赎回时必填
	RedeemAmount *int64 `json:"redeem_amount,omitempty" xml:"redeem_amount,omitempty" minimum:"10"`
	// 赎回类型，为空默认为 TRANSFER
	// 转账代偿：TRANSFER
	// 代扣代偿：WITHHOLD
	RedeemType *string `json:"redeem_type,omitempty" xml:"redeem_type,omitempty" maxLength:"64"`
}

func (s CancelAntchainAtoFundPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoFundPlanRequest) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoFundPlanRequest) SetAuthToken(v string) *CancelAntchainAtoFundPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetProductInstanceId(v string) *CancelAntchainAtoFundPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetOrderId(v string) *CancelAntchainAtoFundPlanRequest {
	s.OrderId = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetMerchantId(v string) *CancelAntchainAtoFundPlanRequest {
	s.MerchantId = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetCancelReason(v string) *CancelAntchainAtoFundPlanRequest {
	s.CancelReason = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetFundId(v string) *CancelAntchainAtoFundPlanRequest {
	s.FundId = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetOperation(v string) *CancelAntchainAtoFundPlanRequest {
	s.Operation = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetRedeemAmount(v int64) *CancelAntchainAtoFundPlanRequest {
	s.RedeemAmount = &v
	return s
}

func (s *CancelAntchainAtoFundPlanRequest) SetRedeemType(v string) *CancelAntchainAtoFundPlanRequest {
	s.RedeemType = &v
	return s
}

type CancelAntchainAtoFundPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CancelAntchainAtoFundPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoFundPlanResponse) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoFundPlanResponse) SetReqMsgId(v string) *CancelAntchainAtoFundPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CancelAntchainAtoFundPlanResponse) SetResultCode(v string) *CancelAntchainAtoFundPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *CancelAntchainAtoFundPlanResponse) SetResultMsg(v string) *CancelAntchainAtoFundPlanResponse {
	s.ResultMsg = &v
	return s
}

type CallbackAntchainAtoFundNotifyRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// ASYNC_UNSIGN_APPLY
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// 数据
	Data *string `json:"data,omitempty" xml:"data,omitempty" require:"true"`
}

func (s CallbackAntchainAtoFundNotifyRequest) String() string {
	return tea.Prettify(s)
}

func (s CallbackAntchainAtoFundNotifyRequest) GoString() string {
	return s.String()
}

func (s *CallbackAntchainAtoFundNotifyRequest) SetAuthToken(v string) *CallbackAntchainAtoFundNotifyRequest {
	s.AuthToken = &v
	return s
}

func (s *CallbackAntchainAtoFundNotifyRequest) SetProductInstanceId(v string) *CallbackAntchainAtoFundNotifyRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CallbackAntchainAtoFundNotifyRequest) SetType(v string) *CallbackAntchainAtoFundNotifyRequest {
	s.Type = &v
	return s
}

func (s *CallbackAntchainAtoFundNotifyRequest) SetData(v string) *CallbackAntchainAtoFundNotifyRequest {
	s.Data = &v
	return s
}

type CallbackAntchainAtoFundNotifyResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CallbackAntchainAtoFundNotifyResponse) String() string {
	return tea.Prettify(s)
}

func (s CallbackAntchainAtoFundNotifyResponse) GoString() string {
	return s.String()
}

func (s *CallbackAntchainAtoFundNotifyResponse) SetReqMsgId(v string) *CallbackAntchainAtoFundNotifyResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CallbackAntchainAtoFundNotifyResponse) SetResultCode(v string) *CallbackAntchainAtoFundNotifyResponse {
	s.ResultCode = &v
	return s
}

func (s *CallbackAntchainAtoFundNotifyResponse) SetResultMsg(v string) *CallbackAntchainAtoFundNotifyResponse {
	s.ResultMsg = &v
	return s
}

type SyncAntchainAtoTradeFinanceloanapplyRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 融资放款申请接口
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true"`
	// 资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" maxLength:"64"`
	// 类型
	// ● 默认为：ORDER, 单订单申请
	// ● PACKAGE_ORDER , 资产包订单模式
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// 资产包id
	// type = PACKAGE_ORDER ， 必填
	AssetPackageId *string `json:"asset_package_id,omitempty" xml:"asset_package_id,omitempty" maxLength:"50" minLength:"6"`
	// type = PACKAGE_ORDER ， 必填
	//
	// ● APPEND: 追加订单列表
	// ● FINIISH : 结束
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// 订单id列表的jsonArray
	OrderIdList *string `json:"order_id_list,omitempty" xml:"order_id_list,omitempty"`
}

func (s SyncAntchainAtoTradeFinanceloanapplyRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeFinanceloanapplyRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetAuthToken(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetOrderId(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetMerchantId(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetMerchantName(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.MerchantName = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetFundId(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.FundId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetType(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.Type = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetAssetPackageId(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.AssetPackageId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetStage(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.Stage = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyRequest) SetOrderIdList(v string) *SyncAntchainAtoTradeFinanceloanapplyRequest {
	s.OrderIdList = &v
	return s
}

type SyncAntchainAtoTradeFinanceloanapplyResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// 非法的订单列表
	IllegalOrderIdList []*string `json:"illegal_order_id_list,omitempty" xml:"illegal_order_id_list,omitempty" type:"Repeated"`
}

func (s SyncAntchainAtoTradeFinanceloanapplyResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeFinanceloanapplyResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetReqMsgId(v string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetResultCode(v string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetResultMsg(v string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetOrderId(v string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetMerchantId(v string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoTradeFinanceloanapplyResponse) SetIllegalOrderIdList(v []*string) *SyncAntchainAtoTradeFinanceloanapplyResponse {
	s.IllegalOrderIdList = v
	return s
}

type GetAntchainAtoTradeMerchantfulfillmentRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 履约期数，不填返回为所有履约期的履约信息
	// - 如果有填写，返回当前期数的履约信息，列表长度为1
	TermIdx *int64 `json:"term_idx,omitempty" xml:"term_idx,omitempty"`
}

func (s GetAntchainAtoTradeMerchantfulfillmentRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeMerchantfulfillmentRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeMerchantfulfillmentRequest) SetAuthToken(v string) *GetAntchainAtoTradeMerchantfulfillmentRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeMerchantfulfillmentRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentRequest) SetOrderId(v string) *GetAntchainAtoTradeMerchantfulfillmentRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentRequest) SetMerchantId(v string) *GetAntchainAtoTradeMerchantfulfillmentRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentRequest) SetTermIdx(v int64) *GetAntchainAtoTradeMerchantfulfillmentRequest {
	s.TermIdx = &v
	return s
}

type GetAntchainAtoTradeMerchantfulfillmentResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回值为 「MerchantFulfillmentResp」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeMerchantfulfillmentResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeMerchantfulfillmentResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeMerchantfulfillmentResponse) SetReqMsgId(v string) *GetAntchainAtoTradeMerchantfulfillmentResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentResponse) SetResultCode(v string) *GetAntchainAtoTradeMerchantfulfillmentResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentResponse) SetResultMsg(v string) *GetAntchainAtoTradeMerchantfulfillmentResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantfulfillmentResponse) SetResponseData(v string) *GetAntchainAtoTradeMerchantfulfillmentResponse {
	s.ResponseData = &v
	return s
}

type SyncAntchainAtoFundMerchantpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// json字符串,填入「MerchantPromiseReq」的json字符串
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true" minLength:"1"`
	// 资方公司社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" maxLength:"64"`
}

func (s SyncAntchainAtoFundMerchantpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundMerchantpromiseRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetAuthToken(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetProductInstanceId(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetOrderId(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetMerchantId(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetBizContent(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.BizContent = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseRequest) SetFundId(v string) *SyncAntchainAtoFundMerchantpromiseRequest {
	s.FundId = &v
	return s
}

type SyncAntchainAtoFundMerchantpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// 订单所属商家社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
}

func (s SyncAntchainAtoFundMerchantpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundMerchantpromiseResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundMerchantpromiseResponse) SetReqMsgId(v string) *SyncAntchainAtoFundMerchantpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseResponse) SetResultCode(v string) *SyncAntchainAtoFundMerchantpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseResponse) SetResultMsg(v string) *SyncAntchainAtoFundMerchantpromiseResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseResponse) SetOrderId(v string) *SyncAntchainAtoFundMerchantpromiseResponse {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundMerchantpromiseResponse) SetMerchantId(v string) *SyncAntchainAtoFundMerchantpromiseResponse {
	s.MerchantId = &v
	return s
}

type SyncAntchainAtoFundFinanceloanresultsRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 商家的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// json字符串,填入「FinanceLoanResultsReq」的json字符串
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true" minLength:"1"`
	// 资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" maxLength:"64"`
}

func (s SyncAntchainAtoFundFinanceloanresultsRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFinanceloanresultsRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetAuthToken(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetProductInstanceId(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetOrderId(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetMerchantId(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetBizContent(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.BizContent = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsRequest) SetFundId(v string) *SyncAntchainAtoFundFinanceloanresultsRequest {
	s.FundId = &v
	return s
}

type SyncAntchainAtoFundFinanceloanresultsResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// "ERROR": 放款同步异常
	// “SUCCESS":放款同步成功
	LoanResult *string `json:"loan_result,omitempty" xml:"loan_result,omitempty"`
}

func (s SyncAntchainAtoFundFinanceloanresultsResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFinanceloanresultsResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetReqMsgId(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetResultCode(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetResultMsg(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetOrderId(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetMerchantId(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceloanresultsResponse) SetLoanResult(v string) *SyncAntchainAtoFundFinanceloanresultsResponse {
	s.LoanResult = &v
	return s
}

type GetAntchainAtoFundUserpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// 资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" maxLength:"64"`
}

func (s GetAntchainAtoFundUserpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundUserpromiseRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundUserpromiseRequest) SetAuthToken(v string) *GetAntchainAtoFundUserpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseRequest) SetProductInstanceId(v string) *GetAntchainAtoFundUserpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseRequest) SetOrderId(v string) *GetAntchainAtoFundUserpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseRequest) SetMerchantId(v string) *GetAntchainAtoFundUserpromiseRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseRequest) SetFundId(v string) *GetAntchainAtoFundUserpromiseRequest {
	s.FundId = &v
	return s
}

type GetAntchainAtoFundUserpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回值为「OrderPromise」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoFundUserpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundUserpromiseResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundUserpromiseResponse) SetReqMsgId(v string) *GetAntchainAtoFundUserpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseResponse) SetResultCode(v string) *GetAntchainAtoFundUserpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseResponse) SetResultMsg(v string) *GetAntchainAtoFundUserpromiseResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundUserpromiseResponse) SetResponseData(v string) *GetAntchainAtoFundUserpromiseResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoTradeUserperformanceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 商家公司社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s GetAntchainAtoTradeUserperformanceRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeUserperformanceRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeUserperformanceRequest) SetAuthToken(v string) *GetAntchainAtoTradeUserperformanceRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeUserperformanceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceRequest) SetOrderId(v string) *GetAntchainAtoTradeUserperformanceRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceRequest) SetMerchantId(v string) *GetAntchainAtoTradeUserperformanceRequest {
	s.MerchantId = &v
	return s
}

type GetAntchainAtoTradeUserperformanceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 「UserPerformanceInfo」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeUserperformanceResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeUserperformanceResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeUserperformanceResponse) SetReqMsgId(v string) *GetAntchainAtoTradeUserperformanceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceResponse) SetResultCode(v string) *GetAntchainAtoTradeUserperformanceResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceResponse) SetResultMsg(v string) *GetAntchainAtoTradeUserperformanceResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeUserperformanceResponse) SetResponseData(v string) *GetAntchainAtoTradeUserperformanceResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoTradeMerchantperformanceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s GetAntchainAtoTradeMerchantperformanceRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeMerchantperformanceRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeMerchantperformanceRequest) SetAuthToken(v string) *GetAntchainAtoTradeMerchantperformanceRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeMerchantperformanceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceRequest) SetOrderId(v string) *GetAntchainAtoTradeMerchantperformanceRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceRequest) SetMerchantId(v string) *GetAntchainAtoTradeMerchantperformanceRequest {
	s.MerchantId = &v
	return s
}

type GetAntchainAtoTradeMerchantperformanceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 「MerchantPerformanceInfo」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeMerchantperformanceResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeMerchantperformanceResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeMerchantperformanceResponse) SetReqMsgId(v string) *GetAntchainAtoTradeMerchantperformanceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceResponse) SetResultCode(v string) *GetAntchainAtoTradeMerchantperformanceResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceResponse) SetResultMsg(v string) *GetAntchainAtoTradeMerchantperformanceResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeMerchantperformanceResponse) SetResponseData(v string) *GetAntchainAtoTradeMerchantperformanceResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoFundUserperformanceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 订单所属融资公司的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s GetAntchainAtoFundUserperformanceRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundUserperformanceRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundUserperformanceRequest) SetAuthToken(v string) *GetAntchainAtoFundUserperformanceRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceRequest) SetProductInstanceId(v string) *GetAntchainAtoFundUserperformanceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceRequest) SetOrderId(v string) *GetAntchainAtoFundUserperformanceRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceRequest) SetMerchantId(v string) *GetAntchainAtoFundUserperformanceRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceRequest) SetFundId(v string) *GetAntchainAtoFundUserperformanceRequest {
	s.FundId = &v
	return s
}

type GetAntchainAtoFundUserperformanceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 「UserPerformanceInfo」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoFundUserperformanceResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundUserperformanceResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundUserperformanceResponse) SetReqMsgId(v string) *GetAntchainAtoFundUserperformanceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceResponse) SetResultCode(v string) *GetAntchainAtoFundUserperformanceResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceResponse) SetResultMsg(v string) *GetAntchainAtoFundUserperformanceResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundUserperformanceResponse) SetResponseData(v string) *GetAntchainAtoFundUserperformanceResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoFundMerchantperformanceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 订单所属融资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s GetAntchainAtoFundMerchantperformanceRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundMerchantperformanceRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundMerchantperformanceRequest) SetAuthToken(v string) *GetAntchainAtoFundMerchantperformanceRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceRequest) SetProductInstanceId(v string) *GetAntchainAtoFundMerchantperformanceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceRequest) SetOrderId(v string) *GetAntchainAtoFundMerchantperformanceRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceRequest) SetMerchantId(v string) *GetAntchainAtoFundMerchantperformanceRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceRequest) SetFundId(v string) *GetAntchainAtoFundMerchantperformanceRequest {
	s.FundId = &v
	return s
}

type GetAntchainAtoFundMerchantperformanceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 「MerchantPerformanceInfo」的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoFundMerchantperformanceResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundMerchantperformanceResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundMerchantperformanceResponse) SetReqMsgId(v string) *GetAntchainAtoFundMerchantperformanceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceResponse) SetResultCode(v string) *GetAntchainAtoFundMerchantperformanceResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceResponse) SetResultMsg(v string) *GetAntchainAtoFundMerchantperformanceResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundMerchantperformanceResponse) SetResponseData(v string) *GetAntchainAtoFundMerchantperformanceResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoFundOrderfullinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单Id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 订单所属商户的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 123
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
}

func (s GetAntchainAtoFundOrderfullinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundOrderfullinfoRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetAuthToken(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetProductInstanceId(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetOrderId(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetMerchantId(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetFundId(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.FundId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoRequest) SetBizType(v string) *GetAntchainAtoFundOrderfullinfoRequest {
	s.BizType = &v
	return s
}

type GetAntchainAtoFundOrderfullinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// OrderFullInfoResp的json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoFundOrderfullinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundOrderfullinfoResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundOrderfullinfoResponse) SetReqMsgId(v string) *GetAntchainAtoFundOrderfullinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoResponse) SetResultCode(v string) *GetAntchainAtoFundOrderfullinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoResponse) SetResultMsg(v string) *GetAntchainAtoFundOrderfullinfoResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundOrderfullinfoResponse) SetResponseData(v string) *GetAntchainAtoFundOrderfullinfoResponse {
	s.ResponseData = &v
	return s
}

type UploadAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	//
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	//
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 模板id
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty" require:"true"`
	// 合同签署时间，格式为yyyy-MM-dd HH:mm:ss
	SignTime *string `json:"sign_time,omitempty" xml:"sign_time,omitempty" require:"true"`
	// 上传的pdf文件，需要以.pdf后缀结尾
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
}

func (s UploadAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignFlowRequest) SetAuthToken(v string) *UploadAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *UploadAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetMerchantId(v string) *UploadAntchainAtoSignFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetOrderId(v string) *UploadAntchainAtoSignFlowRequest {
	s.OrderId = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetSignNo(v string) *UploadAntchainAtoSignFlowRequest {
	s.SignNo = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetTemplateId(v string) *UploadAntchainAtoSignFlowRequest {
	s.TemplateId = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetSignTime(v string) *UploadAntchainAtoSignFlowRequest {
	s.SignTime = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetFileObject(v io.Reader) *UploadAntchainAtoSignFlowRequest {
	s.FileObject = v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetFileObjectName(v string) *UploadAntchainAtoSignFlowRequest {
	s.FileObjectName = &v
	return s
}

func (s *UploadAntchainAtoSignFlowRequest) SetFileId(v string) *UploadAntchainAtoSignFlowRequest {
	s.FileId = &v
	return s
}

type UploadAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 文件编号
	FileItemNo *string `json:"file_item_no,omitempty" xml:"file_item_no,omitempty"`
}

func (s UploadAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignFlowResponse) SetReqMsgId(v string) *UploadAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoSignFlowResponse) SetResultCode(v string) *UploadAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoSignFlowResponse) SetResultMsg(v string) *UploadAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadAntchainAtoSignFlowResponse) SetFileItemNo(v string) *UploadAntchainAtoSignFlowResponse {
	s.FileItemNo = &v
	return s
}

type CreateAntchainAtoWithholdRefundRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"128" minLength:"1"`
	// 第几期
	// 针对用户履约的第几期进行退款申请
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" minimum:"1"`
	// 外部系统传入的退款请求号
	RefundRequestNo *string `json:"refund_request_no,omitempty" xml:"refund_request_no,omitempty" require:"true" maxLength:"128" minLength:"1"`
	// 本次请求的退款金额，单位为分
	// 1234=12.34元
	RefundMoney *int64 `json:"refund_money,omitempty" xml:"refund_money,omitempty" require:"true" minimum:"1"`
	// 退款原因
	RefundReason *string `json:"refund_reason,omitempty" xml:"refund_reason,omitempty" maxLength:"200"`
	// 支付类型
	// ORDER_BUYOUT:买断金
	// ORDER_PENALTY:违约金
	// PERFORMANCE:正常履约（默认）
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty" maxLength:"64"`
	// 多期合并支付第几期
	PayApplyNo *int64 `json:"pay_apply_no,omitempty" xml:"pay_apply_no,omitempty" minimum:"1"`
}

func (s CreateAntchainAtoWithholdRefundRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdRefundRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetAuthToken(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetProductInstanceId(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetOrderId(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.OrderId = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetPeriodNum(v int64) *CreateAntchainAtoWithholdRefundRequest {
	s.PeriodNum = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetRefundRequestNo(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.RefundRequestNo = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetRefundMoney(v int64) *CreateAntchainAtoWithholdRefundRequest {
	s.RefundMoney = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetRefundReason(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.RefundReason = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetPayType(v string) *CreateAntchainAtoWithholdRefundRequest {
	s.PayType = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundRequest) SetPayApplyNo(v int64) *CreateAntchainAtoWithholdRefundRequest {
	s.PayApplyNo = &v
	return s
}

type CreateAntchainAtoWithholdRefundResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 外部系统传入的退款请求号
	RefundRequestNo *string `json:"refund_request_no,omitempty" xml:"refund_request_no,omitempty"`
	// ACCEPT : 受理成功
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 请求支付宝的退款单据号
	RefundOrderNo *string `json:"refund_order_no,omitempty" xml:"refund_order_no,omitempty"`
}

func (s CreateAntchainAtoWithholdRefundResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoWithholdRefundResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetReqMsgId(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetResultCode(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetResultMsg(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetRefundRequestNo(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.RefundRequestNo = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetStatus(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.Status = &v
	return s
}

func (s *CreateAntchainAtoWithholdRefundResponse) SetRefundOrderNo(v string) *CreateAntchainAtoWithholdRefundResponse {
	s.RefundOrderNo = &v
	return s
}

type QueryAntchainAtoWithholdRefundRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"128" minLength:"1"`
	// 几期
	// 针对用户履约的第几期进行退款申请
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" minimum:"1"`
	// 外部系统传入的退款请求号
	RefundRequestNo *string `json:"refund_request_no,omitempty" xml:"refund_request_no,omitempty" require:"true" maxLength:"128" minLength:"1"`
	// 支付类型
	// ORDER_BUYOUT:买断金
	// ORDER_PENALTY:违约金
	// PERFORMANCE:正常履约（默认）
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty" maxLength:"64"`
	// 第几次多期合并支付申请号
	PayApplyNo *int64 `json:"pay_apply_no,omitempty" xml:"pay_apply_no,omitempty" minimum:"1"`
}

func (s QueryAntchainAtoWithholdRefundRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdRefundRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetAuthToken(v string) *QueryAntchainAtoWithholdRefundRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetProductInstanceId(v string) *QueryAntchainAtoWithholdRefundRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetOrderId(v string) *QueryAntchainAtoWithholdRefundRequest {
	s.OrderId = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetPeriodNum(v int64) *QueryAntchainAtoWithholdRefundRequest {
	s.PeriodNum = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetRefundRequestNo(v string) *QueryAntchainAtoWithholdRefundRequest {
	s.RefundRequestNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetPayType(v string) *QueryAntchainAtoWithholdRefundRequest {
	s.PayType = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundRequest) SetPayApplyNo(v int64) *QueryAntchainAtoWithholdRefundRequest {
	s.PayApplyNo = &v
	return s
}

type QueryAntchainAtoWithholdRefundResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 外部系统传入的退款请求号
	RefundRequestNo *string `json:"refund_request_no,omitempty" xml:"refund_request_no,omitempty"`
	// 请求支付宝的退款单据号
	RefundOrderNo *string `json:"refund_order_no,omitempty" xml:"refund_order_no,omitempty"`
	// 退款请求状态
	// ● ACCEPT: 受理成功
	// ● PENDING: 需人工介入
	// ● SUCCESS: 成功
	// ● FAILED : 失败
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 退款失败原因
	RefundErrorMsg *string `json:"refund_error_msg,omitempty" xml:"refund_error_msg,omitempty"`
	// 本笔交易总退款金额，单位为分
	// 12300=123元
	TotalRefundAmount *int64 `json:"total_refund_amount,omitempty" xml:"total_refund_amount,omitempty"`
	// 本次退款申请的实际退款金额，单位为分
	// 12300=123元
	SendBackAmount *int64 `json:"send_back_amount,omitempty" xml:"send_back_amount,omitempty"`
	// 实际退款时间,13位时间戳（毫秒）
	GmtRefundPay *int64 `json:"gmt_refund_pay,omitempty" xml:"gmt_refund_pay,omitempty"`
}

func (s QueryAntchainAtoWithholdRefundResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdRefundResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetReqMsgId(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetResultCode(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetResultMsg(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetRefundRequestNo(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.RefundRequestNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetRefundOrderNo(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.RefundOrderNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetStatus(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.Status = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetRefundErrorMsg(v string) *QueryAntchainAtoWithholdRefundResponse {
	s.RefundErrorMsg = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetTotalRefundAmount(v int64) *QueryAntchainAtoWithholdRefundResponse {
	s.TotalRefundAmount = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetSendBackAmount(v int64) *QueryAntchainAtoWithholdRefundResponse {
	s.SendBackAmount = &v
	return s
}

func (s *QueryAntchainAtoWithholdRefundResponse) SetGmtRefundPay(v int64) *QueryAntchainAtoWithholdRefundResponse {
	s.GmtRefundPay = &v
	return s
}

type UpdateAntchainAtoTradeUserpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"49" minLength:"6"`
	// 商家社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"199" minLength:"1"`
	// 修改的用户履约期数
	TermIdx *int64 `json:"term_idx,omitempty" xml:"term_idx,omitempty" require:"true"`
	// 更新后的租金，单位为分
	// 1234=12.34元
	UpdatedRentalMoney *int64 `json:"updated_rental_money,omitempty" xml:"updated_rental_money,omitempty" require:"true"`
	// 调整原因，枚举
	// ● A01 : 违章罚金
	// ● A02 : 水电煤费用
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true" maxLength:"10" minLength:"1"`
	// 调整说明，本说明同步到支付宝账户备注中，需准确填写
	Desc *string `json:"desc,omitempty" xml:"desc,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s UpdateAntchainAtoTradeUserpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoTradeUserpromiseRequest) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetAuthToken(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetProductInstanceId(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetOrderId(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetMerchantId(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.MerchantId = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetTermIdx(v int64) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.TermIdx = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetUpdatedRentalMoney(v int64) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.UpdatedRentalMoney = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetReason(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.Reason = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseRequest) SetDesc(v string) *UpdateAntchainAtoTradeUserpromiseRequest {
	s.Desc = &v
	return s
}

type UpdateAntchainAtoTradeUserpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UpdateAntchainAtoTradeUserpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoTradeUserpromiseResponse) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoTradeUserpromiseResponse) SetReqMsgId(v string) *UpdateAntchainAtoTradeUserpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseResponse) SetResultCode(v string) *UpdateAntchainAtoTradeUserpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateAntchainAtoTradeUserpromiseResponse) SetResultMsg(v string) *UpdateAntchainAtoTradeUserpromiseResponse {
	s.ResultMsg = &v
	return s
}

type AllAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 分页查询结构体
	PageInfo *PageQuery `json:"page_info,omitempty" xml:"page_info,omitempty" require:"true"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty"`
	// 魔法库模板文件名称
	TemplateName *string `json:"template_name,omitempty" xml:"template_name,omitempty"`
	// 线上模板ID
	TemplateCodeProd *string `json:"template_code_prod,omitempty" xml:"template_code_prod,omitempty"`
}

func (s AllAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s AllAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *AllAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *AllAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *AllAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetPageInfo(v *PageQuery) *AllAntchainAtoInnerTemplateRequest {
	s.PageInfo = v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetTenantId(v string) *AllAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *AllAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetTemplateName(v string) *AllAntchainAtoInnerTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateRequest) SetTemplateCodeProd(v string) *AllAntchainAtoInnerTemplateRequest {
	s.TemplateCodeProd = &v
	return s
}

type AllAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板列表数据
	TemplateList *string `json:"template_list,omitempty" xml:"template_list,omitempty"`
}

func (s AllAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s AllAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *AllAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *AllAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateResponse) SetResultCode(v string) *AllAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *AllAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *AllAntchainAtoInnerTemplateResponse) SetTemplateList(v string) *AllAntchainAtoInnerTemplateResponse {
	s.TemplateList = &v
	return s
}

type ListAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 分页查询
	PageInfo *PageQuery `json:"page_info,omitempty" xml:"page_info,omitempty" require:"true"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
}

func (s ListAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s ListAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *ListAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *ListAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *ListAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateRequest) SetPageInfo(v *PageQuery) *ListAntchainAtoInnerTemplateRequest {
	s.PageInfo = v
	return s
}

func (s *ListAntchainAtoInnerTemplateRequest) SetTenantId(v string) *ListAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *ListAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

type ListAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板列表数据
	TemplateList *string `json:"template_list,omitempty" xml:"template_list,omitempty"`
}

func (s ListAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s ListAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *ListAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *ListAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateResponse) SetResultCode(v string) *ListAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *ListAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *ListAntchainAtoInnerTemplateResponse) SetTemplateList(v string) *ListAntchainAtoInnerTemplateResponse {
	s.TemplateList = &v
	return s
}

type DetailAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	//
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库模板版本
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty" require:"true"`
}

func (s DetailAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s DetailAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *DetailAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *DetailAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *DetailAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateRequest) SetTenantId(v string) *DetailAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *DetailAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateRequest) SetTemplateVersion(v string) *DetailAntchainAtoInnerTemplateRequest {
	s.TemplateVersion = &v
	return s
}

type DetailAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板详情信息
	TemplateInfo *string `json:"template_info,omitempty" xml:"template_info,omitempty"`
}

func (s DetailAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s DetailAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *DetailAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *DetailAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateResponse) SetResultCode(v string) *DetailAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *DetailAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *DetailAntchainAtoInnerTemplateResponse) SetTemplateInfo(v string) *DetailAntchainAtoInnerTemplateResponse {
	s.TemplateInfo = &v
	return s
}

type CreateAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	//
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 创建的模板名称
	TemplateName *string `json:"template_name,omitempty" xml:"template_name,omitempty" require:"true" maxLength:"32"`
	// 文件oss存储的key
	FileKey *string `json:"file_key,omitempty" xml:"file_key,omitempty"`
	// 模板文件的名称
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty"`
}

func (s CreateAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetTenantId(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetTemplateName(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetFileKey(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.FileKey = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateRequest) SetFileName(v string) *CreateAntchainAtoInnerTemplateRequest {
	s.FileName = &v
	return s
}

type CreateAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty"`
}

func (s CreateAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *CreateAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateResponse) SetResultCode(v string) *CreateAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *CreateAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoInnerTemplateResponse) SetTemplateCode(v string) *CreateAntchainAtoInnerTemplateResponse {
	s.TemplateCode = &v
	return s
}

type SaveAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库模板版本
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty" require:"true"`
	// 文件预览地址
	PreviewAddress *string `json:"preview_address,omitempty" xml:"preview_address,omitempty" require:"true"`
	// 创建模板的元素列表
	TemplateElementList *string `json:"template_element_list,omitempty" xml:"template_element_list,omitempty"`
	// 文件oss存储的key
	FileKey *string `json:"file_key,omitempty" xml:"file_key,omitempty" require:"true"`
	// 是否确认保存。点击”保存“按钮传false、点击”下一步“按钮传true
	Confirm *bool `json:"confirm,omitempty" xml:"confirm,omitempty" require:"true"`
}

func (s SaveAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s SaveAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetTenantId(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetTemplateVersion(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.TemplateVersion = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetPreviewAddress(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.PreviewAddress = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetTemplateElementList(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.TemplateElementList = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetFileKey(v string) *SaveAntchainAtoInnerTemplateRequest {
	s.FileKey = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateRequest) SetConfirm(v bool) *SaveAntchainAtoInnerTemplateRequest {
	s.Confirm = &v
	return s
}

type SaveAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SaveAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s SaveAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *SaveAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *SaveAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateResponse) SetResultCode(v string) *SaveAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *SaveAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *SaveAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type PublishAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库版本id
	TemplateVersionId *string `json:"template_version_id,omitempty" xml:"template_version_id,omitempty" require:"true"`
	// 合同模板制作版本id
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty"`
}

func (s PublishAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s PublishAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetTenantId(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetTemplateVersionId(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.TemplateVersionId = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateRequest) SetTemplateVersion(v string) *PublishAntchainAtoInnerTemplateRequest {
	s.TemplateVersion = &v
	return s
}

type PublishAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s PublishAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s PublishAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *PublishAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *PublishAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateResponse) SetResultCode(v string) *PublishAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *PublishAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *PublishAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type PreviewAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 文件oss存储的key
	FileKey *string `json:"file_key,omitempty" xml:"file_key,omitempty" require:"true"`
}

func (s PreviewAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s PreviewAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *PreviewAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *PreviewAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *PreviewAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateRequest) SetTenantId(v string) *PreviewAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateRequest) SetFileKey(v string) *PreviewAntchainAtoInnerTemplateRequest {
	s.FileKey = &v
	return s
}

type PreviewAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 预览接口返回
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s PreviewAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s PreviewAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *PreviewAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *PreviewAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateResponse) SetResultCode(v string) *PreviewAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *PreviewAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *PreviewAntchainAtoInnerTemplateResponse) SetData(v string) *PreviewAntchainAtoInnerTemplateResponse {
	s.Data = &v
	return s
}

type DeleteAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库模板版本
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty" require:"true"`
	// 魔法库模板版本id
	TemplateVersionId *string `json:"template_version_id,omitempty" xml:"template_version_id,omitempty" require:"true"`
}

func (s DeleteAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s DeleteAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetTenantId(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetTemplateVersion(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.TemplateVersion = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateRequest) SetTemplateVersionId(v string) *DeleteAntchainAtoInnerTemplateRequest {
	s.TemplateVersionId = &v
	return s
}

type DeleteAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s DeleteAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s DeleteAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *DeleteAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *DeleteAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateResponse) SetResultCode(v string) *DeleteAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *DeleteAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *DeleteAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type CloneAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库对应模板的模板复制id
	VoucherId *string `json:"voucher_id,omitempty" xml:"voucher_id,omitempty" require:"true"`
}

func (s CloneAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s CloneAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *CloneAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *CloneAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *CloneAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateRequest) SetTenantId(v string) *CloneAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *CloneAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateRequest) SetVoucherId(v string) *CloneAntchainAtoInnerTemplateRequest {
	s.VoucherId = &v
	return s
}

type CloneAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CloneAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s CloneAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *CloneAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *CloneAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateResponse) SetResultCode(v string) *CloneAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *CloneAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *CloneAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type NotifyAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户的订单号
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 返回的文件fileItemNo编号
	FileItemNo *string `json:"file_item_no,omitempty" xml:"file_item_no,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
}

func (s NotifyAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s NotifyAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *NotifyAntchainAtoFundFlowRequest) SetAuthToken(v string) *NotifyAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *NotifyAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetMerchantId(v string) *NotifyAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetOrderId(v string) *NotifyAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetSignNo(v string) *NotifyAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetFileItemNo(v string) *NotifyAntchainAtoFundFlowRequest {
	s.FileItemNo = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowRequest) SetFundId(v string) *NotifyAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

type NotifyAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s NotifyAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s NotifyAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *NotifyAntchainAtoFundFlowResponse) SetReqMsgId(v string) *NotifyAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowResponse) SetResultCode(v string) *NotifyAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *NotifyAntchainAtoFundFlowResponse) SetResultMsg(v string) *NotifyAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

type QueryAntchainAtoInnerTemplateimageRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 分页查询结构体
	PageInfo *PageQuery `json:"page_info,omitempty" xml:"page_info,omitempty" require:"true"`
	// 魔法库模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 魔法库模板版本
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty" require:"true"`
}

func (s QueryAntchainAtoInnerTemplateimageRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateimageRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetAuthToken(v string) *QueryAntchainAtoInnerTemplateimageRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetProductInstanceId(v string) *QueryAntchainAtoInnerTemplateimageRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetTenantId(v string) *QueryAntchainAtoInnerTemplateimageRequest {
	s.TenantId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetPageInfo(v *PageQuery) *QueryAntchainAtoInnerTemplateimageRequest {
	s.PageInfo = v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetTemplateCode(v string) *QueryAntchainAtoInnerTemplateimageRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageRequest) SetTemplateVersion(v string) *QueryAntchainAtoInnerTemplateimageRequest {
	s.TemplateVersion = &v
	return s
}

type QueryAntchainAtoInnerTemplateimageResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板图片列表
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s QueryAntchainAtoInnerTemplateimageResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateimageResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateimageResponse) SetReqMsgId(v string) *QueryAntchainAtoInnerTemplateimageResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageResponse) SetResultCode(v string) *QueryAntchainAtoInnerTemplateimageResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageResponse) SetResultMsg(v string) *QueryAntchainAtoInnerTemplateimageResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateimageResponse) SetData(v string) *QueryAntchainAtoInnerTemplateimageResponse {
	s.Data = &v
	return s
}

type SyncAntchainAtoFrontIndirectorderRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 业务参数,json.toString
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true" minLength:"1"`
}

func (s SyncAntchainAtoFrontIndirectorderRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFrontIndirectorderRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFrontIndirectorderRequest) SetAuthToken(v string) *SyncAntchainAtoFrontIndirectorderRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFrontIndirectorderRequest) SetProductInstanceId(v string) *SyncAntchainAtoFrontIndirectorderRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFrontIndirectorderRequest) SetBizContent(v string) *SyncAntchainAtoFrontIndirectorderRequest {
	s.BizContent = &v
	return s
}

type SyncAntchainAtoFrontIndirectorderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回值，json字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s SyncAntchainAtoFrontIndirectorderResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFrontIndirectorderResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFrontIndirectorderResponse) SetReqMsgId(v string) *SyncAntchainAtoFrontIndirectorderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFrontIndirectorderResponse) SetResultCode(v string) *SyncAntchainAtoFrontIndirectorderResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFrontIndirectorderResponse) SetResultMsg(v string) *SyncAntchainAtoFrontIndirectorderResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoFrontIndirectorderResponse) SetResponseData(v string) *SyncAntchainAtoFrontIndirectorderResponse {
	s.ResponseData = &v
	return s
}

type SyncAntchainAtoTradeIndirectorderRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 业务参数,json.toString
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true" minLength:"1"`
}

func (s SyncAntchainAtoTradeIndirectorderRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeIndirectorderRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeIndirectorderRequest) SetAuthToken(v string) *SyncAntchainAtoTradeIndirectorderRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradeIndirectorderRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradeIndirectorderRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradeIndirectorderRequest) SetBizContent(v string) *SyncAntchainAtoTradeIndirectorderRequest {
	s.BizContent = &v
	return s
}

type SyncAntchainAtoTradeIndirectorderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回业务参数，json.toString
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s SyncAntchainAtoTradeIndirectorderResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeIndirectorderResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeIndirectorderResponse) SetReqMsgId(v string) *SyncAntchainAtoTradeIndirectorderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradeIndirectorderResponse) SetResultCode(v string) *SyncAntchainAtoTradeIndirectorderResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradeIndirectorderResponse) SetResultMsg(v string) *SyncAntchainAtoTradeIndirectorderResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoTradeIndirectorderResponse) SetResponseData(v string) *SyncAntchainAtoTradeIndirectorderResponse {
	s.ResponseData = &v
	return s
}

type RegisterAntchainAtoMerchantexpandMerchantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 公司信息
	CompanyInfo *CompanyInfo `json:"company_info,omitempty" xml:"company_info,omitempty" require:"true"`
	// 法人信息
	LegalInfo *LegalInfo `json:"legal_info,omitempty" xml:"legal_info,omitempty" require:"true"`
	// 应用信息
	ApplicationInfo *ApplicationInfo `json:"application_info,omitempty" xml:"application_info,omitempty"`
	// 进件模式 DIRECT(直连进件) AGENT(代理进件)
	ExpandMode *string `json:"expand_mode,omitempty" xml:"expand_mode,omitempty" require:"true"`
	// expand_mode=_AGENT_ 必填
	SubTenantId *string `json:"sub_tenant_id,omitempty" xml:"sub_tenant_id,omitempty"`
	// 京东商家控股信息
	MerchantHoldingInfo *MerchantHoldingInfo `json:"merchant_holding_info,omitempty" xml:"merchant_holding_info,omitempty"`
	// 京东商家结算信息
	MerchantSettleInfo *MerchantSettleInfo `json:"merchant_settle_info,omitempty" xml:"merchant_settle_info,omitempty"`
	// 支付渠道
	// ALIPAY（默认）
	// JDPAY
	// RECEIPT_COUPON（立减金金融）
	PayChannel *string `json:"pay_channel,omitempty" xml:"pay_channel,omitempty"`
	// 角色
	// MERCHANT（默认）
	// FINANCIER
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// 商家进件时，可自行选择是否需要开通周期代扣产品，默认开通
	// false：不开通
	NeedWithholding *bool `json:"need_withholding,omitempty" xml:"need_withholding,omitempty"`
	// 是否开通“预授权支付”,默认否
	NeedPreAuthPay *bool `json:"need_pre_auth_pay,omitempty" xml:"need_pre_auth_pay,omitempty"`
	// 京东进件参数
	// PROTOCOL_PAY	协议支付	（默认值）
	// AGGREGATE_PAY	聚合支付
	ProductService *string `json:"product_service,omitempty" xml:"product_service,omitempty"`
}

func (s RegisterAntchainAtoMerchantexpandMerchantRequest) String() string {
	return tea.Prettify(s)
}

func (s RegisterAntchainAtoMerchantexpandMerchantRequest) GoString() string {
	return s.String()
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetAuthToken(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.AuthToken = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetProductInstanceId(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetCompanyInfo(v *CompanyInfo) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.CompanyInfo = v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetLegalInfo(v *LegalInfo) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.LegalInfo = v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetApplicationInfo(v *ApplicationInfo) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.ApplicationInfo = v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetExpandMode(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.ExpandMode = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetSubTenantId(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.SubTenantId = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetMerchantHoldingInfo(v *MerchantHoldingInfo) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.MerchantHoldingInfo = v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetMerchantSettleInfo(v *MerchantSettleInfo) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.MerchantSettleInfo = v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetPayChannel(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.PayChannel = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetRole(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.Role = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetNeedWithholding(v bool) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.NeedWithholding = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetNeedPreAuthPay(v bool) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.NeedPreAuthPay = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantRequest) SetProductService(v string) *RegisterAntchainAtoMerchantexpandMerchantRequest {
	s.ProductService = &v
	return s
}

type RegisterAntchainAtoMerchantexpandMerchantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 进件流水号
	PayExpandId *string `json:"pay_expand_id,omitempty" xml:"pay_expand_id,omitempty"`
	// 进件状态
	// INIT 入驻中
	// SUCCESS 入驻成功
	// FAIL 入驻失败
	EnrollmentStatus *string `json:"enrollment_status,omitempty" xml:"enrollment_status,omitempty"`
}

func (s RegisterAntchainAtoMerchantexpandMerchantResponse) String() string {
	return tea.Prettify(s)
}

func (s RegisterAntchainAtoMerchantexpandMerchantResponse) GoString() string {
	return s.String()
}

func (s *RegisterAntchainAtoMerchantexpandMerchantResponse) SetReqMsgId(v string) *RegisterAntchainAtoMerchantexpandMerchantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantResponse) SetResultCode(v string) *RegisterAntchainAtoMerchantexpandMerchantResponse {
	s.ResultCode = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantResponse) SetResultMsg(v string) *RegisterAntchainAtoMerchantexpandMerchantResponse {
	s.ResultMsg = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantResponse) SetPayExpandId(v string) *RegisterAntchainAtoMerchantexpandMerchantResponse {
	s.PayExpandId = &v
	return s
}

func (s *RegisterAntchainAtoMerchantexpandMerchantResponse) SetEnrollmentStatus(v string) *RegisterAntchainAtoMerchantexpandMerchantResponse {
	s.EnrollmentStatus = &v
	return s
}

type UploadAntchainAtoMerchantexpandFileRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 文件名称 包含后缀
	FileName *string `json:"file_name,omitempty" xml:"file_name,omitempty" require:"true"`
	// ● BUSINESS_LICENSE 营业执照 ● CARD_FRONT 身份证正面 ● CARD_BACK 身份证反面 ● SPLITTING 分账
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true"`
}

func (s UploadAntchainAtoMerchantexpandFileRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoMerchantexpandFileRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoMerchantexpandFileRequest) SetAuthToken(v string) *UploadAntchainAtoMerchantexpandFileRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileRequest) SetProductInstanceId(v string) *UploadAntchainAtoMerchantexpandFileRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileRequest) SetFileName(v string) *UploadAntchainAtoMerchantexpandFileRequest {
	s.FileName = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileRequest) SetBizScene(v string) *UploadAntchainAtoMerchantexpandFileRequest {
	s.BizScene = &v
	return s
}

type UploadAntchainAtoMerchantexpandFileResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 临时上传文件地址
	UploadUrl *string `json:"upload_url,omitempty" xml:"upload_url,omitempty"`
	// 文件key
	FileKey *string `json:"file_key,omitempty" xml:"file_key,omitempty"`
}

func (s UploadAntchainAtoMerchantexpandFileResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoMerchantexpandFileResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoMerchantexpandFileResponse) SetReqMsgId(v string) *UploadAntchainAtoMerchantexpandFileResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileResponse) SetResultCode(v string) *UploadAntchainAtoMerchantexpandFileResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileResponse) SetResultMsg(v string) *UploadAntchainAtoMerchantexpandFileResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileResponse) SetUploadUrl(v string) *UploadAntchainAtoMerchantexpandFileResponse {
	s.UploadUrl = &v
	return s
}

func (s *UploadAntchainAtoMerchantexpandFileResponse) SetFileKey(v string) *UploadAntchainAtoMerchantexpandFileResponse {
	s.FileKey = &v
	return s
}

type QueryAntchainAtoMerchantexpandMerchantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户入驻返回的进件编号 expand_mode=AGENT必填
	PayExpandId *string `json:"pay_expand_id,omitempty" xml:"pay_expand_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoMerchantexpandMerchantRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoMerchantexpandMerchantRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoMerchantexpandMerchantRequest) SetAuthToken(v string) *QueryAntchainAtoMerchantexpandMerchantRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantRequest) SetProductInstanceId(v string) *QueryAntchainAtoMerchantexpandMerchantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantRequest) SetPayExpandId(v string) *QueryAntchainAtoMerchantexpandMerchantRequest {
	s.PayExpandId = &v
	return s
}

type QueryAntchainAtoMerchantexpandMerchantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商户入驻状态
	// INIT 入驻中
	// SUCCESS 入驻成功
	// FAIL 入驻失败
	// MERCHANT_CONFIRM 待商户B站确认
	// SUB_MERCHANT_CREDIT 二级户商户签约中
	EnrollmentStatus *string `json:"enrollment_status,omitempty" xml:"enrollment_status,omitempty"`
	// 入驻失败原因
	FailReason *string `json:"fail_reason,omitempty" xml:"fail_reason,omitempty"`
	// 商户进件流程待办事件跳转链接
	PendingEventLink *string `json:"pending_event_link,omitempty" xml:"pending_event_link,omitempty"`
	// 京东进件成功二级商户id
	SubMerchantId *string `json:"sub_merchant_id,omitempty" xml:"sub_merchant_id,omitempty"`
	// 京东支付类型
	// PROTOCOL_PAY	协议支付
	// AGGREGATE_PAY	聚合支付
	ProductService *string `json:"product_service,omitempty" xml:"product_service,omitempty"`
}

func (s QueryAntchainAtoMerchantexpandMerchantResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoMerchantexpandMerchantResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetReqMsgId(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetResultCode(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetResultMsg(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetEnrollmentStatus(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.EnrollmentStatus = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetFailReason(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.FailReason = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetPendingEventLink(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.PendingEventLink = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetSubMerchantId(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.SubMerchantId = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandMerchantResponse) SetProductService(v string) *QueryAntchainAtoMerchantexpandMerchantResponse {
	s.ProductService = &v
	return s
}

type SyncAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 来源魔法库模板code
	SourceTemplateCode *string `json:"source_template_code,omitempty" xml:"source_template_code,omitempty" require:"true"`
	// 目标魔法库模板名称
	TargetTemplateName *string `json:"target_template_name,omitempty" xml:"target_template_name,omitempty"`
	// 模板同步的场景，值参考：CREATE_TEMPLATE、SYNC_PROD
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty" require:"true"`
	// 魔法库来源模板版本
	SourceTemplateVersion *string `json:"source_template_version,omitempty" xml:"source_template_version,omitempty" require:"true"`
}

func (s SyncAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetTenantId(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetSourceTemplateCode(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.SourceTemplateCode = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetTargetTemplateName(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.TargetTemplateName = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetScene(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.Scene = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateRequest) SetSourceTemplateVersion(v string) *SyncAntchainAtoInnerTemplateRequest {
	s.SourceTemplateVersion = &v
	return s
}

type SyncAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 同步后的新模板code
	TargetTemplateCode *string `json:"target_template_code,omitempty" xml:"target_template_code,omitempty"`
	// 模板同步上线时(强管控字段)校验结果
	ValidResult *bool `json:"valid_result,omitempty" xml:"valid_result,omitempty"`
	// 校验结果明细JSONStr
	ValidFieldDetail *string `json:"valid_field_detail,omitempty" xml:"valid_field_detail,omitempty"`
}

func (s SyncAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *SyncAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetResultCode(v string) *SyncAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *SyncAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetTargetTemplateCode(v string) *SyncAntchainAtoInnerTemplateResponse {
	s.TargetTemplateCode = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetValidResult(v bool) *SyncAntchainAtoInnerTemplateResponse {
	s.ValidResult = &v
	return s
}

func (s *SyncAntchainAtoInnerTemplateResponse) SetValidFieldDetail(v string) *SyncAntchainAtoInnerTemplateResponse {
	s.ValidFieldDetail = &v
	return s
}

type UpdateAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户对应租户ID
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 模板名称
	TemplateName *string `json:"template_name,omitempty" xml:"template_name,omitempty" require:"true"`
	// 模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
}

func (s UpdateAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *UpdateAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *UpdateAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateRequest) SetTenantId(v string) *UpdateAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateRequest) SetTemplateName(v string) *UpdateAntchainAtoInnerTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *UpdateAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

type UpdateAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s UpdateAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *UpdateAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateResponse) SetResultCode(v string) *UpdateAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *UpdateAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type UploadAntchainAtoSignTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单所属商户的统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 合同类型
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty"`
	// 模板类型
	AgreementType *string `json:"agreement_type,omitempty" xml:"agreement_type,omitempty"`
	// 签署区坐标配置
	PosConf *string `json:"pos_conf,omitempty" xml:"pos_conf,omitempty" require:"true"`
	// 模板参数
	TemplateArgs *string `json:"template_args,omitempty" xml:"template_args,omitempty"`
	// 上传的pdf文件，需要以.pdf后缀结尾
	// 待上传文件
	FileObject io.Reader `json:"fileObject,omitempty" xml:"fileObject,omitempty"`
	// 待上传文件名
	FileObjectName *string `json:"fileObjectName,omitempty" xml:"fileObjectName,omitempty"`
	FileId         *string `json:"file_id,omitempty" xml:"file_id,omitempty" require:"true"`
	// 资方统一社会信用代码，默认为空
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
	// 是否需要资方签署，默认为否
	FundSign *bool `json:"fund_sign,omitempty" xml:"fund_sign,omitempty"`
	// 资方签署区坐标，默认为空
	FundPosConf *string `json:"fund_pos_conf,omitempty" xml:"fund_pos_conf,omitempty"`
}

func (s UploadAntchainAtoSignTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignTemplateRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignTemplateRequest) SetAuthToken(v string) *UploadAntchainAtoSignTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetProductInstanceId(v string) *UploadAntchainAtoSignTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetMerchantId(v string) *UploadAntchainAtoSignTemplateRequest {
	s.MerchantId = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetContractType(v string) *UploadAntchainAtoSignTemplateRequest {
	s.ContractType = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetAgreementType(v string) *UploadAntchainAtoSignTemplateRequest {
	s.AgreementType = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetPosConf(v string) *UploadAntchainAtoSignTemplateRequest {
	s.PosConf = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetTemplateArgs(v string) *UploadAntchainAtoSignTemplateRequest {
	s.TemplateArgs = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFileObject(v io.Reader) *UploadAntchainAtoSignTemplateRequest {
	s.FileObject = v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFileObjectName(v string) *UploadAntchainAtoSignTemplateRequest {
	s.FileObjectName = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFileId(v string) *UploadAntchainAtoSignTemplateRequest {
	s.FileId = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFundId(v string) *UploadAntchainAtoSignTemplateRequest {
	s.FundId = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFundSign(v bool) *UploadAntchainAtoSignTemplateRequest {
	s.FundSign = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateRequest) SetFundPosConf(v string) *UploadAntchainAtoSignTemplateRequest {
	s.FundPosConf = &v
	return s
}

type UploadAntchainAtoSignTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 上传模板后返回的模板id
	TemplateId *string `json:"template_id,omitempty" xml:"template_id,omitempty"`
}

func (s UploadAntchainAtoSignTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignTemplateResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignTemplateResponse) SetReqMsgId(v string) *UploadAntchainAtoSignTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateResponse) SetResultCode(v string) *UploadAntchainAtoSignTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateResponse) SetResultMsg(v string) *UploadAntchainAtoSignTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadAntchainAtoSignTemplateResponse) SetTemplateId(v string) *UploadAntchainAtoSignTemplateResponse {
	s.TemplateId = &v
	return s
}

type QueryAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 租户8位id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *QueryAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *QueryAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *QueryAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateRequest) SetTenantId(v string) *QueryAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

type QueryAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板的基本信息，json格式
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s QueryAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *QueryAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateResponse) SetResultCode(v string) *QueryAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *QueryAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateResponse) SetData(v string) *QueryAntchainAtoInnerTemplateResponse {
	s.Data = &v
	return s
}

type QueryAntchainAtoInnerTemplateelementlinkRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
	// 模板版本
	TemplateVersion *string `json:"template_version,omitempty" xml:"template_version,omitempty" require:"true"`
}

func (s QueryAntchainAtoInnerTemplateelementlinkRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateelementlinkRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateelementlinkRequest) SetAuthToken(v string) *QueryAntchainAtoInnerTemplateelementlinkRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkRequest) SetProductInstanceId(v string) *QueryAntchainAtoInnerTemplateelementlinkRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkRequest) SetTenantId(v string) *QueryAntchainAtoInnerTemplateelementlinkRequest {
	s.TenantId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkRequest) SetTemplateCode(v string) *QueryAntchainAtoInnerTemplateelementlinkRequest {
	s.TemplateCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkRequest) SetTemplateVersion(v string) *QueryAntchainAtoInnerTemplateelementlinkRequest {
	s.TemplateVersion = &v
	return s
}

type QueryAntchainAtoInnerTemplateelementlinkResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 模板元素列表，json格式
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
}

func (s QueryAntchainAtoInnerTemplateelementlinkResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoInnerTemplateelementlinkResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoInnerTemplateelementlinkResponse) SetReqMsgId(v string) *QueryAntchainAtoInnerTemplateelementlinkResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkResponse) SetResultCode(v string) *QueryAntchainAtoInnerTemplateelementlinkResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkResponse) SetResultMsg(v string) *QueryAntchainAtoInnerTemplateelementlinkResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoInnerTemplateelementlinkResponse) SetData(v string) *QueryAntchainAtoInnerTemplateelementlinkResponse {
	s.Data = &v
	return s
}

type UploadAntchainAtoFundCreditRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单号类型
	OrderNoType *string `json:"order_no_type,omitempty" xml:"order_no_type,omitempty" require:"true"`
	// 订单号，或资产包号
	OrderNo *string `json:"order_no,omitempty" xml:"order_no,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 凭证类型
	CreditType *string `json:"credit_type,omitempty" xml:"credit_type,omitempty" require:"true"`
	// 凭证名称
	CreditName *string `json:"credit_name,omitempty" xml:"credit_name,omitempty"`
	// 文本类型
	ContentType *string `json:"content_type,omitempty" xml:"content_type,omitempty" require:"true"`
	// 文本下载链接，如果类型是FILE则必填
	FileUrl *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	// 内容数据，格式为JSON类型文本，如果类型是JSON_TEXT则必填
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
}

func (s UploadAntchainAtoFundCreditRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoFundCreditRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoFundCreditRequest) SetAuthToken(v string) *UploadAntchainAtoFundCreditRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetProductInstanceId(v string) *UploadAntchainAtoFundCreditRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetOrderNoType(v string) *UploadAntchainAtoFundCreditRequest {
	s.OrderNoType = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetOrderNo(v string) *UploadAntchainAtoFundCreditRequest {
	s.OrderNo = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetFundId(v string) *UploadAntchainAtoFundCreditRequest {
	s.FundId = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetCreditType(v string) *UploadAntchainAtoFundCreditRequest {
	s.CreditType = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetCreditName(v string) *UploadAntchainAtoFundCreditRequest {
	s.CreditName = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetContentType(v string) *UploadAntchainAtoFundCreditRequest {
	s.ContentType = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetFileUrl(v string) *UploadAntchainAtoFundCreditRequest {
	s.FileUrl = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetContent(v string) *UploadAntchainAtoFundCreditRequest {
	s.Content = &v
	return s
}

func (s *UploadAntchainAtoFundCreditRequest) SetMerchantId(v string) *UploadAntchainAtoFundCreditRequest {
	s.MerchantId = &v
	return s
}

type UploadAntchainAtoFundCreditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 凭证内容id
	ContentId *string `json:"content_id,omitempty" xml:"content_id,omitempty"`
}

func (s UploadAntchainAtoFundCreditResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoFundCreditResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoFundCreditResponse) SetReqMsgId(v string) *UploadAntchainAtoFundCreditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoFundCreditResponse) SetResultCode(v string) *UploadAntchainAtoFundCreditResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoFundCreditResponse) SetResultMsg(v string) *UploadAntchainAtoFundCreditResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadAntchainAtoFundCreditResponse) SetContentId(v string) *UploadAntchainAtoFundCreditResponse {
	s.ContentId = &v
	return s
}

type UploadAntchainAtoSignCreditRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单号类型
	OrderNoType *string `json:"order_no_type,omitempty" xml:"order_no_type,omitempty" require:"true"`
	// 订单号，或资产包号
	OrderNo *string `json:"order_no,omitempty" xml:"order_no,omitempty" require:"true"`
	// 凭证合同类型
	CreditType *string `json:"credit_type,omitempty" xml:"credit_type,omitempty" require:"true"`
	// 凭证名称
	CreditName *string `json:"credit_name,omitempty" xml:"credit_name,omitempty"`
	// 文本类型
	ContentType *string `json:"content_type,omitempty" xml:"content_type,omitempty" require:"true"`
	// 文本下载链接，如果类型是FILE则必填
	FileUrl *string `json:"file_url,omitempty" xml:"file_url,omitempty"`
	// 内容数据，格式为JSON类型文本，如果类型是JSON_TEXT则必填
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// 扩展信息
	ExtInfo *string `json:"ext_info,omitempty" xml:"ext_info,omitempty"`
}

func (s UploadAntchainAtoSignCreditRequest) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignCreditRequest) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignCreditRequest) SetAuthToken(v string) *UploadAntchainAtoSignCreditRequest {
	s.AuthToken = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetProductInstanceId(v string) *UploadAntchainAtoSignCreditRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetOrderNoType(v string) *UploadAntchainAtoSignCreditRequest {
	s.OrderNoType = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetOrderNo(v string) *UploadAntchainAtoSignCreditRequest {
	s.OrderNo = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetCreditType(v string) *UploadAntchainAtoSignCreditRequest {
	s.CreditType = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetCreditName(v string) *UploadAntchainAtoSignCreditRequest {
	s.CreditName = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetContentType(v string) *UploadAntchainAtoSignCreditRequest {
	s.ContentType = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetFileUrl(v string) *UploadAntchainAtoSignCreditRequest {
	s.FileUrl = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetContent(v string) *UploadAntchainAtoSignCreditRequest {
	s.Content = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetMerchantId(v string) *UploadAntchainAtoSignCreditRequest {
	s.MerchantId = &v
	return s
}

func (s *UploadAntchainAtoSignCreditRequest) SetExtInfo(v string) *UploadAntchainAtoSignCreditRequest {
	s.ExtInfo = &v
	return s
}

type UploadAntchainAtoSignCreditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 凭证内容id
	ContentId *string `json:"content_id,omitempty" xml:"content_id,omitempty"`
}

func (s UploadAntchainAtoSignCreditResponse) String() string {
	return tea.Prettify(s)
}

func (s UploadAntchainAtoSignCreditResponse) GoString() string {
	return s.String()
}

func (s *UploadAntchainAtoSignCreditResponse) SetReqMsgId(v string) *UploadAntchainAtoSignCreditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UploadAntchainAtoSignCreditResponse) SetResultCode(v string) *UploadAntchainAtoSignCreditResponse {
	s.ResultCode = &v
	return s
}

func (s *UploadAntchainAtoSignCreditResponse) SetResultMsg(v string) *UploadAntchainAtoSignCreditResponse {
	s.ResultMsg = &v
	return s
}

func (s *UploadAntchainAtoSignCreditResponse) SetContentId(v string) *UploadAntchainAtoSignCreditResponse {
	s.ContentId = &v
	return s
}

type QueryAntchainAtoFundCreditRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单号类型
	OrderNoType *string `json:"order_no_type,omitempty" xml:"order_no_type,omitempty" require:"true"`
	// 订单号，或资产包号
	OrderNo *string `json:"order_no,omitempty" xml:"order_no,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoFundCreditRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditRequest) SetAuthToken(v string) *QueryAntchainAtoFundCreditRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundCreditRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundCreditRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditRequest) SetOrderNoType(v string) *QueryAntchainAtoFundCreditRequest {
	s.OrderNoType = &v
	return s
}

func (s *QueryAntchainAtoFundCreditRequest) SetOrderNo(v string) *QueryAntchainAtoFundCreditRequest {
	s.OrderNo = &v
	return s
}

func (s *QueryAntchainAtoFundCreditRequest) SetFundId(v string) *QueryAntchainAtoFundCreditRequest {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditRequest) SetMerchantId(v string) *QueryAntchainAtoFundCreditRequest {
	s.MerchantId = &v
	return s
}

type QueryAntchainAtoFundCreditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 内容信息
	ContentInfo *string `json:"content_info,omitempty" xml:"content_info,omitempty"`
}

func (s QueryAntchainAtoFundCreditResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditResponse) SetReqMsgId(v string) *QueryAntchainAtoFundCreditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditResponse) SetResultCode(v string) *QueryAntchainAtoFundCreditResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundCreditResponse) SetResultMsg(v string) *QueryAntchainAtoFundCreditResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundCreditResponse) SetContentInfo(v string) *QueryAntchainAtoFundCreditResponse {
	s.ContentInfo = &v
	return s
}

type QueryAntchainAtoSignCreditRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单号类型
	OrderNoType *string `json:"order_no_type,omitempty" xml:"order_no_type,omitempty" require:"true"`
	// 订单号，或资产包号
	OrderNo *string `json:"order_no,omitempty" xml:"order_no,omitempty" require:"true"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// 扩展信息json格式
	ExtInfo *string `json:"ext_info,omitempty" xml:"ext_info,omitempty"`
}

func (s QueryAntchainAtoSignCreditRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoSignCreditRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoSignCreditRequest) SetAuthToken(v string) *QueryAntchainAtoSignCreditRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoSignCreditRequest) SetProductInstanceId(v string) *QueryAntchainAtoSignCreditRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoSignCreditRequest) SetOrderNoType(v string) *QueryAntchainAtoSignCreditRequest {
	s.OrderNoType = &v
	return s
}

func (s *QueryAntchainAtoSignCreditRequest) SetOrderNo(v string) *QueryAntchainAtoSignCreditRequest {
	s.OrderNo = &v
	return s
}

func (s *QueryAntchainAtoSignCreditRequest) SetMerchantId(v string) *QueryAntchainAtoSignCreditRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoSignCreditRequest) SetExtInfo(v string) *QueryAntchainAtoSignCreditRequest {
	s.ExtInfo = &v
	return s
}

type QueryAntchainAtoSignCreditResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 内容信息
	ContentInfo *string `json:"content_info,omitempty" xml:"content_info,omitempty"`
}

func (s QueryAntchainAtoSignCreditResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoSignCreditResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoSignCreditResponse) SetReqMsgId(v string) *QueryAntchainAtoSignCreditResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoSignCreditResponse) SetResultCode(v string) *QueryAntchainAtoSignCreditResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoSignCreditResponse) SetResultMsg(v string) *QueryAntchainAtoSignCreditResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoSignCreditResponse) SetContentInfo(v string) *QueryAntchainAtoSignCreditResponse {
	s.ContentInfo = &v
	return s
}

type UpdateAntchainAtoMerchantexpandMerchantRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 公司信息
	CompanyInfo *CompanyInfoUpdate `json:"company_info,omitempty" xml:"company_info,omitempty" require:"true"`
	// 法人信息
	LegalInfo *LegalInfoUpdate `json:"legal_info,omitempty" xml:"legal_info,omitempty" require:"true"`
	// 应用信息
	ApplicationInfo *ApplicationInfoUpdate `json:"application_info,omitempty" xml:"application_info,omitempty" require:"true"`
	// 进件流水号
	PayExpandId *string `json:"pay_expand_id,omitempty" xml:"pay_expand_id,omitempty" require:"true"`
	// 社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
}

func (s UpdateAntchainAtoMerchantexpandMerchantRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoMerchantexpandMerchantRequest) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetAuthToken(v string) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetProductInstanceId(v string) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetCompanyInfo(v *CompanyInfoUpdate) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.CompanyInfo = v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetLegalInfo(v *LegalInfoUpdate) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.LegalInfo = v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetApplicationInfo(v *ApplicationInfoUpdate) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.ApplicationInfo = v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetPayExpandId(v string) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.PayExpandId = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantRequest) SetMerchantId(v string) *UpdateAntchainAtoMerchantexpandMerchantRequest {
	s.MerchantId = &v
	return s
}

type UpdateAntchainAtoMerchantexpandMerchantResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 进件流水号
	PayExpandId *string `json:"pay_expand_id,omitempty" xml:"pay_expand_id,omitempty"`
}

func (s UpdateAntchainAtoMerchantexpandMerchantResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoMerchantexpandMerchantResponse) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoMerchantexpandMerchantResponse) SetReqMsgId(v string) *UpdateAntchainAtoMerchantexpandMerchantResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantResponse) SetResultCode(v string) *UpdateAntchainAtoMerchantexpandMerchantResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantResponse) SetResultMsg(v string) *UpdateAntchainAtoMerchantexpandMerchantResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateAntchainAtoMerchantexpandMerchantResponse) SetPayExpandId(v string) *UpdateAntchainAtoMerchantexpandMerchantResponse {
	s.PayExpandId = &v
	return s
}

type CancelAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 默认:“撤销”，最大长度50
	RevokeReason *string `json:"revoke_reason,omitempty" xml:"revoke_reason,omitempty"`
	// 发起人账户id，即发起本次签署的操作人个人账号id；如不传，默认由对接平台发起
	OperatorId *string `json:"operator_id,omitempty" xml:"operator_id,omitempty"`
}

func (s CancelAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoSignFlowRequest) SetAuthToken(v string) *CancelAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *CancelAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *CancelAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CancelAntchainAtoSignFlowRequest) SetSignNo(v string) *CancelAntchainAtoSignFlowRequest {
	s.SignNo = &v
	return s
}

func (s *CancelAntchainAtoSignFlowRequest) SetRevokeReason(v string) *CancelAntchainAtoSignFlowRequest {
	s.RevokeReason = &v
	return s
}

func (s *CancelAntchainAtoSignFlowRequest) SetOperatorId(v string) *CancelAntchainAtoSignFlowRequest {
	s.OperatorId = &v
	return s
}

type CancelAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CancelAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoSignFlowResponse) SetReqMsgId(v string) *CancelAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CancelAntchainAtoSignFlowResponse) SetResultCode(v string) *CancelAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *CancelAntchainAtoSignFlowResponse) SetResultMsg(v string) *CancelAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

type ReplaceAntchainAtoTradeUserpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// json字符串
	BizContent *string `json:"biz_content,omitempty" xml:"biz_content,omitempty" require:"true"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"6"`
	// 订单所属商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"200" minLength:"0"`
}

func (s ReplaceAntchainAtoTradeUserpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s ReplaceAntchainAtoTradeUserpromiseRequest) GoString() string {
	return s.String()
}

func (s *ReplaceAntchainAtoTradeUserpromiseRequest) SetAuthToken(v string) *ReplaceAntchainAtoTradeUserpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseRequest) SetProductInstanceId(v string) *ReplaceAntchainAtoTradeUserpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseRequest) SetBizContent(v string) *ReplaceAntchainAtoTradeUserpromiseRequest {
	s.BizContent = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseRequest) SetOrderId(v string) *ReplaceAntchainAtoTradeUserpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseRequest) SetMerchantId(v string) *ReplaceAntchainAtoTradeUserpromiseRequest {
	s.MerchantId = &v
	return s
}

type ReplaceAntchainAtoTradeUserpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s ReplaceAntchainAtoTradeUserpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s ReplaceAntchainAtoTradeUserpromiseResponse) GoString() string {
	return s.String()
}

func (s *ReplaceAntchainAtoTradeUserpromiseResponse) SetReqMsgId(v string) *ReplaceAntchainAtoTradeUserpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseResponse) SetResultCode(v string) *ReplaceAntchainAtoTradeUserpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *ReplaceAntchainAtoTradeUserpromiseResponse) SetResultMsg(v string) *ReplaceAntchainAtoTradeUserpromiseResponse {
	s.ResultMsg = &v
	return s
}

type ApplyAntchainAtoTradeFinanceprecheckRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度大于6，小于50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"6"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// 提交预审的资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" minLength:"1"`
	// 透传到资方，不做格式限制
	TransparentInfo *string `json:"transparent_info,omitempty" xml:"transparent_info,omitempty" maxLength:"1000"`
}

func (s ApplyAntchainAtoTradeFinanceprecheckRequest) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoTradeFinanceprecheckRequest) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetAuthToken(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.AuthToken = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetProductInstanceId(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetOrderId(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.OrderId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetMerchantId(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.MerchantId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetFundId(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.FundId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckRequest) SetTransparentInfo(v string) *ApplyAntchainAtoTradeFinanceprecheckRequest {
	s.TransparentInfo = &v
	return s
}

type ApplyAntchainAtoTradeFinanceprecheckResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// ● EXEMPTION ： 资方免预审
	// ● SUBMIT_SUCCESS: 异步预审提交成功
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
}

func (s ApplyAntchainAtoTradeFinanceprecheckResponse) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoTradeFinanceprecheckResponse) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetReqMsgId(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetResultCode(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.ResultCode = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetResultMsg(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetResponseData(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.ResponseData = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetOrderId(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.OrderId = &v
	return s
}

func (s *ApplyAntchainAtoTradeFinanceprecheckResponse) SetMerchantId(v string) *ApplyAntchainAtoTradeFinanceprecheckResponse {
	s.MerchantId = &v
	return s
}

type SyncAntchainAtoFundFinanceprecheckresultRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"6"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// 资方的社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" minLength:"1"`
	// 预审结果
	// ● APPROVAL ： 通过
	// ● REFUSE ：拒绝
	Result *string `json:"result,omitempty" xml:"result,omitempty" require:"true" minLength:"1"`
	// 拒绝原因
	RefuseReason *string `json:"refuse_reason,omitempty" xml:"refuse_reason,omitempty" maxLength:"100"`
}

func (s SyncAntchainAtoFundFinanceprecheckresultRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFinanceprecheckresultRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetAuthToken(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetProductInstanceId(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetOrderId(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetMerchantId(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetFundId(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.FundId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetResult(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.Result = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultRequest) SetRefuseReason(v string) *SyncAntchainAtoFundFinanceprecheckresultRequest {
	s.RefuseReason = &v
	return s
}

type SyncAntchainAtoFundFinanceprecheckresultResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SyncAntchainAtoFundFinanceprecheckresultResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFinanceprecheckresultResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFinanceprecheckresultResponse) SetReqMsgId(v string) *SyncAntchainAtoFundFinanceprecheckresultResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultResponse) SetResultCode(v string) *SyncAntchainAtoFundFinanceprecheckresultResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFundFinanceprecheckresultResponse) SetResultMsg(v string) *SyncAntchainAtoFundFinanceprecheckresultResponse {
	s.ResultMsg = &v
	return s
}

type QueryAntchainAtoFundCompensateaccountRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 商户租户id
	MerchantTenantId *string `json:"merchant_tenant_id,omitempty" xml:"merchant_tenant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s QueryAntchainAtoFundCompensateaccountRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCompensateaccountRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCompensateaccountRequest) SetAuthToken(v string) *QueryAntchainAtoFundCompensateaccountRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundCompensateaccountRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountRequest) SetFundId(v string) *QueryAntchainAtoFundCompensateaccountRequest {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountRequest) SetMerchantId(v string) *QueryAntchainAtoFundCompensateaccountRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountRequest) SetMerchantTenantId(v string) *QueryAntchainAtoFundCompensateaccountRequest {
	s.MerchantTenantId = &v
	return s
}

type QueryAntchainAtoFundCompensateaccountResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 可用余额，单位为分
	AvailableAmount *int64 `json:"available_amount,omitempty" xml:"available_amount,omitempty"`
}

func (s QueryAntchainAtoFundCompensateaccountResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCompensateaccountResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCompensateaccountResponse) SetReqMsgId(v string) *QueryAntchainAtoFundCompensateaccountResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountResponse) SetResultCode(v string) *QueryAntchainAtoFundCompensateaccountResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountResponse) SetResultMsg(v string) *QueryAntchainAtoFundCompensateaccountResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundCompensateaccountResponse) SetAvailableAmount(v int64) *QueryAntchainAtoFundCompensateaccountResponse {
	s.AvailableAmount = &v
	return s
}

type QueryAntchainAtoWithholdCompensateaccountRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 资方租户id
	FundTenantId *string `json:"fund_tenant_id,omitempty" xml:"fund_tenant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s QueryAntchainAtoWithholdCompensateaccountRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdCompensateaccountRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdCompensateaccountRequest) SetAuthToken(v string) *QueryAntchainAtoWithholdCompensateaccountRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountRequest) SetProductInstanceId(v string) *QueryAntchainAtoWithholdCompensateaccountRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountRequest) SetMerchantId(v string) *QueryAntchainAtoWithholdCompensateaccountRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountRequest) SetFundId(v string) *QueryAntchainAtoWithholdCompensateaccountRequest {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountRequest) SetFundTenantId(v string) *QueryAntchainAtoWithholdCompensateaccountRequest {
	s.FundTenantId = &v
	return s
}

type QueryAntchainAtoWithholdCompensateaccountResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 代偿卡号
	CardNo *string `json:"card_no,omitempty" xml:"card_no,omitempty"`
	// 可用余额，单位为分
	AvailableAmount *int64 `json:"available_amount,omitempty" xml:"available_amount,omitempty"`
}

func (s QueryAntchainAtoWithholdCompensateaccountResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoWithholdCompensateaccountResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoWithholdCompensateaccountResponse) SetReqMsgId(v string) *QueryAntchainAtoWithholdCompensateaccountResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountResponse) SetResultCode(v string) *QueryAntchainAtoWithholdCompensateaccountResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountResponse) SetResultMsg(v string) *QueryAntchainAtoWithholdCompensateaccountResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountResponse) SetCardNo(v string) *QueryAntchainAtoWithholdCompensateaccountResponse {
	s.CardNo = &v
	return s
}

func (s *QueryAntchainAtoWithholdCompensateaccountResponse) SetAvailableAmount(v int64) *QueryAntchainAtoWithholdCompensateaccountResponse {
	s.AvailableAmount = &v
	return s
}

type GetAntchainAtoSignContractcertificateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 流程id
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
}

func (s GetAntchainAtoSignContractcertificateRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoSignContractcertificateRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoSignContractcertificateRequest) SetAuthToken(v string) *GetAntchainAtoSignContractcertificateRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoSignContractcertificateRequest) SetProductInstanceId(v string) *GetAntchainAtoSignContractcertificateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoSignContractcertificateRequest) SetSignNo(v string) *GetAntchainAtoSignContractcertificateRequest {
	s.SignNo = &v
	return s
}

type GetAntchainAtoSignContractcertificateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 下载文件地址(一小时内有效)
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s GetAntchainAtoSignContractcertificateResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoSignContractcertificateResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoSignContractcertificateResponse) SetReqMsgId(v string) *GetAntchainAtoSignContractcertificateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoSignContractcertificateResponse) SetResultCode(v string) *GetAntchainAtoSignContractcertificateResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoSignContractcertificateResponse) SetResultMsg(v string) *GetAntchainAtoSignContractcertificateResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoSignContractcertificateResponse) SetUrl(v string) *GetAntchainAtoSignContractcertificateResponse {
	s.Url = &v
	return s
}

type TransferAntchainAtoTradeFinanceRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// 公司社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// 待预审资方列表
	FundIdList []*string `json:"fund_id_list,omitempty" xml:"fund_id_list,omitempty" require:"true" type:"Repeated"`
	// 融资签署模式
	FundSignMode *string `json:"fund_sign_mode,omitempty" xml:"fund_sign_mode,omitempty" require:"true" minLength:"1"`
	// 商户分账起始期数
	DivideStartTermIndex *int64 `json:"divide_start_term_index,omitempty" xml:"divide_start_term_index,omitempty" require:"true" minimum:"1"`
	// 融资模式
	FundMode *string `json:"fund_mode,omitempty" xml:"fund_mode,omitempty"`
}

func (s TransferAntchainAtoTradeFinanceRequest) String() string {
	return tea.Prettify(s)
}

func (s TransferAntchainAtoTradeFinanceRequest) GoString() string {
	return s.String()
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetAuthToken(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.AuthToken = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetProductInstanceId(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetOrderId(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.OrderId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetMerchantId(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.MerchantId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetFundIdList(v []*string) *TransferAntchainAtoTradeFinanceRequest {
	s.FundIdList = v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetFundSignMode(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.FundSignMode = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetDivideStartTermIndex(v int64) *TransferAntchainAtoTradeFinanceRequest {
	s.DivideStartTermIndex = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceRequest) SetFundMode(v string) *TransferAntchainAtoTradeFinanceRequest {
	s.FundMode = &v
	return s
}

type TransferAntchainAtoTradeFinanceResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// jsonArray.toString
	FundCandidates *string `json:"fund_candidates,omitempty" xml:"fund_candidates,omitempty"`
	// 转融资结果
	TransferResult *string `json:"transfer_result,omitempty" xml:"transfer_result,omitempty"`
}

func (s TransferAntchainAtoTradeFinanceResponse) String() string {
	return tea.Prettify(s)
}

func (s TransferAntchainAtoTradeFinanceResponse) GoString() string {
	return s.String()
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetReqMsgId(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.ReqMsgId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetResultCode(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.ResultCode = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetResultMsg(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.ResultMsg = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetOrderId(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.OrderId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetMerchantId(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.MerchantId = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetFundCandidates(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.FundCandidates = &v
	return s
}

func (s *TransferAntchainAtoTradeFinanceResponse) SetTransferResult(v string) *TransferAntchainAtoTradeFinanceResponse {
	s.TransferResult = &v
	return s
}

type UpdateAntchainAtoTradeOrderRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// json字符串
	UpdateOrderInfo *string `json:"update_order_info,omitempty" xml:"update_order_info,omitempty" require:"true" minLength:"1"`
}

func (s UpdateAntchainAtoTradeOrderRequest) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoTradeOrderRequest) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoTradeOrderRequest) SetAuthToken(v string) *UpdateAntchainAtoTradeOrderRequest {
	s.AuthToken = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderRequest) SetProductInstanceId(v string) *UpdateAntchainAtoTradeOrderRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderRequest) SetOrderId(v string) *UpdateAntchainAtoTradeOrderRequest {
	s.OrderId = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderRequest) SetMerchantId(v string) *UpdateAntchainAtoTradeOrderRequest {
	s.MerchantId = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderRequest) SetUpdateOrderInfo(v string) *UpdateAntchainAtoTradeOrderRequest {
	s.UpdateOrderInfo = &v
	return s
}

type UpdateAntchainAtoTradeOrderResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
}

func (s UpdateAntchainAtoTradeOrderResponse) String() string {
	return tea.Prettify(s)
}

func (s UpdateAntchainAtoTradeOrderResponse) GoString() string {
	return s.String()
}

func (s *UpdateAntchainAtoTradeOrderResponse) SetReqMsgId(v string) *UpdateAntchainAtoTradeOrderResponse {
	s.ReqMsgId = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderResponse) SetResultCode(v string) *UpdateAntchainAtoTradeOrderResponse {
	s.ResultCode = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderResponse) SetResultMsg(v string) *UpdateAntchainAtoTradeOrderResponse {
	s.ResultMsg = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderResponse) SetOrderId(v string) *UpdateAntchainAtoTradeOrderResponse {
	s.OrderId = &v
	return s
}

func (s *UpdateAntchainAtoTradeOrderResponse) SetMerchantId(v string) *UpdateAntchainAtoTradeOrderResponse {
	s.MerchantId = &v
	return s
}

type AddAntchainAtoTradeFinanceprecheckRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// ["1","2"]
	FundIdList []*string `json:"fund_id_list,omitempty" xml:"fund_id_list,omitempty" require:"true" type:"Repeated"`
}

func (s AddAntchainAtoTradeFinanceprecheckRequest) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoTradeFinanceprecheckRequest) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoTradeFinanceprecheckRequest) SetAuthToken(v string) *AddAntchainAtoTradeFinanceprecheckRequest {
	s.AuthToken = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckRequest) SetProductInstanceId(v string) *AddAntchainAtoTradeFinanceprecheckRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckRequest) SetOrderId(v string) *AddAntchainAtoTradeFinanceprecheckRequest {
	s.OrderId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckRequest) SetMerchantId(v string) *AddAntchainAtoTradeFinanceprecheckRequest {
	s.MerchantId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckRequest) SetFundIdList(v []*string) *AddAntchainAtoTradeFinanceprecheckRequest {
	s.FundIdList = v
	return s
}

type AddAntchainAtoTradeFinanceprecheckResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty"`
	// fund_candidates
	// List<FundCompanyInfo> 的jsonArray.toString
	FundCandidates *string `json:"fund_candidates,omitempty" xml:"fund_candidates,omitempty"`
}

func (s AddAntchainAtoTradeFinanceprecheckResponse) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoTradeFinanceprecheckResponse) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetReqMsgId(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetResultCode(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.ResultCode = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetResultMsg(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.ResultMsg = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetMerchantId(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.MerchantId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetOrderId(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.OrderId = &v
	return s
}

func (s *AddAntchainAtoTradeFinanceprecheckResponse) SetFundCandidates(v string) *AddAntchainAtoTradeFinanceprecheckResponse {
	s.FundCandidates = &v
	return s
}

type GetAntchainAtoTradeOrderfinanceinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单Id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
}

func (s GetAntchainAtoTradeOrderfinanceinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeOrderfinanceinfoRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeOrderfinanceinfoRequest) SetAuthToken(v string) *GetAntchainAtoTradeOrderfinanceinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeOrderfinanceinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoRequest) SetOrderId(v string) *GetAntchainAtoTradeOrderfinanceinfoRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoRequest) SetMerchantId(v string) *GetAntchainAtoTradeOrderfinanceinfoRequest {
	s.MerchantId = &v
	return s
}

type GetAntchainAtoTradeOrderfinanceinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单融资信息
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeOrderfinanceinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeOrderfinanceinfoResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeOrderfinanceinfoResponse) SetReqMsgId(v string) *GetAntchainAtoTradeOrderfinanceinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoResponse) SetResultCode(v string) *GetAntchainAtoTradeOrderfinanceinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoResponse) SetResultMsg(v string) *GetAntchainAtoTradeOrderfinanceinfoResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfinanceinfoResponse) SetResponseData(v string) *GetAntchainAtoTradeOrderfinanceinfoResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoFundOrderfinanceinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// fund_id
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" minLength:"1"`
}

func (s GetAntchainAtoFundOrderfinanceinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundOrderfinanceinfoRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundOrderfinanceinfoRequest) SetAuthToken(v string) *GetAntchainAtoFundOrderfinanceinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoRequest) SetProductInstanceId(v string) *GetAntchainAtoFundOrderfinanceinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoRequest) SetOrderId(v string) *GetAntchainAtoFundOrderfinanceinfoRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoRequest) SetMerchantId(v string) *GetAntchainAtoFundOrderfinanceinfoRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoRequest) SetFundId(v string) *GetAntchainAtoFundOrderfinanceinfoRequest {
	s.FundId = &v
	return s
}

type GetAntchainAtoFundOrderfinanceinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// {}
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoFundOrderfinanceinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundOrderfinanceinfoResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundOrderfinanceinfoResponse) SetReqMsgId(v string) *GetAntchainAtoFundOrderfinanceinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoResponse) SetResultCode(v string) *GetAntchainAtoFundOrderfinanceinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoResponse) SetResultMsg(v string) *GetAntchainAtoFundOrderfinanceinfoResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundOrderfinanceinfoResponse) SetResponseData(v string) *GetAntchainAtoFundOrderfinanceinfoResponse {
	s.ResponseData = &v
	return s
}

type SyncAntchainAtoTradeUserpromisedelayRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// 1
	DelayStartPeriod *int64 `json:"delay_start_period,omitempty" xml:"delay_start_period,omitempty" require:"true" minimum:"1"`
	// 延期时间单位
	DelayTimeUnit *string `json:"delay_time_unit,omitempty" xml:"delay_time_unit,omitempty" require:"true" minLength:"1"`
	// 延期时间数值
	DelayTimeValue *int64 `json:"delay_time_value,omitempty" xml:"delay_time_value,omitempty" require:"true" minimum:"1"`
	// 原因描述
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true" minLength:"1"`
}

func (s SyncAntchainAtoTradeUserpromisedelayRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeUserpromisedelayRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetAuthToken(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetOrderId(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetMerchantId(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetDelayStartPeriod(v int64) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.DelayStartPeriod = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetDelayTimeUnit(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.DelayTimeUnit = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetDelayTimeValue(v int64) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.DelayTimeValue = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayRequest) SetReason(v string) *SyncAntchainAtoTradeUserpromisedelayRequest {
	s.Reason = &v
	return s
}

type SyncAntchainAtoTradeUserpromisedelayResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SyncAntchainAtoTradeUserpromisedelayResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeUserpromisedelayResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeUserpromisedelayResponse) SetReqMsgId(v string) *SyncAntchainAtoTradeUserpromisedelayResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayResponse) SetResultCode(v string) *SyncAntchainAtoTradeUserpromisedelayResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradeUserpromisedelayResponse) SetResultMsg(v string) *SyncAntchainAtoTradeUserpromisedelayResponse {
	s.ResultMsg = &v
	return s
}

type PauseAntchainAtoTradeUserpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// 社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
	// 理由
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true" minLength:"1"`
}

func (s PauseAntchainAtoTradeUserpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s PauseAntchainAtoTradeUserpromiseRequest) GoString() string {
	return s.String()
}

func (s *PauseAntchainAtoTradeUserpromiseRequest) SetAuthToken(v string) *PauseAntchainAtoTradeUserpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseRequest) SetProductInstanceId(v string) *PauseAntchainAtoTradeUserpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseRequest) SetOrderId(v string) *PauseAntchainAtoTradeUserpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseRequest) SetMerchantId(v string) *PauseAntchainAtoTradeUserpromiseRequest {
	s.MerchantId = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseRequest) SetReason(v string) *PauseAntchainAtoTradeUserpromiseRequest {
	s.Reason = &v
	return s
}

type PauseAntchainAtoTradeUserpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 暂停后自动重启时间
	AutoResumeDay *string `json:"auto_resume_day,omitempty" xml:"auto_resume_day,omitempty"`
	// 暂停后自动执行代扣时间，为autoResumeDay的第二天重新开始执行代扣计划
	AutoWithholdRestartDay *string `json:"auto_withhold_restart_day,omitempty" xml:"auto_withhold_restart_day,omitempty"`
}

func (s PauseAntchainAtoTradeUserpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s PauseAntchainAtoTradeUserpromiseResponse) GoString() string {
	return s.String()
}

func (s *PauseAntchainAtoTradeUserpromiseResponse) SetReqMsgId(v string) *PauseAntchainAtoTradeUserpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseResponse) SetResultCode(v string) *PauseAntchainAtoTradeUserpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseResponse) SetResultMsg(v string) *PauseAntchainAtoTradeUserpromiseResponse {
	s.ResultMsg = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseResponse) SetAutoResumeDay(v string) *PauseAntchainAtoTradeUserpromiseResponse {
	s.AutoResumeDay = &v
	return s
}

func (s *PauseAntchainAtoTradeUserpromiseResponse) SetAutoWithholdRestartDay(v string) *PauseAntchainAtoTradeUserpromiseResponse {
	s.AutoWithholdRestartDay = &v
	return s
}

type ResumeAntchainAtoTradeUserpromiseRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// order_id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" minLength:"1"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" minLength:"1"`
}

func (s ResumeAntchainAtoTradeUserpromiseRequest) String() string {
	return tea.Prettify(s)
}

func (s ResumeAntchainAtoTradeUserpromiseRequest) GoString() string {
	return s.String()
}

func (s *ResumeAntchainAtoTradeUserpromiseRequest) SetAuthToken(v string) *ResumeAntchainAtoTradeUserpromiseRequest {
	s.AuthToken = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseRequest) SetProductInstanceId(v string) *ResumeAntchainAtoTradeUserpromiseRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseRequest) SetOrderId(v string) *ResumeAntchainAtoTradeUserpromiseRequest {
	s.OrderId = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseRequest) SetMerchantId(v string) *ResumeAntchainAtoTradeUserpromiseRequest {
	s.MerchantId = &v
	return s
}

type ResumeAntchainAtoTradeUserpromiseResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 订单重启时间
	ResumeDay *string `json:"resume_day,omitempty" xml:"resume_day,omitempty"`
	// withhold_restart_day
	WithholdRestartDay *string `json:"withhold_restart_day,omitempty" xml:"withhold_restart_day,omitempty"`
}

func (s ResumeAntchainAtoTradeUserpromiseResponse) String() string {
	return tea.Prettify(s)
}

func (s ResumeAntchainAtoTradeUserpromiseResponse) GoString() string {
	return s.String()
}

func (s *ResumeAntchainAtoTradeUserpromiseResponse) SetReqMsgId(v string) *ResumeAntchainAtoTradeUserpromiseResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseResponse) SetResultCode(v string) *ResumeAntchainAtoTradeUserpromiseResponse {
	s.ResultCode = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseResponse) SetResultMsg(v string) *ResumeAntchainAtoTradeUserpromiseResponse {
	s.ResultMsg = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseResponse) SetResumeDay(v string) *ResumeAntchainAtoTradeUserpromiseResponse {
	s.ResumeDay = &v
	return s
}

func (s *ResumeAntchainAtoTradeUserpromiseResponse) SetWithholdRestartDay(v string) *ResumeAntchainAtoTradeUserpromiseResponse {
	s.WithholdRestartDay = &v
	return s
}

type AddAntchainAtoMerchantexpandDividerelationRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 被分账方社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 分账方信息，最多支持10组
	DivideBindingTransInInfoList []*DivideBindingTransInInfo `json:"divide_binding_trans_in_info_list,omitempty" xml:"divide_binding_trans_in_info_list,omitempty" require:"true" type:"Repeated"`
	// 分账比例上限
	DivideRadio *string `json:"divide_radio,omitempty" xml:"divide_radio,omitempty"`
}

func (s AddAntchainAtoMerchantexpandDividerelationRequest) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoMerchantexpandDividerelationRequest) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoMerchantexpandDividerelationRequest) SetAuthToken(v string) *AddAntchainAtoMerchantexpandDividerelationRequest {
	s.AuthToken = &v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationRequest) SetProductInstanceId(v string) *AddAntchainAtoMerchantexpandDividerelationRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationRequest) SetMerchantId(v string) *AddAntchainAtoMerchantexpandDividerelationRequest {
	s.MerchantId = &v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationRequest) SetDivideBindingTransInInfoList(v []*DivideBindingTransInInfo) *AddAntchainAtoMerchantexpandDividerelationRequest {
	s.DivideBindingTransInInfoList = v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationRequest) SetDivideRadio(v string) *AddAntchainAtoMerchantexpandDividerelationRequest {
	s.DivideRadio = &v
	return s
}

type AddAntchainAtoMerchantexpandDividerelationResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s AddAntchainAtoMerchantexpandDividerelationResponse) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoMerchantexpandDividerelationResponse) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoMerchantexpandDividerelationResponse) SetReqMsgId(v string) *AddAntchainAtoMerchantexpandDividerelationResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationResponse) SetResultCode(v string) *AddAntchainAtoMerchantexpandDividerelationResponse {
	s.ResultCode = &v
	return s
}

func (s *AddAntchainAtoMerchantexpandDividerelationResponse) SetResultMsg(v string) *AddAntchainAtoMerchantexpandDividerelationResponse {
	s.ResultMsg = &v
	return s
}

type QueryAntchainAtoMerchantexpandDividerelationRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 被分账方社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoMerchantexpandDividerelationRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoMerchantexpandDividerelationRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoMerchantexpandDividerelationRequest) SetAuthToken(v string) *QueryAntchainAtoMerchantexpandDividerelationRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationRequest) SetProductInstanceId(v string) *QueryAntchainAtoMerchantexpandDividerelationRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationRequest) SetMerchantId(v string) *QueryAntchainAtoMerchantexpandDividerelationRequest {
	s.MerchantId = &v
	return s
}

type QueryAntchainAtoMerchantexpandDividerelationResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 分账绑定关系支付宝pid
	AlipayPidList []*string `json:"alipay_pid_list,omitempty" xml:"alipay_pid_list,omitempty" type:"Repeated"`
	// 分账比例上限
	DivideRadio *string `json:"divide_radio,omitempty" xml:"divide_radio,omitempty"`
}

func (s QueryAntchainAtoMerchantexpandDividerelationResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoMerchantexpandDividerelationResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoMerchantexpandDividerelationResponse) SetReqMsgId(v string) *QueryAntchainAtoMerchantexpandDividerelationResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationResponse) SetResultCode(v string) *QueryAntchainAtoMerchantexpandDividerelationResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationResponse) SetResultMsg(v string) *QueryAntchainAtoMerchantexpandDividerelationResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationResponse) SetAlipayPidList(v []*string) *QueryAntchainAtoMerchantexpandDividerelationResponse {
	s.AlipayPidList = v
	return s
}

func (s *QueryAntchainAtoMerchantexpandDividerelationResponse) SetDivideRadio(v string) *QueryAntchainAtoMerchantexpandDividerelationResponse {
	s.DivideRadio = &v
	return s
}

type AddAntchainAtoInnerTemplateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 合同模板code
	TemplateCode *string `json:"template_code,omitempty" xml:"template_code,omitempty" require:"true"`
}

func (s AddAntchainAtoInnerTemplateRequest) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoInnerTemplateRequest) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoInnerTemplateRequest) SetAuthToken(v string) *AddAntchainAtoInnerTemplateRequest {
	s.AuthToken = &v
	return s
}

func (s *AddAntchainAtoInnerTemplateRequest) SetProductInstanceId(v string) *AddAntchainAtoInnerTemplateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AddAntchainAtoInnerTemplateRequest) SetTenantId(v string) *AddAntchainAtoInnerTemplateRequest {
	s.TenantId = &v
	return s
}

func (s *AddAntchainAtoInnerTemplateRequest) SetTemplateCode(v string) *AddAntchainAtoInnerTemplateRequest {
	s.TemplateCode = &v
	return s
}

type AddAntchainAtoInnerTemplateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s AddAntchainAtoInnerTemplateResponse) String() string {
	return tea.Prettify(s)
}

func (s AddAntchainAtoInnerTemplateResponse) GoString() string {
	return s.String()
}

func (s *AddAntchainAtoInnerTemplateResponse) SetReqMsgId(v string) *AddAntchainAtoInnerTemplateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AddAntchainAtoInnerTemplateResponse) SetResultCode(v string) *AddAntchainAtoInnerTemplateResponse {
	s.ResultCode = &v
	return s
}

func (s *AddAntchainAtoInnerTemplateResponse) SetResultMsg(v string) *AddAntchainAtoInnerTemplateResponse {
	s.ResultMsg = &v
	return s
}

type ApplyAntchainAtoFundCreditutilizationRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单列表
	OrderList []*CreditUtilizationOrder `json:"order_list,omitempty" xml:"order_list,omitempty" require:"true" type:"Repeated"`
	// 商户租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true" maxLength:"20" minLength:"1"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// 授信Id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty" require:"true" maxLength:"20" minLength:"10"`
	// 用信授权id
	UtilizationAuthId *string `json:"utilization_auth_id,omitempty" xml:"utilization_auth_id,omitempty" require:"true" maxLength:"20" minLength:"10"`
	// 用信id, 需保证唯一性
	UtilizationId *string `json:"utilization_id,omitempty" xml:"utilization_id,omitempty" require:"true" maxLength:"20" minLength:"10"`
}

func (s ApplyAntchainAtoFundCreditutilizationRequest) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoFundCreditutilizationRequest) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetAuthToken(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.AuthToken = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetProductInstanceId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetOrderList(v []*CreditUtilizationOrder) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.OrderList = v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetTenantId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.TenantId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetMerchantId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.MerchantId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetFundId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.FundId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetGrantingId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.GrantingId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetUtilizationAuthId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.UtilizationAuthId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationRequest) SetUtilizationId(v string) *ApplyAntchainAtoFundCreditutilizationRequest {
	s.UtilizationId = &v
	return s
}

type ApplyAntchainAtoFundCreditutilizationResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 用信Id
	UtilizationId *string `json:"utilization_id,omitempty" xml:"utilization_id,omitempty"`
	// 用信授权id
	UtilizationAuthId *string `json:"utilization_auth_id,omitempty" xml:"utilization_auth_id,omitempty"`
	// 资产包id
	AssetPackageId *string `json:"asset_package_id,omitempty" xml:"asset_package_id,omitempty"`
	// 商户授权链接
	MerchantAuthUrl *string `json:"merchant_auth_url,omitempty" xml:"merchant_auth_url,omitempty"`
}

func (s ApplyAntchainAtoFundCreditutilizationResponse) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoFundCreditutilizationResponse) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetReqMsgId(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetResultCode(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.ResultCode = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetResultMsg(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.ResultMsg = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetUtilizationId(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.UtilizationId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetUtilizationAuthId(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.UtilizationAuthId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetAssetPackageId(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.AssetPackageId = &v
	return s
}

func (s *ApplyAntchainAtoFundCreditutilizationResponse) SetMerchantAuthUrl(v string) *ApplyAntchainAtoFundCreditutilizationResponse {
	s.MerchantAuthUrl = &v
	return s
}

type SyncAntchainAtoFundCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 授信id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty" require:"true" maxLength:"50" minLength:"6"`
	// 授信授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true" maxLength:"50" minLength:"6"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"32" minLength:"1"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"32" minLength:"1"`
	// 商户租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true" maxLength:"32" minLength:"1"`
	// 授信额度，单位为分
	GrantingLine *int64 `json:"granting_line,omitempty" xml:"granting_line,omitempty" minimum:"1"`
	// 授信有效期开始时间(yyyy-MM-dd HH:mm:ss)
	EffectStartTime *string `json:"effect_start_time,omitempty" xml:"effect_start_time,omitempty" maxLength:"20" minLength:"10"`
	// 授信有效期结束时间(yyyy-MM-dd HH:mm:ss)
	EffectEndTime *string `json:"effect_end_time,omitempty" xml:"effect_end_time,omitempty" maxLength:"20" minLength:"10"`
	// 审核结果
	ReviewResult *string `json:"review_result,omitempty" xml:"review_result,omitempty"`
}

func (s SyncAntchainAtoFundCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetAuthToken(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetProductInstanceId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetGrantingId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.GrantingId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetAuthId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.AuthId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetFundId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.FundId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetMerchantId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetTenantId(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.TenantId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetGrantingLine(v int64) *SyncAntchainAtoFundCreditgrantingRequest {
	s.GrantingLine = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetEffectStartTime(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.EffectStartTime = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetEffectEndTime(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.EffectEndTime = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingRequest) SetReviewResult(v string) *SyncAntchainAtoFundCreditgrantingRequest {
	s.ReviewResult = &v
	return s
}

type SyncAntchainAtoFundCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SyncAntchainAtoFundCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundCreditgrantingResponse) SetReqMsgId(v string) *SyncAntchainAtoFundCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingResponse) SetResultCode(v string) *SyncAntchainAtoFundCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFundCreditgrantingResponse) SetResultMsg(v string) *SyncAntchainAtoFundCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

type AuthAntchainAtoFundCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true"`
	// 授权开始时间，格式为yyyy-MM-dd
	AuthBeginTime *string `json:"auth_begin_time,omitempty" xml:"auth_begin_time,omitempty"`
	// 授权结束时间，格式为yyyy-MM-dd
	AuthEndTime *string `json:"auth_end_time,omitempty" xml:"auth_end_time,omitempty"`
	// 订单查询开始时间，格式为yyyy-MM-dd HH:mm:ss，需要在auth_begin_time之后。
	OrderQueryBegin *string `json:"order_query_begin,omitempty" xml:"order_query_begin,omitempty" require:"true"`
	// 订单查询结束时间，格式为yyyy-MM-dd HH:mm:ss，需要在auth_end_time之前
	OrderQueryEnd *string `json:"order_query_end,omitempty" xml:"order_query_end,omitempty"`
}

func (s AuthAntchainAtoFundCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoFundCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetAuthToken(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetProductInstanceId(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetTenantId(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.TenantId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetMerchantId(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.MerchantId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetFundId(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.FundId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetAuthId(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.AuthId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetAuthBeginTime(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.AuthBeginTime = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetAuthEndTime(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.AuthEndTime = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetOrderQueryBegin(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.OrderQueryBegin = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingRequest) SetOrderQueryEnd(v string) *AuthAntchainAtoFundCreditgrantingRequest {
	s.OrderQueryEnd = &v
	return s
}

type AuthAntchainAtoFundCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 商家授权链接
	MerchantAuthUrl *string `json:"merchant_auth_url,omitempty" xml:"merchant_auth_url,omitempty"`
	// 传入的auth_id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty"`
}

func (s AuthAntchainAtoFundCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoFundCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoFundCreditgrantingResponse) SetReqMsgId(v string) *AuthAntchainAtoFundCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingResponse) SetResultCode(v string) *AuthAntchainAtoFundCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingResponse) SetResultMsg(v string) *AuthAntchainAtoFundCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingResponse) SetMerchantAuthUrl(v string) *AuthAntchainAtoFundCreditgrantingResponse {
	s.MerchantAuthUrl = &v
	return s
}

func (s *AuthAntchainAtoFundCreditgrantingResponse) SetAuthId(v string) *AuthAntchainAtoFundCreditgrantingResponse {
	s.AuthId = &v
	return s
}

type QueryAntchainAtoFundCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 授信id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"32" minLength:"1"`
}

func (s QueryAntchainAtoFundCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditgrantingRequest) SetAuthToken(v string) *QueryAntchainAtoFundCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingRequest) SetGrantingId(v string) *QueryAntchainAtoFundCreditgrantingRequest {
	s.GrantingId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingRequest) SetFundId(v string) *QueryAntchainAtoFundCreditgrantingRequest {
	s.FundId = &v
	return s
}

type QueryAntchainAtoFundCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 授信id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty"`
	// 授信授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// 商户租户id
	//
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty"`
	// 授信额度，单位为分
	GrantingLine *int64 `json:"granting_line,omitempty" xml:"granting_line,omitempty"`
	// 授信有效期开始时间(yyyy-MM-dd HH:mm:ss)
	EffectStartTime *string `json:"effect_start_time,omitempty" xml:"effect_start_time,omitempty"`
	// 授信有效期结束时间(yyyy-MM-dd HH:mm:ss)
	EffectEndTime *string `json:"effect_end_time,omitempty" xml:"effect_end_time,omitempty"`
	// 授信状态
	// CREDITED:已授信
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 授信业务
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty"`
	// 授信额外数据
	CreditExtraData *string `json:"credit_extra_data,omitempty" xml:"credit_extra_data,omitempty"`
	// 相关文件列表
	CreditInfoList []*string `json:"credit_info_list,omitempty" xml:"credit_info_list,omitempty" type:"Repeated"`
}

func (s QueryAntchainAtoFundCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetReqMsgId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetResultCode(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetResultMsg(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetGrantingId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.GrantingId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetAuthId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.AuthId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetFundId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetMerchantId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetTenantId(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.TenantId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetGrantingLine(v int64) *QueryAntchainAtoFundCreditgrantingResponse {
	s.GrantingLine = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetEffectStartTime(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.EffectStartTime = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetEffectEndTime(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.EffectEndTime = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetStatus(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.Status = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetBizType(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.BizType = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetCreditExtraData(v string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.CreditExtraData = &v
	return s
}

func (s *QueryAntchainAtoFundCreditgrantingResponse) SetCreditInfoList(v []*string) *QueryAntchainAtoFundCreditgrantingResponse {
	s.CreditInfoList = v
	return s
}

type QueryAntchainAtoFundCreditauthRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 资方社会引用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoFundCreditauthRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditauthRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditauthRequest) SetAuthToken(v string) *QueryAntchainAtoFundCreditauthRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundCreditauthRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthRequest) SetFundId(v string) *QueryAntchainAtoFundCreditauthRequest {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthRequest) SetAuthId(v string) *QueryAntchainAtoFundCreditauthRequest {
	s.AuthId = &v
	return s
}

type QueryAntchainAtoFundCreditauthResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty"`
	// 授权类型
	// ● CREDIT_GRANTING 授信
	// ● CREDIT_UTILIZATION 用信
	AuthType *string `json:"auth_type,omitempty" xml:"auth_type,omitempty"`
	// 授权结果
	// AUTHORIZED 已同意
	// REJECTED 已拒绝
	// EXPIRED 已过期
	AuthResult *string `json:"auth_result,omitempty" xml:"auth_result,omitempty"`
	// 授权开始时间
	AuthBeginTime *string `json:"auth_begin_time,omitempty" xml:"auth_begin_time,omitempty"`
	// 授权结束时间
	AuthEndTime *string `json:"auth_end_time,omitempty" xml:"auth_end_time,omitempty"`
	// 授权申请过期时间
	AuthApplyExpireTime *string `json:"auth_apply_expire_time,omitempty" xml:"auth_apply_expire_time,omitempty"`
	// 授信/用信授权信息,json结构
	AuthInfo *string `json:"auth_info,omitempty" xml:"auth_info,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// fund_id
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
	// json字符串
	AuthContract *string `json:"auth_contract,omitempty" xml:"auth_contract,omitempty"`
}

func (s QueryAntchainAtoFundCreditauthResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundCreditauthResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetReqMsgId(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetResultCode(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetResultMsg(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthId(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthType(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthType = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthResult(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthResult = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthBeginTime(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthBeginTime = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthEndTime(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthEndTime = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthApplyExpireTime(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthApplyExpireTime = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthInfo(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthInfo = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetMerchantId(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetFundId(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundCreditauthResponse) SetAuthContract(v string) *QueryAntchainAtoFundCreditauthResponse {
	s.AuthContract = &v
	return s
}

type QueryAntchainAtoFundAssetpackageRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// 商家统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"200" minLength:"1"`
	// 商户的租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true" maxLength:"10" minLength:"1"`
	// 用信id
	UtilizationId *string `json:"utilization_id,omitempty" xml:"utilization_id,omitempty" maxLength:"32" minLength:"1"`
	// 资产包id
	AssetPackageId *string `json:"asset_package_id,omitempty" xml:"asset_package_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
}

func (s QueryAntchainAtoFundAssetpackageRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundAssetpackageRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetAuthToken(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetFundId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetMerchantId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetTenantId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.TenantId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetUtilizationId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.UtilizationId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageRequest) SetAssetPackageId(v string) *QueryAntchainAtoFundAssetpackageRequest {
	s.AssetPackageId = &v
	return s
}

type QueryAntchainAtoFundAssetpackageResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 资产包id
	AssetPackageId *string `json:"asset_package_id,omitempty" xml:"asset_package_id,omitempty"`
	// 用信id
	UtilizationId *string `json:"utilization_id,omitempty" xml:"utilization_id,omitempty"`
	// 资产包状态
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 组包完成时间， yyyy-MM-dd HH:mm:ss
	GmtGroupingEnd *string `json:"gmt_grouping_end,omitempty" xml:"gmt_grouping_end,omitempty"`
	// 订单列表
	OrderList []*AssetPackageOrderInfo `json:"order_list,omitempty" xml:"order_list,omitempty" type:"Repeated"`
}

func (s QueryAntchainAtoFundAssetpackageResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundAssetpackageResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetReqMsgId(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetResultCode(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetResultMsg(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetAssetPackageId(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.AssetPackageId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetUtilizationId(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.UtilizationId = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetStatus(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.Status = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetGmtGroupingEnd(v string) *QueryAntchainAtoFundAssetpackageResponse {
	s.GmtGroupingEnd = &v
	return s
}

func (s *QueryAntchainAtoFundAssetpackageResponse) SetOrderList(v []*AssetPackageOrderInfo) *QueryAntchainAtoFundAssetpackageResponse {
	s.OrderList = v
	return s
}

type RepayAntchainAtoFundPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"50" minLength:"1"`
	// 订单所属商户的社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 融资单的资方社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// 商户履约的期数
	TermIndex *int64 `json:"term_index,omitempty" xml:"term_index,omitempty" require:"true" minimum:"1"`
	// 还款金额
	Amount *int64 `json:"amount,omitempty" xml:"amount,omitempty" require:"true" minimum:"0"`
	// 支付描述
	PaymentDescription *string `json:"payment_description,omitempty" xml:"payment_description,omitempty" require:"true" maxLength:"300" minLength:"0"`
}

func (s RepayAntchainAtoFundPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s RepayAntchainAtoFundPlanRequest) GoString() string {
	return s.String()
}

func (s *RepayAntchainAtoFundPlanRequest) SetAuthToken(v string) *RepayAntchainAtoFundPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetProductInstanceId(v string) *RepayAntchainAtoFundPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetOrderId(v string) *RepayAntchainAtoFundPlanRequest {
	s.OrderId = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetMerchantId(v string) *RepayAntchainAtoFundPlanRequest {
	s.MerchantId = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetFundId(v string) *RepayAntchainAtoFundPlanRequest {
	s.FundId = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetTermIndex(v int64) *RepayAntchainAtoFundPlanRequest {
	s.TermIndex = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetAmount(v int64) *RepayAntchainAtoFundPlanRequest {
	s.Amount = &v
	return s
}

func (s *RepayAntchainAtoFundPlanRequest) SetPaymentDescription(v string) *RepayAntchainAtoFundPlanRequest {
	s.PaymentDescription = &v
	return s
}

type RepayAntchainAtoFundPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RepayAntchainAtoFundPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s RepayAntchainAtoFundPlanResponse) GoString() string {
	return s.String()
}

func (s *RepayAntchainAtoFundPlanResponse) SetReqMsgId(v string) *RepayAntchainAtoFundPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RepayAntchainAtoFundPlanResponse) SetResultCode(v string) *RepayAntchainAtoFundPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *RepayAntchainAtoFundPlanResponse) SetResultMsg(v string) *RepayAntchainAtoFundPlanResponse {
	s.ResultMsg = &v
	return s
}

type GetAntchainAtoFundCompensatesignurlRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	//  资方社会统一信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 商户租户id
	MerchantTenantId *string `json:"merchant_tenant_id,omitempty" xml:"merchant_tenant_id,omitempty" require:"true"`
	// 商户社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 签约串类型
	// TRANSFER:转账代偿签约串
	// WITHHOLD:代扣代偿签约串
	Type *string `json:"type,omitempty" xml:"type,omitempty" require:"true"`
	// 支付宝uid
	AlipayUid *string `json:"alipay_uid,omitempty" xml:"alipay_uid,omitempty"`
}

func (s GetAntchainAtoFundCompensatesignurlRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundCompensatesignurlRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetAuthToken(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetProductInstanceId(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetFundId(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.FundId = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetMerchantTenantId(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.MerchantTenantId = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetMerchantId(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetType(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.Type = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlRequest) SetAlipayUid(v string) *GetAntchainAtoFundCompensatesignurlRequest {
	s.AlipayUid = &v
	return s
}

type GetAntchainAtoFundCompensatesignurlResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签约链接
	SignUrl *string `json:"sign_url,omitempty" xml:"sign_url,omitempty"`
}

func (s GetAntchainAtoFundCompensatesignurlResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoFundCompensatesignurlResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoFundCompensatesignurlResponse) SetReqMsgId(v string) *GetAntchainAtoFundCompensatesignurlResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlResponse) SetResultCode(v string) *GetAntchainAtoFundCompensatesignurlResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlResponse) SetResultMsg(v string) *GetAntchainAtoFundCompensatesignurlResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoFundCompensatesignurlResponse) SetSignUrl(v string) *GetAntchainAtoFundCompensatesignurlResponse {
	s.SignUrl = &v
	return s
}

type ConfirmAntchainAtoFundCompensateRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 资方社会统一信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 商户租户id
	MerchantTenantId *string `json:"merchant_tenant_id,omitempty" xml:"merchant_tenant_id,omitempty" require:"true"`
	// 商户社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 签约串类型
	// TRANSFER:转账代偿签约串
	// WITHHOLD:代扣代偿签约串
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ConfirmAntchainAtoFundCompensateRequest) String() string {
	return tea.Prettify(s)
}

func (s ConfirmAntchainAtoFundCompensateRequest) GoString() string {
	return s.String()
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetAuthToken(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.AuthToken = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetProductInstanceId(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetFundId(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.FundId = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetMerchantTenantId(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.MerchantTenantId = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetMerchantId(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.MerchantId = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateRequest) SetType(v string) *ConfirmAntchainAtoFundCompensateRequest {
	s.Type = &v
	return s
}

type ConfirmAntchainAtoFundCompensateResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s ConfirmAntchainAtoFundCompensateResponse) String() string {
	return tea.Prettify(s)
}

func (s ConfirmAntchainAtoFundCompensateResponse) GoString() string {
	return s.String()
}

func (s *ConfirmAntchainAtoFundCompensateResponse) SetReqMsgId(v string) *ConfirmAntchainAtoFundCompensateResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateResponse) SetResultCode(v string) *ConfirmAntchainAtoFundCompensateResponse {
	s.ResultCode = &v
	return s
}

func (s *ConfirmAntchainAtoFundCompensateResponse) SetResultMsg(v string) *ConfirmAntchainAtoFundCompensateResponse {
	s.ResultMsg = &v
	return s
}

type RetryAntchainAtoWithholdPlanpendingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 第几期
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" require:"true" minimum:"1"`
}

func (s RetryAntchainAtoWithholdPlanpendingRequest) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdPlanpendingRequest) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdPlanpendingRequest) SetAuthToken(v string) *RetryAntchainAtoWithholdPlanpendingRequest {
	s.AuthToken = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanpendingRequest) SetProductInstanceId(v string) *RetryAntchainAtoWithholdPlanpendingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanpendingRequest) SetOrderId(v string) *RetryAntchainAtoWithholdPlanpendingRequest {
	s.OrderId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanpendingRequest) SetPeriodNum(v int64) *RetryAntchainAtoWithholdPlanpendingRequest {
	s.PeriodNum = &v
	return s
}

type RetryAntchainAtoWithholdPlanpendingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RetryAntchainAtoWithholdPlanpendingResponse) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdPlanpendingResponse) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdPlanpendingResponse) SetReqMsgId(v string) *RetryAntchainAtoWithholdPlanpendingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanpendingResponse) SetResultCode(v string) *RetryAntchainAtoWithholdPlanpendingResponse {
	s.ResultCode = &v
	return s
}

func (s *RetryAntchainAtoWithholdPlanpendingResponse) SetResultMsg(v string) *RetryAntchainAtoWithholdPlanpendingResponse {
	s.ResultMsg = &v
	return s
}

type RetryAntchainAtoWithholdDividependingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 第几期
	PeriodNum *int64 `json:"period_num,omitempty" xml:"period_num,omitempty" require:"true" minimum:"1"`
}

func (s RetryAntchainAtoWithholdDividependingRequest) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdDividependingRequest) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdDividependingRequest) SetAuthToken(v string) *RetryAntchainAtoWithholdDividependingRequest {
	s.AuthToken = &v
	return s
}

func (s *RetryAntchainAtoWithholdDividependingRequest) SetProductInstanceId(v string) *RetryAntchainAtoWithholdDividependingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *RetryAntchainAtoWithholdDividependingRequest) SetOrderId(v string) *RetryAntchainAtoWithholdDividependingRequest {
	s.OrderId = &v
	return s
}

func (s *RetryAntchainAtoWithholdDividependingRequest) SetPeriodNum(v int64) *RetryAntchainAtoWithholdDividependingRequest {
	s.PeriodNum = &v
	return s
}

type RetryAntchainAtoWithholdDividependingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s RetryAntchainAtoWithholdDividependingResponse) String() string {
	return tea.Prettify(s)
}

func (s RetryAntchainAtoWithholdDividependingResponse) GoString() string {
	return s.String()
}

func (s *RetryAntchainAtoWithholdDividependingResponse) SetReqMsgId(v string) *RetryAntchainAtoWithholdDividependingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *RetryAntchainAtoWithholdDividependingResponse) SetResultCode(v string) *RetryAntchainAtoWithholdDividependingResponse {
	s.ResultCode = &v
	return s
}

func (s *RetryAntchainAtoWithholdDividependingResponse) SetResultMsg(v string) *RetryAntchainAtoWithholdDividependingResponse {
	s.ResultMsg = &v
	return s
}

type SyncAntchainAtoTradePromoorderinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"49" minLength:"7"`
	// 营销id
	PromotionId *string `json:"promotion_id,omitempty" xml:"promotion_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// 订单创建时间
	OrderCreateTime *string `json:"order_create_time,omitempty" xml:"order_create_time,omitempty" require:"true" maxLength:"20" minLength:"1"`
	// 买断价，单位为分
	BuyOutPrice *int64 `json:"buy_out_price,omitempty" xml:"buy_out_price,omitempty" require:"true"`
	// 代扣履约总金额，单位为分
	OrderPromiseTotalMoney *int64 `json:"order_promise_total_money,omitempty" xml:"order_promise_total_money,omitempty" require:"true"`
	// 商户公司的名字
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true" maxLength:"199" minLength:"1"`
	// verification_token
	VerificationToken *string `json:"verification_token,omitempty" xml:"verification_token,omitempty"`
}

func (s SyncAntchainAtoTradePromoorderinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradePromoorderinfoRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetAuthToken(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetMerchantId(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetOrderId(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetPromotionId(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.PromotionId = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetOrderCreateTime(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.OrderCreateTime = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetBuyOutPrice(v int64) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.BuyOutPrice = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetOrderPromiseTotalMoney(v int64) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.OrderPromiseTotalMoney = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetMerchantName(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.MerchantName = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoRequest) SetVerificationToken(v string) *SyncAntchainAtoTradePromoorderinfoRequest {
	s.VerificationToken = &v
	return s
}

type SyncAntchainAtoTradePromoorderinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SyncAntchainAtoTradePromoorderinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradePromoorderinfoResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradePromoorderinfoResponse) SetReqMsgId(v string) *SyncAntchainAtoTradePromoorderinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoResponse) SetResultCode(v string) *SyncAntchainAtoTradePromoorderinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradePromoorderinfoResponse) SetResultMsg(v string) *SyncAntchainAtoTradePromoorderinfoResponse {
	s.ResultMsg = &v
	return s
}

type BindAntchainAtoMerchantexpandSettlecardRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 银行卡号
	AccountNo *string `json:"account_no,omitempty" xml:"account_no,omitempty" require:"true"`
	// 银行账户名称
	AccountName *string `json:"account_name,omitempty" xml:"account_name,omitempty" require:"true"`
	// 开户行所在省
	BankProvince *string `json:"bank_province,omitempty" xml:"bank_province,omitempty" require:"true"`
	// 开户行所在地-市
	BankCity *string `json:"bank_city,omitempty" xml:"bank_city,omitempty" require:"true"`
	// 账号使用类型
	// 对公: 01
	// 对私: 02
	UsageType *string `json:"usage_type,omitempty" xml:"usage_type,omitempty" require:"true"`
	// 卡类型
	// 借记卡: DC
	// 信用卡: CC
	AccountType *string `json:"account_type,omitempty" xml:"account_type,omitempty" require:"true"`
	// 开户支行名
	BankBranchName *string `json:"bank_branch_name,omitempty" xml:"bank_branch_name,omitempty" require:"true"`
	// 银行名称
	BankName *string `json:"bank_name,omitempty" xml:"bank_name,omitempty" require:"true"`
	// 开户行简称缩写
	BankInstId *string `json:"bank_inst_id,omitempty" xml:"bank_inst_id,omitempty" require:"true"`
	// 联行号
	BankCode *string `json:"bank_code,omitempty" xml:"bank_code,omitempty"`
}

func (s BindAntchainAtoMerchantexpandSettlecardRequest) String() string {
	return tea.Prettify(s)
}

func (s BindAntchainAtoMerchantexpandSettlecardRequest) GoString() string {
	return s.String()
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetAuthToken(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.AuthToken = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetProductInstanceId(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetMerchantId(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.MerchantId = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetAccountNo(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.AccountNo = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetAccountName(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.AccountName = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankProvince(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankProvince = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankCity(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankCity = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetUsageType(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.UsageType = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetAccountType(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.AccountType = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankBranchName(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankBranchName = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankName(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankName = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankInstId(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankInstId = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardRequest) SetBankCode(v string) *BindAntchainAtoMerchantexpandSettlecardRequest {
	s.BankCode = &v
	return s
}

type BindAntchainAtoMerchantexpandSettlecardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 流水号
	PayExpandId *string `json:"pay_expand_id,omitempty" xml:"pay_expand_id,omitempty"`
}

func (s BindAntchainAtoMerchantexpandSettlecardResponse) String() string {
	return tea.Prettify(s)
}

func (s BindAntchainAtoMerchantexpandSettlecardResponse) GoString() string {
	return s.String()
}

func (s *BindAntchainAtoMerchantexpandSettlecardResponse) SetReqMsgId(v string) *BindAntchainAtoMerchantexpandSettlecardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardResponse) SetResultCode(v string) *BindAntchainAtoMerchantexpandSettlecardResponse {
	s.ResultCode = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardResponse) SetResultMsg(v string) *BindAntchainAtoMerchantexpandSettlecardResponse {
	s.ResultMsg = &v
	return s
}

func (s *BindAntchainAtoMerchantexpandSettlecardResponse) SetPayExpandId(v string) *BindAntchainAtoMerchantexpandSettlecardResponse {
	s.PayExpandId = &v
	return s
}

type SyncAntchainAtoTradeReceiptorderfullinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"49" minLength:"7"`
	// 商户社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// 商户公司名字
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true" maxLength:"199" minLength:"1"`
	// 场景码
	BizScene *string `json:"biz_scene,omitempty" xml:"biz_scene,omitempty" require:"true" minLength:"1"`
	// 业务类型
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true" minLength:"1"`
	// 主订单信息，资产订单定义
	ReceiptOrderInfo *string `json:"receipt_order_info,omitempty" xml:"receipt_order_info,omitempty" require:"true" minLength:"1"`
	// 订单包含的商品信息
	ProductInfo *string `json:"product_info,omitempty" xml:"product_info,omitempty" require:"true" minLength:"1"`
}

func (s SyncAntchainAtoTradeReceiptorderfullinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeReceiptorderfullinfoRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetAuthToken(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetProductInstanceId(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetOrderId(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetMerchantId(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetMerchantName(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.MerchantName = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetBizScene(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.BizScene = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetBizType(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.BizType = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetReceiptOrderInfo(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.ReceiptOrderInfo = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoRequest) SetProductInfo(v string) *SyncAntchainAtoTradeReceiptorderfullinfoRequest {
	s.ProductInfo = &v
	return s
}

type SyncAntchainAtoTradeReceiptorderfullinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回字符串
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s SyncAntchainAtoTradeReceiptorderfullinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoTradeReceiptorderfullinfoResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoResponse) SetReqMsgId(v string) *SyncAntchainAtoTradeReceiptorderfullinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoResponse) SetResultCode(v string) *SyncAntchainAtoTradeReceiptorderfullinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoResponse) SetResultMsg(v string) *SyncAntchainAtoTradeReceiptorderfullinfoResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoTradeReceiptorderfullinfoResponse) SetResponseData(v string) *SyncAntchainAtoTradeReceiptorderfullinfoResponse {
	s.ResponseData = &v
	return s
}

type GetAntchainAtoTradeOrderfullinfoRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true" maxLength:"49" minLength:"7"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"199" minLength:"1"`
	// 订单业务类型
	BizType *string `json:"biz_type,omitempty" xml:"biz_type,omitempty" require:"true" minLength:"1"`
}

func (s GetAntchainAtoTradeOrderfullinfoRequest) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeOrderfullinfoRequest) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeOrderfullinfoRequest) SetAuthToken(v string) *GetAntchainAtoTradeOrderfullinfoRequest {
	s.AuthToken = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoRequest) SetProductInstanceId(v string) *GetAntchainAtoTradeOrderfullinfoRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoRequest) SetOrderId(v string) *GetAntchainAtoTradeOrderfullinfoRequest {
	s.OrderId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoRequest) SetMerchantId(v string) *GetAntchainAtoTradeOrderfullinfoRequest {
	s.MerchantId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoRequest) SetBizType(v string) *GetAntchainAtoTradeOrderfullinfoRequest {
	s.BizType = &v
	return s
}

type GetAntchainAtoTradeOrderfullinfoResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 返回对象
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s GetAntchainAtoTradeOrderfullinfoResponse) String() string {
	return tea.Prettify(s)
}

func (s GetAntchainAtoTradeOrderfullinfoResponse) GoString() string {
	return s.String()
}

func (s *GetAntchainAtoTradeOrderfullinfoResponse) SetReqMsgId(v string) *GetAntchainAtoTradeOrderfullinfoResponse {
	s.ReqMsgId = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoResponse) SetResultCode(v string) *GetAntchainAtoTradeOrderfullinfoResponse {
	s.ResultCode = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoResponse) SetResultMsg(v string) *GetAntchainAtoTradeOrderfullinfoResponse {
	s.ResultMsg = &v
	return s
}

func (s *GetAntchainAtoTradeOrderfullinfoResponse) SetResponseData(v string) *GetAntchainAtoTradeOrderfullinfoResponse {
	s.ResponseData = &v
	return s
}

type SubmitAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 商户租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 商户id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商家签署tag
	MerchantSignTag *string `json:"merchant_sign_tag,omitempty" xml:"merchant_sign_tag,omitempty" require:"true"`
	// 资方id
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 资方签署tag
	FundSignTag *string `json:"fund_sign_tag,omitempty" xml:"fund_sign_tag,omitempty" require:"true"`
	// 资方是否自动签署
	FundAutoSign *bool `json:"fund_auto_sign,omitempty" xml:"fund_auto_sign,omitempty"`
	// 模板参数列表，需要传入模板id和对应的渲染参数，如果有多个文件则传入多个值
	TemplateList []*TemplateArgs `json:"template_list,omitempty" xml:"template_list,omitempty" require:"true" type:"Repeated"`
	// xxx合同
	BusinessScene *string `json:"business_scene,omitempty" xml:"business_scene,omitempty" require:"true"`
}

func (s SubmitAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoFundFlowRequest) SetAuthToken(v string) *SubmitAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *SubmitAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetTenantId(v string) *SubmitAntchainAtoFundFlowRequest {
	s.TenantId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetOrderId(v string) *SubmitAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetMerchantId(v string) *SubmitAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetMerchantSignTag(v string) *SubmitAntchainAtoFundFlowRequest {
	s.MerchantSignTag = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetFundId(v string) *SubmitAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetFundSignTag(v string) *SubmitAntchainAtoFundFlowRequest {
	s.FundSignTag = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetFundAutoSign(v bool) *SubmitAntchainAtoFundFlowRequest {
	s.FundAutoSign = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetTemplateList(v []*TemplateArgs) *SubmitAntchainAtoFundFlowRequest {
	s.TemplateList = v
	return s
}

func (s *SubmitAntchainAtoFundFlowRequest) SetBusinessScene(v string) *SubmitAntchainAtoFundFlowRequest {
	s.BusinessScene = &v
	return s
}

type SubmitAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署编号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
	// 签署信息，包括短链接、长链接、小程序链接等。
	SignInfo *string `json:"sign_info,omitempty" xml:"sign_info,omitempty"`
}

func (s SubmitAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s SubmitAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *SubmitAntchainAtoFundFlowResponse) SetReqMsgId(v string) *SubmitAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowResponse) SetResultCode(v string) *SubmitAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowResponse) SetResultMsg(v string) *SubmitAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowResponse) SetSignNo(v string) *SubmitAntchainAtoFundFlowResponse {
	s.SignNo = &v
	return s
}

func (s *SubmitAntchainAtoFundFlowResponse) SetSignInfo(v string) *SubmitAntchainAtoFundFlowResponse {
	s.SignInfo = &v
	return s
}

type CancelAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 签署合同单号
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 撤销原因
	RevokeReason *string `json:"revoke_reason,omitempty" xml:"revoke_reason,omitempty"`
}

func (s CancelAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoFundFlowRequest) SetAuthToken(v string) *CancelAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *CancelAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *CancelAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CancelAntchainAtoFundFlowRequest) SetSignNo(v string) *CancelAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *CancelAntchainAtoFundFlowRequest) SetFundId(v string) *CancelAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

func (s *CancelAntchainAtoFundFlowRequest) SetRevokeReason(v string) *CancelAntchainAtoFundFlowRequest {
	s.RevokeReason = &v
	return s
}

type CancelAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s CancelAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s CancelAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *CancelAntchainAtoFundFlowResponse) SetReqMsgId(v string) *CancelAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CancelAntchainAtoFundFlowResponse) SetResultCode(v string) *CancelAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *CancelAntchainAtoFundFlowResponse) SetResultMsg(v string) *CancelAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

type SyncAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 电子签署流程ID, 业务方唯一id，每一个签署流程唯一确定一个flowId
	FlowId *string `json:"flow_id,omitempty" xml:"flow_id,omitempty" require:"true"`
	// 合同待签署url
	SignUrl *string `json:"sign_url,omitempty" xml:"sign_url,omitempty" require:"true"`
	// 合同类型
	// TRANSFER(传授信合同)、AUTHORIZATION(授权函)、CREDIT_UTILIZATION(用信合同)、OTHER(其他)
	ContractType *string `json:"contract_type,omitempty" xml:"contract_type,omitempty" require:"true"`
	// 合同名称，资方可自行命名，传授信合同/征信授权函/保理合同/其他
	ContractName *string `json:"contract_name,omitempty" xml:"contract_name,omitempty" require:"true"`
	// json格式 拓展信息 由资方自行推送补充内容，例如签署最晚时间、签署要求等
	ExtendInfo *string `json:"extend_info,omitempty" xml:"extend_info,omitempty" require:"true"`
	// 商户租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
}

func (s SyncAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFlowRequest) SetAuthToken(v string) *SyncAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *SyncAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetOrderId(v string) *SyncAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetMerchantId(v string) *SyncAntchainAtoFundFlowRequest {
	s.MerchantId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetFundId(v string) *SyncAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetFlowId(v string) *SyncAntchainAtoFundFlowRequest {
	s.FlowId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetSignUrl(v string) *SyncAntchainAtoFundFlowRequest {
	s.SignUrl = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetContractType(v string) *SyncAntchainAtoFundFlowRequest {
	s.ContractType = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetContractName(v string) *SyncAntchainAtoFundFlowRequest {
	s.ContractName = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetExtendInfo(v string) *SyncAntchainAtoFundFlowRequest {
	s.ExtendInfo = &v
	return s
}

func (s *SyncAntchainAtoFundFlowRequest) SetTenantId(v string) *SyncAntchainAtoFundFlowRequest {
	s.TenantId = &v
	return s
}

type SyncAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 签署的电子合同ID
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
}

func (s SyncAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s SyncAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *SyncAntchainAtoFundFlowResponse) SetReqMsgId(v string) *SyncAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SyncAntchainAtoFundFlowResponse) SetResultCode(v string) *SyncAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *SyncAntchainAtoFundFlowResponse) SetResultMsg(v string) *SyncAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *SyncAntchainAtoFundFlowResponse) SetSignNo(v string) *SyncAntchainAtoFundFlowResponse {
	s.SignNo = &v
	return s
}

type SignAntchainAtoFundFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 合同待签署url
	SignDocUrl *string `json:"sign_doc_url,omitempty" xml:"sign_doc_url,omitempty"`
	// 签署状态 FINISH-已签署 UNDO-作废
	SignStatus *string `json:"sign_status,omitempty" xml:"sign_status,omitempty" require:"true"`
	// 签约id
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty" require:"true"`
	// 商户租户id
	TenantId *string `json:"tenant_id,omitempty" xml:"tenant_id,omitempty" require:"true"`
	// 文件名 非必填，sign_doc_url传了，此字段必传
	ContractName *string `json:"contract_name,omitempty" xml:"contract_name,omitempty"`
}

func (s SignAntchainAtoFundFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s SignAntchainAtoFundFlowRequest) GoString() string {
	return s.String()
}

func (s *SignAntchainAtoFundFlowRequest) SetAuthToken(v string) *SignAntchainAtoFundFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetProductInstanceId(v string) *SignAntchainAtoFundFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetOrderId(v string) *SignAntchainAtoFundFlowRequest {
	s.OrderId = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetFundId(v string) *SignAntchainAtoFundFlowRequest {
	s.FundId = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetSignDocUrl(v string) *SignAntchainAtoFundFlowRequest {
	s.SignDocUrl = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetSignStatus(v string) *SignAntchainAtoFundFlowRequest {
	s.SignStatus = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetSignNo(v string) *SignAntchainAtoFundFlowRequest {
	s.SignNo = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetTenantId(v string) *SignAntchainAtoFundFlowRequest {
	s.TenantId = &v
	return s
}

func (s *SignAntchainAtoFundFlowRequest) SetContractName(v string) *SignAntchainAtoFundFlowRequest {
	s.ContractName = &v
	return s
}

type SignAntchainAtoFundFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s SignAntchainAtoFundFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s SignAntchainAtoFundFlowResponse) GoString() string {
	return s.String()
}

func (s *SignAntchainAtoFundFlowResponse) SetReqMsgId(v string) *SignAntchainAtoFundFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *SignAntchainAtoFundFlowResponse) SetResultCode(v string) *SignAntchainAtoFundFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *SignAntchainAtoFundFlowResponse) SetResultMsg(v string) *SignAntchainAtoFundFlowResponse {
	s.ResultMsg = &v
	return s
}

type ApplyAntchainAtoTradeCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 授信id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty" require:"true" maxLength:"49" minLength:"6"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// merchant_name
	MerchantName *string `json:"merchant_name,omitempty" xml:"merchant_name,omitempty" require:"true" maxLength:"199" minLength:"1"`
	// fund_id
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// auth_id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
	// 授信附加信息
	CreditExtraData *string `json:"credit_extra_data,omitempty" xml:"credit_extra_data,omitempty"`
}

func (s ApplyAntchainAtoTradeCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoTradeCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetAuthToken(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetProductInstanceId(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetGrantingId(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.GrantingId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetMerchantId(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.MerchantId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetMerchantName(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.MerchantName = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetFundId(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.FundId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetAuthId(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.AuthId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingRequest) SetCreditExtraData(v string) *ApplyAntchainAtoTradeCreditgrantingRequest {
	s.CreditExtraData = &v
	return s
}

type ApplyAntchainAtoTradeCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s ApplyAntchainAtoTradeCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s ApplyAntchainAtoTradeCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *ApplyAntchainAtoTradeCreditgrantingResponse) SetReqMsgId(v string) *ApplyAntchainAtoTradeCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingResponse) SetResultCode(v string) *ApplyAntchainAtoTradeCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *ApplyAntchainAtoTradeCreditgrantingResponse) SetResultMsg(v string) *ApplyAntchainAtoTradeCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

type QueryAntchainAtoTradeCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// granting_id
	GrantingId *string `json:"granting_id,omitempty" xml:"granting_id,omitempty" require:"true" maxLength:"49" minLength:"6"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"63" minLength:"1"`
}

func (s QueryAntchainAtoTradeCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeCreditgrantingRequest) SetAuthToken(v string) *QueryAntchainAtoTradeCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingRequest) SetProductInstanceId(v string) *QueryAntchainAtoTradeCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingRequest) SetGrantingId(v string) *QueryAntchainAtoTradeCreditgrantingRequest {
	s.GrantingId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingRequest) SetMerchantId(v string) *QueryAntchainAtoTradeCreditgrantingRequest {
	s.MerchantId = &v
	return s
}

type QueryAntchainAtoTradeCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// CreditGrantingInfo
	ResponseData *string `json:"response_data,omitempty" xml:"response_data,omitempty"`
}

func (s QueryAntchainAtoTradeCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeCreditgrantingResponse) SetReqMsgId(v string) *QueryAntchainAtoTradeCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingResponse) SetResultCode(v string) *QueryAntchainAtoTradeCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingResponse) SetResultMsg(v string) *QueryAntchainAtoTradeCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditgrantingResponse) SetResponseData(v string) *QueryAntchainAtoTradeCreditgrantingResponse {
	s.ResponseData = &v
	return s
}

type AuthAntchainAtoTradeCreditgrantingRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// fund_id
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// auth_id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true" maxLength:"20" minLength:"10"`
	// apply_role
	ApplyRole *string `json:"apply_role,omitempty" xml:"apply_role,omitempty" require:"true" maxLength:"32" minLength:"1"`
	// auth_sign_type
	AuthSignType *string `json:"auth_sign_type,omitempty" xml:"auth_sign_type,omitempty" require:"true" maxLength:"32" minLength:"1"`
	// auth_begin_date
	// 授权开始时间
	// yyyy-MM-dd HH:mm:ss
	// 非空，不可早于当前时间
	// 为空，设置为当前时间
	AuthBeginDate *string `json:"auth_begin_date,omitempty" xml:"auth_begin_date,omitempty"`
	// 授权结束时间
	// yyyy-MM-dd HH:mm:ss
	// 非空，不可早于authBeginDate
	AuthEndDate *string `json:"auth_end_date,omitempty" xml:"auth_end_date,omitempty"`
}

func (s AuthAntchainAtoTradeCreditgrantingRequest) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoTradeCreditgrantingRequest) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetAuthToken(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.AuthToken = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetProductInstanceId(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetMerchantId(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.MerchantId = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetFundId(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.FundId = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetAuthId(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.AuthId = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetApplyRole(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.ApplyRole = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetAuthSignType(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.AuthSignType = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetAuthBeginDate(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.AuthBeginDate = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingRequest) SetAuthEndDate(v string) *AuthAntchainAtoTradeCreditgrantingRequest {
	s.AuthEndDate = &v
	return s
}

type AuthAntchainAtoTradeCreditgrantingResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s AuthAntchainAtoTradeCreditgrantingResponse) String() string {
	return tea.Prettify(s)
}

func (s AuthAntchainAtoTradeCreditgrantingResponse) GoString() string {
	return s.String()
}

func (s *AuthAntchainAtoTradeCreditgrantingResponse) SetReqMsgId(v string) *AuthAntchainAtoTradeCreditgrantingResponse {
	s.ReqMsgId = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingResponse) SetResultCode(v string) *AuthAntchainAtoTradeCreditgrantingResponse {
	s.ResultCode = &v
	return s
}

func (s *AuthAntchainAtoTradeCreditgrantingResponse) SetResultMsg(v string) *AuthAntchainAtoTradeCreditgrantingResponse {
	s.ResultMsg = &v
	return s
}

type QueryAntchainAtoTradeCreditauthRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// merchant_id
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true" maxLength:"64" minLength:"1"`
	// auth_id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty" require:"true" maxLength:"32" minLength:"1"`
}

func (s QueryAntchainAtoTradeCreditauthRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeCreditauthRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeCreditauthRequest) SetAuthToken(v string) *QueryAntchainAtoTradeCreditauthRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthRequest) SetProductInstanceId(v string) *QueryAntchainAtoTradeCreditauthRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthRequest) SetMerchantId(v string) *QueryAntchainAtoTradeCreditauthRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthRequest) SetAuthId(v string) *QueryAntchainAtoTradeCreditauthRequest {
	s.AuthId = &v
	return s
}

type QueryAntchainAtoTradeCreditauthResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 授权id
	AuthId *string `json:"auth_id,omitempty" xml:"auth_id,omitempty"`
	// 商户统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty"`
	// 资方统一社会信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty"`
	// 授权类型
	AuthType *string `json:"auth_type,omitempty" xml:"auth_type,omitempty"`
	// 授权结果
	AuthResult *string `json:"auth_result,omitempty" xml:"auth_result,omitempty"`
	// 授权开始时间
	AuthBeginTime *string `json:"auth_begin_time,omitempty" xml:"auth_begin_time,omitempty"`
	// 授权结束时间
	AuthEndTime *string `json:"auth_end_time,omitempty" xml:"auth_end_time,omitempty"`
	// 授权申请过期时间
	AuthApplyExpireTime *string `json:"auth_apply_expire_time,omitempty" xml:"auth_apply_expire_time,omitempty"`
	// 授权信息
	AuthInfo *string `json:"auth_info,omitempty" xml:"auth_info,omitempty"`
	// 合同信息
	AuthContract *string `json:"auth_contract,omitempty" xml:"auth_contract,omitempty"`
}

func (s QueryAntchainAtoTradeCreditauthResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeCreditauthResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetReqMsgId(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetResultCode(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetResultMsg(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthId(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetMerchantId(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetFundId(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.FundId = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthType(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthType = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthResult(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthResult = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthBeginTime(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthBeginTime = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthEndTime(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthEndTime = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthApplyExpireTime(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthApplyExpireTime = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthInfo(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthInfo = &v
	return s
}

func (s *QueryAntchainAtoTradeCreditauthResponse) SetAuthContract(v string) *QueryAntchainAtoTradeCreditauthResponse {
	s.AuthContract = &v
	return s
}

type CreateAntchainAtoSignFlowRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 用户协议
	SignFlowTitle *string `json:"sign_flow_title,omitempty" xml:"sign_flow_title,omitempty" require:"true"`
	// 签署有效期毫秒时间戳，不传默认7天有效期
	SignValidity *int64 `json:"sign_validity,omitempty" xml:"sign_validity,omitempty"`
	// 签署完成后的跳转链接
	RedirectUrl *string `json:"redirect_url,omitempty" xml:"redirect_url,omitempty"`
	// 业务id，可以是订单id或其他业务id
	BusinessId *string `json:"business_id,omitempty" xml:"business_id,omitempty" require:"true"`
	// 签署业务场景
	BusinessScene *string `json:"business_scene,omitempty" xml:"business_scene,omitempty" require:"true"`
	// 签署人列表
	SignAccountList []*SignAccount `json:"sign_account_list,omitempty" xml:"sign_account_list,omitempty" require:"true" type:"Repeated"`
	// 签署模板列表
	TemplateInfoList []*TemplateInfo `json:"template_info_list,omitempty" xml:"template_info_list,omitempty" require:"true" type:"Repeated"`
}

func (s CreateAntchainAtoSignFlowRequest) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoSignFlowRequest) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoSignFlowRequest) SetAuthToken(v string) *CreateAntchainAtoSignFlowRequest {
	s.AuthToken = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetProductInstanceId(v string) *CreateAntchainAtoSignFlowRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetSignFlowTitle(v string) *CreateAntchainAtoSignFlowRequest {
	s.SignFlowTitle = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetSignValidity(v int64) *CreateAntchainAtoSignFlowRequest {
	s.SignValidity = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetRedirectUrl(v string) *CreateAntchainAtoSignFlowRequest {
	s.RedirectUrl = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetBusinessId(v string) *CreateAntchainAtoSignFlowRequest {
	s.BusinessId = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetBusinessScene(v string) *CreateAntchainAtoSignFlowRequest {
	s.BusinessScene = &v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetSignAccountList(v []*SignAccount) *CreateAntchainAtoSignFlowRequest {
	s.SignAccountList = v
	return s
}

func (s *CreateAntchainAtoSignFlowRequest) SetTemplateInfoList(v []*TemplateInfo) *CreateAntchainAtoSignFlowRequest {
	s.TemplateInfoList = v
	return s
}

type CreateAntchainAtoSignFlowResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 合同签署编号，作为合同查询的依据
	SignNo *string `json:"sign_no,omitempty" xml:"sign_no,omitempty"`
	// 签署链接结果
	SignUrlResult *SignUrlResult `json:"sign_url_result,omitempty" xml:"sign_url_result,omitempty"`
}

func (s CreateAntchainAtoSignFlowResponse) String() string {
	return tea.Prettify(s)
}

func (s CreateAntchainAtoSignFlowResponse) GoString() string {
	return s.String()
}

func (s *CreateAntchainAtoSignFlowResponse) SetReqMsgId(v string) *CreateAntchainAtoSignFlowResponse {
	s.ReqMsgId = &v
	return s
}

func (s *CreateAntchainAtoSignFlowResponse) SetResultCode(v string) *CreateAntchainAtoSignFlowResponse {
	s.ResultCode = &v
	return s
}

func (s *CreateAntchainAtoSignFlowResponse) SetResultMsg(v string) *CreateAntchainAtoSignFlowResponse {
	s.ResultMsg = &v
	return s
}

func (s *CreateAntchainAtoSignFlowResponse) SetSignNo(v string) *CreateAntchainAtoSignFlowResponse {
	s.SignNo = &v
	return s
}

func (s *CreateAntchainAtoSignFlowResponse) SetSignUrlResult(v *SignUrlResult) *CreateAntchainAtoSignFlowResponse {
	s.SignUrlResult = v
	return s
}

type InitAntchainAtoFundAlipaysettletocardRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 支付渠道: ALIPAY-支付宝支付 JDPAY-京东支付
	PayChannel *string `json:"pay_channel,omitempty" xml:"pay_channel,omitempty" require:"true"`
	// 京东二级商户号,当pay_channel=JDPAY时，该字段必填
	SubMerchantId *string `json:"sub_merchant_id,omitempty" xml:"sub_merchant_id,omitempty"`
	// 账单开始日期, 格式：YYYY-MM-DD
	GmtPlan *string `json:"gmt_plan,omitempty" xml:"gmt_plan,omitempty" require:"true"`
	// 账单结束日期；格式：YYYY-MM-DD
	GmtFinish *string `json:"gmt_finish,omitempty" xml:"gmt_finish,omitempty" require:"true"`
	// 交易流水:SETTLE
	BillType *string `json:"bill_type,omitempty" xml:"bill_type,omitempty" require:"true"`
}

func (s InitAntchainAtoFundAlipaysettletocardRequest) String() string {
	return tea.Prettify(s)
}

func (s InitAntchainAtoFundAlipaysettletocardRequest) GoString() string {
	return s.String()
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetAuthToken(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.AuthToken = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetProductInstanceId(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetMerchantId(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.MerchantId = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetPayChannel(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.PayChannel = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetSubMerchantId(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.SubMerchantId = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetGmtPlan(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.GmtPlan = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetGmtFinish(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.GmtFinish = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardRequest) SetBillType(v string) *InitAntchainAtoFundAlipaysettletocardRequest {
	s.BillType = &v
	return s
}

type InitAntchainAtoFundAlipaysettletocardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s InitAntchainAtoFundAlipaysettletocardResponse) String() string {
	return tea.Prettify(s)
}

func (s InitAntchainAtoFundAlipaysettletocardResponse) GoString() string {
	return s.String()
}

func (s *InitAntchainAtoFundAlipaysettletocardResponse) SetReqMsgId(v string) *InitAntchainAtoFundAlipaysettletocardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardResponse) SetResultCode(v string) *InitAntchainAtoFundAlipaysettletocardResponse {
	s.ResultCode = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardResponse) SetResultMsg(v string) *InitAntchainAtoFundAlipaysettletocardResponse {
	s.ResultMsg = &v
	return s
}

func (s *InitAntchainAtoFundAlipaysettletocardResponse) SetTaskId(v string) *InitAntchainAtoFundAlipaysettletocardResponse {
	s.TaskId = &v
	return s
}

type QueryAntchainAtoFundAlipaysettletocardRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoFundAlipaysettletocardRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundAlipaysettletocardRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundAlipaysettletocardRequest) SetAuthToken(v string) *QueryAntchainAtoFundAlipaysettletocardRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardRequest) SetProductInstanceId(v string) *QueryAntchainAtoFundAlipaysettletocardRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardRequest) SetMerchantId(v string) *QueryAntchainAtoFundAlipaysettletocardRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardRequest) SetTaskId(v string) *QueryAntchainAtoFundAlipaysettletocardRequest {
	s.TaskId = &v
	return s
}

type QueryAntchainAtoFundAlipaysettletocardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 账单下载地址
	DownloadUrl *string `json:"download_url,omitempty" xml:"download_url,omitempty"`
}

func (s QueryAntchainAtoFundAlipaysettletocardResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoFundAlipaysettletocardResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoFundAlipaysettletocardResponse) SetReqMsgId(v string) *QueryAntchainAtoFundAlipaysettletocardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardResponse) SetResultCode(v string) *QueryAntchainAtoFundAlipaysettletocardResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardResponse) SetResultMsg(v string) *QueryAntchainAtoFundAlipaysettletocardResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoFundAlipaysettletocardResponse) SetDownloadUrl(v string) *QueryAntchainAtoFundAlipaysettletocardResponse {
	s.DownloadUrl = &v
	return s
}

type InitAntchainAtoTradeSettletocardRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 支付渠道: ALIPAY-支付宝支付 JDPAY-京东支付
	PayChannel *string `json:"pay_channel,omitempty" xml:"pay_channel,omitempty" require:"true"`
	// 京东二级商户号,当pay_channel=JDPAY时，该字段必填
	SubMerchantId *string `json:"sub_merchant_id,omitempty" xml:"sub_merchant_id,omitempty"`
	// 账单开始日期, 格式：YYYY-MM-DD
	GmtPlan *string `json:"gmt_plan,omitempty" xml:"gmt_plan,omitempty" require:"true"`
	// 账单结束日期；格式：YYYY-MM-DD
	GmtFinish *string `json:"gmt_finish,omitempty" xml:"gmt_finish,omitempty" require:"true"`
	// 交易流水:TRADE,结算流水:SETTLE
	BillType *string `json:"bill_type,omitempty" xml:"bill_type,omitempty" require:"true"`
}

func (s InitAntchainAtoTradeSettletocardRequest) String() string {
	return tea.Prettify(s)
}

func (s InitAntchainAtoTradeSettletocardRequest) GoString() string {
	return s.String()
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetAuthToken(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.AuthToken = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetProductInstanceId(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetMerchantId(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.MerchantId = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetPayChannel(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.PayChannel = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetSubMerchantId(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.SubMerchantId = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetGmtPlan(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.GmtPlan = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetGmtFinish(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.GmtFinish = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardRequest) SetBillType(v string) *InitAntchainAtoTradeSettletocardRequest {
	s.BillType = &v
	return s
}

type InitAntchainAtoTradeSettletocardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s InitAntchainAtoTradeSettletocardResponse) String() string {
	return tea.Prettify(s)
}

func (s InitAntchainAtoTradeSettletocardResponse) GoString() string {
	return s.String()
}

func (s *InitAntchainAtoTradeSettletocardResponse) SetReqMsgId(v string) *InitAntchainAtoTradeSettletocardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardResponse) SetResultCode(v string) *InitAntchainAtoTradeSettletocardResponse {
	s.ResultCode = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardResponse) SetResultMsg(v string) *InitAntchainAtoTradeSettletocardResponse {
	s.ResultMsg = &v
	return s
}

func (s *InitAntchainAtoTradeSettletocardResponse) SetTaskId(v string) *InitAntchainAtoTradeSettletocardResponse {
	s.TaskId = &v
	return s
}

type QueryAntchainAtoTradeSettletocardRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 统一社会信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 任务id
	TaskId *string `json:"task_id,omitempty" xml:"task_id,omitempty" require:"true"`
}

func (s QueryAntchainAtoTradeSettletocardRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeSettletocardRequest) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeSettletocardRequest) SetAuthToken(v string) *QueryAntchainAtoTradeSettletocardRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardRequest) SetProductInstanceId(v string) *QueryAntchainAtoTradeSettletocardRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardRequest) SetMerchantId(v string) *QueryAntchainAtoTradeSettletocardRequest {
	s.MerchantId = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardRequest) SetTaskId(v string) *QueryAntchainAtoTradeSettletocardRequest {
	s.TaskId = &v
	return s
}

type QueryAntchainAtoTradeSettletocardResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 账单下载地址
	DownloadUrl *string `json:"download_url,omitempty" xml:"download_url,omitempty"`
	// 任务状态：FINISH(成功)、FAILURE(失败)、查询中(EXEC)
	TaskStatus *string `json:"task_status,omitempty" xml:"task_status,omitempty"`
}

func (s QueryAntchainAtoTradeSettletocardResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntchainAtoTradeSettletocardResponse) GoString() string {
	return s.String()
}

func (s *QueryAntchainAtoTradeSettletocardResponse) SetReqMsgId(v string) *QueryAntchainAtoTradeSettletocardResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardResponse) SetResultCode(v string) *QueryAntchainAtoTradeSettletocardResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardResponse) SetResultMsg(v string) *QueryAntchainAtoTradeSettletocardResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardResponse) SetDownloadUrl(v string) *QueryAntchainAtoTradeSettletocardResponse {
	s.DownloadUrl = &v
	return s
}

func (s *QueryAntchainAtoTradeSettletocardResponse) SetTaskStatus(v string) *QueryAntchainAtoTradeSettletocardResponse {
	s.TaskStatus = &v
	return s
}

type ExecAntchainAtoFundPlanRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 订单id 长度不可超过50
	OrderId *string `json:"order_id,omitempty" xml:"order_id,omitempty" require:"true"`
	// 资方社会统一信用代码
	FundId *string `json:"fund_id,omitempty" xml:"fund_id,omitempty" require:"true"`
	// 商户社会统一信用代码
	MerchantId *string `json:"merchant_id,omitempty" xml:"merchant_id,omitempty" require:"true"`
	// 商户履约的期数
	TermIndex *int64 `json:"term_index,omitempty" xml:"term_index,omitempty" require:"true"`
	// 签约串类型
	// TRANSFER:转账代偿签约串
	// WITHHOLD:代扣代偿签约串
	RetryType *string `json:"retry_type,omitempty" xml:"retry_type,omitempty" require:"true"`
	// 支付类型：
	// ● PERFORMANCE:正常履约
	// ● EXCESS：超额
	PayType *string `json:"pay_type,omitempty" xml:"pay_type,omitempty" require:"true"`
}

func (s ExecAntchainAtoFundPlanRequest) String() string {
	return tea.Prettify(s)
}

func (s ExecAntchainAtoFundPlanRequest) GoString() string {
	return s.String()
}

func (s *ExecAntchainAtoFundPlanRequest) SetAuthToken(v string) *ExecAntchainAtoFundPlanRequest {
	s.AuthToken = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetProductInstanceId(v string) *ExecAntchainAtoFundPlanRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetOrderId(v string) *ExecAntchainAtoFundPlanRequest {
	s.OrderId = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetFundId(v string) *ExecAntchainAtoFundPlanRequest {
	s.FundId = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetMerchantId(v string) *ExecAntchainAtoFundPlanRequest {
	s.MerchantId = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetTermIndex(v int64) *ExecAntchainAtoFundPlanRequest {
	s.TermIndex = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetRetryType(v string) *ExecAntchainAtoFundPlanRequest {
	s.RetryType = &v
	return s
}

func (s *ExecAntchainAtoFundPlanRequest) SetPayType(v string) *ExecAntchainAtoFundPlanRequest {
	s.PayType = &v
	return s
}

type ExecAntchainAtoFundPlanResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
}

func (s ExecAntchainAtoFundPlanResponse) String() string {
	return tea.Prettify(s)
}

func (s ExecAntchainAtoFundPlanResponse) GoString() string {
	return s.String()
}

func (s *ExecAntchainAtoFundPlanResponse) SetReqMsgId(v string) *ExecAntchainAtoFundPlanResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ExecAntchainAtoFundPlanResponse) SetResultCode(v string) *ExecAntchainAtoFundPlanResponse {
	s.ResultCode = &v
	return s
}

func (s *ExecAntchainAtoFundPlanResponse) SetResultMsg(v string) *ExecAntchainAtoFundPlanResponse {
	s.ResultMsg = &v
	return s
}

type CreateAntcloudGatewayxFileUploadRequest struct {
	// OAuth模式下的授权token
	AuthToken *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	// 产品方的api归属集群，即productInstanceId
	ApiCluster *string `json:"api_cluster,omitempty" xml:"api_cluster,omitempty"`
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

func (s *CreateAntcloudGatewayxFileUploadRequest) SetApiCluster(v string) *CreateAntcloudGatewayxFileUploadRequest {
	s.ApiCluster = &v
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
	UploadHeaders []*NameValuePair `json:"upload_headers,omitempty" xml:"upload_headers,omitempty" type:"Repeated"`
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

func (s *CreateAntcloudGatewayxFileUploadResponse) SetUploadHeaders(v []*NameValuePair) *CreateAntcloudGatewayxFileUploadResponse {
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
				"sdk_version":      tea.String("1.8.9"),
				"_prod_code":       tea.String("ak_195dff03d395462ea294bafdba69df3f"),
				"_prod_channel":    tea.String("saas"),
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
// Description: 对账saas交易信息同步接口
//
// Summary: 对账saas交易信息同步接口
func (client *Client) SyncAntchainAtoTrade(request *SyncAntchainAtoTradeRequest) (_result *SyncAntchainAtoTradeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradeResponse{}
	_body, _err := client.SyncAntchainAtoTradeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 对账saas交易信息同步接口
//
// Summary: 对账saas交易信息同步接口
func (client *Client) SyncAntchainAtoTradeEx(request *SyncAntchainAtoTradeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取详情
//
// Summary: 获取详情
func (client *Client) GetAntchainAtoTrade(request *GetAntchainAtoTradeRequest) (_result *GetAntchainAtoTradeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeResponse{}
	_body, _err := client.GetAntchainAtoTradeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取详情
//
// Summary: 获取详情
func (client *Client) GetAntchainAtoTradeEx(request *GetAntchainAtoTradeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 可信身份认证，创建认证
//
// Summary: 创建认证
func (client *Client) CreateAntchainAtoRealpersonFacevrf(request *CreateAntchainAtoRealpersonFacevrfRequest) (_result *CreateAntchainAtoRealpersonFacevrfResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoRealpersonFacevrfResponse{}
	_body, _err := client.CreateAntchainAtoRealpersonFacevrfEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 可信身份认证，创建认证
//
// Summary: 创建认证
func (client *Client) CreateAntchainAtoRealpersonFacevrfEx(request *CreateAntchainAtoRealpersonFacevrfRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoRealpersonFacevrfResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoRealpersonFacevrfResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.realperson.facevrf.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询认证的结果和相关信息
//
// Summary: 查询认证结果
func (client *Client) QueryAntchainAtoRealpersonFacevrf(request *QueryAntchainAtoRealpersonFacevrfRequest) (_result *QueryAntchainAtoRealpersonFacevrfResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoRealpersonFacevrfResponse{}
	_body, _err := client.QueryAntchainAtoRealpersonFacevrfEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询认证的结果和相关信息
//
// Summary: 查询认证结果
func (client *Client) QueryAntchainAtoRealpersonFacevrfEx(request *QueryAntchainAtoRealpersonFacevrfRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoRealpersonFacevrfResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoRealpersonFacevrfResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.realperson.facevrf.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 电子合同签署的合同模板查询服务
//
// Summary: 电子合同签署的合同模板查询服务
func (client *Client) AllAntchainAtoSignTemplate(request *AllAntchainAtoSignTemplateRequest) (_result *AllAntchainAtoSignTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AllAntchainAtoSignTemplateResponse{}
	_body, _err := client.AllAntchainAtoSignTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 电子合同签署的合同模板查询服务
//
// Summary: 电子合同签署的合同模板查询服务
func (client *Client) AllAntchainAtoSignTemplateEx(request *AllAntchainAtoSignTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AllAntchainAtoSignTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AllAntchainAtoSignTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.template.all"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 提交电子合同的签署流程(后置签署模式)
//
// Summary: 提交电子合同的签署流程（后置签署模式）
func (client *Client) SubmitAntchainAtoSignFlow(request *SubmitAntchainAtoSignFlowRequest) (_result *SubmitAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitAntchainAtoSignFlowResponse{}
	_body, _err := client.SubmitAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 提交电子合同的签署流程(后置签署模式)
//
// Summary: 提交电子合同的签署流程（后置签署模式）
func (client *Client) SubmitAntchainAtoSignFlowEx(request *SubmitAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SubmitAntchainAtoSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SubmitAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.submit"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询签署流程详情
//
// Summary: 查询签署流程详情
func (client *Client) GetAntchainAtoSignFlow(request *GetAntchainAtoSignFlowRequest) (_result *GetAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoSignFlowResponse{}
	_body, _err := client.GetAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询签署流程详情
//
// Summary: 查询签署流程详情
func (client *Client) GetAntchainAtoSignFlowEx(request *GetAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 代扣签约创建
//
// Summary: 代扣签约
func (client *Client) CreateAntchainAtoWithholdSign(request *CreateAntchainAtoWithholdSignRequest) (_result *CreateAntchainAtoWithholdSignResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoWithholdSignResponse{}
	_body, _err := client.CreateAntchainAtoWithholdSignEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 代扣签约创建
//
// Summary: 代扣签约
func (client *Client) CreateAntchainAtoWithholdSignEx(request *CreateAntchainAtoWithholdSignRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoWithholdSignResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoWithholdSignResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.sign.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 代扣签约查询
//
// Summary: 代扣签约查询
func (client *Client) QueryAntchainAtoWithholdSign(request *QueryAntchainAtoWithholdSignRequest) (_result *QueryAntchainAtoWithholdSignResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoWithholdSignResponse{}
	_body, _err := client.QueryAntchainAtoWithholdSignEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 代扣签约查询
//
// Summary: 代扣签约查询
func (client *Client) QueryAntchainAtoWithholdSignEx(request *QueryAntchainAtoWithholdSignRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoWithholdSignResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoWithholdSignResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.sign.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 电子合同签署模块，机构调用这个接口进行签署的授权落签
//
// Summary: 电子合同签署模块，机构调用这个接口进行签署的授权落签
func (client *Client) AuthAntchainAtoSignFlow(request *AuthAntchainAtoSignFlowRequest) (_result *AuthAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AuthAntchainAtoSignFlowResponse{}
	_body, _err := client.AuthAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 电子合同签署模块，机构调用这个接口进行签署的授权落签
//
// Summary: 电子合同签署模块，机构调用这个接口进行签署的授权落签
func (client *Client) AuthAntchainAtoSignFlowEx(request *AuthAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AuthAntchainAtoSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AuthAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.auth"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单关闭后,可以通过此接口解绑签约
//
// Summary: 代扣签约解绑
func (client *Client) UnbindAntchainAtoWithholdSign(request *UnbindAntchainAtoWithholdSignRequest) (_result *UnbindAntchainAtoWithholdSignResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UnbindAntchainAtoWithholdSignResponse{}
	_body, _err := client.UnbindAntchainAtoWithholdSignEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单关闭后,可以通过此接口解绑签约
//
// Summary: 代扣签约解绑
func (client *Client) UnbindAntchainAtoWithholdSignEx(request *UnbindAntchainAtoWithholdSignRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UnbindAntchainAtoWithholdSignResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UnbindAntchainAtoWithholdSignResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.sign.unbind"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 取消代扣计划，将未扣款的全部代扣计划进行取消
//
// Summary: 取消代扣计划
func (client *Client) CancelAntchainAtoWithholdPlan(request *CancelAntchainAtoWithholdPlanRequest) (_result *CancelAntchainAtoWithholdPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAntchainAtoWithholdPlanResponse{}
	_body, _err := client.CancelAntchainAtoWithholdPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 取消代扣计划，将未扣款的全部代扣计划进行取消
//
// Summary: 取消代扣计划
func (client *Client) CancelAntchainAtoWithholdPlanEx(request *CancelAntchainAtoWithholdPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CancelAntchainAtoWithholdPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CancelAntchainAtoWithholdPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.plan.cancel"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 重要说明：
//
// 1.这个接口是取消订单某一、多期代扣计划中以其他方式还款的金额，取消之后代扣不再执行该期计划。
//
// 2.对通过其他方式还款的第三方单号留存;例如：银行流水号或微信流水号。
//
// Summary: 重要说明：
//
// 1.这个接口是取消订单某一、多期代扣计划中以其他方式还款的金额，取消之后代扣不再执行该期计划。
//
// 2.对通过其他方式还款的第三方单号留存;例如：银行流水号或微信流水号。
func (client *Client) RepayAntchainAtoWithholdPlan(request *RepayAntchainAtoWithholdPlanRequest) (_result *RepayAntchainAtoWithholdPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RepayAntchainAtoWithholdPlanResponse{}
	_body, _err := client.RepayAntchainAtoWithholdPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 重要说明：
//
// 1.这个接口是取消订单某一、多期代扣计划中以其他方式还款的金额，取消之后代扣不再执行该期计划。
//
// 2.对通过其他方式还款的第三方单号留存;例如：银行流水号或微信流水号。
//
// Summary: 重要说明：
//
// 1.这个接口是取消订单某一、多期代扣计划中以其他方式还款的金额，取消之后代扣不再执行该期计划。
//
// 2.对通过其他方式还款的第三方单号留存;例如：银行流水号或微信流水号。
func (client *Client) RepayAntchainAtoWithholdPlanEx(request *RepayAntchainAtoWithholdPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RepayAntchainAtoWithholdPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RepayAntchainAtoWithholdPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.plan.repay"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 提交前置签署的电子合同签署流程（前置签署模式）
//
// Summary: 提交签署的电子合同签署流程（前置签署）
func (client *Client) SubmitAntchainAtoFrontSign(request *SubmitAntchainAtoFrontSignRequest) (_result *SubmitAntchainAtoFrontSignResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitAntchainAtoFrontSignResponse{}
	_body, _err := client.SubmitAntchainAtoFrontSignEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 提交前置签署的电子合同签署流程（前置签署模式）
//
// Summary: 提交签署的电子合同签署流程（前置签署）
func (client *Client) SubmitAntchainAtoFrontSignEx(request *SubmitAntchainAtoFrontSignRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SubmitAntchainAtoFrontSignResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SubmitAntchainAtoFrontSignResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.front.sign.submit"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单创建，前置签署
//
// Summary: 前置签署订单创建
func (client *Client) SyncAntchainAtoFrontTrade(request *SyncAntchainAtoFrontTradeRequest) (_result *SyncAntchainAtoFrontTradeResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFrontTradeResponse{}
	_body, _err := client.SyncAntchainAtoFrontTradeEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单创建，前置签署
//
// Summary: 前置签署订单创建
func (client *Client) SyncAntchainAtoFrontTradeEx(request *SyncAntchainAtoFrontTradeRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFrontTradeResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFrontTradeResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.front.trade.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 当代扣未成功时，商户可与用户进行沟通补款到支付宝，补款完成后通过代扣重试能力实时触发重试扣款。
//
// Summary: 扣款计划重试
func (client *Client) RetryAntchainAtoWithholdPlan(request *RetryAntchainAtoWithholdPlanRequest) (_result *RetryAntchainAtoWithholdPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RetryAntchainAtoWithholdPlanResponse{}
	_body, _err := client.RetryAntchainAtoWithholdPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 当代扣未成功时，商户可与用户进行沟通补款到支付宝，补款完成后通过代扣重试能力实时触发重试扣款。
//
// Summary: 扣款计划重试
func (client *Client) RetryAntchainAtoWithholdPlanEx(request *RetryAntchainAtoWithholdPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RetryAntchainAtoWithholdPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RetryAntchainAtoWithholdPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.plan.retry"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 当代扣签约时，用户在支付宝侧发起异步解约，此时需要经过商户确认才可以完成解约。saas会通知商户用户的异步解约申请，由商户通过此接口确认是否解约
//
// Summary: 代扣签约的异步解约确认
func (client *Client) ConfirmAntchainAtoWithholdSignasyncunsign(request *ConfirmAntchainAtoWithholdSignasyncunsignRequest) (_result *ConfirmAntchainAtoWithholdSignasyncunsignResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ConfirmAntchainAtoWithholdSignasyncunsignResponse{}
	_body, _err := client.ConfirmAntchainAtoWithholdSignasyncunsignEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 当代扣签约时，用户在支付宝侧发起异步解约，此时需要经过商户确认才可以完成解约。saas会通知商户用户的异步解约申请，由商户通过此接口确认是否解约
//
// Summary: 代扣签约的异步解约确认
func (client *Client) ConfirmAntchainAtoWithholdSignasyncunsignEx(request *ConfirmAntchainAtoWithholdSignasyncunsignRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ConfirmAntchainAtoWithholdSignasyncunsignResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ConfirmAntchainAtoWithholdSignasyncunsignResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.signasyncunsign.confirm"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用于资方将盖章后的合同文件上传
//
// Summary: 资方合同文件上传接口
func (client *Client) UploadAntchainAtoFundFlow(request *UploadAntchainAtoFundFlowRequest) (_result *UploadAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoFundFlowResponse{}
	_body, _err := client.UploadAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用于资方将盖章后的合同文件上传
//
// Summary: 资方合同文件上传接口
func (client *Client) UploadAntchainAtoFundFlowEx(request *UploadAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoFundFlowResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antchain.ato.fund.flow.upload"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			uploadAntchainAtoFundFlowResponse := &UploadAntchainAtoFundFlowResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = uploadAntchainAtoFundFlowResponse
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
	_result = &UploadAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取商户签署后的合同文件，用于资方签署落章
//
// Summary: 资方合同文件获取接口
func (client *Client) GetAntchainAtoFundFlow(request *GetAntchainAtoFundFlowRequest) (_result *GetAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundFlowResponse{}
	_body, _err := client.GetAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取商户签署后的合同文件，用于资方签署落章
//
// Summary: 资方合同文件获取接口
func (client *Client) GetAntchainAtoFundFlowEx(request *GetAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用户资方通知合同签署的状态，一般用于拒绝落章文件时，需要通知拒绝原因
//
// Summary: 资方合同签署状态通知
func (client *Client) RefuseAntchainAtoFundFlow(request *RefuseAntchainAtoFundFlowRequest) (_result *RefuseAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RefuseAntchainAtoFundFlowResponse{}
	_body, _err := client.RefuseAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用户资方通知合同签署的状态，一般用于拒绝落章文件时，需要通知拒绝原因
//
// Summary: 资方合同签署状态通知
func (client *Client) RefuseAntchainAtoFundFlowEx(request *RefuseAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RefuseAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RefuseAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.refuse"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方合同落签
//
// Summary: 资方合同落签
func (client *Client) AuthAntchainAtoFundFlow(request *AuthAntchainAtoFundFlowRequest) (_result *AuthAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AuthAntchainAtoFundFlowResponse{}
	_body, _err := client.AuthAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方合同落签
//
// Summary: 资方合同落签
func (client *Client) AuthAntchainAtoFundFlowEx(request *AuthAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AuthAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AuthAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.auth"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 主动支付创建
//
// Summary: 主动支付创建
func (client *Client) CreateAntchainAtoWithholdActivepay(request *CreateAntchainAtoWithholdActivepayRequest) (_result *CreateAntchainAtoWithholdActivepayResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.CreateAntchainAtoWithholdActivepayEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 主动支付创建
//
// Summary: 主动支付创建
func (client *Client) CreateAntchainAtoWithholdActivepayEx(request *CreateAntchainAtoWithholdActivepayRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoWithholdActivepayResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.activepay.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 主动支付查询
//
// Summary: 主动支付查询
func (client *Client) QueryAntchainAtoWithholdActivepay(request *QueryAntchainAtoWithholdActivepayRequest) (_result *QueryAntchainAtoWithholdActivepayResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.QueryAntchainAtoWithholdActivepayEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 主动支付查询
//
// Summary: 主动支付查询
func (client *Client) QueryAntchainAtoWithholdActivepayEx(request *QueryAntchainAtoWithholdActivepayRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoWithholdActivepayResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.activepay.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 主动支付取消
//
// Summary: 主动支付取消
func (client *Client) CancelAntchainAtoWithholdActivepay(request *CancelAntchainAtoWithholdActivepayRequest) (_result *CancelAntchainAtoWithholdActivepayResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.CancelAntchainAtoWithholdActivepayEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 主动支付取消
//
// Summary: 主动支付取消
func (client *Client) CancelAntchainAtoWithholdActivepayEx(request *CancelAntchainAtoWithholdActivepayRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CancelAntchainAtoWithholdActivepayResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CancelAntchainAtoWithholdActivepayResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.activepay.cancel"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方调用，取消商户履约计划
//
// Summary: 商户履约计划取消
func (client *Client) CancelAntchainAtoFundPlan(request *CancelAntchainAtoFundPlanRequest) (_result *CancelAntchainAtoFundPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAntchainAtoFundPlanResponse{}
	_body, _err := client.CancelAntchainAtoFundPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方调用，取消商户履约计划
//
// Summary: 商户履约计划取消
func (client *Client) CancelAntchainAtoFundPlanEx(request *CancelAntchainAtoFundPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CancelAntchainAtoFundPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CancelAntchainAtoFundPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.plan.cancel"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 通知回调
//
// Summary: 通知回调
func (client *Client) CallbackAntchainAtoFundNotify(request *CallbackAntchainAtoFundNotifyRequest) (_result *CallbackAntchainAtoFundNotifyResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CallbackAntchainAtoFundNotifyResponse{}
	_body, _err := client.CallbackAntchainAtoFundNotifyEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 通知回调
//
// Summary: 通知回调
func (client *Client) CallbackAntchainAtoFundNotifyEx(request *CallbackAntchainAtoFundNotifyRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CallbackAntchainAtoFundNotifyResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CallbackAntchainAtoFundNotifyResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.notify.callback"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 融资放款申请接口
//
// Summary: 融资放款申请接口
func (client *Client) SyncAntchainAtoTradeFinanceloanapply(request *SyncAntchainAtoTradeFinanceloanapplyRequest) (_result *SyncAntchainAtoTradeFinanceloanapplyResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradeFinanceloanapplyResponse{}
	_body, _err := client.SyncAntchainAtoTradeFinanceloanapplyEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 融资放款申请接口
//
// Summary: 融资放款申请接口
func (client *Client) SyncAntchainAtoTradeFinanceloanapplyEx(request *SyncAntchainAtoTradeFinanceloanapplyRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradeFinanceloanapplyResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradeFinanceloanapplyResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.financeloanapply.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户履约查询
//
// Summary: 商户履约查询
func (client *Client) GetAntchainAtoTradeMerchantfulfillment(request *GetAntchainAtoTradeMerchantfulfillmentRequest) (_result *GetAntchainAtoTradeMerchantfulfillmentResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeMerchantfulfillmentResponse{}
	_body, _err := client.GetAntchainAtoTradeMerchantfulfillmentEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户履约查询
//
// Summary: 商户履约查询
func (client *Client) GetAntchainAtoTradeMerchantfulfillmentEx(request *GetAntchainAtoTradeMerchantfulfillmentRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeMerchantfulfillmentResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeMerchantfulfillmentResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.merchantfulfillment.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户还款承诺同步
//
// Summary: 商户还款承诺同步
func (client *Client) SyncAntchainAtoFundMerchantpromise(request *SyncAntchainAtoFundMerchantpromiseRequest) (_result *SyncAntchainAtoFundMerchantpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFundMerchantpromiseResponse{}
	_body, _err := client.SyncAntchainAtoFundMerchantpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户还款承诺同步
//
// Summary: 商户还款承诺同步
func (client *Client) SyncAntchainAtoFundMerchantpromiseEx(request *SyncAntchainAtoFundMerchantpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFundMerchantpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFundMerchantpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.merchantpromise.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 融资放款结果同步
//
// Summary: 融资放款结果同步
func (client *Client) SyncAntchainAtoFundFinanceloanresults(request *SyncAntchainAtoFundFinanceloanresultsRequest) (_result *SyncAntchainAtoFundFinanceloanresultsResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFundFinanceloanresultsResponse{}
	_body, _err := client.SyncAntchainAtoFundFinanceloanresultsEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 融资放款结果同步
//
// Summary: 融资放款结果同步
func (client *Client) SyncAntchainAtoFundFinanceloanresultsEx(request *SyncAntchainAtoFundFinanceloanresultsRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFundFinanceloanresultsResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFundFinanceloanresultsResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.financeloanresults.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 查询用户承诺
//
// Summary: 查询用户承诺
func (client *Client) GetAntchainAtoFundUserpromise(request *GetAntchainAtoFundUserpromiseRequest) (_result *GetAntchainAtoFundUserpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundUserpromiseResponse{}
	_body, _err := client.GetAntchainAtoFundUserpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 查询用户承诺
//
// Summary: 查询用户承诺
func (client *Client) GetAntchainAtoFundUserpromiseEx(request *GetAntchainAtoFundUserpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundUserpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundUserpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.userpromise.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用户履约信息查询（履约承诺+记录）
//
// Summary: 用户履约信息查询（履约承诺+记录）
func (client *Client) GetAntchainAtoTradeUserperformance(request *GetAntchainAtoTradeUserperformanceRequest) (_result *GetAntchainAtoTradeUserperformanceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeUserperformanceResponse{}
	_body, _err := client.GetAntchainAtoTradeUserperformanceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用户履约信息查询（履约承诺+记录）
//
// Summary: 用户履约信息查询（履约承诺+记录）
func (client *Client) GetAntchainAtoTradeUserperformanceEx(request *GetAntchainAtoTradeUserperformanceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeUserperformanceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeUserperformanceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userperformance.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户履约信息查询（履约承诺+履约记录）
//
// Summary: 商户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoTradeMerchantperformance(request *GetAntchainAtoTradeMerchantperformanceRequest) (_result *GetAntchainAtoTradeMerchantperformanceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeMerchantperformanceResponse{}
	_body, _err := client.GetAntchainAtoTradeMerchantperformanceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户履约信息查询（履约承诺+履约记录）
//
// Summary: 商户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoTradeMerchantperformanceEx(request *GetAntchainAtoTradeMerchantperformanceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeMerchantperformanceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeMerchantperformanceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.merchantperformance.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用户履约信息查询（履约承诺+履约记录）
//
// Summary: 用户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoFundUserperformance(request *GetAntchainAtoFundUserperformanceRequest) (_result *GetAntchainAtoFundUserperformanceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundUserperformanceResponse{}
	_body, _err := client.GetAntchainAtoFundUserperformanceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用户履约信息查询（履约承诺+履约记录）
//
// Summary: 用户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoFundUserperformanceEx(request *GetAntchainAtoFundUserperformanceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundUserperformanceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundUserperformanceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.userperformance.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户履约信息查询（履约承诺+履约记录）
//
// Summary: 商户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoFundMerchantperformance(request *GetAntchainAtoFundMerchantperformanceRequest) (_result *GetAntchainAtoFundMerchantperformanceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundMerchantperformanceResponse{}
	_body, _err := client.GetAntchainAtoFundMerchantperformanceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户履约信息查询（履约承诺+履约记录）
//
// Summary: 商户履约信息查询（履约承诺+履约记录）
func (client *Client) GetAntchainAtoFundMerchantperformanceEx(request *GetAntchainAtoFundMerchantperformanceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundMerchantperformanceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundMerchantperformanceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.merchantperformance.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方调用、订单详情获取
//
// Summary: 资方调用、订单详情获取
func (client *Client) GetAntchainAtoFundOrderfullinfo(request *GetAntchainAtoFundOrderfullinfoRequest) (_result *GetAntchainAtoFundOrderfullinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundOrderfullinfoResponse{}
	_body, _err := client.GetAntchainAtoFundOrderfullinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方调用、订单详情获取
//
// Summary: 资方调用、订单详情获取
func (client *Client) GetAntchainAtoFundOrderfullinfoEx(request *GetAntchainAtoFundOrderfullinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundOrderfullinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundOrderfullinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.orderfullinfo.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 调用该接口，追加上传无法在原有链路上签署的合同
//
// Summary: 商户调用合同追加接口
func (client *Client) UploadAntchainAtoSignFlow(request *UploadAntchainAtoSignFlowRequest) (_result *UploadAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoSignFlowResponse{}
	_body, _err := client.UploadAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 调用该接口，追加上传无法在原有链路上签署的合同
//
// Summary: 商户调用合同追加接口
func (client *Client) UploadAntchainAtoSignFlowEx(request *UploadAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoSignFlowResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antchain.ato.sign.flow.upload"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			uploadAntchainAtoSignFlowResponse := &UploadAntchainAtoSignFlowResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = uploadAntchainAtoSignFlowResponse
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
	_result = &UploadAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建退款请求
//
// Summary: 创建退款申请
func (client *Client) CreateAntchainAtoWithholdRefund(request *CreateAntchainAtoWithholdRefundRequest) (_result *CreateAntchainAtoWithholdRefundResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoWithholdRefundResponse{}
	_body, _err := client.CreateAntchainAtoWithholdRefundEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建退款请求
//
// Summary: 创建退款申请
func (client *Client) CreateAntchainAtoWithholdRefundEx(request *CreateAntchainAtoWithholdRefundRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoWithholdRefundResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoWithholdRefundResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.refund.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 退款申请结果查询
//
// Summary: 退款申请结果查询
func (client *Client) QueryAntchainAtoWithholdRefund(request *QueryAntchainAtoWithholdRefundRequest) (_result *QueryAntchainAtoWithholdRefundResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoWithholdRefundResponse{}
	_body, _err := client.QueryAntchainAtoWithholdRefundEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 退款申请结果查询
//
// Summary: 退款申请结果查询
func (client *Client) QueryAntchainAtoWithholdRefundEx(request *QueryAntchainAtoWithholdRefundRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoWithholdRefundResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoWithholdRefundResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.refund.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户调用，修改订单的用户还款承诺
//
// Summary: 用户还款承诺信息修改
func (client *Client) UpdateAntchainAtoTradeUserpromise(request *UpdateAntchainAtoTradeUserpromiseRequest) (_result *UpdateAntchainAtoTradeUserpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.UpdateAntchainAtoTradeUserpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户调用，修改订单的用户还款承诺
//
// Summary: 用户还款承诺信息修改
func (client *Client) UpdateAntchainAtoTradeUserpromiseEx(request *UpdateAntchainAtoTradeUserpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateAntchainAtoTradeUserpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userpromise.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据租户查询合同模板列表
//
// Summary: 查询模板列表
func (client *Client) AllAntchainAtoInnerTemplate(request *AllAntchainAtoInnerTemplateRequest) (_result *AllAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AllAntchainAtoInnerTemplateResponse{}
	_body, _err := client.AllAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据租户查询合同模板列表
//
// Summary: 查询模板列表
func (client *Client) AllAntchainAtoInnerTemplateEx(request *AllAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AllAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AllAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.all"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据模板code查询合同模板版本列表
//
// Summary: 查询魔法库某一模板版本列表
func (client *Client) ListAntchainAtoInnerTemplate(request *ListAntchainAtoInnerTemplateRequest) (_result *ListAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListAntchainAtoInnerTemplateResponse{}
	_body, _err := client.ListAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据模板code查询合同模板版本列表
//
// Summary: 查询魔法库某一模板版本列表
func (client *Client) ListAntchainAtoInnerTemplateEx(request *ListAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ListAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ListAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.list"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据模板code查询指定版本的模板详情
//
// Summary: 查询魔法库模板详情
func (client *Client) DetailAntchainAtoInnerTemplate(request *DetailAntchainAtoInnerTemplateRequest) (_result *DetailAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DetailAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DetailAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据模板code查询指定版本的模板详情
//
// Summary: 查询魔法库模板详情
func (client *Client) DetailAntchainAtoInnerTemplateEx(request *DetailAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DetailAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DetailAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.detail"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，创建魔法库模板
//
// Summary: 创建模板
func (client *Client) CreateAntchainAtoInnerTemplate(request *CreateAntchainAtoInnerTemplateRequest) (_result *CreateAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoInnerTemplateResponse{}
	_body, _err := client.CreateAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，创建魔法库模板
//
// Summary: 创建模板
func (client *Client) CreateAntchainAtoInnerTemplateEx(request *CreateAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，保存魔法库模板
//
// Summary: 保存魔法库模板
func (client *Client) SaveAntchainAtoInnerTemplate(request *SaveAntchainAtoInnerTemplateRequest) (_result *SaveAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SaveAntchainAtoInnerTemplateResponse{}
	_body, _err := client.SaveAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，保存魔法库模板
//
// Summary: 保存魔法库模板
func (client *Client) SaveAntchainAtoInnerTemplateEx(request *SaveAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SaveAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SaveAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.save"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，发布魔法库模板
//
// Summary: 发布魔法库模板
func (client *Client) PublishAntchainAtoInnerTemplate(request *PublishAntchainAtoInnerTemplateRequest) (_result *PublishAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PublishAntchainAtoInnerTemplateResponse{}
	_body, _err := client.PublishAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，发布魔法库模板
//
// Summary: 发布魔法库模板
func (client *Client) PublishAntchainAtoInnerTemplateEx(request *PublishAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PublishAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PublishAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.publish"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据code预览对应魔法库模板
//
// Summary: 预览魔法库模板
func (client *Client) PreviewAntchainAtoInnerTemplate(request *PreviewAntchainAtoInnerTemplateRequest) (_result *PreviewAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PreviewAntchainAtoInnerTemplateResponse{}
	_body, _err := client.PreviewAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据code预览对应魔法库模板
//
// Summary: 预览魔法库模板
func (client *Client) PreviewAntchainAtoInnerTemplateEx(request *PreviewAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PreviewAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PreviewAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.preview"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据code删除对应魔法库模板
//
// Summary: 删除魔法库模板
func (client *Client) DeleteAntchainAtoInnerTemplate(request *DeleteAntchainAtoInnerTemplateRequest) (_result *DeleteAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DeleteAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，根据code删除对应魔法库模板
//
// Summary: 删除魔法库模板
func (client *Client) DeleteAntchainAtoInnerTemplateEx(request *DeleteAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *DeleteAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &DeleteAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.delete"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 内部接口，复制一个魔法库模板
//
// Summary: 复制魔法库模板
func (client *Client) CloneAntchainAtoInnerTemplate(request *CloneAntchainAtoInnerTemplateRequest) (_result *CloneAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CloneAntchainAtoInnerTemplateResponse{}
	_body, _err := client.CloneAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 内部接口，复制一个魔法库模板
//
// Summary: 复制魔法库模板
func (client *Client) CloneAntchainAtoInnerTemplateEx(request *CloneAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CloneAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CloneAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.clone"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用于资方将盖章后的合同文件上传给ISV后，ISV通过该接口通知资方已上传合同
//
// Summary: 资方合同文件已上传确认接口
func (client *Client) NotifyAntchainAtoFundFlow(request *NotifyAntchainAtoFundFlowRequest) (_result *NotifyAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &NotifyAntchainAtoFundFlowResponse{}
	_body, _err := client.NotifyAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用于资方将盖章后的合同文件上传给ISV后，ISV通过该接口通知资方已上传合同
//
// Summary: 资方合同文件已上传确认接口
func (client *Client) NotifyAntchainAtoFundFlowEx(request *NotifyAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *NotifyAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &NotifyAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.notify"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取模板的图片列表
//
// Summary: 获取模板的图片列表
func (client *Client) QueryAntchainAtoInnerTemplateimage(request *QueryAntchainAtoInnerTemplateimageRequest) (_result *QueryAntchainAtoInnerTemplateimageResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoInnerTemplateimageResponse{}
	_body, _err := client.QueryAntchainAtoInnerTemplateimageEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取模板的图片列表
//
// Summary: 获取模板的图片列表
func (client *Client) QueryAntchainAtoInnerTemplateimageEx(request *QueryAntchainAtoInnerTemplateimageRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoInnerTemplateimageResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoInnerTemplateimageResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.templateimage.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 前置签署间联模式订单进件
//
// Summary: 前置签署间联模式订单进件
func (client *Client) SyncAntchainAtoFrontIndirectorder(request *SyncAntchainAtoFrontIndirectorderRequest) (_result *SyncAntchainAtoFrontIndirectorderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFrontIndirectorderResponse{}
	_body, _err := client.SyncAntchainAtoFrontIndirectorderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 前置签署间联模式订单进件
//
// Summary: 前置签署间联模式订单进件
func (client *Client) SyncAntchainAtoFrontIndirectorderEx(request *SyncAntchainAtoFrontIndirectorderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFrontIndirectorderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFrontIndirectorderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.front.indirectorder.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 间联模式-后置模式订单进件
//
// Summary: 间联模式-后置模式订单进件
func (client *Client) SyncAntchainAtoTradeIndirectorder(request *SyncAntchainAtoTradeIndirectorderRequest) (_result *SyncAntchainAtoTradeIndirectorderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradeIndirectorderResponse{}
	_body, _err := client.SyncAntchainAtoTradeIndirectorderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 间联模式-后置模式订单进件
//
// Summary: 间联模式-后置模式订单进件
func (client *Client) SyncAntchainAtoTradeIndirectorderEx(request *SyncAntchainAtoTradeIndirectorderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradeIndirectorderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradeIndirectorderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.indirectorder.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户入驻
//
// Summary: 商户入驻
func (client *Client) RegisterAntchainAtoMerchantexpandMerchant(request *RegisterAntchainAtoMerchantexpandMerchantRequest) (_result *RegisterAntchainAtoMerchantexpandMerchantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RegisterAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.RegisterAntchainAtoMerchantexpandMerchantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户入驻
//
// Summary: 商户入驻
func (client *Client) RegisterAntchainAtoMerchantexpandMerchantEx(request *RegisterAntchainAtoMerchantexpandMerchantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RegisterAntchainAtoMerchantexpandMerchantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RegisterAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.merchant.register"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取临时上传文件链接
//
// Summary: 获取临时上传文件链接
func (client *Client) UploadAntchainAtoMerchantexpandFile(request *UploadAntchainAtoMerchantexpandFileRequest) (_result *UploadAntchainAtoMerchantexpandFileResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoMerchantexpandFileResponse{}
	_body, _err := client.UploadAntchainAtoMerchantexpandFileEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取临时上传文件链接
//
// Summary: 获取临时上传文件链接
func (client *Client) UploadAntchainAtoMerchantexpandFileEx(request *UploadAntchainAtoMerchantexpandFileRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoMerchantexpandFileResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadAntchainAtoMerchantexpandFileResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.file.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户入驻查询
//
// Summary: 商户入驻查询
func (client *Client) QueryAntchainAtoMerchantexpandMerchant(request *QueryAntchainAtoMerchantexpandMerchantRequest) (_result *QueryAntchainAtoMerchantexpandMerchantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.QueryAntchainAtoMerchantexpandMerchantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户入驻查询
//
// Summary: 商户入驻查询
func (client *Client) QueryAntchainAtoMerchantexpandMerchantEx(request *QueryAntchainAtoMerchantexpandMerchantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoMerchantexpandMerchantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.merchant.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 同步已发布的模板
//
// Summary: 同步已发布的模板
func (client *Client) SyncAntchainAtoInnerTemplate(request *SyncAntchainAtoInnerTemplateRequest) (_result *SyncAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoInnerTemplateResponse{}
	_body, _err := client.SyncAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 同步已发布的模板
//
// Summary: 同步已发布的模板
func (client *Client) SyncAntchainAtoInnerTemplateEx(request *SyncAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 更新魔法库模板基本信息
//
// Summary: 更新魔法库模板基本信息
func (client *Client) UpdateAntchainAtoInnerTemplate(request *UpdateAntchainAtoInnerTemplateRequest) (_result *UpdateAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateAntchainAtoInnerTemplateResponse{}
	_body, _err := client.UpdateAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 更新魔法库模板基本信息
//
// Summary: 更新魔法库模板基本信息
func (client *Client) UpdateAntchainAtoInnerTemplateEx(request *UpdateAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户合同模板上传接口
//
// Summary: 商户合同模板上传
func (client *Client) UploadAntchainAtoSignTemplate(request *UploadAntchainAtoSignTemplateRequest) (_result *UploadAntchainAtoSignTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoSignTemplateResponse{}
	_body, _err := client.UploadAntchainAtoSignTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户合同模板上传接口
//
// Summary: 商户合同模板上传
func (client *Client) UploadAntchainAtoSignTemplateEx(request *UploadAntchainAtoSignTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoSignTemplateResponse, _err error) {
	if !tea.BoolValue(util.IsUnset(request.FileObject)) {
		uploadReq := &CreateAntcloudGatewayxFileUploadRequest{
			AuthToken: request.AuthToken,
			ApiCode:   tea.String("antchain.ato.sign.template.upload"),
			FileName:  request.FileObjectName,
		}
		uploadResp, _err := client.CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime)
		if _err != nil {
			return _result, _err
		}

		if !tea.BoolValue(antchainutil.IsSuccess(uploadResp.ResultCode, tea.String("ok"))) {
			uploadAntchainAtoSignTemplateResponse := &UploadAntchainAtoSignTemplateResponse{
				ReqMsgId:   uploadResp.ReqMsgId,
				ResultCode: uploadResp.ResultCode,
				ResultMsg:  uploadResp.ResultMsg,
			}
			_result = uploadAntchainAtoSignTemplateResponse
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
	_result = &UploadAntchainAtoSignTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.template.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 通过模板code更新模板的基本信息，比如模板名称等
//
// Summary: 查询模板的基本信息
func (client *Client) QueryAntchainAtoInnerTemplate(request *QueryAntchainAtoInnerTemplateRequest) (_result *QueryAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoInnerTemplateResponse{}
	_body, _err := client.QueryAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 通过模板code更新模板的基本信息，比如模板名称等
//
// Summary: 查询模板的基本信息
func (client *Client) QueryAntchainAtoInnerTemplateEx(request *QueryAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取模板关联的元素列表信息，包括组件信息
//
// Summary: 获取模板关联的元素列表信息
func (client *Client) QueryAntchainAtoInnerTemplateelementlink(request *QueryAntchainAtoInnerTemplateelementlinkRequest) (_result *QueryAntchainAtoInnerTemplateelementlinkResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoInnerTemplateelementlinkResponse{}
	_body, _err := client.QueryAntchainAtoInnerTemplateelementlinkEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取模板关联的元素列表信息，包括组件信息
//
// Summary: 获取模板关联的元素列表信息
func (client *Client) QueryAntchainAtoInnerTemplateelementlinkEx(request *QueryAntchainAtoInnerTemplateelementlinkRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoInnerTemplateelementlinkResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoInnerTemplateelementlinkResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.templateelementlink.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方资产凭证上传，可以是文本或文件
//
// Summary: 资方资产凭证上传
func (client *Client) UploadAntchainAtoFundCredit(request *UploadAntchainAtoFundCreditRequest) (_result *UploadAntchainAtoFundCreditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoFundCreditResponse{}
	_body, _err := client.UploadAntchainAtoFundCreditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方资产凭证上传，可以是文本或文件
//
// Summary: 资方资产凭证上传
func (client *Client) UploadAntchainAtoFundCreditEx(request *UploadAntchainAtoFundCreditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoFundCreditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadAntchainAtoFundCreditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.credit.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户资产凭证上传，可以是文本或文件
//
// Summary: 商户资产凭证上传，可以是文本或文件
func (client *Client) UploadAntchainAtoSignCredit(request *UploadAntchainAtoSignCreditRequest) (_result *UploadAntchainAtoSignCreditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UploadAntchainAtoSignCreditResponse{}
	_body, _err := client.UploadAntchainAtoSignCreditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户资产凭证上传，可以是文本或文件
//
// Summary: 商户资产凭证上传，可以是文本或文件
func (client *Client) UploadAntchainAtoSignCreditEx(request *UploadAntchainAtoSignCreditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UploadAntchainAtoSignCreditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UploadAntchainAtoSignCreditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.credit.upload"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方资产凭证查询，需要提供订单号或资产包号
//
// Summary: 资方资产凭证查询
func (client *Client) QueryAntchainAtoFundCredit(request *QueryAntchainAtoFundCreditRequest) (_result *QueryAntchainAtoFundCreditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundCreditResponse{}
	_body, _err := client.QueryAntchainAtoFundCreditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方资产凭证查询，需要提供订单号或资产包号
//
// Summary: 资方资产凭证查询
func (client *Client) QueryAntchainAtoFundCreditEx(request *QueryAntchainAtoFundCreditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundCreditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundCreditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.credit.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户资产凭证查询，需要提供订单号或资产包号
//
// Summary: 商户资产凭证查询，需要提供订单号或资产包号
func (client *Client) QueryAntchainAtoSignCredit(request *QueryAntchainAtoSignCreditRequest) (_result *QueryAntchainAtoSignCreditResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoSignCreditResponse{}
	_body, _err := client.QueryAntchainAtoSignCreditEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户资产凭证查询，需要提供订单号或资产包号
//
// Summary: 商户资产凭证查询，需要提供订单号或资产包号
func (client *Client) QueryAntchainAtoSignCreditEx(request *QueryAntchainAtoSignCreditRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoSignCreditResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoSignCreditResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.credit.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商家信息修改
//
// Summary: 商家信息修改
func (client *Client) UpdateAntchainAtoMerchantexpandMerchant(request *UpdateAntchainAtoMerchantexpandMerchantRequest) (_result *UpdateAntchainAtoMerchantexpandMerchantResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.UpdateAntchainAtoMerchantexpandMerchantEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商家信息修改
//
// Summary: 商家信息修改
func (client *Client) UpdateAntchainAtoMerchantexpandMerchantEx(request *UpdateAntchainAtoMerchantexpandMerchantRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateAntchainAtoMerchantexpandMerchantResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateAntchainAtoMerchantexpandMerchantResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.merchant.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 撤销签署流程
//
// Summary: 撤销签署流程
func (client *Client) CancelAntchainAtoSignFlow(request *CancelAntchainAtoSignFlowRequest) (_result *CancelAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAntchainAtoSignFlowResponse{}
	_body, _err := client.CancelAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 撤销签署流程
//
// Summary: 撤销签署流程
func (client *Client) CancelAntchainAtoSignFlowEx(request *CancelAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CancelAntchainAtoSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CancelAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.cancel"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 用户履约承诺替换更新
//
// Summary: 用户履约承诺替换更新
func (client *Client) ReplaceAntchainAtoTradeUserpromise(request *ReplaceAntchainAtoTradeUserpromiseRequest) (_result *ReplaceAntchainAtoTradeUserpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ReplaceAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.ReplaceAntchainAtoTradeUserpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 用户履约承诺替换更新
//
// Summary: 用户履约承诺替换更新
func (client *Client) ReplaceAntchainAtoTradeUserpromiseEx(request *ReplaceAntchainAtoTradeUserpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ReplaceAntchainAtoTradeUserpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ReplaceAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userpromise.replace"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单融资预审申请接口
//
// Summary: 订单融资预审申请接口
func (client *Client) ApplyAntchainAtoTradeFinanceprecheck(request *ApplyAntchainAtoTradeFinanceprecheckRequest) (_result *ApplyAntchainAtoTradeFinanceprecheckResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApplyAntchainAtoTradeFinanceprecheckResponse{}
	_body, _err := client.ApplyAntchainAtoTradeFinanceprecheckEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单融资预审申请接口
//
// Summary: 订单融资预审申请接口
func (client *Client) ApplyAntchainAtoTradeFinanceprecheckEx(request *ApplyAntchainAtoTradeFinanceprecheckRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApplyAntchainAtoTradeFinanceprecheckResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApplyAntchainAtoTradeFinanceprecheckResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.financeprecheck.apply"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 融资预审结果同步
//
// Summary: 融资预审结果同步
func (client *Client) SyncAntchainAtoFundFinanceprecheckresult(request *SyncAntchainAtoFundFinanceprecheckresultRequest) (_result *SyncAntchainAtoFundFinanceprecheckresultResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFundFinanceprecheckresultResponse{}
	_body, _err := client.SyncAntchainAtoFundFinanceprecheckresultEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 融资预审结果同步
//
// Summary: 融资预审结果同步
func (client *Client) SyncAntchainAtoFundFinanceprecheckresultEx(request *SyncAntchainAtoFundFinanceprecheckresultRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFundFinanceprecheckresultResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFundFinanceprecheckresultResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.financeprecheckresult.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方查询代偿户余额
//
// Summary: 代偿户查询
func (client *Client) QueryAntchainAtoFundCompensateaccount(request *QueryAntchainAtoFundCompensateaccountRequest) (_result *QueryAntchainAtoFundCompensateaccountResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundCompensateaccountResponse{}
	_body, _err := client.QueryAntchainAtoFundCompensateaccountEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方查询代偿户余额
//
// Summary: 代偿户查询
func (client *Client) QueryAntchainAtoFundCompensateaccountEx(request *QueryAntchainAtoFundCompensateaccountRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundCompensateaccountResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundCompensateaccountResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.compensateaccount.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 代偿户账户查询
//
// Summary: 代偿户账户查询
func (client *Client) QueryAntchainAtoWithholdCompensateaccount(request *QueryAntchainAtoWithholdCompensateaccountRequest) (_result *QueryAntchainAtoWithholdCompensateaccountResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoWithholdCompensateaccountResponse{}
	_body, _err := client.QueryAntchainAtoWithholdCompensateaccountEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 代偿户账户查询
//
// Summary: 代偿户账户查询
func (client *Client) QueryAntchainAtoWithholdCompensateaccountEx(request *QueryAntchainAtoWithholdCompensateaccountRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoWithholdCompensateaccountResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoWithholdCompensateaccountResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.compensateaccount.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 获取合同存证证明
//
// Summary: 获取合同存证证明
func (client *Client) GetAntchainAtoSignContractcertificate(request *GetAntchainAtoSignContractcertificateRequest) (_result *GetAntchainAtoSignContractcertificateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoSignContractcertificateResponse{}
	_body, _err := client.GetAntchainAtoSignContractcertificateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 获取合同存证证明
//
// Summary: 获取合同存证证明
func (client *Client) GetAntchainAtoSignContractcertificateEx(request *GetAntchainAtoSignContractcertificateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoSignContractcertificateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoSignContractcertificateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.contractcertificate.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 非融转融资
//
// Summary: 非融转融资
func (client *Client) TransferAntchainAtoTradeFinance(request *TransferAntchainAtoTradeFinanceRequest) (_result *TransferAntchainAtoTradeFinanceResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TransferAntchainAtoTradeFinanceResponse{}
	_body, _err := client.TransferAntchainAtoTradeFinanceEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 非融转融资
//
// Summary: 非融转融资
func (client *Client) TransferAntchainAtoTradeFinanceEx(request *TransferAntchainAtoTradeFinanceRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *TransferAntchainAtoTradeFinanceResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &TransferAntchainAtoTradeFinanceResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.finance.transfer"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 更新订单信息
//
// Summary: 更新订单信息
func (client *Client) UpdateAntchainAtoTradeOrder(request *UpdateAntchainAtoTradeOrderRequest) (_result *UpdateAntchainAtoTradeOrderResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateAntchainAtoTradeOrderResponse{}
	_body, _err := client.UpdateAntchainAtoTradeOrderEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 更新订单信息
//
// Summary: 更新订单信息
func (client *Client) UpdateAntchainAtoTradeOrderEx(request *UpdateAntchainAtoTradeOrderRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *UpdateAntchainAtoTradeOrderResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &UpdateAntchainAtoTradeOrderResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.order.update"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 融资订单追加预审资金方
//
// Summary: 融资订单追加预审资金方
func (client *Client) AddAntchainAtoTradeFinanceprecheck(request *AddAntchainAtoTradeFinanceprecheckRequest) (_result *AddAntchainAtoTradeFinanceprecheckResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddAntchainAtoTradeFinanceprecheckResponse{}
	_body, _err := client.AddAntchainAtoTradeFinanceprecheckEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 融资订单追加预审资金方
//
// Summary: 融资订单追加预审资金方
func (client *Client) AddAntchainAtoTradeFinanceprecheckEx(request *AddAntchainAtoTradeFinanceprecheckRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AddAntchainAtoTradeFinanceprecheckResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AddAntchainAtoTradeFinanceprecheckResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.financeprecheck.add"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单融资信息查询接口
//
// Summary: 订单融资信息查询接口
func (client *Client) GetAntchainAtoTradeOrderfinanceinfo(request *GetAntchainAtoTradeOrderfinanceinfoRequest) (_result *GetAntchainAtoTradeOrderfinanceinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeOrderfinanceinfoResponse{}
	_body, _err := client.GetAntchainAtoTradeOrderfinanceinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单融资信息查询接口
//
// Summary: 订单融资信息查询接口
func (client *Client) GetAntchainAtoTradeOrderfinanceinfoEx(request *GetAntchainAtoTradeOrderfinanceinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeOrderfinanceinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeOrderfinanceinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.orderfinanceinfo.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方查询订单融资信息
//
// Summary: 资方查询订单融资信息
func (client *Client) GetAntchainAtoFundOrderfinanceinfo(request *GetAntchainAtoFundOrderfinanceinfoRequest) (_result *GetAntchainAtoFundOrderfinanceinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundOrderfinanceinfoResponse{}
	_body, _err := client.GetAntchainAtoFundOrderfinanceinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方查询订单融资信息
//
// Summary: 资方查询订单融资信息
func (client *Client) GetAntchainAtoFundOrderfinanceinfoEx(request *GetAntchainAtoFundOrderfinanceinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundOrderfinanceinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundOrderfinanceinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.orderfinanceinfo.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单代扣计划延期
//
// Summary: 订单代扣计划延期
func (client *Client) SyncAntchainAtoTradeUserpromisedelay(request *SyncAntchainAtoTradeUserpromisedelayRequest) (_result *SyncAntchainAtoTradeUserpromisedelayResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradeUserpromisedelayResponse{}
	_body, _err := client.SyncAntchainAtoTradeUserpromisedelayEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单代扣计划延期
//
// Summary: 订单代扣计划延期
func (client *Client) SyncAntchainAtoTradeUserpromisedelayEx(request *SyncAntchainAtoTradeUserpromisedelayRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradeUserpromisedelayResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradeUserpromisedelayResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userpromisedelay.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单代扣计划暂停
//
// Summary: 订单代扣计划暂停
func (client *Client) PauseAntchainAtoTradeUserpromise(request *PauseAntchainAtoTradeUserpromiseRequest) (_result *PauseAntchainAtoTradeUserpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &PauseAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.PauseAntchainAtoTradeUserpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单代扣计划暂停
//
// Summary: 订单代扣计划暂停
func (client *Client) PauseAntchainAtoTradeUserpromiseEx(request *PauseAntchainAtoTradeUserpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *PauseAntchainAtoTradeUserpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &PauseAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userpromise.pause"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 代扣计划重启
//
// Summary: 代扣计划重启
func (client *Client) ResumeAntchainAtoTradeUserpromise(request *ResumeAntchainAtoTradeUserpromiseRequest) (_result *ResumeAntchainAtoTradeUserpromiseResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ResumeAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.ResumeAntchainAtoTradeUserpromiseEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 代扣计划重启
//
// Summary: 代扣计划重启
func (client *Client) ResumeAntchainAtoTradeUserpromiseEx(request *ResumeAntchainAtoTradeUserpromiseRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ResumeAntchainAtoTradeUserpromiseResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ResumeAntchainAtoTradeUserpromiseResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.userpromise.resume"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 添加分账绑定关系
//
// Summary: 添加分账绑定关系
func (client *Client) AddAntchainAtoMerchantexpandDividerelation(request *AddAntchainAtoMerchantexpandDividerelationRequest) (_result *AddAntchainAtoMerchantexpandDividerelationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddAntchainAtoMerchantexpandDividerelationResponse{}
	_body, _err := client.AddAntchainAtoMerchantexpandDividerelationEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 添加分账绑定关系
//
// Summary: 添加分账绑定关系
func (client *Client) AddAntchainAtoMerchantexpandDividerelationEx(request *AddAntchainAtoMerchantexpandDividerelationRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AddAntchainAtoMerchantexpandDividerelationResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AddAntchainAtoMerchantexpandDividerelationResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.dividerelation.add"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 分账绑定关系查询
//
// Summary: 分账绑定关系查询
func (client *Client) QueryAntchainAtoMerchantexpandDividerelation(request *QueryAntchainAtoMerchantexpandDividerelationRequest) (_result *QueryAntchainAtoMerchantexpandDividerelationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoMerchantexpandDividerelationResponse{}
	_body, _err := client.QueryAntchainAtoMerchantexpandDividerelationEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 分账绑定关系查询
//
// Summary: 分账绑定关系查询
func (client *Client) QueryAntchainAtoMerchantexpandDividerelationEx(request *QueryAntchainAtoMerchantexpandDividerelationRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoMerchantexpandDividerelationResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoMerchantexpandDividerelationResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.dividerelation.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 合同模板制作根据已有模板新增合同模板文件
//
// Summary: 根据已有模板新增合同模板文件
func (client *Client) AddAntchainAtoInnerTemplate(request *AddAntchainAtoInnerTemplateRequest) (_result *AddAntchainAtoInnerTemplateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddAntchainAtoInnerTemplateResponse{}
	_body, _err := client.AddAntchainAtoInnerTemplateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 合同模板制作根据已有模板新增合同模板文件
//
// Summary: 根据已有模板新增合同模板文件
func (client *Client) AddAntchainAtoInnerTemplateEx(request *AddAntchainAtoInnerTemplateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AddAntchainAtoInnerTemplateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AddAntchainAtoInnerTemplateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.inner.template.add"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: ● 本接口获取用信授权
//
// ●本接口返回成功后，仅代表用信申请成功；不代表订单融资发起申请成功，融资申请结果通过异步消息通知
//
// Summary: 用信申请接口
func (client *Client) ApplyAntchainAtoFundCreditutilization(request *ApplyAntchainAtoFundCreditutilizationRequest) (_result *ApplyAntchainAtoFundCreditutilizationResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApplyAntchainAtoFundCreditutilizationResponse{}
	_body, _err := client.ApplyAntchainAtoFundCreditutilizationEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: ● 本接口获取用信授权
//
// ●本接口返回成功后，仅代表用信申请成功；不代表订单融资发起申请成功，融资申请结果通过异步消息通知
//
// Summary: 用信申请接口
func (client *Client) ApplyAntchainAtoFundCreditutilizationEx(request *ApplyAntchainAtoFundCreditutilizationRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApplyAntchainAtoFundCreditutilizationResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApplyAntchainAtoFundCreditutilizationResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.creditutilization.apply"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 调用说明：
//
// ●本接口用于授信额度试算完成后同步授信结果。
//
// Summary: 授信结果同步接口
func (client *Client) SyncAntchainAtoFundCreditgranting(request *SyncAntchainAtoFundCreditgrantingRequest) (_result *SyncAntchainAtoFundCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.SyncAntchainAtoFundCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 调用说明：
//
// ●本接口用于授信额度试算完成后同步授信结果。
//
// Summary: 授信结果同步接口
func (client *Client) SyncAntchainAtoFundCreditgrantingEx(request *SyncAntchainAtoFundCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFundCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.creditgranting.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 本接口用于授信授权。本接口返回成功后，代表授权申请已发起。如果授权通过，会发送异步通知。
//
// Summary: 授信授权申请接口
func (client *Client) AuthAntchainAtoFundCreditgranting(request *AuthAntchainAtoFundCreditgrantingRequest) (_result *AuthAntchainAtoFundCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AuthAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.AuthAntchainAtoFundCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 本接口用于授信授权。本接口返回成功后，代表授权申请已发起。如果授权通过，会发送异步通知。
//
// Summary: 授信授权申请接口
func (client *Client) AuthAntchainAtoFundCreditgrantingEx(request *AuthAntchainAtoFundCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AuthAntchainAtoFundCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AuthAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.creditgranting.auth"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 本接口用于查询授信结果
//
// Summary: 授信结果查询
func (client *Client) QueryAntchainAtoFundCreditgranting(request *QueryAntchainAtoFundCreditgrantingRequest) (_result *QueryAntchainAtoFundCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.QueryAntchainAtoFundCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 本接口用于查询授信结果
//
// Summary: 授信结果查询
func (client *Client) QueryAntchainAtoFundCreditgrantingEx(request *QueryAntchainAtoFundCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.creditgranting.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 授权信息查询
//
// Summary: 授权信息查询
func (client *Client) QueryAntchainAtoFundCreditauth(request *QueryAntchainAtoFundCreditauthRequest) (_result *QueryAntchainAtoFundCreditauthResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundCreditauthResponse{}
	_body, _err := client.QueryAntchainAtoFundCreditauthEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 授权信息查询
//
// Summary: 授权信息查询
func (client *Client) QueryAntchainAtoFundCreditauthEx(request *QueryAntchainAtoFundCreditauthRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundCreditauthResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundCreditauthResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.creditauth.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资产包详情查询
//
// Summary: 资产包详情查询
func (client *Client) QueryAntchainAtoFundAssetpackage(request *QueryAntchainAtoFundAssetpackageRequest) (_result *QueryAntchainAtoFundAssetpackageResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundAssetpackageResponse{}
	_body, _err := client.QueryAntchainAtoFundAssetpackageEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资产包详情查询
//
// Summary: 资产包详情查询
func (client *Client) QueryAntchainAtoFundAssetpackageEx(request *QueryAntchainAtoFundAssetpackageRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundAssetpackageResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundAssetpackageResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.assetpackage.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 调用说明：
//
// 1.当商户通过其他方式还款后，通过次接口同步信息，同步完成后会将扣款进行取消
//
// Summary: 商户履约其他方式还款（单期取消）
func (client *Client) RepayAntchainAtoFundPlan(request *RepayAntchainAtoFundPlanRequest) (_result *RepayAntchainAtoFundPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RepayAntchainAtoFundPlanResponse{}
	_body, _err := client.RepayAntchainAtoFundPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 调用说明：
//
// 1.当商户通过其他方式还款后，通过次接口同步信息，同步完成后会将扣款进行取消
//
// Summary: 商户履约其他方式还款（单期取消）
func (client *Client) RepayAntchainAtoFundPlanEx(request *RepayAntchainAtoFundPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RepayAntchainAtoFundPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RepayAntchainAtoFundPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.plan.repay"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方代偿签约链接获取
//
// Summary: 资方代偿签约链接获取
func (client *Client) GetAntchainAtoFundCompensatesignurl(request *GetAntchainAtoFundCompensatesignurlRequest) (_result *GetAntchainAtoFundCompensatesignurlResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoFundCompensatesignurlResponse{}
	_body, _err := client.GetAntchainAtoFundCompensatesignurlEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方代偿签约链接获取
//
// Summary: 资方代偿签约链接获取
func (client *Client) GetAntchainAtoFundCompensatesignurlEx(request *GetAntchainAtoFundCompensatesignurlRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoFundCompensatesignurlResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoFundCompensatesignurlResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.compensatesignurl.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 转账代偿签约结果确认
//
// Summary: 转账代偿签约结果确认
func (client *Client) ConfirmAntchainAtoFundCompensate(request *ConfirmAntchainAtoFundCompensateRequest) (_result *ConfirmAntchainAtoFundCompensateResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ConfirmAntchainAtoFundCompensateResponse{}
	_body, _err := client.ConfirmAntchainAtoFundCompensateEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 转账代偿签约结果确认
//
// Summary: 转账代偿签约结果确认
func (client *Client) ConfirmAntchainAtoFundCompensateEx(request *ConfirmAntchainAtoFundCompensateRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ConfirmAntchainAtoFundCompensateResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ConfirmAntchainAtoFundCompensateResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.compensate.confirm"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 重试pending状态的代扣计划
//
// Summary: 重试pending状态的代扣计划
func (client *Client) RetryAntchainAtoWithholdPlanpending(request *RetryAntchainAtoWithholdPlanpendingRequest) (_result *RetryAntchainAtoWithholdPlanpendingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RetryAntchainAtoWithholdPlanpendingResponse{}
	_body, _err := client.RetryAntchainAtoWithholdPlanpendingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 重试pending状态的代扣计划
//
// Summary: 重试pending状态的代扣计划
func (client *Client) RetryAntchainAtoWithholdPlanpendingEx(request *RetryAntchainAtoWithholdPlanpendingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RetryAntchainAtoWithholdPlanpendingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RetryAntchainAtoWithholdPlanpendingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.planpending.retry"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 分账pending重试
//
// Summary: 分账pending重试
func (client *Client) RetryAntchainAtoWithholdDividepending(request *RetryAntchainAtoWithholdDividependingRequest) (_result *RetryAntchainAtoWithholdDividependingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RetryAntchainAtoWithholdDividependingResponse{}
	_body, _err := client.RetryAntchainAtoWithholdDividependingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 分账pending重试
//
// Summary: 分账pending重试
func (client *Client) RetryAntchainAtoWithholdDividependingEx(request *RetryAntchainAtoWithholdDividependingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *RetryAntchainAtoWithholdDividependingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &RetryAntchainAtoWithholdDividependingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.withhold.dividepending.retry"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: promo订单信息同步
//
// Summary: promo订单信息同步
func (client *Client) SyncAntchainAtoTradePromoorderinfo(request *SyncAntchainAtoTradePromoorderinfoRequest) (_result *SyncAntchainAtoTradePromoorderinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradePromoorderinfoResponse{}
	_body, _err := client.SyncAntchainAtoTradePromoorderinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: promo订单信息同步
//
// Summary: promo订单信息同步
func (client *Client) SyncAntchainAtoTradePromoorderinfoEx(request *SyncAntchainAtoTradePromoorderinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradePromoorderinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradePromoorderinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.promoorderinfo.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 二级户进件绑定结算卡信息
//
// Summary: 二级户进件绑定结算卡信息
func (client *Client) BindAntchainAtoMerchantexpandSettlecard(request *BindAntchainAtoMerchantexpandSettlecardRequest) (_result *BindAntchainAtoMerchantexpandSettlecardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &BindAntchainAtoMerchantexpandSettlecardResponse{}
	_body, _err := client.BindAntchainAtoMerchantexpandSettlecardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 二级户进件绑定结算卡信息
//
// Summary: 二级户进件绑定结算卡信息
func (client *Client) BindAntchainAtoMerchantexpandSettlecardEx(request *BindAntchainAtoMerchantexpandSettlecardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *BindAntchainAtoMerchantexpandSettlecardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &BindAntchainAtoMerchantexpandSettlecardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.merchantexpand.settlecard.bind"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资产订单同步
//
// Summary: 资产订单同步
func (client *Client) SyncAntchainAtoTradeReceiptorderfullinfo(request *SyncAntchainAtoTradeReceiptorderfullinfoRequest) (_result *SyncAntchainAtoTradeReceiptorderfullinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoTradeReceiptorderfullinfoResponse{}
	_body, _err := client.SyncAntchainAtoTradeReceiptorderfullinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资产订单同步
//
// Summary: 资产订单同步
func (client *Client) SyncAntchainAtoTradeReceiptorderfullinfoEx(request *SyncAntchainAtoTradeReceiptorderfullinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoTradeReceiptorderfullinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoTradeReceiptorderfullinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.receiptorderfullinfo.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 订单信息查询（新）
//
// Summary: 订单获取
func (client *Client) GetAntchainAtoTradeOrderfullinfo(request *GetAntchainAtoTradeOrderfullinfoRequest) (_result *GetAntchainAtoTradeOrderfullinfoResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAntchainAtoTradeOrderfullinfoResponse{}
	_body, _err := client.GetAntchainAtoTradeOrderfullinfoEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 订单信息查询（新）
//
// Summary: 订单获取
func (client *Client) GetAntchainAtoTradeOrderfullinfoEx(request *GetAntchainAtoTradeOrderfullinfoRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *GetAntchainAtoTradeOrderfullinfoResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &GetAntchainAtoTradeOrderfullinfoResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.orderfullinfo.get"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方提交合同签署
//
// Summary: 资方提交合同签署
func (client *Client) SubmitAntchainAtoFundFlow(request *SubmitAntchainAtoFundFlowRequest) (_result *SubmitAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitAntchainAtoFundFlowResponse{}
	_body, _err := client.SubmitAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方提交合同签署
//
// Summary: 资方提交合同签署
func (client *Client) SubmitAntchainAtoFundFlowEx(request *SubmitAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SubmitAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SubmitAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.submit"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方合同流程撤销
//
// Summary: 资方合同流程撤销
func (client *Client) CancelAntchainAtoFundFlow(request *CancelAntchainAtoFundFlowRequest) (_result *CancelAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelAntchainAtoFundFlowResponse{}
	_body, _err := client.CancelAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方合同流程撤销
//
// Summary: 资方合同流程撤销
func (client *Client) CancelAntchainAtoFundFlowEx(request *CancelAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CancelAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CancelAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.cancel"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方自有合同同步
//
// Summary: 资方自有合同同步
func (client *Client) SyncAntchainAtoFundFlow(request *SyncAntchainAtoFundFlowRequest) (_result *SyncAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SyncAntchainAtoFundFlowResponse{}
	_body, _err := client.SyncAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方自有合同同步
//
// Summary: 资方自有合同同步
func (client *Client) SyncAntchainAtoFundFlowEx(request *SyncAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SyncAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SyncAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.sync"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 资方自有合同签署
//
// Summary: 资方自有合同签署
func (client *Client) SignAntchainAtoFundFlow(request *SignAntchainAtoFundFlowRequest) (_result *SignAntchainAtoFundFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SignAntchainAtoFundFlowResponse{}
	_body, _err := client.SignAntchainAtoFundFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 资方自有合同签署
//
// Summary: 资方自有合同签署
func (client *Client) SignAntchainAtoFundFlowEx(request *SignAntchainAtoFundFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *SignAntchainAtoFundFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &SignAntchainAtoFundFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.flow.sign"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 提交授信申请
//
// Summary: 提交授信申请
func (client *Client) ApplyAntchainAtoTradeCreditgranting(request *ApplyAntchainAtoTradeCreditgrantingRequest) (_result *ApplyAntchainAtoTradeCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ApplyAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.ApplyAntchainAtoTradeCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 提交授信申请
//
// Summary: 提交授信申请
func (client *Client) ApplyAntchainAtoTradeCreditgrantingEx(request *ApplyAntchainAtoTradeCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ApplyAntchainAtoTradeCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ApplyAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.creditgranting.apply"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 授信信息查询
//
// Summary: 授信信息查询
func (client *Client) QueryAntchainAtoTradeCreditgranting(request *QueryAntchainAtoTradeCreditgrantingRequest) (_result *QueryAntchainAtoTradeCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.QueryAntchainAtoTradeCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 授信信息查询
//
// Summary: 授信信息查询
func (client *Client) QueryAntchainAtoTradeCreditgrantingEx(request *QueryAntchainAtoTradeCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoTradeCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.creditgranting.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 授信授权申请
//
// Summary: 授信授权申请
func (client *Client) AuthAntchainAtoTradeCreditgranting(request *AuthAntchainAtoTradeCreditgrantingRequest) (_result *AuthAntchainAtoTradeCreditgrantingResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AuthAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.AuthAntchainAtoTradeCreditgrantingEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 授信授权申请
//
// Summary: 授信授权申请
func (client *Client) AuthAntchainAtoTradeCreditgrantingEx(request *AuthAntchainAtoTradeCreditgrantingRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *AuthAntchainAtoTradeCreditgrantingResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &AuthAntchainAtoTradeCreditgrantingResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.creditgranting.auth"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 商户查询授权
//
// Summary: 商户查询授权
func (client *Client) QueryAntchainAtoTradeCreditauth(request *QueryAntchainAtoTradeCreditauthRequest) (_result *QueryAntchainAtoTradeCreditauthResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoTradeCreditauthResponse{}
	_body, _err := client.QueryAntchainAtoTradeCreditauthEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 商户查询授权
//
// Summary: 商户查询授权
func (client *Client) QueryAntchainAtoTradeCreditauthEx(request *QueryAntchainAtoTradeCreditauthRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoTradeCreditauthResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoTradeCreditauthResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.creditauth.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 标准合同创建接口
//
// Summary: 标准合同创建接口
func (client *Client) CreateAntchainAtoSignFlow(request *CreateAntchainAtoSignFlowRequest) (_result *CreateAntchainAtoSignFlowResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateAntchainAtoSignFlowResponse{}
	_body, _err := client.CreateAntchainAtoSignFlowEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 标准合同创建接口
//
// Summary: 标准合同创建接口
func (client *Client) CreateAntchainAtoSignFlowEx(request *CreateAntchainAtoSignFlowRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *CreateAntchainAtoSignFlowResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &CreateAntchainAtoSignFlowResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.sign.flow.create"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 支付宝结算到卡交易流水任务创建接口
//
// Summary: 支付宝结算到卡交易流水任务创建接口
func (client *Client) InitAntchainAtoFundAlipaysettletocard(request *InitAntchainAtoFundAlipaysettletocardRequest) (_result *InitAntchainAtoFundAlipaysettletocardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &InitAntchainAtoFundAlipaysettletocardResponse{}
	_body, _err := client.InitAntchainAtoFundAlipaysettletocardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 支付宝结算到卡交易流水任务创建接口
//
// Summary: 支付宝结算到卡交易流水任务创建接口
func (client *Client) InitAntchainAtoFundAlipaysettletocardEx(request *InitAntchainAtoFundAlipaysettletocardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *InitAntchainAtoFundAlipaysettletocardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &InitAntchainAtoFundAlipaysettletocardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.alipaysettletocard.init"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 支付宝结算到卡流水任务结果查询接口
//
// Summary: 支付宝结算到卡流水任务结果查询接口
func (client *Client) QueryAntchainAtoFundAlipaysettletocard(request *QueryAntchainAtoFundAlipaysettletocardRequest) (_result *QueryAntchainAtoFundAlipaysettletocardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoFundAlipaysettletocardResponse{}
	_body, _err := client.QueryAntchainAtoFundAlipaysettletocardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 支付宝结算到卡流水任务结果查询接口
//
// Summary: 支付宝结算到卡流水任务结果查询接口
func (client *Client) QueryAntchainAtoFundAlipaysettletocardEx(request *QueryAntchainAtoFundAlipaysettletocardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoFundAlipaysettletocardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoFundAlipaysettletocardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.alipaysettletocard.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 创建结算到卡交易流水任务接口
//
// Summary: 创建结算到卡交易流水任务接口
func (client *Client) InitAntchainAtoTradeSettletocard(request *InitAntchainAtoTradeSettletocardRequest) (_result *InitAntchainAtoTradeSettletocardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &InitAntchainAtoTradeSettletocardResponse{}
	_body, _err := client.InitAntchainAtoTradeSettletocardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 创建结算到卡交易流水任务接口
//
// Summary: 创建结算到卡交易流水任务接口
func (client *Client) InitAntchainAtoTradeSettletocardEx(request *InitAntchainAtoTradeSettletocardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *InitAntchainAtoTradeSettletocardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &InitAntchainAtoTradeSettletocardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.settletocard.init"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 下载结算到卡流水任务接口
//
// Summary: 下载结算到卡流水任务接口
func (client *Client) QueryAntchainAtoTradeSettletocard(request *QueryAntchainAtoTradeSettletocardRequest) (_result *QueryAntchainAtoTradeSettletocardResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntchainAtoTradeSettletocardResponse{}
	_body, _err := client.QueryAntchainAtoTradeSettletocardEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 下载结算到卡流水任务接口
//
// Summary: 下载结算到卡流水任务接口
func (client *Client) QueryAntchainAtoTradeSettletocardEx(request *QueryAntchainAtoTradeSettletocardRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntchainAtoTradeSettletocardResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntchainAtoTradeSettletocardResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.trade.settletocard.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 新融资状态机资方主动重试接口
//
// Summary: 新融资状态机资方主动重试接口
func (client *Client) ExecAntchainAtoFundPlan(request *ExecAntchainAtoFundPlanRequest) (_result *ExecAntchainAtoFundPlanResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ExecAntchainAtoFundPlanResponse{}
	_body, _err := client.ExecAntchainAtoFundPlanEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 新融资状态机资方主动重试接口
//
// Summary: 新融资状态机资方主动重试接口
func (client *Client) ExecAntchainAtoFundPlanEx(request *ExecAntchainAtoFundPlanRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ExecAntchainAtoFundPlanResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ExecAntchainAtoFundPlanResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antchain.ato.fund.plan.exec"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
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

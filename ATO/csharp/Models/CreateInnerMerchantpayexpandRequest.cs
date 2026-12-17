// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class CreateInnerMerchantpayexpandRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 租户ID
        [NameInMap("tenant_id")]
        [Validation(Required=true)]
        public string TenantId { get; set; }

        // 公司信息
        [NameInMap("company_info")]
        [Validation(Required=true)]
        public CompanyInfo CompanyInfo { get; set; }

        // 法人信息
        [NameInMap("legal_info")]
        [Validation(Required=true)]
        public LegalInfo LegalInfo { get; set; }

        // 应用信息
        [NameInMap("application_info")]
        [Validation(Required=true)]
        public ApplicationInfo ApplicationInfo { get; set; }

        // 是否直接提交
        // SUBMITTED 直接提交
        // STAGE 暂存
        [NameInMap("submit")]
        [Validation(Required=true)]
        public string Submit { get; set; }

        // 进件模式
        // DIRECT(直连进件)
        // AGENT(代理进件)
        [NameInMap("expand_mode")]
        [Validation(Required=true)]
        public string ExpandMode { get; set; }

        // expand_mode=_AGENT_ 必填
        [NameInMap("sub_tenant_id")]
        [Validation(Required=false)]
        public string SubTenantId { get; set; }

        // 操作人名称
        [NameInMap("user_name")]
        [Validation(Required=true)]
        public string UserName { get; set; }

        // 第一次暂存或保存可以不传，后端直接生成
        [NameInMap("pay_expand_id")]
        [Validation(Required=false)]
        public string PayExpandId { get; set; }

        // true允许重复进件，false不允许重复进件
        [NameInMap("allow_duplicate")]
        [Validation(Required=false)]
        public bool? AllowDuplicate { get; set; }

        // 支付渠道
        // JDPAY
        // ALIPAY
        [NameInMap("pay_channel")]
        [Validation(Required=false)]
        public string PayChannel { get; set; }

        // 京东进件控股信息
        [NameInMap("merchant_holding_info")]
        [Validation(Required=false)]
        public MerchantHoldingInfo MerchantHoldingInfo { get; set; }

        //  京东进件结算信息
        [NameInMap("merchant_settle_info")]
        [Validation(Required=false)]
        public MerchantSettleInfo MerchantSettleInfo { get; set; }

        // traceId
        [NameInMap("trace_id")]
        [Validation(Required=false)]
        public string TraceId { get; set; }

        // 是否需要开通代扣，默认是
        [NameInMap("need_withholding")]
        [Validation(Required=false)]
        public bool? NeedWithholding { get; set; }

        // 是否需要开通预授权，默认否
        [NameInMap("need_pre_auth_pay")]
        [Validation(Required=false)]
        public bool? NeedPreAuthPay { get; set; }

        // 京东进件参数 PROTOCOL_PAY 协议支付 （默认值） AGGREGATE_PAY 聚合支付
        [NameInMap("product_service")]
        [Validation(Required=false)]
        public string ProductService { get; set; }

    }

}

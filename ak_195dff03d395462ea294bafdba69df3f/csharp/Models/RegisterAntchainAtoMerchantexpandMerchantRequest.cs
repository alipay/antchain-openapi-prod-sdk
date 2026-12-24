// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.Ak_195dff03d395462ea294bafdba69df3f.Models
{
    public class RegisterAntchainAtoMerchantexpandMerchantRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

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
        [Validation(Required=false)]
        public ApplicationInfo ApplicationInfo { get; set; }

        // 进件模式 DIRECT(直连进件) AGENT(代理进件)
        [NameInMap("expand_mode")]
        [Validation(Required=true)]
        public string ExpandMode { get; set; }

        // expand_mode=_AGENT_ 必填
        [NameInMap("sub_tenant_id")]
        [Validation(Required=false)]
        public string SubTenantId { get; set; }

        // 京东商家控股信息
        [NameInMap("merchant_holding_info")]
        [Validation(Required=false)]
        public MerchantHoldingInfo MerchantHoldingInfo { get; set; }

        // 京东商家结算信息
        [NameInMap("merchant_settle_info")]
        [Validation(Required=false)]
        public MerchantSettleInfo MerchantSettleInfo { get; set; }

        // 支付渠道
        // ALIPAY（默认）
        // JDPAY
        // RECEIPT_COUPON（立减金金融）
        [NameInMap("pay_channel")]
        [Validation(Required=false)]
        public string PayChannel { get; set; }

        // 角色
        // MERCHANT（默认）
        // FINANCIER
        [NameInMap("role")]
        [Validation(Required=false)]
        public string Role { get; set; }

        // 商家进件时，可自行选择是否需要开通周期代扣产品，默认开通
        // false：不开通
        [NameInMap("need_withholding")]
        [Validation(Required=false)]
        public bool? NeedWithholding { get; set; }

        // 是否开通“预授权支付”,默认否
        [NameInMap("need_pre_auth_pay")]
        [Validation(Required=false)]
        public bool? NeedPreAuthPay { get; set; }

        // 京东进件参数
        // PROTOCOL_PAY	协议支付	（默认值）
        // AGGREGATE_PAY	聚合支付
        [NameInMap("product_service")]
        [Validation(Required=false)]
        public string ProductService { get; set; }

    }

}

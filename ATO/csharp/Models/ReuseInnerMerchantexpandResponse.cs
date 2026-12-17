// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ReuseInnerMerchantexpandResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 应用信息
        [NameInMap("application_info")]
        [Validation(Required=false)]
        public ApplicationInfo ApplicationInfo { get; set; }

        // 京东商户控股信息
        [NameInMap("merchant_holding_info")]
        [Validation(Required=false)]
        public MerchantHoldingInfo MerchantHoldingInfo { get; set; }

        // 京东商户结算信息
        [NameInMap("merchant_settle_info")]
        [Validation(Required=false)]
        public MerchantSettleInfo MerchantSettleInfo { get; set; }

        // 支付渠道 
        // JDPAY 
        // ALIPAY
        [NameInMap("pay_channel")]
        [Validation(Required=false)]
        public string PayChannel { get; set; }

        // 开户许可证
        [NameInMap("bank_opening_license_file")]
        [Validation(Required=false)]
        public FileInfo BankOpeningLicenseFile { get; set; }

        // 商户和租赁平台合作协议图片
        [NameInMap("cooperation_agreement_file")]
        [Validation(Required=false)]
        public FileInfo CooperationAgreementFile { get; set; }

    }

}

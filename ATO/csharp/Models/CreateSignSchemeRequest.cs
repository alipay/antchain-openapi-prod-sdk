// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class CreateSignSchemeRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 订单号，须为商户名下短租订单且处于已进件状态（未建单）
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 商户社会信用代码
        [NameInMap("merchant_id")]
        [Validation(Required=true)]
        public string MerchantId { get; set; }

        // 押金方案
        [NameInMap("deposit_type")]
        [Validation(Required=true)]
        public string DepositType { get; set; }

        // 信用减免金额（分）。仅免押=depositAmount，仅预授权=0，免押&预授权 ∈ (0, depositAmount)
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 预授权申请冻结额（分）。仅预授权=depositAmount；免押&预授权满足 0 < preauth_amount ≤ depositAmount；仅免押=0
        [NameInMap("preauth_amount")]
        [Validation(Required=false)]
        public long? PreauthAmount { get; set; }

        // 签约后允许的超期时长（分钟）；签约完成时随订单域 signed 透传，用于订单侧计算关单时间
        [NameInMap("signed_overdue_minutes")]
        [Validation(Required=true)]
        public long? SignedOverdueMinutes { get; set; }

        // 签约场景：RENTAL（短租）
        [NameInMap("scene")]
        [Validation(Required=true)]
        public string Scene { get; set; }

        // 是否需要合同签署
        [NameInMap("contract_enabled")]
        [Validation(Required=true)]
        public bool? ContractEnabled { get; set; }

    }

}

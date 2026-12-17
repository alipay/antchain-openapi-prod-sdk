// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ModifySignSchemeRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 订单号，须为商户名下短租订单，且尚未发起签约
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

        // 签约后允许的超期时长（分钟）；建单/修改落库后用于签约完成时 signed 透传
        [NameInMap("signed_overdue_minutes")]
        [Validation(Required=true)]
        public long? SignedOverdueMinutes { get; set; }

    }

}

// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ResetAcctTradeorderbreachRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 平台的统一社会信用代码，长度大于0小于等于200
        [NameInMap("platform_id")]
        [Validation(Required=true)]
        public string PlatformId { get; set; }

        // 签约单号，长度不可超过50
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 交易订单号，长度大于6小于50
        [NameInMap("acct_trade_order_id")]
        [Validation(Required=true)]
        public string AcctTradeOrderId { get; set; }

        // 撤销类型：BREACH_REVOCATION（平台主动撤销违约）、BUYER_WITHDRAW（买家主动撤销违约）
        [NameInMap("revoke_type")]
        [Validation(Required=true)]
        public string RevokeType { get; set; }

        // 撤销描述，长度小于等于64
        [NameInMap("revoke_desc")]
        [Validation(Required=false)]
        public string RevokeDesc { get; set; }

    }

}

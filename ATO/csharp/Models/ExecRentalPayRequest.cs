// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class ExecRentalPayRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 订单单号
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 商家本次扣款请求号
        [NameInMap("request_no")]
        [Validation(Required=true)]
        public string RequestNo { get; set; }

        // 扣款金额(分)
        [NameInMap("deduct_amount")]
        [Validation(Required=true)]
        public long? DeductAmount { get; set; }

        // 扣款原因
        [NameInMap("deduct_reason")]
        [Validation(Required=true)]
        public string DeductReason { get; set; }

        // 扣款类型
        // WITHHOLD:代扣
        // PREAUTH:预授权
        [NameInMap("deduct_type")]
        [Validation(Required=true)]
        public string DeductType { get; set; }

    }

}

// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QueryRentalPayRequest : TeaModel {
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

        // 商家本次扣款请求号,用于定位指令
        // 如果传递返回最新的
        [NameInMap("request_no")]
        [Validation(Required=false)]
        public string RequestNo { get; set; }

        // 扣款类型 WITHHOLD:代扣 PREAUTH:预授权
        [NameInMap("deduct_type")]
        [Validation(Required=true)]
        public string DeductType { get; set; }

    }

}

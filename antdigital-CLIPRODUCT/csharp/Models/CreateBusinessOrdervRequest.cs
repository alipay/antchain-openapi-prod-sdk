// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CLIPRODUCT.Models
{
    public class CreateBusinessOrdervRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 订单编号
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 订单名称
        [NameInMap("order_name")]
        [Validation(Required=true)]
        public string OrderName { get; set; }

        // 订单金额
        [NameInMap("order_amount")]
        [Validation(Required=false)]
        public long? OrderAmount { get; set; }

        // 订单名称
        [NameInMap("order_namez")]
        [Validation(Required=true)]
        public string OrderNamez { get; set; }

    }

}
